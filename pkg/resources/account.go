package resources

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/util"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var accountSchema = map[string]*schema.Schema{
	"name": {
		Type:     schema.TypeString,
		Required: true,
		Description: joinWithSpace(
			"Specifies the identifier (i.e. name) for the account. It must be unique within an organization,",
			"regardless of which Snowflake Region the account is in and must start with an alphabetic character and cannot contain spaces or special characters except for underscores (_).",
			"Note that if the account name includes underscores, features that do not accept account names with underscores (e.g. Okta SSO or SCIM) can reference a version of the account name that substitutes hyphens (-) for the underscores.",
			"Note: with the 2026_03 bundle ([BCR-2215](https://docs.snowflake.com/en/release-notes/bcr-bundles/2026_03/bcr-2215)), Snowflake enforces that the combined `<orgname>-<name>` identifier is at most 63 characters and that `name` does not end with `_`;",
			"otherwise `CREATE ACCOUNT` and `ALTER ACCOUNT ... RENAME TO` fail with `ORG_ACCOUNT_NAME_EXCEEDS_DNS_LIMIT` / `ACCOUNT_NAME_INVALID_FOR_DNS`. Existing accounts that do not comply keep working but cannot be renamed back to a non-compliant value once renamed to a compliant one.",
		),
	},
	"admin_name": {
		Type:             schema.TypeString,
		Required:         true,
		Sensitive:        true,
		Description:      externalChangesNotDetectedFieldDescription("Login name of the initial administrative user of the account. A new user is created in the new account with this name and password and granted the ACCOUNTADMIN role in the account. A login name can be any string consisting of letters, numbers, and underscores. Login names are always case-insensitive."),
		DiffSuppressFunc: IgnoreAfterCreation,
	},
	"admin_password": {
		Type:             schema.TypeString,
		Optional:         true,
		Sensitive:        true,
		Description:      externalChangesNotDetectedFieldDescription("Password for the initial administrative user of the account. Either admin_password or admin_rsa_public_key has to be specified. This field cannot be used whenever admin_user_type is set to SERVICE."),
		DiffSuppressFunc: IgnoreAfterCreation,
		AtLeastOneOf:     []string{"admin_password", "admin_rsa_public_key"},
	},
	"admin_rsa_public_key": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      externalChangesNotDetectedFieldDescription("Assigns a public key to the initial administrative user of the account. Either admin_password or admin_rsa_public_key has to be specified."),
		DiffSuppressFunc: IgnoreAfterCreation,
		AtLeastOneOf:     []string{"admin_password", "admin_rsa_public_key"},
	},
	"admin_user_type": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      externalChangesNotDetectedFieldDescription(fmt.Sprintf("Used for setting the type of the first user that is assigned the ACCOUNTADMIN role during account creation. Valid options are: %s", docs.PossibleValuesListed(sdk.AllUserTypes))),
		DiffSuppressFunc: SuppressIfAny(IgnoreAfterCreation, NormalizeAndCompare(sdk.ToUserType)),
		ValidateDiagFunc: sdkValidation(sdk.ToUserType),
	},
	"first_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Sensitive:        true,
		Description:      externalChangesNotDetectedFieldDescription("First name of the initial administrative user of the account. This field cannot be used whenever admin_user_type is set to SERVICE."),
		DiffSuppressFunc: IgnoreAfterCreation,
	},
	"last_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Sensitive:        true,
		Description:      externalChangesNotDetectedFieldDescription("Last name of the initial administrative user of the account. This field cannot be used whenever admin_user_type is set to SERVICE."),
		DiffSuppressFunc: IgnoreAfterCreation,
	},
	"email": {
		Type:             schema.TypeString,
		Required:         true,
		Sensitive:        true,
		Description:      externalChangesNotDetectedFieldDescription("Email address of the initial administrative user of the account. This email address is used to send any notifications about the account."),
		DiffSuppressFunc: IgnoreAfterCreation,
	},
	"must_change_password": {
		Type:             schema.TypeString,
		Optional:         true,
		Default:          BooleanDefault,
		Description:      externalChangesNotDetectedFieldDescription("Specifies whether the new user created to administer the account is forced to change their password upon first login into the account. This field cannot be used whenever admin_user_type is set to SERVICE."),
		DiffSuppressFunc: IgnoreAfterCreation,
		ValidateDiagFunc: validateBooleanString,
	},
	"edition": {
		Type:             schema.TypeString,
		Required:         true,
		ForceNew:         true,
		Description:      fmt.Sprintf("Snowflake Edition of the account. See more about Snowflake Editions in the [official documentation](https://docs.snowflake.com/en/user-guide/intro-editions). Valid options are: %s", docs.PossibleValuesListed(sdk.AllAccountEditions)),
		DiffSuppressFunc: NormalizeAndCompare(sdk.ToAccountEdition),
		ValidateDiagFunc: sdkValidation(sdk.ToAccountEdition),
	},
	"region_group": {
		Type:        schema.TypeString,
		Optional:    true,
		ForceNew:    true,
		Description: "ID of the region group where the account is created. To retrieve the region group ID for existing accounts in your organization, execute the [SHOW REGIONS](https://docs.snowflake.com/en/sql-reference/sql/show-regions) command. For information about when you might need to specify region group, see [Region groups](https://docs.snowflake.com/en/user-guide/admin-account-identifier.html#label-region-groups).",
	},
	"region": {
		Type:        schema.TypeString,
		Optional:    true,
		ForceNew:    true,
		Description: "[Snowflake Region ID](https://docs.snowflake.com/en/user-guide/admin-account-identifier.html#label-snowflake-region-ids) of the region where the account is created. If no value is provided, Snowflake creates the account in the same Snowflake Region as the current account (i.e. the account in which the CREATE ACCOUNT statement is executed.)",
	},
	"comment": {
		Type:        schema.TypeString,
		Optional:    true,
		ForceNew:    true,
		Description: "Specifies a comment for the account.",
		DiffSuppressFunc: SuppressIfAny(
			IgnoreChangeToCurrentSnowflakeValueInShow("comment"),
			func(k, oldValue, newValue string, d *schema.ResourceData) bool {
				return oldValue == "SNOWFLAKE" && newValue == ""
			},
		),
	},
	"is_org_admin": {
		Type:             schema.TypeString,
		Optional:         true,
		Default:          BooleanDefault,
		DiffSuppressFunc: IgnoreChangeToCurrentSnowflakeValueInShow("is_org_admin"),
		ValidateDiagFunc: validateBooleanString,
		Description:      "Sets an account property that determines whether the ORGADMIN role is enabled in the account. Only an organization administrator (i.e. user with the ORGADMIN role) can set the property.",
	},
	"grace_period_in_days": {
		Type:             schema.TypeInt,
		Required:         true,
		Description:      "Specifies the number of days during which the account can be restored (\"undropped\"). The minimum is 3 days and the maximum is 90 days.",
		ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(3)),
	},
	"consumption_billing_entity": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      "This field is deprecated. It will be removed in the next major release. Use `contract_number` instead. Determines which billing entity is responsible for the account's consumption-based billing..",
		Deprecated:       "This field is deprecated. It will be removed in the next major release. Use `contract_number` instead. These two fields are mutually exclusive.",
		DiffSuppressFunc: IgnoreChangeToCurrentSnowflakeValueInShow("consumption_billing_entity_name"),
		ConflictsWith:    []string{"contract_number"},
	},
	"contract_number": {
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          IntDefault,
		Description:      "Specifies the contract number for the account (check `SHOW ORGANIZATION CONTRACTS`). Removing it from the configuration does not change the contract of the account, because Snowflake has no way to unset it. This field is mutually exclusive with deprecated `consumption_billing_entity` field.",
		ConflictsWith:    []string{"consumption_billing_entity"},
		ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(1)),
		DiffSuppressFunc: IgnoreChangeToCurrentSnowflakeValueInShow("contract_number"),
	},
	FullyQualifiedNameAttributeName: schemas.FullyQualifiedNameSchema,
	ShowOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the result of `SHOW ACCOUNTS` for the given account.",
		Elem: &schema.Resource{
			Schema: schemas.ShowAccountSchema,
		},
	},
}

