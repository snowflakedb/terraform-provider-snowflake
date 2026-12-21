//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	acchelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Expected values of the mfa_policy, pat_policy, and workload_identity_policy describe output attributes.
// They are compared after parsing the raw DESCRIBE value with the SDK, so properties not modeled in the SDK
// (e.g. ALLOWED_AWS_PARTITIONS, ALLOW_SUBJECT_WILDCARDS) do not break the tests when Snowflake adds or changes them.
var (
	describeMfaPolicyDefault = sdk.AuthenticationPolicyMfaPolicyDetails{
		AllowedMethods:                     []sdk.MfaPolicyAllowedMethodsOption{sdk.MfaPolicyAllowedMethodsOptionAll},
		EnforceMfaOnExternalAuthentication: sdk.EnforceMfaOnExternalAuthenticationOptionNone,
	}
	describeMfaPolicyComplete = sdk.AuthenticationPolicyMfaPolicyDetails{
		AllowedMethods:                     []sdk.MfaPolicyAllowedMethodsOption{sdk.MfaPolicyAllowedMethodsOptionPasskey, sdk.MfaPolicyAllowedMethodsOptionDuo},
		EnforceMfaOnExternalAuthentication: sdk.EnforceMfaOnExternalAuthenticationOptionAll,
	}
	describeMfaPolicyTotpDuo = sdk.AuthenticationPolicyMfaPolicyDetails{
		AllowedMethods:                     []sdk.MfaPolicyAllowedMethodsOption{sdk.MfaPolicyAllowedMethodsOptionTotp, sdk.MfaPolicyAllowedMethodsOptionDuo},
		EnforceMfaOnExternalAuthentication: sdk.EnforceMfaOnExternalAuthenticationOptionNone,
	}
	describeMfaPolicyTotp = sdk.AuthenticationPolicyMfaPolicyDetails{
		AllowedMethods:                     []sdk.MfaPolicyAllowedMethodsOption{sdk.MfaPolicyAllowedMethodsOptionTotp},
		EnforceMfaOnExternalAuthentication: sdk.EnforceMfaOnExternalAuthenticationOptionNone,
	}

	describePatPolicyDefault = sdk.AuthenticationPolicyPatPolicyDetails{
		DefaultExpiryInDays:                   15,
		MaxExpiryInDays:                       365,
		NetworkPolicyEvaluation:               sdk.NetworkPolicyEvaluationOptionEnforcedRequired,
		RequireRoleRestrictionForServiceUsers: true,
		RequireRoleRestrictionForPersonUsers:  false,
		BlockedRolesList:                      []sdk.AccountObjectIdentifier{},
	}
	describePatPolicyDefaultWithBlockedRoles = sdk.AuthenticationPolicyPatPolicyDetails{
		DefaultExpiryInDays:                   15,
		MaxExpiryInDays:                       365,
		NetworkPolicyEvaluation:               sdk.NetworkPolicyEvaluationOptionEnforcedRequired,
		RequireRoleRestrictionForServiceUsers: true,
		RequireRoleRestrictionForPersonUsers:  false,
		BlockedRolesList:                      []sdk.AccountObjectIdentifier{sdk.NewAccountObjectIdentifier("ACCOUNTADMIN"), sdk.NewAccountObjectIdentifier("SYSADMIN")},
	}
	describePatPolicyComplete = sdk.AuthenticationPolicyPatPolicyDetails{
		DefaultExpiryInDays:                   1,
		MaxExpiryInDays:                       30,
		NetworkPolicyEvaluation:               sdk.NetworkPolicyEvaluationOptionNotEnforced,
		RequireRoleRestrictionForServiceUsers: false,
		RequireRoleRestrictionForPersonUsers:  true,
		BlockedRolesList:                      []sdk.AccountObjectIdentifier{sdk.NewAccountObjectIdentifier("ACCOUNTADMIN"), sdk.NewAccountObjectIdentifier("SYSADMIN")},
	}
	describePatPolicyCompleteWithDifferentValues = sdk.AuthenticationPolicyPatPolicyDetails{
		DefaultExpiryInDays:                   2,
		MaxExpiryInDays:                       40,
		NetworkPolicyEvaluation:               sdk.NetworkPolicyEvaluationOptionEnforcedNotRequired,
		RequireRoleRestrictionForServiceUsers: true,
		RequireRoleRestrictionForPersonUsers:  false,
		BlockedRolesList:                      []sdk.AccountObjectIdentifier{sdk.NewAccountObjectIdentifier("SECURITYADMIN")},
	}

	describeWorkloadIdentityPolicyDefault = sdk.AuthenticationPolicyWorkloadIdentityPolicyDetails{
		AllowedProviders:    []sdk.AllowedProviderOption{sdk.AllowedProviderOptionAll},
		AllowedAwsAccounts:  []string{"ALL"},
		AllowedAzureIssuers: []string{"ALL"},
		AllowedOidcIssuers:  []string{"ALL"},
	}
	describeWorkloadIdentityPolicyComplete = sdk.AuthenticationPolicyWorkloadIdentityPolicyDetails{
		AllowedProviders:    []sdk.AllowedProviderOption{sdk.AllowedProviderOptionAll},
		AllowedAwsAccounts:  []string{"111122223333"},
		AllowedAzureIssuers: []string{"https://login.microsoftonline.com/tenantid/v2.0"},
		AllowedOidcIssuers:  []string{"https://example.com"},
	}
	describeWorkloadIdentityPolicyCompleteWithDifferentValues = sdk.AuthenticationPolicyWorkloadIdentityPolicyDetails{
		AllowedProviders:    []sdk.AllowedProviderOption{sdk.AllowedProviderOptionAzure},
		AllowedAwsAccounts:  []string{"444455556666"},
		AllowedAzureIssuers: []string{"https://login.microsoftonline.com/tenantid/v3.0"},
		AllowedOidcIssuers:  []string{"https://example2.com"},
	}
	describeWorkloadIdentityPolicyMultiple = sdk.AuthenticationPolicyWorkloadIdentityPolicyDetails{
		AllowedProviders:    []sdk.AllowedProviderOption{sdk.AllowedProviderOptionAzure},
		AllowedAwsAccounts:  []string{"111111111111", "222222222222"},
		AllowedAzureIssuers: []string{"https://login.microsoftonline.com/one/v2.0", "https://login.microsoftonline.com/two/v2.0"},
		AllowedOidcIssuers:  []string{"https://one.com", "https://two.com"},
	}
)

