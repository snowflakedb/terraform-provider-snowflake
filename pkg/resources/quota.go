package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var quotaSchema = map[string]*schema.Schema{
	"name": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      blocklistedCharactersFieldDescription("Specifies the identifier for the quota; must be unique for the database and schema in which the quota is created."),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
	"database": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      blocklistedCharactersFieldDescription("The database in which to create the quota."),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
	"schema": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      blocklistedCharactersFieldDescription("The schema in which to create the quota."),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
	"comment": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Specifies a comment for the quota.",
	},
	"shared_resources": {
		Type:     schema.TypeSet,
		Optional: true,
		Set:      quotaSharedResourceHash,
		Description: joinWithSpace(
			"Resources (domains) whose spend counts toward the quota.",
			"A quota can monitor either the WAREHOUSE domain or the AI domains, not both, and a domain either as a whole or by its instances.",
		),
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"domain": {
					Type:             schema.TypeString,
					Required:         true,
					Description:      joinWithSpace("Monitored domain.", enumValuesDescription(sdk.AllQuotaSharedResourceDomains)),
					ValidateDiagFunc: sdkValidation(sdk.ToQuotaSharedResourceDomain),
					DiffSuppressFunc: NormalizeAndCompare(sdk.ToQuotaSharedResourceDomain),
				},
				"instance": {
					Type:     schema.TypeString,
					Optional: true,
					Description: joinWithSpace(
						"A single instance of the domain; if not set, the whole domain is monitored.",
						"For `AI FUNCTION` and `SNOWFLAKE COCO`, the instance name (e.g. `AI_CLASSIFY`, `SNOWFLAKE_COCO_CLI`).",
						"For `CORTEX AGENT`, the fully qualified agent name; Snowflake returns only the agent's name, so Cortex agents are neither imported nor checked for external changes.",
						"For `WAREHOUSE`, `SNOWFLAKE COWORK` (a Snowflake Intelligence object), and `AI GATEWAY`, the object name.",
					),
					DiffSuppressFunc: suppressQuotaSharedResourceInstance,
				},
			},
		},
	},
	"user_tags": {
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Description: "Applies the quota to users with the given tags.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"operator": {
					Type:             schema.TypeString,
					Required:         true,
					Description:      joinWithSpace("How the tags are combined.", enumValuesDescription(quotaUserTagsOperators)),
					ValidateDiagFunc: sdkValidation(toQuotaUserTagsOperatorToCombineTags),
					DiffSuppressFunc: NormalizeAndCompare(toQuotaUserTagsOperatorToCombineTags),
				},
				"tag": func() *schema.Schema {
					s := quotaTagValueSchema("Tag and value pairs that select the users.")
					s.Required = true
					s.MinItems = 1
					return s
				}(),
			},
		},
	},
	"excluded_user_tags": func() *schema.Schema {
		s := quotaTagValueSchema("Excludes the users with the given tag and value from the quota.")
		s.Optional = true
		return s
	}(),
	"included_users": {
		Type:             schema.TypeSet,
		Optional:         true,
		Elem:             &schema.Schema{Type: schema.TypeString},
		DiffSuppressFunc: SuppressIfAny(NormalizeAndCompareIdentifiersInSet("included_users"), IgnoreCaseInSet("included_users")),
		Description:      relatedResourceDescription("Names of individual users the quota applies to. Names are resolved case-insensitively.", resources.User),
	},
	"excluded_users": {
		Type:             schema.TypeSet,
		Optional:         true,
		Elem:             &schema.Schema{Type: schema.TypeString},
		DiffSuppressFunc: SuppressIfAny(NormalizeAndCompareIdentifiersInSet("excluded_users"), IgnoreCaseInSet("excluded_users")),
		Description:      relatedResourceDescription("Names of individual users excluded from the quota. Names are resolved case-insensitively.", resources.User),
	},
	"per_user_limit_monthly": quotaPerUserLimitSchema("monthly"),
	"per_user_limit_weekly":  quotaPerUserLimitSchema("weekly"),
	"per_user_limit_daily":   quotaPerUserLimitSchema("daily"),
	"block_enforcement_enabled": {
		Type:             schema.TypeString,
		Optional:         true,
		Default:          BooleanDefault,
		ValidateDiagFunc: validateBooleanString,
		DiffSuppressFunc: quotaIgnoreChangeToCurrentConfigValue("block_enforcement_enabled"),
		Description: booleanStringFieldDescription(joinWithSpace(
			"Blocks new requests of users who reached their limit. Snowflake's default is `false`.",
			"It applies only to the AI domains; Snowflake accepts it for the WAREHOUSE domain too, but it has no effect there.",
			"Snowflake applies a change of the scope (`shared_resources`, `user_tags`, `excluded_user_tags`, `included_users`, `excluded_users`) within minutes, so a quota that blocks users can briefly block users who should be out of scope.",
		)),
	},
	"notify_blocked_users": {
		Type:             schema.TypeString,
		Optional:         true,
		Default:          BooleanDefault,
		ValidateDiagFunc: validateBooleanString,
		DiffSuppressFunc: quotaIgnoreChangeToCurrentConfigValue("per_user_block_notifications_enabled"),
		Description:      booleanStringFieldDescription("Sends an email to users when they are blocked. Used only when `block_enforcement_enabled` is true. Snowflake's default is `true`."),
	},
	"notification_threshold": {
		Type:     schema.TypeSet,
		Optional: true,
		Set:      quotaNotificationThresholdHash,
		Description: joinWithSpace(
			"Thresholds (percentages of the limit) at which notifications are sent.",
			"Snowflake keeps one threshold per threshold, spend strategy, and cycle, so two elements with the same threshold, spend strategy, and cycle (differing at most in `notify_user`) are rejected.",
		),
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"threshold": {
					Type:        schema.TypeInt,
					Required:    true,
					Description: "Percentage of the limit.",
				},
				"spend_strategy": {
					Type:             schema.TypeString,
					Required:         true,
					Description:      joinWithSpace("Whether the threshold applies to actual or projected spend.", enumValuesDescription(sdk.AllQuotaSpendStrategies)),
					ValidateDiagFunc: sdkValidation(sdk.ToQuotaSpendStrategy),
					DiffSuppressFunc: NormalizeAndCompare(sdk.ToQuotaSpendStrategy),
				},
				"notify_user": {
					Type:        schema.TypeBool,
					Required:    true,
					Description: "Notifies the user who crossed the threshold.",
				},
				"cycle": {
					Type:             schema.TypeString,
					Required:         true,
					Description:      joinWithSpace("Cycle the threshold applies to.", enumValuesDescription(sdk.AllQuotaCycles)),
					ValidateDiagFunc: sdkValidation(sdk.ToQuotaCycle),
					DiffSuppressFunc: NormalizeAndCompare(sdk.ToQuotaCycle),
				},
			},
		},
	},
	"notification_integrations": {
		Type:     schema.TypeSet,
		Optional: true,
		Elem: &schema.Schema{
			Type:             schema.TypeString,
			ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		},
		DiffSuppressFunc: NormalizeAndCompareIdentifiersInSet("notification_integrations"),
		Description:      relatedResourceDescription("Webhook or queue notification integrations used to send admin summaries; email integrations aren't accepted (use `admin_emails` for email recipients). USAGE on each integration must be granted to the SNOWFLAKE application.", resources.NotificationIntegration),
	},
	"admin_emails": {
		Type:             schema.TypeSet,
		Optional:         true,
		Elem:             &schema.Schema{Type: schema.TypeString},
		DiffSuppressFunc: IgnoreCaseInSet("admin_emails"),
		Description:      "Email addresses that receive admin summary notifications. Each must be the verified email of a user in the account.",
	},
	"custom_action": {
		Type:        schema.TypeSet,
		Optional:    true,
		Set:         quotaCustomActionHash,
		Description: "Stored procedures called when users cross a threshold of their monthly limit.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"procedure": quotaProcedureSchema(joinWithSpace(
					"Fully qualified name of the procedure with its argument types.",
					"The procedure must use EXECUTE AS OWNER and be granted to the SNOWFLAKE application; its first argument receives the IDs of the users who crossed the threshold.",
				)),
				"arguments": {
					Type:        schema.TypeList,
					Optional:    true,
					Elem:        &schema.Schema{Type: schema.TypeString},
					Description: "Additional arguments passed to the procedure.",
				},
				"spend_strategy": {
					Type:             schema.TypeString,
					Required:         true,
					Description:      joinWithSpace("Whether the threshold applies to actual or projected spend.", enumValuesDescription(sdk.AllQuotaSpendStrategies)),
					ValidateDiagFunc: sdkValidation(sdk.ToQuotaSpendStrategy),
					DiffSuppressFunc: NormalizeAndCompare(sdk.ToQuotaSpendStrategy),
				},
				"threshold": {
					Type:        schema.TypeInt,
					Required:    true,
					Description: "Percentage of the monthly limit.",
				},
			},
		},
	},
	"cycle_start_action": {
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Description: "Stored procedure called at the start of each monthly cycle.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"procedure": quotaProcedureSchema(joinWithSpace(
					"Fully qualified name of the procedure with its argument types.",
					"The procedure must use EXECUTE AS OWNER and be granted to the SNOWFLAKE application.",
				)),
				"arguments": {
					Type:        schema.TypeList,
					Optional:    true,
					Elem:        &schema.Schema{Type: schema.TypeString},
					Description: "Arguments passed to the procedure.",
				},
			},
		},
	},
	ShowOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the result of `SHOW SNOWFLAKE.CORE.QUOTA` for the given quota.",
		Elem: &schema.Resource{
			Schema: schemas.ShowQuotaSchema,
		},
	},
	GetMethodsOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the quota scope and config, read with GET_QUOTA_SCOPE and GET_CONFIG.",
		Elem: &schema.Resource{
			Schema: schemas.DescribeQuotaDetailsSchema,
		},
	},
	FullyQualifiedNameAttributeName: schemas.FullyQualifiedNameSchema,
}