func Account() *schema.Resource {
	return &schema.Resource{
		Description:   "The account resource allows you to create and manage Snowflake accounts. For more information, check [account documentation](https://docs.snowflake.com/en/user-guide/organizations-manage-accounts).",
		CreateContext: TrackingCreateWrapper(resources.Account, CreateAccount),
		ReadContext:   TrackingReadWrapper(resources.Account, ReadAccount(true)),
		UpdateContext: TrackingUpdateWrapper(resources.Account, UpdateAccount),
		DeleteContext: TrackingDeleteWrapper(resources.Account, DeleteAccount),

		CustomizeDiff: TrackingCustomDiffWrapper(resources.Account, customdiff.All(
			ComputedIfAnyAttributeChanged(accountSchema, FullyQualifiedNameAttributeName, "name"),
			ComputedIfAnyAttributeChanged(accountSchema, ShowOutputAttributeName, "name", "is_org_admin", "consumption_billing_entity", "contract_number"),
		)),

		Schema: accountSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.Account, ImportAccount),
		},

		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Version: 0,
				// setting type to cty.EmptyObject is a bit hacky here but following https://developer.hashicorp.com/terraform/plugin/framework/migrating/resources/state-upgrade#sdkv2-1 would require lots of repetitive code; this should work with cty.EmptyObject
				Type:    cty.EmptyObject,
				Upgrade: v0_99_0_AccountStateUpgrader,
			},
		},
		Timeouts: defaultTimeouts,
	}
}