func describePatPolicyCompleteWithQuotedRole(role sdk.AccountObjectIdentifier) sdk.AuthenticationPolicyPatPolicyDetails {
	// DESCRIBE lists the role names unquoted.
	details := describePatPolicyComplete
	details.BlockedRolesList = []sdk.AccountObjectIdentifier{sdk.NewAccountObjectIdentifier("ACCOUNTADMIN"), sdk.NewAccountObjectIdentifier(role.Name())}
	return details
}

func TestAcc_AuthenticationPolicy_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	id2 := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	changedComment := random.Comment()

	samlIntegration, cleanupSamlIntegration := testClient().SecurityIntegration.CreateSaml2(t)
	t.Cleanup(cleanupSamlIntegration)

	quotedRole, cleanupQuotedRole := testClient().Role.CreateRoleWithIdentifier(t, testClient().Ids.RandomAccountObjectIdentifierContaining("a b"))
	t.Cleanup(cleanupQuotedRole)

	completeModelClientPolicy := []sdk.AuthenticationPolicyClientPolicyRequest{
		{
			ClientType: sdk.ClientPolicyDriverTypeGoDriver,
			Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "1.14.1"},
		},
		{
			ClientType: sdk.ClientPolicyDriverTypeJdbcDriver,
			Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "3.25.0"},
		},
	}
	differentModelClientPolicy := []sdk.AuthenticationPolicyClientPolicyRequest{
		{
			ClientType: sdk.ClientPolicyDriverTypeGoDriver,
			Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "1.14.1"},
		},
		{
			ClientType: sdk.ClientPolicyDriverTypeJdbcDriver,
			Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "4.0.0"},
		},
	}

	completePatPolicy := *sdk.NewAuthenticationPolicyPatPolicyRequest().
		WithDefaultExpiryInDays(1).
		WithMaxExpiryInDays(30).
		WithRequireRoleRestrictionForServiceUsers(false).
		WithRequireRoleRestrictionForPersonUsers(true).
		WithBlockedRolesList([]string{
			"ACCOUNTADMIN",
			quotedRole.ID().FullyQualifiedName(),
		}).
		WithNetworkPolicyEvaluation(sdk.NetworkPolicyEvaluationOptionNotEnforced)
	differentPatPolicy := *sdk.NewAuthenticationPolicyPatPolicyRequest().
		WithDefaultExpiryInDays(2).
		WithMaxExpiryInDays(40).
		WithRequireRoleRestrictionForServiceUsers(true).
		WithRequireRoleRestrictionForPersonUsers(false).
		WithBlockedRolesList([]string{
			"SECURITYADMIN",
		}).
		WithNetworkPolicyEvaluation(sdk.NetworkPolicyEvaluationOptionEnforcedNotRequired)

	basicModel := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name())

	basicModelWithDifferentName := model.AuthenticationPolicy("test", id2.DatabaseName(), id2.SchemaName(), id2.Name())

	completeModel := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithComment(comment).
		WithAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionPassword).
		WithMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequired).
		WithClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi, sdk.ClientTypesOptionDrivers).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionAll).
				WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{
					{Value: sdk.MfaPolicyAllowedMethodsOptionPasskey},
					{Value: sdk.MfaPolicyAllowedMethodsOptionDuo},
				}),
		).
		WithPatPolicy(completePatPolicy).
		WithWorkloadIdentityPolicy(
			*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
				WithAllowedProviders([]sdk.AllowedProviderOptionListItem{
					{Value: sdk.AllowedProviderOptionAll},
				}).
				WithAllowedAwsAccounts([]string{
					"111122223333",
				}).
				WithAllowedAzureIssuers([]string{
					"https://login.microsoftonline.com/tenantid/v2.0",
				}).
				WithAllowedOidcIssuers([]string{
					"https://example.com",
				}),
		).
		WithSecurityIntegrationsValue(tfconfig.SetVariable(tfconfig.StringVariable("ALL"))).
		WithClientPolicy(completeModelClientPolicy...)

	completeModelWithDifferentValues := model.AuthenticationPolicy("test", id2.DatabaseName(), id2.SchemaName(), id2.Name()).
		WithComment(changedComment).
		WithAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionSaml).
		WithMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequiredPasswordOnly).
		WithClientTypesEnum(sdk.ClientTypesOptionSnowflakeCli, sdk.ClientTypesOptionDrivers).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionNone).
				WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{
					{Value: sdk.MfaPolicyAllowedMethodsOptionTotp},
				}),
		).
		WithPatPolicy(differentPatPolicy).
		WithWorkloadIdentityPolicy(
			*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
				WithAllowedProviders([]sdk.AllowedProviderOptionListItem{
					{Value: sdk.AllowedProviderOptionAzure},
				}).
				WithAllowedAwsAccounts([]string{
					"444455556666",
				}).
				WithAllowedAzureIssuers([]string{
					"https://login.microsoftonline.com/tenantid/v3.0",
				}).
				WithAllowedOidcIssuers([]string{
					"https://example2.com",
				}),
		).
		WithSecurityIntegrationsSdk(samlIntegration.ID()).
		WithClientPolicy(differentModelClientPolicy...)
	completeWithDifferentValuesRef := completeModelWithDifferentValues.ResourceReference()

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			// create with empty optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, basicModel),
				Check: assertThat(
					t,
					resourceassert.AuthenticationPolicyResource(t, basicModel.ResourceReference()).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentString("").
						HasAuthenticationMethodsEmpty().
						HasNoMfaEnrollment().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty(),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, basicModel.ResourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("").
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, basicModel.ResourceReference()).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("null").
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionAll).
						HasClientTypes(sdk.ClientTypesOptionAll).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOption(testClient().SnowflakeDefaults.DefaultMfaEnrollment(t))).
						HasMfaPolicy(describeMfaPolicyDefault).
						HasPatPolicy(describePatPolicyDefault).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyDefault).
						HasClientPolicy(),
				),
			},
			// import - without optionals, permissive mode
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, basicModel),
				ResourceName:             basicModel.ResourceReference(),
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// set optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, completeModel),
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, completeModel.ResourceReference()).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentString(comment).
						HasAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionPassword).
						HasMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequired).
						HasClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi, sdk.ClientTypesOptionDrivers).
						HasSecurityIntegrations("ALL").
						HasClientPolicyEntries(completeModelClientPolicy...).
						HasPatPolicy(completePatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, completeModel.ResourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, completeModel.ResourceReference()).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionPassword).
						HasClientTypes(sdk.ClientTypesOptionDrivers, sdk.ClientTypesOptionSnowflakeUi).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOptionRequired).
						HasMfaPolicy(describeMfaPolicyComplete).
						HasPatPolicy(describePatPolicyCompleteWithQuotedRole(quotedRole.ID())).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyComplete).
						HasClientPolicy(sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeJdbcDriver, MinimumVersion: "3.25.0"}, sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeGoDriver, MinimumVersion: "1.14.1"}),
				),
			},
			// alter
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, completeModelWithDifferentValues),
				Check: assertThat(
					t,
					resourceassert.AuthenticationPolicyResource(t, completeModelWithDifferentValues.ResourceReference()).
						HasNameString(id2.Name()).
						HasDatabaseString(id2.DatabaseName()).
						HasSchemaString(id2.SchemaName()).
						HasCommentString(changedComment).
						HasAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionSaml).
						HasMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequiredPasswordOnly).
						HasClientTypesEnum(sdk.ClientTypesOptionSnowflakeCli, sdk.ClientTypesOptionDrivers).
						HasSecurityIntegrationsSdk(samlIntegration.ID()).
						HasClientPolicyEntries(differentModelClientPolicy...).
						HasPatPolicy(differentPatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, completeModelWithDifferentValues.ResourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id2.Name()).
						HasDatabaseName(id2.DatabaseName()).
						HasSchemaName(id2.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(changedComment).
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, completeModelWithDifferentValues.ResourceReference()).
						HasName(id2.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(changedComment).
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionSaml).
						HasClientTypes(sdk.ClientTypesOptionDrivers, sdk.ClientTypesOptionSnowflakeCli).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{SecurityIntegrations: []sdk.AccountObjectIdentifier{samlIntegration.ID()}}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOptionRequiredPasswordOnly).
						HasMfaPolicy(describeMfaPolicyTotp).
						HasPatPolicy(describePatPolicyCompleteWithDifferentValues).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyCompleteWithDifferentValues).
						HasClientPolicy(sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeJdbcDriver, MinimumVersion: "4.0.0"}, sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeGoDriver, MinimumVersion: "1.14.1"}),
				),
			},
			// change externally
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().AuthenticationPolicy.Alter(t, sdk.NewAlterAuthenticationPolicyRequest(id2).WithSet(
						*sdk.NewAuthenticationPolicySetRequest().
							WithComment(random.Comment()).
							WithAuthenticationMethods([]sdk.AuthenticationMethodsOptionListItem{{Value: sdk.AuthenticationMethodsOptionPassword}}).
							WithMfaEnrollment(sdk.MfaEnrollmentOptionRequired).
							WithClientTypes([]sdk.ClientTypesOptionListItem{{Value: sdk.ClientTypesOptionSnowflakeUi}, {Value: sdk.ClientTypesOptionDrivers}}).
							WithSecurityIntegrations(*sdk.NewAuthenticationPolicySecurityIntegrationsOptionRequest().WithAll(true)).
							WithMfaPolicy(*sdk.NewAuthenticationPolicyMfaPolicyRequest().
								WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionAll).
								WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{{Value: sdk.MfaPolicyAllowedMethodsOptionPasskey}}),
							).
							WithPatPolicy(*sdk.NewAuthenticationPolicyPatPolicyRequest().
								WithDefaultExpiryInDays(5).
								WithMaxExpiryInDays(50).
								WithRequireRoleRestrictionForServiceUsers(false).
								WithRequireRoleRestrictionForPersonUsers(true).
								WithBlockedRolesList([]string{
									"ACCOUNTADMIN",
									"SYSADMIN",
								}).
								WithNetworkPolicyEvaluation(sdk.NetworkPolicyEvaluationOptionNotEnforced),
							).
							WithWorkloadIdentityPolicy(*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
								WithAllowedProviders([]sdk.AllowedProviderOptionListItem{{Value: sdk.AllowedProviderOptionAws}}).
								WithAllowedAwsAccounts([]string{"111122223333"}).
								WithAllowedAzureIssuers([]string{"https://login.microsoftonline.com/tenantid/v2.0"}).
								WithAllowedOidcIssuers([]string{"https://example.com"}),
							).
							WithClientPolicy([]sdk.AuthenticationPolicyClientPolicyRequest{{
								ClientType: sdk.ClientPolicyDriverTypeGoDriver,
								Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "1.15.0"},
							}}),
					))
				},
				Config: accconfig.FromModels(t, completeModelWithDifferentValues),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(completeWithDifferentValuesRef, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "mfa_policy.0.enforce_mfa_on_external_authentication", tfjson.ActionUpdate, new(string(sdk.EnforceMfaOnExternalAuthenticationOptionAll)), new(string(sdk.EnforceMfaOnExternalAuthenticationOptionNone))),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "mfa_policy.0.allowed_methods.0", tfjson.ActionUpdate, new(string(sdk.MfaPolicyAllowedMethodsOptionPasskey)), new(string(sdk.MfaPolicyAllowedMethodsOptionTotp))),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "pat_policy.0.default_expiry_in_days", tfjson.ActionUpdate, new("5"), new("2")),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "pat_policy.0.max_expiry_in_days", tfjson.ActionUpdate, new("50"), new("40")),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "pat_policy.0.require_role_restriction_for_service_users", tfjson.ActionUpdate, new(r.BooleanFalse), new(r.BooleanTrue)),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "pat_policy.0.require_role_restriction_for_person_users", tfjson.ActionUpdate, new(r.BooleanTrue), new(r.BooleanFalse)),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "pat_policy.0.network_policy_evaluation", tfjson.ActionUpdate, new(string(sdk.NetworkPolicyEvaluationOptionNotEnforced)), new(string(sdk.NetworkPolicyEvaluationOptionEnforcedNotRequired))),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "workload_identity_policy.0.allowed_providers.0", tfjson.ActionUpdate, new(string(sdk.AllowedProviderOptionAws)), new(string(sdk.AllowedProviderOptionAzure))),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "workload_identity_policy.0.allowed_aws_accounts.0", tfjson.ActionUpdate, new("111122223333"), new("444455556666")),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "workload_identity_policy.0.allowed_azure_issuers.0", tfjson.ActionUpdate, new("https://login.microsoftonline.com/tenantid/v2.0"), new("https://login.microsoftonline.com/tenantid/v3.0")),
						planchecks.ExpectChange(completeWithDifferentValuesRef, "workload_identity_policy.0.allowed_oidc_issuers.0", tfjson.ActionUpdate, new("https://example.com"), new("https://example2.com")),
					},
				},
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, completeModelWithDifferentValues.ResourceReference()).
						HasNameString(id2.Name()).
						HasDatabaseString(id2.DatabaseName()).
						HasSchemaString(id2.SchemaName()).
						HasCommentString(changedComment).
						HasAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionSaml).
						HasMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequiredPasswordOnly).
						HasClientTypesEnum(sdk.ClientTypesOptionSnowflakeCli, sdk.ClientTypesOptionDrivers).
						HasSecurityIntegrationsSdk(samlIntegration.ID()).
						HasClientPolicyEntries(differentModelClientPolicy...).
						HasPatPolicy(differentPatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, completeModelWithDifferentValues.ResourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id2.Name()).
						HasDatabaseName(id2.DatabaseName()).
						HasSchemaName(id2.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(changedComment).
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, completeModelWithDifferentValues.ResourceReference()).
						HasName(id2.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(changedComment).
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionSaml).
						HasClientTypes(sdk.ClientTypesOptionDrivers, sdk.ClientTypesOptionSnowflakeCli).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{SecurityIntegrations: []sdk.AccountObjectIdentifier{samlIntegration.ID()}}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOptionRequiredPasswordOnly).
						HasMfaPolicy(describeMfaPolicyTotp).
						HasPatPolicy(describePatPolicyCompleteWithDifferentValues).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyCompleteWithDifferentValues).
						HasClientPolicy(sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeJdbcDriver, MinimumVersion: "4.0.0"}, sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeGoDriver, MinimumVersion: "1.14.1"}),
				),
			},
			// unset
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, basicModelWithDifferentName),
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, basicModelWithDifferentName.ResourceReference()).
						HasNameString(id2.Name()).
						HasDatabaseString(id2.DatabaseName()).
						HasSchemaString(id2.SchemaName()).
						HasCommentString("").
						HasAuthenticationMethodsEmpty().
						HasMfaEnrollmentEmpty().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty(),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, basicModelWithDifferentName.ResourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id2.Name()).
						HasDatabaseName(id2.DatabaseName()).
						HasSchemaName(id2.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("").
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, basicModelWithDifferentName.ResourceReference()).
						HasName(id2.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("null").
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionAll).
						HasClientTypes(sdk.ClientTypesOptionAll).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOption(testClient().SnowflakeDefaults.DefaultMfaEnrollment(t))).
						HasMfaPolicy(describeMfaPolicyDefault).
						HasPatPolicy(describePatPolicyDefault).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyDefault).
						HasClientPolicy(),
				),
			},
		},
	})
}