func quotaTagValueSchema(description string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeSet,
		Set:         quotaTagValueHash,
		Description: description,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"tag": {
					Type:             schema.TypeString,
					Required:         true,
					Description:      "Fully qualified name of the tag, e.g. `\"<database>\".\"<schema>\".\"<tag>\"`. The role managing the quota needs the APPLYBUDGET privilege on the tag.",
					ValidateDiagFunc: IsValidIdentifier[sdk.SchemaObjectIdentifier](),
					DiffSuppressFunc: suppressIdentifierQuoting,
				},
				"value": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "Tag value.",
				},
			},
		},
	}
}

func quotaPerUserLimitSchema(cycle string) *schema.Schema {
	return &schema.Schema{
		Type:             schema.TypeInt,
		Optional:         true,
		ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		Description:      fmt.Sprintf("Credit limit (a whole number of credits) applied to each user in scope for every %s cycle (UTC-aligned). If not set, the limit is unset.", cycle),
	}
}

func quotaProcedureSchema(description string) *schema.Schema {
	return &schema.Schema{
		Type:             schema.TypeString,
		Required:         true,
		Description:      description,
		ValidateDiagFunc: sdkValidation(sdk.ParseSchemaObjectIdentifierWithArguments),
		DiffSuppressFunc: NormalizeAndCompareUsingFunc(sdk.ParseSchemaObjectIdentifierWithArguments, func(a, b sdk.SchemaObjectIdentifierWithArguments) bool {
			return a.FullyQualifiedName() == b.FullyQualifiedName()
		}),
	}
}

func Quota() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		sdk.ParseSchemaObjectIdentifier,
		func(client *sdk.Client) DropSafelyFunc[sdk.SchemaObjectIdentifier] {
			return client.Quotas.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: TrackingCreateWrapper(resources.Quota, CreateQuota),
		ReadContext:   TrackingReadWrapper(resources.Quota, ReadQuotaFunc(true)),
		UpdateContext: TrackingUpdateWrapper(resources.Quota, UpdateQuota),
		DeleteContext: TrackingDeleteWrapper(resources.Quota, deleteFunc),
		Description: joinWithSpace(
			"Resource used to manage per-user quota objects (`SNOWFLAKE.CORE.QUOTA`).",
			"For more information, check [per-user quotas documentation](https://docs.snowflake.com/en/user-guide/budgets/per-user-quotas).",
		),

		Schema: quotaSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.Quota, ImportQuota),
		},

		CustomizeDiff: TrackingCustomDiffWrapper(resources.Quota, customdiff.All(
			TemporaryWorkaroundIdentifierForceNewIfHierarchyRenamesExperimentNotEnabled("database"),
			TemporaryWorkaroundIdentifierForceNewIfHierarchyRenamesExperimentNotEnabled("schema"),
			ComputedIfAnyAttributeChanged(quotaSchema, ShowOutputAttributeName, "name", "comment"),
			ComputedIfAnyAttributeChanged(
				quotaSchema, GetMethodsOutputAttributeName,
				"included_users",
				"excluded_users",
				"per_user_limit_monthly",
				"per_user_limit_weekly",
				"per_user_limit_daily",
				"block_enforcement_enabled",
				"notify_blocked_users",
			),
			quotaNotificationThresholdsUnique,
			// The sets and the block of tags hash and compare equivalent spellings as equal, but HasChange compares their raw
			// values, so ComputedIfAnyAttributeChanged would mark get_methods_output as changed when only the spelling differs.
			customdiff.ComputedIf(GetMethodsOutputAttributeName, quotaTagsOrSharedResourcesChanged),
			ComputedIfAnyAttributeChanged(quotaSchema, FullyQualifiedNameAttributeName, "name", "schema", "database"),
		)),
		Timeouts: defaultTimeouts,
	}
}

func CreateQuota(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id := sdk.NewSchemaObjectIdentifier(d.Get("database").(string), d.Get("schema").(string), d.Get("name").(string))

	request := sdk.NewCreateQuotaRequest(id)
	if err := stringAttributeCreateBuilder(d, "comment", request.WithComment); err != nil {
		return diag.FromErr(err)
	}
	if err := client.Quotas.Create(ctx, request); err != nil {
		return diag.FromErr(fmt.Errorf("error creating quota %v, err = %w", id.FullyQualifiedName(), err))
	}
	d.SetId(helpers.EncodeResourceIdentifier(id))

	if err := applyQuotaConfiguration(ctx, d, client.Quotas, id); err != nil {
		return diag.FromErr(fmt.Errorf("error configuring quota %v, err = %w", id.FullyQualifiedName(), err))
	}

	return ReadQuotaFunc(false)(ctx, d, meta)
}