func ImportAccount(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	client := meta.(*provider.Context).Client

	id, err := sdk.ParseAccountIdentifier(d.Id())
	if err != nil {
		return nil, err
	}

	account, err := client.Accounts.ShowByID(ctx, id.AsAccountObjectIdentifier())
	if err != nil {
		return nil, err
	}

	if _, err := ImportName[sdk.AccountIdentifier](ctx, d, nil); err != nil {
		return nil, err
	}

	if account.RegionGroup != nil {
		if err = d.Set("region_group", *account.RegionGroup); err != nil {
			return nil, err
		}
	}

	var comment string
	if account.Comment != nil {
		comment = *account.Comment
	}

	var edition string
	if account.Edition != nil {
		edition = string(*account.Edition)
	}

	var isOrgAdmin string
	if account.IsOrgAdmin != nil {
		isOrgAdmin = booleanStringFromBool(*account.IsOrgAdmin)
	}

	var consumptionBillingEntity string
	if account.ConsumptionBillingEntityName != nil {
		consumptionBillingEntity = *account.ConsumptionBillingEntityName
	}

	if err := errors.Join(
		d.Set("edition", edition),
		d.Set("region", account.SnowflakeRegion),
		d.Set("comment", comment),
		d.Set("is_org_admin", isOrgAdmin),
		d.Set("consumption_billing_entity", consumptionBillingEntity),
		d.Set("contract_number", IntDefault),
	); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func CreateAccount(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id := sdk.NewAccountObjectIdentifier(d.Get("name").(string))

	req := sdk.NewCreateAccountRequest(id, d.Get("admin_name").(string), d.Get("email").(string)).
		WithEdition(sdk.AccountEdition(d.Get("edition").(string)))

	if v, ok := d.GetOk("admin_password"); ok {
		req.WithAdminPassword(v.(string))
	}
	if v, ok := d.GetOk("admin_rsa_public_key"); ok {
		req.WithAdminRsaPublicKey(v.(string))
	}
	if v, ok := d.GetOk("admin_user_type"); ok {
		userType, err := sdk.ToUserType(v.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		req.WithAdminUserType(userType)
	}
	if v, ok := d.GetOk("first_name"); ok {
		req.WithFirstName(v.(string))
	}
	if v, ok := d.GetOk("last_name"); ok {
		req.WithLastName(v.(string))
	}
	if v := d.Get("must_change_password"); v != BooleanDefault {
		parsedBool, err := booleanStringToBool(v.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		req.WithMustChangePassword(parsedBool)
	}
	if v, ok := d.GetOk("region_group"); ok {
		req.WithRegionGroup(v.(string))
	}
	if v, ok := d.GetOk("region"); ok {
		req.WithRegion(v.(string))
	}
	if v, ok := d.GetOk("comment"); ok {
		req.WithComment(v.(string))
	}
	if v, ok := d.GetOk("consumption_billing_entity"); ok {
		req.WithConsumptionBillingEntity(v.(string))
	}
	if v := d.Get("contract_number").(int); v != IntDefault {
		req.WithContractNumber(v)
	}

	err := client.Accounts.Create(ctx, req)
	if err != nil {
		return diag.FromErr(err)
	}

	// CREATE ACCOUNT can succeed before the account is visible in SHOW ACCOUNTS
	// (especially across regions). Poll until it appears or the create timeout
	// on ctx is reached (also configurable via timeouts.create).
	// When contract_number is configured, also wait until SHOW ACCOUNTS returns it, because Snowflake applies it with a delay
	// and the show_output would otherwise keep the default contract of the organization.
	contractNumber := d.Get("contract_number").(int)
	contractNumberConfigured := contractNumber != IntDefault
	var account *sdk.Account
	if err := util.RetryWithContext(ctx, 3*time.Second, func() (error, bool) {
		account, err = client.Accounts.ShowByID(ctx, id)
		if err != nil {
			log.Printf("[DEBUG] retryable operation resulted in error: %v", err)
			if errors.Is(err, sdk.ErrObjectNotFound) || errors.Is(err, sdk.ErrObjectNotExistOrAuthorized) {
				return nil, false
			}
			return err, true
		}
		if contractNumberConfigured && (account.ContractNumber == nil || *account.ContractNumber != contractNumber) {
			return nil, false
		}
		return nil, true
	}); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return diag.FromErr(fmt.Errorf("failed to query account (%s) after creation within the create timeout: %w; increase timeouts.create, or import the account if it already exists", id.FullyQualifiedName(), err))
		}
		return diag.FromErr(fmt.Errorf("failed to query account (%s) after creation, err: %w", id.FullyQualifiedName(), err))
	}

	d.SetId(helpers.EncodeResourceIdentifier(sdk.NewAccountIdentifier(account.OrganizationName, account.AccountName)))

	if v, ok := d.GetOk("is_org_admin"); ok && v == BooleanTrue {
		err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
			WithName(id).
			WithSet(*sdk.NewAccountSetRequest().WithOrgAdmin(true)))
		if err != nil {
			return diag.FromErr(err)
		}
	}

	return ReadAccount(false)(ctx, d, meta)
}