func TestAcc_AuthenticationPolicy_CompleteUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	completeModelClientPolicy := []sdk.AuthenticationPolicyClientPolicyRequest{
		{
			ClientType: sdk.ClientPolicyDriverTypeGoDriver,
			Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "1.14.1"},
		},
		{
			ClientType: sdk.ClientPolicyDriverTypeJdbcDriver,
			Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "3.25.0"},
		},
	}
	completePatPolicy := *sdk.NewAuthenticationPolicyPatPolicyRequest().
		WithDefaultExpiryInDays(1).
		WithMaxExpiryInDays(30).
		WithRequireRoleRestrictionForServiceUsers(false).
		WithRequireRoleRestrictionForPersonUsers(true).
		WithBlockedRolesList([]string{
			"ACCOUNTADMIN",
			"SYSADMIN",
		}).
		WithNetworkPolicyEvaluation(sdk.NetworkPolicyEvaluationOptionNotEnforced)

	completeModel := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionPassword).
		WithMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequired).
		WithClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi, sdk.ClientTypesOptionDrivers).
		WithSecurityIntegrationsValue(tfconfig.SetVariable(tfconfig.StringVariable("ALL"))).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionAll).
				WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{
					{Value: sdk.MfaPolicyAllowedMethodsOptionPasskey},
					{Value: sdk.MfaPolicyAllowedMethodsOptionDuo},
				}),
		).
		WithPatPolicy(completePatPolicy).
		WithWorkloadIdentityPolicy(
			*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
				WithAllowedProviders([]sdk.AllowedProviderOptionListItem{
					{Value: sdk.AllowedProviderOptionAll},
				}).
				WithAllowedAwsAccounts([]string{
					"111122223333",
				}).
				WithAllowedAzureIssuers([]string{
					"https://login.microsoftonline.com/tenantid/v2.0",
				}).
				WithAllowedOidcIssuers([]string{
					"https://example.com",
				}),
		).
		WithComment(comment).
		WithClientPolicy(completeModelClientPolicy...)

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			// create
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, completeModel),
				Check: assertThat(
					t,
					resourceassert.AuthenticationPolicyResource(t, completeModel.ResourceReference()).
						HasNameString(id.Name()).
						HasCommentString(comment).
						HasAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionPassword).
						HasMfaEnrollmentEnum(sdk.MfaEnrollmentOptionRequired).
						HasClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi, sdk.ClientTypesOptionDrivers).
						HasSecurityIntegrations("ALL").
						HasClientPolicyEntries(completeModelClientPolicy...).
						HasPatPolicy(completePatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, completeModel.ResourceReference()).
						HasName(id.Name()).
						HasCreatedOnNotEmpty().
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, completeModel.ResourceReference()).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionPassword).
						HasClientTypes(sdk.ClientTypesOptionDrivers, sdk.ClientTypesOptionSnowflakeUi).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOptionRequired).
						HasMfaPolicy(describeMfaPolicyComplete).
						HasPatPolicy(describePatPolicyComplete).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyComplete).
						HasClientPolicy(sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeJdbcDriver, MinimumVersion: "3.25.0"}, sdk.AuthenticationPolicyClientPolicyDetails{ClientType: sdk.ClientPolicyDriverTypeGoDriver, MinimumVersion: "1.14.1"}),
				),
			},
			// import - complete
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, completeModel),
				ResourceName:             completeModel.ResourceReference(),
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImport(
					t,
					resourceassert.ImportedAuthenticationPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasCommentString(comment).
						HasAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionPassword).
						HasMfaEnrollmentString(string(sdk.MfaEnrollmentReadOptionRequired)).
						HasClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi, sdk.ClientTypesOptionDrivers).
						HasSecurityIntegrations("ALL"),
					resourceshowoutputassert.ImportedAuthenticationPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.ImportedAuthenticationPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionPassword).
						HasClientTypes(sdk.ClientTypesOptionDrivers, sdk.ClientTypesOptionSnowflakeUi).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOptionRequired),
				),
			},
			// import - complete, permissive mode
			// TODO(SNOW-4392614): add suppressors for the authentication_methods, client_types, and security_integrations sets
			// and the mfa_policy, pat_policy, and workload_identity_policy blocks, then expect an empty plan.
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, completeModel),
				ResourceName:             completeModel.ResourceReference(),
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
				ExpectNonEmptyPlan:       true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(completeModel.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAcc_AuthenticationPolicy_BasicUseCase_Import(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	resourceId := helpers.EncodeResourceIdentifier(id)
	defaultMfaEnrollment := testClient().SnowflakeDefaults.DefaultMfaEnrollment(t)

	basicModel := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name())
	ref := basicModel.ResourceReference()

	_, cleanup := testClient().AuthenticationPolicy.CreateWithOptions(t, id, sdk.NewCreateAuthenticationPolicyRequest(id))
	t.Cleanup(cleanup)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			// Import - without optionals
			{
				Config:             accconfig.FromModels(t, basicModel),
				ResourceName:       ref,
				ImportState:        true,
				ImportStateId:      resourceId,
				ImportStatePersist: true,
			},
			// Expect empty plan after the plan after import is applied
			{
				Config: accconfig.FromModels(t, basicModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "authentication_methods", tfjson.ActionUpdate, new("[ALL]"), new("[]")),
						planchecks.ExpectChange(ref, "mfa_enrollment", tfjson.ActionUpdate, new(defaultMfaEnrollment), nil),
						planchecks.ExpectChange(ref, "client_types", tfjson.ActionUpdate, new("[ALL]"), new("[]")),
						planchecks.ExpectChange(ref, "security_integrations", tfjson.ActionUpdate, new("[ALL]"), new("[]")),
						planchecks.ExpectChange(ref, "client_policy", tfjson.ActionUpdate, new("[]"), new("[]")),
						planchecks.ExpectChange(ref, "mfa_policy", tfjson.ActionUpdate, new("[map[allowed_methods:[ALL] enforce_mfa_on_external_authentication:NONE]]"), new("[]")),
						planchecks.ExpectChange(ref, "pat_policy", tfjson.ActionUpdate, new("[map[blocked_roles_list:[] default_expiry_in_days:15 max_expiry_in_days:365 network_policy_evaluation:ENFORCED_REQUIRED require_role_restriction_for_person_users:false require_role_restriction_for_service_users:true]]"), new("[]")),
						planchecks.ExpectChange(ref, "workload_identity_policy", tfjson.ActionUpdate, new("[map[allowed_aws_accounts:[ALL] allowed_azure_issuers:[ALL] allowed_oidc_issuers:[ALL] allowed_providers:[ALL]]]"), new("[]")),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(
					t,
					resourceassert.AuthenticationPolicyResource(t, ref).
						HasAuthenticationMethodsEmpty().
						HasMfaEnrollmentEmpty().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty(),
					assert.Check(resource.TestCheckResourceAttr(ref, "mfa_policy.#", "0")),
					assert.Check(resource.TestCheckResourceAttr(ref, "pat_policy.#", "0")),
					assert.Check(resource.TestCheckResourceAttr(ref, "workload_identity_policy.#", "0")),
				),
			},
		},
	})
}