// ImportQuota sets the identifier parts and the attributes that Read marks as externally changed only, to their Snowflake values.
// The ones that Snowflake doesn't return are left unset, like after a create that omits them.
func ImportQuota(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseSchemaObjectIdentifier(d.Id())
	if err != nil {
		return nil, err
	}
	quota, err := client.Quotas.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	details, err := client.Quotas.DescribeManagedFields(ctx, id)
	if err != nil {
		return nil, err
	}

	importPermissiveMode := meta.(*provider.Context).Experiments.IsEnabled(experimentalfeatures.ImportPermissiveMode)

	configuration := quotaConfigurationFromDetails(details)
	if err := errors.Join(
		d.Set("database", id.DatabaseName()),
		d.Set("schema", id.SchemaName()),
		d.Set("name", id.Name()),
		d.Set("shared_resources", configuration.sharedResources),
		d.Set("user_tags", configuration.userTags),
		d.Set("excluded_user_tags", configuration.excludedUserTags),
		d.Set("included_users", configuration.includedUsers),
		d.Set("excluded_users", configuration.excludedUsers),
		importBooleanStringAttribute(d, "block_enforcement_enabled", importPermissiveMode, configuration.blockEnforcementEnabled),
		importBooleanStringAttribute(d, "notify_blocked_users", importPermissiveMode, configuration.notifyBlockedUsers),
		d.Set("admin_emails", configuration.adminEmails),
		d.Set("notification_threshold", configuration.notificationThresholds),
		d.Set("notification_integrations", configuration.notificationIntegrations),
		d.Set("custom_action", configuration.customActions),
		d.Set("cycle_start_action", configuration.cycleStartAction),
	); err != nil {
		return nil, err
	}
	if comment := quotaComment(quota); comment != nil {
		if err := d.Set("comment", *comment); err != nil {
			return nil, err
		}
	}
	for key, limit := range map[string]*int{
		"per_user_limit_monthly": details.Config.PerUserLimit,
		"per_user_limit_weekly":  details.Config.PerUserLimitWeekly,
		"per_user_limit_daily":   details.Config.PerUserLimitDaily,
	} {
		if limit == nil {
			continue
		}
		if err := d.Set(key, *limit); err != nil {
			return nil, err
		}
	}
	return []*schema.ResourceData{d}, nil
}

func ReadQuotaFunc(withExternalChangesMarking bool) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		return readQuota(ctx, d, meta, withExternalChangesMarking)
	}
}

func readQuota(ctx context.Context, d *schema.ResourceData, meta any, withExternalChangesMarking bool) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseSchemaObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	quota, err := client.Quotas.ShowByIDSafely(ctx, id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query quota. Marking the resource as removed.",
					Detail:   fmt.Sprintf("Quota id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	details, err := client.Quotas.DescribeManagedFields(ctx, id)
	if err != nil {
		return diag.FromErr(err)
	}

	getMethodsOutput := schemas.QuotaDetailsToSchema(details)
	configuration := quotaConfigurationFromDetails(details)
	if withExternalChangesMarking {
		comment := quotaCommentOrEmpty(quota)
		if err := handleExternalChangesToObjectInShow(d, outputMapping{"comment", "comment", comment, comment, nil}); err != nil {
			return diag.FromErr(err)
		}
		if err := handleExternalChangesToObjectDeepEqual(d, GetMethodsOutputAttributeName, quotaOutputMappings(d, details, getMethodsOutput, configuration)...); err != nil {
			return diag.FromErr(err)
		}
	}

	errs := errors.Join(
		d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()),
		d.Set(ShowOutputAttributeName, []map[string]any{schemas.QuotaToSchema(quota)}),
		d.Set(GetMethodsOutputAttributeName, []map[string]any{getMethodsOutput}),
	)
	if errs != nil {
		return diag.FromErr(errs)
	}
	if len(configuration.unsupportedSharedResources) > 0 {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Quota monitors shared resources this provider version doesn't support",
				Detail: fmt.Sprintf("Quota %s monitors %s, which can't be managed with this provider version; they're left out of the state and shown in get_methods_output only.",
					id.FullyQualifiedName(), strings.Join(configuration.unsupportedSharedResources, ", ")),
			},
		}
	}
	return nil
}

func UpdateQuota(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseSchemaObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	rename := func(currentId, targetId sdk.SchemaObjectIdentifier) error {
		return client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(currentId).WithRenameTo(targetId))
	}
	if diags := handleThreeLevelHierarchyRenameIfEnabled(ctx, d, meta, &id, rename, client.Quotas.ShowByID, "quota"); diags != nil {
		return diags
	}

	if d.HasChange("name") {
		newId := sdk.NewSchemaObjectIdentifierInSchema(id.SchemaId(), d.Get("name").(string))
		if err := rename(id, newId); err != nil {
			d.Partial(true)
			return diag.FromErr(fmt.Errorf("error renaming quota from %v to %v, err = %w", id.FullyQualifiedName(), newId.FullyQualifiedName(), err))
		}
		d.SetId(helpers.EncodeResourceIdentifier(newId))
		id = newId
	}

	set := sdk.NewQuotaSetRequest()
	unset := sdk.NewQuotaUnsetRequest()
	if err := stringAttributeUpdate(d, "comment", &set.Comment, &unset.Comment); err != nil {
		return diag.FromErr(err)
	}
	if !reflect.DeepEqual(*set, *sdk.NewQuotaSetRequest()) {
		if err := client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithSet(*set)); err != nil {
			d.Partial(true)
			return diag.FromErr(fmt.Errorf("error updating the comment of quota %v, err = %w", id.FullyQualifiedName(), err))
		}
	}
	if !reflect.DeepEqual(*unset, *sdk.NewQuotaUnsetRequest()) {
		if err := client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithUnset(*unset)); err != nil {
			d.Partial(true)
			return diag.FromErr(fmt.Errorf("error updating the comment of quota %v, err = %w", id.FullyQualifiedName(), err))
		}
	}

	if err := applyQuotaConfiguration(ctx, d, client.Quotas, id); err != nil {
		return diag.FromErr(fmt.Errorf("error updating quota %v, err = %w", id.FullyQualifiedName(), err))
	}

	return ReadQuotaFunc(false)(ctx, d, meta)
}