func ReadAccount(withExternalChangesMarking bool) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		client := meta.(*provider.Context).Client

		id, err := sdk.ParseAccountIdentifier(d.Id())
		if err != nil {
			return diag.FromErr(err)
		}

		account, err := client.Accounts.ShowByIDSafely(ctx, id.AsAccountObjectIdentifier())
		if err != nil {
			if errors.Is(err, sdk.ErrObjectNotFound) {
				d.SetId("")
				return diag.Diagnostics{
					diag.Diagnostic{
						Severity: diag.Warning,
						Summary:  "Failed to query account. Marking the resource as removed.",
						Detail:   fmt.Sprintf("Account: %s, Err: %s", id.FullyQualifiedName(), err),
					},
				}
			}
			return diag.FromErr(err)
		}

		if withExternalChangesMarking {
			var regionGroup string
			if account.RegionGroup != nil {
				regionGroup = *account.RegionGroup

				// For organizations that have accounts in multiple region groups, returns <region_group>.<region> so we need to split on "."
				parts := strings.Split(regionGroup, ".")
				if len(parts) == 2 {
					regionGroup = parts[0]
				}
			}
			var comment string
			if account.Comment != nil {
				comment = *account.Comment
			}

			// consumption_billing_entity is deprecated and not read anymore: Snowflake does not keep its name in sync
			// with the contract number (the name keeps pointing at the previous billing entity after contract_number is changed).
			// The contract number is returned for every account, even when it was not set explicitly (the first contract of the organization is used then).
			// The state keeps IntDefault for a contract_number that is not configured, so the external change is reported only for a configured one.
			var contractNumber int
			if account.ContractNumber != nil {
				contractNumber = *account.ContractNumber
			}
			contractNumberInState := contractNumber
			if d.Get("contract_number").(int) == IntDefault {
				contractNumberInState = IntDefault
			}

			var edition sdk.AccountEdition
			if account.Edition != nil {
				edition = *account.Edition
			}

			var isOrgAdmin bool
			if account.IsOrgAdmin != nil {
				isOrgAdmin = *account.IsOrgAdmin
			}

			if err = handleExternalChangesToObjectInShow(
				d,
				outputMapping{"edition", "edition", edition, edition, nil},
				outputMapping{"is_org_admin", "is_org_admin", isOrgAdmin, booleanStringFromBool(isOrgAdmin), nil},
				outputMapping{"region_group", "region_group", regionGroup, regionGroup, nil},
				outputMapping{"snowflake_region", "region", account.SnowflakeRegion, account.SnowflakeRegion, nil},
				outputMapping{"comment", "comment", comment, comment, nil},
				outputMapping{"contract_number", "contract_number", contractNumber, contractNumberInState, nil},
			); err != nil {
				return diag.FromErr(err)
			}
		} else {
			if err = setStateToValuesFromConfig(d, accountSchema, []string{
				"name",
				"admin_name",
				"admin_password",
				"admin_rsa_public_key",
				"admin_user_type",
				"first_name",
				"last_name",
				"email",
				"must_change_password",
				"edition",
				"region_group",
				"region",
				"comment",
				"is_org_admin",
				"grace_period_in_days",
				"consumption_billing_entity",
				"contract_number",
			}); err != nil {
				return diag.FromErr(err)
			}
		}

		if errs := errors.Join(
			d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()),
			d.Set(ShowOutputAttributeName, []map[string]any{schemas.AccountToSchema(account)}),
		); errs != nil {
			return diag.FromErr(errs)
		}

		return nil
	}
}

