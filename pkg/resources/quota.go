package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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
	"shared_resource": {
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
						"For `CORTEX AGENT`, the fully qualified agent name; Snowflake returns only the agent's name, so it's read back only when one agent in the account has it.",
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
					Optional:         true,
					Default:          string(sdk.QuotaUserTagsOperatorUnion),
					Description:      joinWithSpace("How the tags are combined.", enumValuesDescription(quotaUserTagsOperators)),
					ValidateDiagFunc: sdkValidation(sdk.ToQuotaUserTagsOperator),
					DiffSuppressFunc: NormalizeAndCompare(sdk.ToQuotaUserTagsOperator),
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
	"excluded_user_tag": func() *schema.Schema {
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
	ShowOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the result of `SHOW SNOWFLAKE.CORE.QUOTA` for the given quota.",
		Elem: &schema.Resource{
			Schema: schemas.ShowQuotaSchema,
		},
	},
	DescribeOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the quota configuration read with its GET_* methods (scope, config, notifications, and actions).",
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
		Type:        schema.TypeInt,
		Optional:    true,
		Description: fmt.Sprintf("Credit limit (a whole number of credits) applied to each user in scope for every %s cycle (UTC-aligned). If not set, the limit is unset.", cycle),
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
			// Set and list blocks are excluded from describe_output invalidation, because they produce false-positive
			// HasChange results in ComputedIfAnyAttributeChanged. describe_output is still refreshed after every apply.
			// TODO [SNOW-1648997]: address the above comment (same pattern as external_access_integration)
			ComputedIfAnyAttributeChanged(
				quotaSchema, DescribeOutputAttributeName,
				"per_user_limit_monthly",
				"per_user_limit_weekly",
				"per_user_limit_daily",
			),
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

// ImportQuota sets the identifier parts and every configured attribute from Snowflake, as Read only marks external changes.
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
	details, err := client.Quotas.DescribeDetails(ctx, id)
	if err != nil {
		return nil, err
	}

	fields, _ := quotaFieldsFromDetails(details)
	errs := []error{
		d.Set("database", id.DatabaseName()),
		d.Set("schema", id.SchemaName()),
		d.Set("name", id.Name()),
		d.Set("comment", quotaComment(quota)),
	}
	for _, field := range fields {
		errs = append(errs, d.Set(field.name, field.value))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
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

	details, err := client.Quotas.DescribeDetails(ctx, id)
	if err != nil {
		return diag.FromErr(err)
	}

	describeOutput := schemas.QuotaDetailsToSchema(details)
	fields, unsupportedSharedResources := quotaFieldsFromDetails(details)
	if withExternalChangesMarking {
		comment := quotaComment(quota)
		if err := handleExternalChangesToObjectInShow(d, outputMapping{"comment", "comment", comment, comment, nil}); err != nil {
			return diag.FromErr(err)
		}
		mappings := make([]outputMapping, len(fields))
		for i, field := range fields {
			mappings[i] = outputMapping{field.describeKey, field.name, describeOutput[field.describeKey], field.value, nil}
		}
		if err := handleExternalChangesToObjectCmp(d, DescribeOutputAttributeName, quotaOutputEqual, mappings...); err != nil {
			return diag.FromErr(err)
		}
	}

	errs := errors.Join(
		d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()),
		d.Set(ShowOutputAttributeName, []map[string]any{schemas.QuotaToSchema(quota)}),
		d.Set(DescribeOutputAttributeName, []map[string]any{describeOutput}),
	)
	if errs != nil {
		return diag.FromErr(errs)
	}
	if len(unsupportedSharedResources) > 0 {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Quota monitors shared resources this provider version doesn't support",
				Detail: fmt.Sprintf("Quota %s monitors %s, which can't be managed with this provider version; they're left out of the state and shown in describe_output only.",
					id.FullyQualifiedName(), strings.Join(unsupportedSharedResources, ", ")),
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
	// set when removing the user tags clears the excluded tags and both user lists, which are then set again
	scopeReset := false
	steps := []func() error{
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
	if !d.HasChange("shared_resource") {
		return nil
	}
	removed, added := quotaSetChange(d, "shared_resource")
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
	configured := d.Get("excluded_user_tag").(*schema.Set).List()
	if !d.HasChange("excluded_user_tag") && (!scopeReset || len(configured) == 0) {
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

func quotaTagValueFromRaw(raw any) (sdk.SchemaObjectIdentifier, string, error) {
	tagValue := raw.(map[string]any)
	tag, err := sdk.ParseSchemaObjectIdentifier(tagValue["tag"].(string))
	return tag, tagValue["value"].(string), err
}

// quotaField is a configured attribute as Snowflake reports it, with the part of describe_output it's read from.
type quotaField struct {
	name        string
	describeKey string
	value       any
}

// quotaFieldsFromDetails returns the configured attributes as Snowflake reports them, and the shared resources of domains this
// provider version doesn't support.
func quotaFieldsFromDetails(details *sdk.QuotaDetails) ([]quotaField, []string) {
	sharedResources, unsupportedSharedResources := quotaSharedResourcesToSchema(details.Scope)
	userTags := make([]map[string]any, 0)
	if tags := details.Scope.SelectionTags(); len(tags) > 0 {
		userTags = append(userTags, map[string]any{"operator": string(details.Scope.UserTags.Operator), "tag": quotaTagValuesToSchema(tags)})
	}
	return []quotaField{
		{"shared_resource", "scope", sharedResources},
		{"user_tags", "scope", userTags},
		{"excluded_user_tag", "scope", quotaTagValuesToSchema(details.Scope.ExclusionTags())},
		{"included_users", "scope", quotaUserNames(details.Scope.IncludedUsers)},
		{"excluded_users", "scope", quotaUserNames(details.Scope.ExcludedUsers)},
		{"per_user_limit_monthly", "config", quotaPerUserLimit(details.Config.PerUserLimit)},
		{"per_user_limit_weekly", "config", quotaPerUserLimit(details.Config.PerUserLimitWeekly)},
		{"per_user_limit_daily", "config", quotaPerUserLimit(details.Config.PerUserLimitDaily)},
	}, unsupportedSharedResources
}

func quotaComment(quota *sdk.Quota) string {
	if quota.Comment == nil {
		return ""
	}
	return *quota.Comment
}

// quotaOutputEqual compares a part of describe_output in the state with the one read from Snowflake. describe_output is nested,
// and the state holds every attribute, with zero values for the ones Snowflake didn't return, so both are compared as JSON without
// zero values.
func quotaOutputEqual(previous any, current any) bool {
	return reflect.DeepEqual(quotaOutputWithoutZeroValues(previous), quotaOutputWithoutZeroValues(current))
}

func quotaOutputWithoutZeroValues(value any) any {
	raw, err := json.Marshal(value)
	if err != nil {
		return value
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return value
	}
	return withoutZeroValues(decoded)
}

func withoutZeroValues(value any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any)
		for key, element := range v {
			if element = withoutZeroValues(element); element != nil {
				result[key] = element
			}
		}
		if len(result) == 0 {
			return nil
		}
		return result
	case []any:
		if len(v) == 0 {
			return nil
		}
		result := make([]any, len(v))
		for i, element := range v {
			result[i] = withoutZeroValues(element)
		}
		return result
	case string:
		if v == "" {
			return nil
		}
	case float64:
		if v == 0 {
			return nil
		}
	case bool:
		if !v {
			return nil
		}
	}
	return value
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
		instance := ""
		switch {
		case resource.IsWholeDomain():
		case resource.CortexAgentId != nil:
			instance = resource.CortexAgentId.FullyQualifiedName()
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