// applyQuotaConfiguration calls the instance methods for the attributes that changed, which on create are the configured ones.
// The calls aren't transactional: if one fails on update, the state is marked partial.
func applyQuotaConfiguration(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	blockEnforcementEnabled := quotaBooleanString(d.Get("block_enforcement_enabled").(string), quotaBlockEnforcementEnabledDefault)
	notifyBlockedUsers := quotaBooleanString(d.Get("notify_blocked_users").(string), quotaNotifyBlockedUsersDefault)
	// a new quota has the Snowflake defaults
	previousBlockEnforcementEnabled, previousNotifyBlockedUsers := quotaBlockEnforcementEnabledDefault, quotaNotifyBlockedUsersDefault
	if !d.IsNewResource() {
		oldBlockEnforcementEnabled, _ := d.GetChange("block_enforcement_enabled")
		oldNotifyBlockedUsers, _ := d.GetChange("notify_blocked_users")
		previousBlockEnforcementEnabled = quotaBooleanString(oldBlockEnforcementEnabled.(string), quotaBlockEnforcementEnabledDefault)
		previousNotifyBlockedUsers = quotaBooleanString(oldNotifyBlockedUsers.(string), quotaNotifyBlockedUsersDefault)
	}
	// the call is made only when the effective value changes, because default and the value Snowflake has by default are the same
	blockEnforcementChanged := blockEnforcementEnabled != previousBlockEnforcementEnabled || notifyBlockedUsers != previousNotifyBlockedUsers

	setBlockEnforcement := func() error {
		// both arguments are always passed, because the one-argument form disables the notifications
		args := sdk.NewQuotaSetBlockEnforcementEnabledArgsRequest(blockEnforcementEnabled).WithNotifyUsers(notifyBlockedUsers)
		_, err := quotas.SetBlockEnforcementEnabled(ctx, sdk.NewSetBlockEnforcementEnabledQuotaRequest(id, *args))
		return err
	}

	// set when removing the user tags clears the excluded tags and both user lists, which are then set again
	scopeReset := false
	// SET_BLOCK_ENFORCEMENT_ENABLED is placed before and after the other steps, and an apply runs at most one of the two: the first
	// runs when the enforcement is turned off (or stays off while the notifications change), the last when it is turned on (or stays
	// on while the notifications change).
	//   - Turning the enforcement off happens first. If a later step fails, users are not left blocked by a quota that is only
	//     partly updated.
	//   - Turning the enforcement on happens last, after the scope, the limits, and the notifications are in place. Snowflake applies
	//     a change of the scope within minutes, so a quota that is blocking against a half-applied configuration could block users
	//     who should be out of scope, or with the wrong limit.
	// The ordering doesn't help when the enforcement stays on while the scope changes; Snowflake allows it.
	steps := []func() error{
		func() error {
			if blockEnforcementChanged && !blockEnforcementEnabled {
				return setBlockEnforcement()
			}
			return nil
		},
		func() error { return updateQuotaSharedResources(ctx, d, quotas, id) },
		func() (err error) {
			scopeReset, err = updateQuotaUserTags(ctx, d, quotas, id)
			return err
		},
		func() error { return updateQuotaExcludedUserTags(ctx, d, quotas, id, scopeReset) },
		func() error {
			return updateQuotaUserList(d, "included_users", scopeReset, func(users []sdk.AccountObjectIdentifier) error {
				_, err := quotas.IncludeUsers(ctx, sdk.NewIncludeUsersQuotaRequest(id, *sdk.NewQuotaIncludeUsersArgsRequestFromIds(users...)))
				return err
			})
		},
		func() error {
			return updateQuotaUserList(d, "excluded_users", scopeReset, func(users []sdk.AccountObjectIdentifier) error {
				args := sdk.NewQuotaExcludeUsersArgsRequest().WithByUser(*sdk.NewQuotaExcludeUsersByUserRequestFromIds(users...))
				_, err := quotas.ExcludeUsers(ctx, sdk.NewExcludeUsersQuotaRequest(id, *args))
				return err
			})
		},
		func() error { return updateQuotaPerUserLimits(ctx, d, quotas, id) },
		func() error { return updateQuotaNotificationThresholds(ctx, d, quotas, id) },
		func() error { return updateQuotaNotificationIntegrations(ctx, d, quotas, id) },
		func() error {
			if !d.HasChange("admin_emails") {
				return nil
			}
			args := sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails(expandStringList(d.Get("admin_emails").(*schema.Set).List())...)
			_, err := quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *args))
			return err
		},
		func() error { return updateQuotaCustomActions(ctx, d, quotas, id) },
		func() error { return updateQuotaCycleStartAction(ctx, d, quotas, id) },
		func() error {
			if blockEnforcementChanged && blockEnforcementEnabled {
				return setBlockEnforcement()
			}
			return nil
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			if !d.IsNewResource() {
				d.Partial(true)
			}
			return err
		}
	}
	return nil
}

func quotaSetChange(d *schema.ResourceData, key string) (removed []any, added []any) {
	oldRaw, newRaw := d.GetChange(key)
	oldSet, newSet := oldRaw.(*schema.Set), newRaw.(*schema.Set)
	return oldSet.Difference(newSet).List(), newSet.Difference(oldSet).List()
}

func updateQuotaSharedResources(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	if !d.HasChange("shared_resources") {
		return nil
	}
	removed, added := quotaSetChange(d, "shared_resources")
	return removeThenAdd(removed, added,
		func(raw any) error {
			resource := raw.(map[string]any)
			domain, err := sdk.ToQuotaSharedResourceDomain(resource["domain"].(string))
			if err != nil {
				return err
			}
			args, err := sdk.NewQuotaRemoveSharedResourceArgsRequestFromInstance(domain, resource["instance"].(string))
			if err != nil {
				return err
			}
			_, err = quotas.RemoveSharedResource(ctx, sdk.NewRemoveSharedResourceQuotaRequest(id, *args))
			return err
		},
		func(raw any) error {
			resource := raw.(map[string]any)
			domain, err := sdk.ToQuotaSharedResourceDomain(resource["domain"].(string))
			if err != nil {
				return err
			}
			args, err := sdk.NewQuotaAddSharedResourceArgsRequestFromInstance(domain, resource["instance"].(string))
			if err != nil {
				return err
			}
			_, err = quotas.AddSharedResource(ctx, sdk.NewAddSharedResourceQuotaRequest(id, *args))
			return err
		},
	)
}

// quotaUserTagsOperators are the operators that combine user tags; ALL_USERS is used only to remove them.
var quotaUserTagsOperators = []sdk.QuotaUserTagsOperator{sdk.QuotaUserTagsOperatorUnion, sdk.QuotaUserTagsOperatorIntersection}

func toQuotaUserTagsOperatorToCombineTags(value string) (sdk.QuotaUserTagsOperator, error) {
	operator, err := sdk.ToQuotaUserTagsOperator(value)
	if err != nil {
		return "", err
	}
	if !slices.Contains(quotaUserTagsOperators, operator) {
		return "", fmt.Errorf("invalid quota user tags operator: %s, valid operators are: %v", value, quotaUserTagsOperators)
	}
	return operator, nil
}

// SET_USER_TAGS replaces all the tags. Removing them applies the quota to all users again with SET_USER_TAGS([], 'ALL_USERS'),
// which also clears the excluded tags and both user lists; the returned value reports that they need to be set again.
func updateQuotaUserTags(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) (bool, error) {
	if !d.HasChange("user_tags") {
		return false, nil
	}
	userTags := d.Get("user_tags").([]any)
	if len(userTags) == 0 || userTags[0] == nil {
		_, err := quotas.SetUserTags(ctx, sdk.NewSetUserTagsQuotaRequest(id, *sdk.NewQuotaSetUserTagsArgsRequest(nil, sdk.QuotaUserTagsOperatorAllUsers)))
		return err == nil, err
	}
	block := userTags[0].(map[string]any)
	operator, err := sdk.ToQuotaUserTagsOperator(block["operator"].(string))
	if err != nil {
		return false, err
	}
	tags := make([]sdk.QuotaUserTagRequest, 0)
	for _, raw := range block["tag"].(*schema.Set).List() {
		tag, value, err := quotaTagValueFromRaw(raw)
		if err != nil {
			return false, err
		}
		tags = append(tags, *sdk.NewQuotaUserTagRequest(tag, value))
	}
	_, err = quotas.SetUserTags(ctx, sdk.NewSetUserTagsQuotaRequest(id, *sdk.NewQuotaSetUserTagsArgsRequest(tags, operator)))
	return false, err
}