func UpdateAccount(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id, err := sdk.ParseAccountIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	if d.HasChange("name") {
		newId := sdk.NewAccountIdentifier(id.OrganizationName(), d.Get("name").(string))

		err = client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
			WithName(id.AsAccountObjectIdentifier()).
			WithRenameTo(newId.AsAccountObjectIdentifier()))
		if err != nil {
			return diag.FromErr(err)
		}

		d.SetId(helpers.EncodeResourceIdentifier(newId))
		id = newId
	}

	if d.HasChange("is_org_admin") {
		oldIsOrgAdmin, newIsOrgAdmin := d.GetChange("is_org_admin")

		// Setting from default to false and vice versa is not allowed because Snowflake throws an error on already disabled IsOrgAdmin
		canUpdate := true
		if (oldIsOrgAdmin.(string) == BooleanFalse && newIsOrgAdmin.(string) == BooleanDefault) ||
			(oldIsOrgAdmin.(string) == BooleanDefault && newIsOrgAdmin.(string) == BooleanFalse) {
			canUpdate = false
		}

		if canUpdate {
			if newIsOrgAdmin.(string) != BooleanDefault {
				parsed, err := booleanStringToBool(newIsOrgAdmin.(string))
				if err != nil {
					return diag.FromErr(err)
				}
				if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
					WithName(id.AsAccountObjectIdentifier()).
					WithSet(*sdk.NewAccountSetRequest().WithOrgAdmin(parsed))); err != nil {
					return diag.FromErr(err)
				}
			} else {
				if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
					WithName(id.AsAccountObjectIdentifier()).
					// No unset available for this field (setting Snowflake default)
					WithSet(*sdk.NewAccountSetRequest().WithOrgAdmin(false))); err != nil {
					return diag.FromErr(err)
				}
			}
		}
	}

	if d.HasChange("consumption_billing_entity") {
		newConsumptionBillingEntity := d.Get("consumption_billing_entity").(string)
		if newConsumptionBillingEntity != "" {
			if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
				WithName(id.AsAccountObjectIdentifier()).
				WithSet(*sdk.NewAccountSetRequest().WithConsumptionBillingEntity(newConsumptionBillingEntity))); err != nil {
				return diag.FromErr(err)
			}
		} else {
			if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
				WithName(id.AsAccountObjectIdentifier()).
				WithUnset(*sdk.NewAccountUnsetRequest().WithConsumptionBillingEntity(true))); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	if d.HasChange("contract_number") {
		newContractNumber := d.Get("contract_number").(int)
		if newContractNumber != IntDefault {
			if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
				WithName(id.AsAccountObjectIdentifier()).
				WithSet(*sdk.NewAccountSetRequest().WithContractNumber(newContractNumber)),
			); err != nil {
				return diag.FromErr(err)
			}

			// ALTER ACCOUNT SET CONTRACT_NUMBER is applied by Snowflake with a delay of a few seconds, and SHOW ACCOUNTS returns the previous
			// contract until then. Poll until the new one is returned, so the read below (and the show_output saved in the state) is not stale.
			// The wait never fails the update: after the timeout the next refresh picks the value up.
			accountId := id.AsAccountObjectIdentifier()
			waitCtx, cancel := context.WithTimeout(ctx, time.Minute)
			defer cancel()
			if err := util.RetryWithContext(waitCtx, 2*time.Second, func() (error, bool) {
				account, err := client.Accounts.ShowByID(waitCtx, accountId)
				if err != nil {
					log.Printf("[DEBUG] waiting for the contract number of account %s resulted in error: %v", accountId.FullyQualifiedName(), err)
					return nil, false
				}
				return nil, account.ContractNumber != nil && *account.ContractNumber == newContractNumber
			}); err != nil {
				log.Printf("[WARN] contract number of account %s was not observed as %d in SHOW ACCOUNTS: %v", accountId.FullyQualifiedName(), newContractNumber, err)
			}
		}
		// Removing contract_number from the configuration is intentionally a no-op: Snowflake has no UNSET for it,
		// and the account keeps its current contract (the first contract of the organization when it was never set).
	}

	return ReadAccount(false)(ctx, d, meta)
}

func DeleteAccount(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id, err := sdk.ParseAccountIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	err = client.Accounts.Drop(ctx, sdk.NewDropAccountRequest(id.AsAccountObjectIdentifier()).
		WithIfExists(true).
		WithGracePeriodInDays(d.Get("grace_period_in_days").(int)))
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId("")

	return nil
}