func TestAcc_AuthenticationPolicy_enumSetCustomDiff(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	modelWithEnumSets := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithAuthenticationMethodsEnum(sdk.AuthenticationMethodsOptionPassword).
		WithClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi)
	modelWithLowercaseEnumSets := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithAuthenticationMethodsEnum(acchelpers.EnumToLower(sdk.AuthenticationMethodsOptionPassword)).
		WithClientTypesEnum(acchelpers.EnumToLower(sdk.ClientTypesOptionSnowflakeUi))
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, modelWithEnumSets),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(modelWithEnumSets.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, modelWithLowercaseEnumSets),
			},
		},
	})
}

func TestAcc_AuthenticationPolicy_handlingLists(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	basicPatPolicy := *sdk.NewAuthenticationPolicyPatPolicyRequest().
		WithBlockedRolesList([]string{
			"ACCOUNTADMIN",
			"SYSADMIN",
		})
	emptyPatPolicy := *sdk.NewAuthenticationPolicyPatPolicyRequest().
		WithBlockedRolesList([]string{})
	swappedPatPolicy := *sdk.NewAuthenticationPolicyPatPolicyRequest().
		WithBlockedRolesList([]string{
			"SYSADMIN",
			"ACCOUNTADMIN",
		})

	modelWithBasicLists := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithPatPolicy(basicPatPolicy).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionNone).
				WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{
					{Value: sdk.MfaPolicyAllowedMethodsOptionTotp},
					{Value: sdk.MfaPolicyAllowedMethodsOptionDuo},
				}),
		).
		WithWorkloadIdentityPolicy(
			*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
				WithAllowedProviders([]sdk.AllowedProviderOptionListItem{
					{Value: sdk.AllowedProviderOptionAzure},
				}).
				WithAllowedAwsAccounts([]string{
					"111111111111", "222222222222",
				}).
				WithAllowedAzureIssuers([]string{
					"https://login.microsoftonline.com/one/v2.0", "https://login.microsoftonline.com/two/v2.0",
				}).
				WithAllowedOidcIssuers([]string{
					"https://one.com", "https://two.com",
				}),
		)

	modelWithSomeListsEmpty := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithPatPolicy(emptyPatPolicy).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionNone),
		).
		WithWorkloadIdentityPolicy(*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest())

	modelWithSwappedLists := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithPatPolicy(swappedPatPolicy).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication(sdk.EnforceMfaOnExternalAuthenticationOptionNone).
				WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{
					{Value: sdk.MfaPolicyAllowedMethodsOptionDuo},
					{Value: sdk.MfaPolicyAllowedMethodsOptionTotp},
				}),
		).
		WithWorkloadIdentityPolicy(
			*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
				WithAllowedProviders([]sdk.AllowedProviderOptionListItem{
					{Value: sdk.AllowedProviderOptionAzure},
				}).
				WithAllowedAwsAccounts([]string{
					"222222222222", "111111111111",
				}).
				WithAllowedAzureIssuers([]string{
					"https://login.microsoftonline.com/two/v2.0", "https://login.microsoftonline.com/one/v2.0",
				}).
				WithAllowedOidcIssuers([]string{
					"https://two.com", "https://one.com",
				}),
		)

	ref := modelWithBasicLists.ResourceReference()
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, modelWithBasicLists),
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, ref).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentString("").
						HasAuthenticationMethodsEmpty().
						HasNoMfaEnrollment().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty().
						HasPatPolicy(basicPatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, ref).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("").
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, ref).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("null").
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionAll).
						HasClientTypes(sdk.ClientTypesOptionAll).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOption(testClient().SnowflakeDefaults.DefaultMfaEnrollment(t))).
						HasMfaPolicy(describeMfaPolicyTotpDuo).
						HasPatPolicy(describePatPolicyDefaultWithBlockedRoles).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyMultiple),
				),
			},
			{
				Config: accconfig.FromModels(t, modelWithSomeListsEmpty),
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, ref).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentString("").
						HasAuthenticationMethodsEmpty().
						HasNoMfaEnrollment().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty().
						HasPatPolicy(emptyPatPolicy),
					assert.Check(resource.TestCheckResourceAttr(ref, "workload_identity_policy.#", "1")),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, ref).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("").
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, ref).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("null").
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionAll).
						HasClientTypes(sdk.ClientTypesOptionAll).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOption(testClient().SnowflakeDefaults.DefaultMfaEnrollment(t))).
						HasMfaPolicy(describeMfaPolicyDefault).
						HasPatPolicy(describePatPolicyDefault).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyDefault),
				),
			},
			{
				Config: accconfig.FromModels(t, modelWithBasicLists),
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, ref).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentString("").
						HasAuthenticationMethodsEmpty().
						HasNoMfaEnrollment().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty().
						HasPatPolicy(basicPatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, ref).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("").
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, ref).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("null").
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionAll).
						HasClientTypes(sdk.ClientTypesOptionAll).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOption(testClient().SnowflakeDefaults.DefaultMfaEnrollment(t))).
						HasMfaPolicy(describeMfaPolicyTotpDuo).
						HasPatPolicy(describePatPolicyDefaultWithBlockedRoles).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyMultiple),
				),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(modelWithSwappedLists.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, modelWithSwappedLists),
				Check: assertThat(
					t, resourceassert.AuthenticationPolicyResource(t, ref).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentString("").
						HasAuthenticationMethodsEmpty().
						HasNoMfaEnrollment().
						HasClientTypesEmpty().
						HasSecurityIntegrationsEmpty().
						HasPatPolicy(swappedPatPolicy),
					resourceshowoutputassert.AuthenticationPolicyShowOutput(t, ref).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind(string(sdk.PolicyKindAuthenticationPolicy)).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("").
						HasOwnerRoleType("ROLE").
						HasOptions("").
						HasNoTargetScopes(),
					resourceshowoutputassert.AuthenticationPolicyDescribeOutput(t, ref).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment("null").
						HasAuthenticationMethods(sdk.AuthenticationMethodsOptionAll).
						HasClientTypes(sdk.ClientTypesOptionAll).
						HasSecurityIntegrations(sdk.AuthenticationPolicySecurityIntegrationsDetails{All: true}).
						HasMfaEnrollment(sdk.MfaEnrollmentReadOption(testClient().SnowflakeDefaults.DefaultMfaEnrollment(t))).
						HasMfaPolicy(describeMfaPolicyTotpDuo).
						HasPatPolicy(describePatPolicyDefaultWithBlockedRoles).
						HasWorkloadIdentityPolicy(describeWorkloadIdentityPolicyMultiple),
				),
			},
		},
	})
}