// EXCLUDE_USERS('TAG', ...) replaces all the excluded tags, and an empty list clears them. After a scope reset, the configured
// tags are set again.
func updateQuotaExcludedUserTags(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier, scopeReset bool) error {
	configured := d.Get("excluded_user_tags").(*schema.Set).List()
	if !d.HasChange("excluded_user_tags") && (!scopeReset || len(configured) == 0) {
		return nil
	}
	tags := make([]sdk.QuotaExcludedUserTagRequest, 0)
	for _, raw := range configured {
		tag, value, err := quotaTagValueFromRaw(raw)
		if err != nil {
			return err
		}
		tags = append(tags, *sdk.NewQuotaExcludedUserTagRequest(tag, value))
	}
	args := sdk.NewQuotaExcludeUsersArgsRequest().WithByTag(*sdk.NewQuotaExcludeUsersByTagRequest(tags))
	_, err := quotas.ExcludeUsers(ctx, sdk.NewExcludeUsersQuotaRequest(id, *args))
	return err
}

// INCLUDE_USERS and EXCLUDE_USERS('USER', ...) add to their lists, and an empty list clears them. Removing a user therefore
// clears the list and sets the remaining users again. After a scope reset, the list is empty, so the configured users are set
// again.
func updateQuotaUserList(d *schema.ResourceData, key string, scopeReset bool, set func([]sdk.AccountObjectIdentifier) error) error {
	setUsers := func(raw []any) error {
		users, err := collections.MapErr(expandStringList(raw), sdk.ParseAccountObjectIdentifier)
		if err != nil {
			return err
		}
		return set(users)
	}
	desired := d.Get(key).(*schema.Set).List()
	switch {
	case scopeReset:
		if len(desired) == 0 {
			return nil
		}
		return setUsers(desired)
	case !d.HasChange(key):
		return nil
	}
	removed, added := quotaSetChange(d, key)
	if len(removed) == 0 {
		return setUsers(added)
	}
	if err := set(nil); err != nil {
		return err
	}
	if len(desired) > 0 {
		return setUsers(desired)
	}
	return nil
}

func updateQuotaPerUserLimits(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	for key, cycle := range map[string]sdk.QuotaCycle{
		"per_user_limit_monthly": sdk.QuotaCycleMonthly,
		"per_user_limit_weekly":  sdk.QuotaCycleWeekly,
		"per_user_limit_daily":   sdk.QuotaCycleDaily,
	} {
		if !d.HasChange(key) {
			continue
		}
		if limit := d.Get(key).(int); limit != 0 {
			args := sdk.NewQuotaSetPerUserLimitArgsRequest(limit).WithCycle(cycle)
			if _, err := quotas.SetPerUserLimit(ctx, sdk.NewSetPerUserLimitQuotaRequest(id, *args)); err != nil {
				return err
			}
			continue
		}
		if _, err := quotas.UnsetPerUserLimit(ctx, sdk.NewUnsetPerUserLimitQuotaRequest(id, *sdk.NewQuotaUnsetPerUserLimitArgsRequest(cycle))); err != nil {
			return err
		}
	}
	return nil
}

func updateQuotaNotificationThresholds(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	if !d.HasChange("notification_threshold") {
		return nil
	}
	removed, added := quotaSetChange(d, "notification_threshold")
	return removeThenAdd(removed, added,
		func(raw any) error {
			threshold, err := quotaNotificationThresholdFromRaw(raw)
			if err != nil {
				return err
			}
			args := sdk.NewQuotaRemoveNotificationThresholdArgsRequest(threshold.Threshold, threshold.SpendStrategy).WithCycle(threshold.Cycle)
			_, err = quotas.RemoveNotificationThreshold(ctx, sdk.NewRemoveNotificationThresholdQuotaRequest(id, *args))
			return err
		},
		func(raw any) error {
			threshold, err := quotaNotificationThresholdFromRaw(raw)
			if err != nil {
				return err
			}
			args := sdk.NewQuotaAddNotificationThresholdArgsRequest(threshold.Threshold, threshold.SpendStrategy, threshold.NotifyUser, threshold.Cycle)
			_, err = quotas.AddNotificationThreshold(ctx, sdk.NewAddNotificationThresholdQuotaRequest(id, *args))
			return err
		},
	)
}

func updateQuotaNotificationIntegrations(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	if !d.HasChange("notification_integrations") {
		return nil
	}
	removed, added := quotaSetChange(d, "notification_integrations")
	return removeThenAdd(removed, added,
		func(raw any) error {
			integrationId, err := sdk.ParseAccountObjectIdentifier(raw.(string))
			if err != nil {
				return err
			}
			args := sdk.NewQuotaRemoveNotificationIntegrationArgsRequest(integrationId)
			_, err = quotas.RemoveNotificationIntegration(ctx, sdk.NewRemoveNotificationIntegrationQuotaRequest(id, *args))
			return err
		},
		func(raw any) error {
			integrationId, err := sdk.ParseAccountObjectIdentifier(raw.(string))
			if err != nil {
				return err
			}
			args := sdk.NewQuotaAddNotificationIntegrationArgsRequest(integrationId)
			_, err = quotas.AddNotificationIntegration(ctx, sdk.NewAddNotificationIntegrationQuotaRequest(id, *args))
			return err
		},
	)
}

// Snowflake limitations that shape this function (verified against a live account):
//   - REMOVE_CUSTOM_ACTIONS(<threshold>, <procedure>) takes no spend strategy (a third argument fails with "too many arguments"),
//     so it always removes the actions of both strategies at the threshold. An action can't be removed on its own: the removal is
//     done once per threshold and procedure, and the configured actions that shared them are added again (they get new action
//     IDs and timestamps).
//   - The procedure is matched by exact string, and a mismatch removes nothing and returns no error. It has to be rendered the way
//     Snowflake does, with only the identifiers that need quotes quoted; WithProcedureId of the request does that, the fully
//     quoted FullyQualifiedName() does not match.
func updateQuotaCustomActions(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	if !d.HasChange("custom_action") {
		return nil
	}
	removed, added := quotaSetChange(d, "custom_action")
	removedGroups := make(map[string]struct{})
	for _, raw := range removed {
		action, err := quotaCustomActionFromRaw(raw)
		if err != nil {
			return err
		}
		group := quotaCustomActionGroup(action.Procedure, action.Threshold)
		if _, ok := removedGroups[group]; ok {
			continue
		}
		removedGroups[group] = struct{}{}
		args := sdk.NewQuotaRemoveCustomActionsArgsRequest().WithThreshold(action.Threshold).WithProcedureId(action.Procedure)
		if _, err := quotas.RemoveCustomActions(ctx, sdk.NewRemoveCustomActionsQuotaRequest(id, *args)); err != nil {
			return err
		}
	}
	// the configured actions that shared a removed group were removed with it
	for _, raw := range d.Get("custom_action").(*schema.Set).List() {
		action, err := quotaCustomActionFromRaw(raw)
		if err != nil {
			return err
		}
		if _, ok := removedGroups[quotaCustomActionGroup(action.Procedure, action.Threshold)]; ok && !slices.ContainsFunc(added, func(a any) bool { return reflect.DeepEqual(a, raw) }) {
			added = append(added, raw)
		}
	}
	for _, raw := range added {
		action, err := quotaCustomActionFromRaw(raw)
		if err != nil {
			return err
		}
		args := sdk.NewQuotaAddCustomActionArgsRequest(action.Procedure, action.Arguments, action.SpendStrategy, action.Threshold)
		if _, err := quotas.AddCustomAction(ctx, sdk.NewAddCustomActionQuotaRequest(id, *args)); err != nil {
			return err
		}
	}
	return nil
}

func updateQuotaCycleStartAction(ctx context.Context, d *schema.ResourceData, quotas sdk.Quotas, id sdk.SchemaObjectIdentifier) error {
	if !d.HasChange("cycle_start_action") {
		return nil
	}
	cycleStartAction := d.Get("cycle_start_action").([]any)
	if len(cycleStartAction) == 0 || cycleStartAction[0] == nil {
		_, err := quotas.RemoveCycleStartAction(ctx, sdk.NewRemoveCycleStartActionQuotaRequest(id))
		return err
	}
	action := cycleStartAction[0].(map[string]any)
	procedure, err := sdk.ParseSchemaObjectIdentifierWithArguments(action["procedure"].(string))
	if err != nil {
		return err
	}
	args := sdk.NewQuotaSetCycleStartActionArgsRequest(procedure, expandStringListAllowEmpty(action["arguments"].([]any)))
	_, err = quotas.SetCycleStartAction(ctx, sdk.NewSetCycleStartActionQuotaRequest(id, *args))
	return err
}

type quotaCustomAction struct {
	Procedure     sdk.SchemaObjectIdentifierWithArguments
	Arguments     []string
	SpendStrategy sdk.QuotaSpendStrategy
	Threshold     int
}

func quotaCustomActionFromRaw(raw any) (quotaCustomAction, error) {
	action := raw.(map[string]any)
	procedure, err := sdk.ParseSchemaObjectIdentifierWithArguments(action["procedure"].(string))
	if err != nil {
		return quotaCustomAction{}, err
	}
	spendStrategy, err := sdk.ToQuotaSpendStrategy(action["spend_strategy"].(string))
	if err != nil {
		return quotaCustomAction{}, err
	}
	return quotaCustomAction{
		Procedure:     procedure,
		Arguments:     expandStringListAllowEmpty(action["arguments"].([]any)),
		SpendStrategy: spendStrategy,
		Threshold:     action["threshold"].(int),
	}, nil
}

func quotaCustomActionGroup(procedure sdk.SchemaObjectIdentifierWithArguments, threshold int) string {
	return fmt.Sprintf("%d/%s", threshold, procedure.FullyQualifiedName())
}

func quotaNotificationThresholdFromRaw(raw any) (sdk.QuotaNotificationThreshold, error) {
	threshold := raw.(map[string]any)
	spendStrategy, err := sdk.ToQuotaSpendStrategy(threshold["spend_strategy"].(string))
	if err != nil {
		return sdk.QuotaNotificationThreshold{}, err
	}
	cycle, err := sdk.ToQuotaCycle(threshold["cycle"].(string))
	if err != nil {
		return sdk.QuotaNotificationThreshold{}, err
	}
	return sdk.QuotaNotificationThreshold{
		Threshold:     threshold["threshold"].(int),
		SpendStrategy: spendStrategy,
		NotifyUser:    threshold["notify_user"].(bool),
		Cycle:         cycle,
	}, nil
}

func quotaTagValueFromRaw(raw any) (sdk.SchemaObjectIdentifier, string, error) {
	tagValue := raw.(map[string]any)
	tag, err := sdk.ParseSchemaObjectIdentifier(tagValue["tag"].(string))
	return tag, tagValue["value"].(string), err
}

// quotaConfiguration is the configured attributes as Snowflake reports them.
type quotaConfiguration struct {
	sharedResources []map[string]any
	// shared resources of domains this provider version doesn't support
	unsupportedSharedResources []string
	userTags                   []map[string]any
	excludedUserTags           []map[string]any
	includedUsers              []string
	excludedUsers              []string
	blockEnforcementEnabled    bool
	notifyBlockedUsers         bool
	adminEmails                []string
	notificationThresholds     []map[string]any
	notificationIntegrations   []string
	customActions              []map[string]any
	cycleStartAction           []map[string]any
}

func quotaConfigurationFromDetails(details *sdk.QuotaDetails) quotaConfiguration {
	sharedResources, unsupportedSharedResources := quotaSharedResourcesToSchema(details.Scope)
	userTags := make([]map[string]any, 0)
	if tags := details.Scope.SelectionTags(); len(tags) > 0 {
		userTags = append(userTags, map[string]any{"operator": string(details.Scope.UserTags.Operator), "tag": quotaTagValuesToSchema(tags)})
	}
	return quotaConfiguration{
		sharedResources:            sharedResources,
		unsupportedSharedResources: unsupportedSharedResources,
		userTags:                   userTags,
		excludedUserTags:           quotaTagValuesToSchema(details.Scope.ExclusionTags()),
		includedUsers:              quotaUserNames(details.Scope.IncludedUsers),
		excludedUsers:              quotaUserNames(details.Scope.ExcludedUsers),
		blockEnforcementEnabled:    details.Config.BlockEnforcementEnabled,
		notifyBlockedUsers:         details.Config.PerUserBlockNotificationsEnabled,
		adminEmails:                details.Config.AdminEmails,
		notificationThresholds:     quotaNotificationThresholdsToSchema(details.NotificationThresholds),
		notificationIntegrations:   quotaNotificationIntegrationNames(details.NotificationIntegrations),
		customActions:              quotaCustomActionsToSchema(details.CustomActions),
		cycleStartAction:           quotaCycleStartActionToSchema(details.CycleStartAction),
	}
}

// quotaOutputMappings maps the parts of get_methods_output that the configured attributes are read from. The state keeps
// get_methods_output as it was after the previous read, and the mappers return it in the same form, so they're compared with
// reflect.DeepEqual.
func quotaOutputMappings(d *schema.ResourceData, details *sdk.QuotaDetails, getMethodsOutput map[string]any, configuration quotaConfiguration) []outputMapping {
	mapping := func(name string, block string, keys []string, valueToSet any, normalize func(any) any) outputMapping {
		pick := func(output any) any {
			value := quotaGetMethodsOutputValue(output, keys...)
			if normalize != nil {
				return normalize(value)
			}
			return value
		}
		return outputMapping{
			nameInOutput:   block,
			nameInConfig:   name,
			valueToCompare: pick(getMethodsOutput[block]),
			valueToSet:     valueToSet,
			normalizeFunc:  pick,
		}
	}
	// listMapping compares only the given keys of the elements of a list in get_methods_output.
	listMapping := func(name string, block string, keys []string, valueToSet any) outputMapping {
		pick := func(output any) any { return quotaGetMethodsOutputListKeys(output, keys...) }
		return outputMapping{
			nameInOutput:   block,
			nameInConfig:   name,
			valueToCompare: pick(getMethodsOutput[block]),
			valueToSet:     valueToSet,
			normalizeFunc:  pick,
		}
	}
	// Snowflake returns only the name of a Cortex agent, so single agents can't be compared with the configured ones. They are left
	// out of the comparison, and kept in the state when the shared resources are set.
	sharedResources := append(slices.Clone(configuration.sharedResources), quotaCortexAgentsFromState(d)...)
	return []outputMapping{
		mapping("shared_resources", "scope", []string{"shared_resources"}, sharedResources, quotaWithoutCortexAgents),
		mapping("user_tags", "scope", []string{"user_tags_operator", "user_tags"}, configuration.userTags, nil),
		mapping("excluded_user_tags", "scope", []string{"excluded_user_tags"}, configuration.excludedUserTags, nil),
		mapping("included_users", "scope", []string{"included_users"}, configuration.includedUsers, nil),
		mapping("excluded_users", "scope", []string{"excluded_users"}, configuration.excludedUsers, nil),
		mapping("per_user_limit_monthly", "config", []string{"per_user_limit"}, quotaPerUserLimit(details.Config.PerUserLimit), nil),
		mapping("per_user_limit_weekly", "config", []string{"per_user_limit_weekly"}, quotaPerUserLimit(details.Config.PerUserLimitWeekly), nil),
		mapping("per_user_limit_daily", "config", []string{"per_user_limit_daily"}, quotaPerUserLimit(details.Config.PerUserLimitDaily), nil),
		mapping("block_enforcement_enabled", "config", []string{"block_enforcement_enabled"}, booleanStringFromBool(configuration.blockEnforcementEnabled), nil),
		mapping("notify_blocked_users", "config", []string{"per_user_block_notifications_enabled"}, booleanStringFromBool(configuration.notifyBlockedUsers), nil),
		mapping("admin_emails", "config", []string{"admin_emails"}, configuration.adminEmails, nil),
		// get_methods_output keeps timestamps that change without the quota being changed, so only the attributes that are configured are compared
		listMapping("notification_threshold", "notification_thresholds", []string{"threshold", "spend_strategy", "notify_user", "cycle"}, configuration.notificationThresholds),
		listMapping("notification_integrations", "notification_integrations", []string{"integration_name"}, configuration.notificationIntegrations),
		listMapping("custom_action", "custom_actions", []string{"procedure", "procedure_arguments", "spend_strategy", "threshold"}, configuration.customActions),
		listMapping("cycle_start_action", "cycle_start_action", []string{"procedure", "procedure_arguments"}, configuration.cycleStartAction),
	}
}