func TestAcc_AuthenticationPolicy_Validations(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	modelInvalidAuthenticationMethods := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithAuthenticationMethodsEnum("invalid")
	modelInvalidMfaEnrollment := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithMfaEnrollmentEnum("invalid")
	modelInvalidClientTypes := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithClientTypesEnum("invalid")
	modelInvalidEnforceMfaOnExternalAuthentication := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithEnforceMfaOnExternalAuthentication("invalid"),
		)
	modelInvalidAllowedMethods := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithMfaPolicy(
			*sdk.NewAuthenticationPolicyMfaPolicyRequest().
				WithAllowedMethods([]sdk.MfaPolicyAllowedMethodsOptionListItem{
					{Value: "invalid"},
				}),
		)
	modelInvalidDefaultExpiryInDays := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithPatPolicy(
			*sdk.NewAuthenticationPolicyPatPolicyRequest().
				WithDefaultExpiryInDays(0),
		)
	modelInvalidMaxExpiryInDays := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithPatPolicy(
			*sdk.NewAuthenticationPolicyPatPolicyRequest().
				WithMaxExpiryInDays(0),
		)
	modelInvalidNetworkPolicyEvaluation := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithPatPolicy(
			*sdk.NewAuthenticationPolicyPatPolicyRequest().
				WithNetworkPolicyEvaluation("invalid"),
		)
	modelInvalidAllowedProviders := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithWorkloadIdentityPolicy(
			*sdk.NewAuthenticationPolicyWorkloadIdentityPolicyRequest().
				WithAllowedProviders([]sdk.AllowedProviderOptionListItem{
					{Value: "invalid"},
				}),
		)
	modelInvalidClientPolicyDriverType := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithClientTypesEnum(sdk.ClientTypesOptionDrivers).
		WithClientPolicyValue(tfconfig.SetVariable(
			tfconfig.ObjectVariable(map[string]tfconfig.Variable{
				"client_type":     tfconfig.StringVariable("invalid"),
				"minimum_version": tfconfig.StringVariable("1.0.0"),
			}),
		))
	modelClientPolicyIncompatibleClientTypes := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithClientTypesEnum(sdk.ClientTypesOptionSnowflakeUi).
		WithClientPolicy(
			sdk.AuthenticationPolicyClientPolicyRequest{
				ClientType: sdk.ClientPolicyDriverTypeGoDriver,
				Params:     sdk.AuthenticationPolicyClientPolicyParamsRequest{MinimumVersion: "1.0.0"},
			},
		)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, modelInvalidAuthenticationMethods),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid authentication methods option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidMfaEnrollment),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid mfa enrollment option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidClientTypes),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid client types option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidEnforceMfaOnExternalAuthentication),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid enforce mfa on external authentication option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidAllowedMethods),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid mfa policy allowed methods option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidDefaultExpiryInDays),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected default_expiry_in_days to be at least \(1\), got 0`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidMaxExpiryInDays),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected max_expiry_in_days to be at least \(1\), got 0`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidNetworkPolicyEvaluation),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid network policy evaluation option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidAllowedProviders),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid allowed provider option: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidClientPolicyDriverType),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid client policy driver type: INVALID`),
			},
			{
				Config:      accconfig.FromModels(t, modelClientPolicyIncompatibleClientTypes),
				ExpectError: regexp.MustCompile(`can not contain CLIENT_POLICY`),
			},
		},
	})
}

// proves the fix for https://github.com/snowflakedb/terraform-provider-snowflake/issues/4557
func TestAcc_AuthenticationPolicy_migrateFromV2_14_0(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	completeModel := model.AuthenticationPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name())
	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.AuthenticationPolicyResource))

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.AuthenticationPolicy),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.14.0"),
				Config:            accconfig.FromModels(t, providerModel, completeModel),
				ExpectError:       regexp.MustCompile("Error: object does not exist"),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(completeModel.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, completeModel),
			},
		},
	})
}