// quotaGetMethodsOutputValue returns the values of the keys of a get_methods_output block, which is a list of one element. It returns a
// single value for one key, and a list of them for more keys.
func quotaGetMethodsOutputValue(block any, keys ...string) any {
	list, ok := block.([]any)
	if !ok || len(list) != 1 {
		return nil
	}
	element, ok := list[0].(map[string]any)
	if !ok {
		return nil
	}
	if len(keys) == 1 {
		return element[keys[0]]
	}
	values := make([]any, len(keys))
	for i, key := range keys {
		values[i] = element[key]
	}
	return values
}

// quotaGetMethodsOutputListKeys returns the given keys of every element of a list in get_methods_output.
func quotaGetMethodsOutputListKeys(list any, keys ...string) any {
	elements, ok := list.([]any)
	if !ok {
		return nil
	}
	result := make([]any, len(elements))
	for i, raw := range elements {
		element, ok := raw.(map[string]any)
		if !ok {
			return nil
		}
		projected := make(map[string]any, len(keys))
		for _, key := range keys {
			projected[key] = element[key]
		}
		result[i] = projected
	}
	return result
}

func quotaWithoutCortexAgents(sharedResources any) any {
	resources, ok := sharedResources.([]any)
	if !ok {
		return sharedResources
	}
	return slices.DeleteFunc(slices.Clone(resources), func(resource any) bool {
		element, ok := resource.(map[string]any)
		return ok && element["domain"] == string(sdk.QuotaSharedResourceDomainCortexAgent) && element["id"] != -1
	})
}

func quotaCortexAgentsFromState(d *schema.ResourceData) []map[string]any {
	agents := make([]map[string]any, 0)
	for _, raw := range d.Get("shared_resources").(*schema.Set).List() {
		resource := raw.(map[string]any)
		if domain, err := sdk.ToQuotaSharedResourceDomain(resource["domain"].(string)); err == nil && domain == sdk.QuotaSharedResourceDomainCortexAgent && resource["instance"] != "" {
			agents = append(agents, resource)
		}
	}
	return agents
}

// quotaComment returns nil when the quota has no comment, which is what a create that omits the comment leaves in the state.
func quotaComment(quota *sdk.Quota) *string {
	if quota.Comment == nil || *quota.Comment == "" {
		return nil
	}
	return quota.Comment
}

func quotaCommentOrEmpty(quota *sdk.Quota) string {
	if comment := quotaComment(quota); comment != nil {
		return *comment
	}
	return ""
}

// quotaTagsOrSharedResourcesChanged reports whether the sets of shared resources or excluded user tags, or the block of user tags,
// changed in a way that isn't only a different spelling of the same values.
func quotaTagsOrSharedResourcesChanged(_ context.Context, diff *schema.ResourceDiff, _ any) bool {
	for _, key := range []string{"shared_resources", "excluded_user_tags"} {
		if !diff.NewValueKnown(key) {
			return true
		}
		oldValue, newValue := diff.GetChange(key)
		if !quotaSetsEquivalent(oldValue.(*schema.Set), newValue.(*schema.Set)) {
			return true
		}
	}
	if !diff.NewValueKnown("user_tags") {
		return true
	}
	oldValue, newValue := diff.GetChange("user_tags")
	return quotaUserTagsKey(oldValue) != quotaUserTagsKey(newValue)
}

// quotaSetsEquivalent compares the sets by their hashes, which are the same for equivalent spellings.
func quotaSetsEquivalent(a, b *schema.Set) bool {
	return a.Len() == b.Len() && a.Difference(b).Len() == 0
}

func quotaUserTagsKey(userTags any) string {
	list, ok := userTags.([]any)
	if !ok || len(list) == 0 || list[0] == nil {
		return ""
	}
	block := list[0].(map[string]any)
	hashes := make([]int, 0)
	if tags, ok := block["tag"].(*schema.Set); ok {
		for _, tag := range tags.List() {
			hashes = append(hashes, quotaTagValueHash(tag))
		}
	}
	slices.Sort(hashes)
	return fmt.Sprintf("%s:%v", strings.ToUpper(block["operator"].(string)), hashes)
}

func quotaSharedResourcesToSchema(scope sdk.QuotaScope) ([]map[string]any, []string) {
	sharedResources := make([]map[string]any, 0, len(scope.SharedResources))
	var unsupported []string
	for _, resource := range scope.SharedResources {
		domain, err := resource.NormalizedDomain()
		if err != nil {
			description := resource.Domain
			if !resource.IsWholeDomain() {
				description = fmt.Sprintf("%s (%s)", resource.Domain, resource.Name)
			}
			unsupported = append(unsupported, description)
			continue
		}
		// Snowflake returns only the name of a Cortex agent, so it can't be read as a configured value.
		if domain == sdk.QuotaSharedResourceDomainCortexAgent && !resource.IsWholeDomain() {
			continue
		}
		instance := ""
		switch {
		case resource.IsWholeDomain():
		case domain == sdk.QuotaSharedResourceDomainSnowflakeCoco:
			instance = sdk.NormalizeQuotaSnowflakeCocoInstance(resource.Name)
		case slices.Contains(quotaDomainsWithPlainInstances, domain), !strings.ContainsAny(resource.Name, `."`):
			instance = resource.Name
		default:
			instance = sdk.NewAccountObjectIdentifier(resource.Name).FullyQualifiedName()
		}
		sharedResources = append(sharedResources, map[string]any{"domain": string(domain), "instance": instance})
	}
	return sharedResources, unsupported
}

func quotaTagValuesToSchema(tags []sdk.QuotaScopeTag) []map[string]any {
	result := make([]map[string]any, 0)
	for _, tag := range tags {
		for _, value := range tag.TagValues {
			result = append(result, map[string]any{"tag": tag.TagId().FullyQualifiedName(), "value": value})
		}
	}
	return result
}

func quotaUserNames(users []sdk.QuotaScopeUser) []string {
	names := make([]string, len(users))
	for i, user := range users {
		names[i] = user.UserName
	}
	return names
}

func quotaPerUserLimit(limit *int) int {
	if limit == nil {
		return 0
	}
	return *limit
}

func quotaNotificationThresholdsToSchema(thresholds []sdk.QuotaNotificationThreshold) []map[string]any {
	result := make([]map[string]any, len(thresholds))
	for i, threshold := range thresholds {
		result[i] = map[string]any{
			"threshold":      threshold.Threshold,
			"spend_strategy": string(threshold.SpendStrategy),
			"notify_user":    threshold.NotifyUser,
			"cycle":          string(threshold.Cycle),
		}
	}
	return result
}

func quotaNotificationIntegrationNames(integrations []sdk.QuotaNotificationIntegration) []string {
	names := make([]string, len(integrations))
	for i, integration := range integrations {
		names[i] = integration.IntegrationName
	}
	return names
}

func quotaCustomActionsToSchema(actions []sdk.QuotaCustomAction) []map[string]any {
	result := make([]map[string]any, 0, len(actions))
	for _, action := range actions {
		result = append(result, map[string]any{
			"procedure":      action.ProcedureId.FullyQualifiedName(),
			"arguments":      action.ProcedureArgs,
			"spend_strategy": string(action.SpendStrategy),
			"threshold":      action.Threshold,
		})
	}
	return result
}

func quotaCycleStartActionToSchema(action *sdk.QuotaCycleStartAction) []map[string]any {
	if action == nil || !action.IsSet() {
		return []map[string]any{}
	}
	procedure := *action.ProcedureFqn
	if id, err := action.ProcedureId(); err == nil {
		procedure = id.FullyQualifiedName()
	}
	return []map[string]any{{"procedure": procedure, "arguments": action.ProcedureArgs}}
}

var quotaDomainsWithPlainInstances = []sdk.QuotaSharedResourceDomain{sdk.QuotaSharedResourceDomainAiFunction, sdk.QuotaSharedResourceDomainSnowflakeCoco}

// quotaInstanceKey normalizes an instance of a shared resource domain, so that its equivalent spellings hash and compare the same.
func quotaInstanceKey(domainRaw string, instance string) string {
	domain, err := sdk.ToQuotaSharedResourceDomain(domainRaw)
	switch {
	case instance == "", err != nil:
		return instance
	case domain == sdk.QuotaSharedResourceDomainSnowflakeCoco:
		return sdk.NormalizeQuotaSnowflakeCocoInstance(instance)
	case slices.Contains(quotaDomainsWithPlainInstances, domain):
		return strings.ToUpper(instance)
	case domain == sdk.QuotaSharedResourceDomainCortexAgent:
		if id, err := sdk.ParseSchemaObjectIdentifier(instance); err == nil {
			return id.FullyQualifiedName()
		}
	default:
		if id, err := sdk.ParseAccountObjectIdentifier(instance); err == nil {
			return id.FullyQualifiedName()
		}
	}
	return instance
}

func quotaSharedResourceHash(v any) int {
	resource := v.(map[string]any)
	domain := strings.ToUpper(resource["domain"].(string))
	return schema.HashString(domain + "/" + quotaInstanceKey(domain, resource["instance"].(string)))
}

// suppressQuotaSharedResourceInstance suppresses the diff between equivalent spellings of an instance. Empty values are never
// suppressed: the instance of a removed element is diffed against an empty value, and a suppressed diff would keep it in the set.
func suppressQuotaSharedResourceInstance(k, oldValue, newValue string, d *schema.ResourceData) bool {
	if oldValue == "" || newValue == "" {
		return false
	}
	domain, _ := d.Get(strings.TrimSuffix(k, "instance") + "domain").(string)
	return quotaInstanceKey(domain, oldValue) == quotaInstanceKey(domain, newValue)
}

func quotaTagValueHash(v any) int {
	tagValue := v.(map[string]any)
	tag := tagValue["tag"].(string)
	if id, err := sdk.ParseSchemaObjectIdentifier(tag); err == nil {
		tag = id.FullyQualifiedName()
	}
	return schema.HashString(tag + "=" + tagValue["value"].(string))
}

func quotaNotificationThresholdHash(v any) int {
	threshold := v.(map[string]any)
	return schema.HashString(fmt.Sprintf("%d/%s/%t/%s",
		threshold["threshold"].(int),
		strings.ToUpper(threshold["spend_strategy"].(string)),
		threshold["notify_user"].(bool),
		strings.ToUpper(threshold["cycle"].(string)),
	))
}

// quotaNotificationThresholdsUnique rejects thresholds that Snowflake keeps as one: it identifies a threshold by the threshold, the
// spend strategy, and the cycle, so two of them differing only in notify_user can't both exist.
func quotaNotificationThresholdsUnique(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if !d.NewValueKnown("notification_threshold") {
		return nil
	}
	seen := make(map[string]struct{})
	for _, raw := range d.Get("notification_threshold").(*schema.Set).List() {
		threshold := raw.(map[string]any)
		key := fmt.Sprintf("%d/%s/%s", threshold["threshold"].(int), strings.ToUpper(threshold["spend_strategy"].(string)), strings.ToUpper(threshold["cycle"].(string)))
		if _, ok := seen[key]; ok {
			return fmt.Errorf("notification_threshold contains more than one element with the threshold %d, the spend strategy %s, and the cycle %s: Snowflake keeps one threshold per combination of them", threshold["threshold"].(int), threshold["spend_strategy"], threshold["cycle"])
		}
		seen[key] = struct{}{}
	}
	return nil
}

// Snowflake's defaults of the boolean string attributes. Snowflake can't unset them (SET_BLOCK_ENFORCEMENT_ENABLED has no unset form),
// so default means setting these values.
const (
	quotaBlockEnforcementEnabledDefault = false
	quotaNotifyBlockedUsersDefault      = true
)

// quotaBooleanString maps the boolean string to the value Snowflake gets.
func quotaBooleanString(value string, defaultValue bool) bool {
	parsed, err := booleanStringToBool(value)
	if err != nil {
		return defaultValue
	}
	return parsed
}

// quotaIgnoreChangeToCurrentConfigValue ignores a change of the boolean string to an explicit value that Snowflake currently reports in
// the config of get_methods_output, which IgnoreChangeToCurrentSnowflakeValueInDescribe can't read because the config is a nested block.
// A change to default is never ignored, so the plan after an enforcing import (which writes the Snowflake values) shows the attributes
// that the configuration omits.
func quotaIgnoreChangeToCurrentConfigValue(keyInConfig string) schema.SchemaDiffSuppressFunc {
	return func(_, _, newValue string, d *schema.ResourceData) bool {
		if d.Id() == "" || newValue == BooleanDefault {
			return false
		}
		current, ok := d.Get(fmt.Sprintf("%s.0.config.0.%s", GetMethodsOutputAttributeName, keyInConfig)).(bool)
		return ok && newValue == booleanStringFromBool(current)
	}
}

func quotaCustomActionHash(v any) int {
	action := v.(map[string]any)
	procedure := action["procedure"].(string)
	if id, err := sdk.ParseSchemaObjectIdentifierWithArguments(procedure); err == nil {
		procedure = id.FullyQualifiedName()
	}
	arguments, _ := action["arguments"].([]any)
	return schema.HashString(fmt.Sprintf("%s/%q/%s/%d", procedure, expandStringListAllowEmpty(arguments), strings.ToUpper(action["spend_strategy"].(string)), action["threshold"].(int)))
}
