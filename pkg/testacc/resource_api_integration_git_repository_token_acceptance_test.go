//go:build non_account_level_tests

package testacc

import (
	"testing"

	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_ApiIntegrationGitRepositoryToken_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	apiProvider := string(sdk.ApiIntegrationGitApiProviderTypeGitHttpsApi)

	comment := random.Comment()
	externalComment := random.Comment()

	certSecretId := testClient().Ids.RandomSchemaObjectIdentifier()
	_, cleanupCert := testClient().Secret.CreateWithGenericString(t, certSecretId, random.GenerateX509(t))
	t.Cleanup(cleanupCert)

	basic := model.ApiIntegrationGitRepositoryToken("t", id.Name(), []string{gitAllowedPrefix}, true).
		WithAllAllowedAuthenticationSecrets(true)
	withOptionals := model.ApiIntegrationGitRepositoryToken("t", id.Name(), []string{gitAllowedPrefix}, true).
		WithAllAllowedAuthenticationSecrets(true).
		WithApiBlockedPrefixes([]string{gitBlockedPrefix}).
		WithUsePrivatelinkEndpoint(r.BooleanTrue).
		WithTlsTrustedCertificates([]sdk.SchemaObjectIdentifier{certSecretId}).
		WithComment(comment)

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	ref := basic.ResourceReference()
	assertBasic := []assert.TestCheckFuncProvider{
		resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
			HasNameString(id.Name()).
			HasEnabledString(r.BooleanTrue).
			HasAllAllowedAuthenticationSecrets(true).
			HasApiAllowedPrefixes(gitAllowedPrefix).
			HasApiBlockedPrefixesEmpty().
			HasUsePrivatelinkEndpointString(r.BooleanDefault).
			HasTlsTrustedCertificatesEmpty().
			HasCommentEmpty(),
		resourceshowoutputassert.ApiIntegrationShowOutput(t, ref).
			HasName(id.Name()).
			HasEnabled(true).
			HasComment(""),
		resourceshowoutputassert.ApiIntegrationGitHttpsApiDescribeOutput(t, ref).
			HasApiProvider(apiProvider).
			HasAllowedAuthenticationSecrets("ALL").
			HasUsePrivatelinkEndpoint(false).
			HasNoTlsTrustedCertificates().
			HasComment(""),
		objectassert.ApiIntegrationGitHttpsApiDetails(t, id).
			HasEnabled(true).
			HasApiProviderType(sdk.ApiIntegrationGitApiProviderTypeGitHttpsApi).
			HasAllowedAuthenticationSecrets("ALL").
			HasNoUserAuthType().
			HasUsePrivatelinkEndpoint(false).
			HasNoTlsTrustedCertificates().
			HasAllowedPrefixes(gitAllowedPrefix).
			HasNoBlockedPrefixes().
			HasComment(""),
	}

	assertWithOptionals := []assert.TestCheckFuncProvider{
		resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
			HasNameString(id.Name()).
			HasEnabledString(r.BooleanTrue).
			HasAllAllowedAuthenticationSecrets(true).
			HasApiAllowedPrefixes(gitAllowedPrefix).
			HasApiBlockedPrefixes(gitBlockedPrefix).
			HasUsePrivatelinkEndpointString(r.BooleanTrue).
			HasTlsTrustedCertificates(certSecretId.FullyQualifiedName()).
			HasCommentString(comment),
		resourceshowoutputassert.ApiIntegrationShowOutput(t, ref).
			HasName(id.Name()).
			HasEnabled(true).
			HasComment(comment),
		resourceshowoutputassert.ApiIntegrationGitHttpsApiDescribeOutput(t, ref).
			HasApiProvider(apiProvider).
			HasAllowedAuthenticationSecrets("ALL").
			HasUsePrivatelinkEndpoint(true).
			HasTlsTrustedCertificates(certSecretId.FullyQualifiedName()).
			HasComment(comment),
		objectassert.ApiIntegrationGitHttpsApiDetails(t, id).
			HasEnabled(true).
			HasApiProviderType(sdk.ApiIntegrationGitApiProviderTypeGitHttpsApi).
			HasAllowedAuthenticationSecrets("ALL").
			HasNoUserAuthType().
			HasUsePrivatelinkEndpoint(true).
			HasTlsTrustedCertificates(certSecretId).
			HasAllowedPrefixes(gitAllowedPrefix).
			HasBlockedPrefixes(gitBlockedPrefix).
			HasComment(comment),
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ApiIntegrationGitRepositoryToken),
		Steps: []resource.TestStep{
			// Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// Import - without optionals, permissive mode
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateVerifyIgnore:  []string{"all_allowed_authentication_secrets", "no_allowed_authentication_secrets", "allowed_authentication_secrets"},
			},
			// Update - set optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import - with optionals, enforcing mode
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateVerifyIgnore:  []string{"all_allowed_authentication_secrets", "no_allowed_authentication_secrets", "allowed_authentication_secrets"},
			},
			// Import - with optionals, permissive mode (the secrets are not read from Snowflake, so only they are planned)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
				ExpectNonEmptyPlan:       true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectNoChangeOnField(ref, "use_privatelink_endpoint"),
						planchecks.ExpectNoChangeOnField(ref, "tls_trusted_certificates"),
					},
				},
			},
			// Update - unset optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().ApiIntegration.Alter(t, sdk.NewAlterApiIntegrationRequest(id).WithSet(
						*sdk.NewApiIntegrationSetRequest().
							WithComment(externalComment).
							WithGitHttpsApiTokenBasedParams(*sdk.NewSetGitHttpsApiTokenBasedParamsRequest().WithUsePrivatelinkEndpoint(true)),
					))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "use_privatelink_endpoint", tfjson.ActionUpdate, sdk.String(r.BooleanTrue), sdk.String(r.BooleanDefault)),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Destroy
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Destroy:                  true,
				Config:                   config.FromModels(t, basic),
			},
			// Create - with optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					_, err := testClient().ApiIntegration.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_ApiIntegrationGitRepositoryToken_Import(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()

	certSecretId := testClient().Ids.RandomSchemaObjectIdentifier()
	_, cleanupCert := testClient().Secret.CreateWithGenericString(t, certSecretId, random.GenerateX509(t))
	t.Cleanup(cleanupCert)

	testModel := model.ApiIntegrationGitRepositoryToken("t", id.Name(), []string{gitAllowedPrefix}, true).
		WithApiBlockedPrefixes([]string{gitBlockedPrefix}).
		WithComment(comment)
	ref := testModel.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ApiIntegrationGitRepositoryToken),
		Steps: []resource.TestStep{
			{
				// The integration is created like the deprecated snowflake_api_integration_git_repository_private_link resource does it.
				PreConfig: func() {
					_, cleanup := testClient().ApiIntegration.CreateWithRequest(
						t,
						sdk.NewCreateApiIntegrationRequest(id,
							[]sdk.ApiIntegrationEndpointPrefix{{Path: gitAllowedPrefix}}, true).
							WithComment(comment).
							WithApiBlockedPrefixes([]sdk.ApiIntegrationEndpointPrefix{{Path: gitBlockedPrefix}}).
							WithGitHttpsApiPrivateLinkProviderParams(
								*sdk.NewGitHttpsApiPrivateLinkParamsRequest(true).
									WithTlsTrustedCertificates([]sdk.SchemaObjectIdentifier{certSecretId}),
							),
					)
					t.Cleanup(cleanup)
				},
				Config:             config.FromModels(t, testModel),
				ResourceName:       ref,
				ImportState:        true,
				ImportStateId:      id.FullyQualifiedName(),
				ImportStatePersist: true,
			},
			// Enforcing mode: the import writes the values from Snowflake, so applying the config that omits them resets them.
			{
				Config: config.FromModels(t, testModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "use_privatelink_endpoint", tfjson.ActionUpdate, sdk.String(r.BooleanTrue), sdk.String(r.BooleanDefault)),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasUsePrivatelinkEndpointString(r.BooleanDefault).
						HasTlsTrustedCertificatesEmpty(),
					objectassert.ApiIntegrationGitHttpsApiDetails(t, id).
						HasUsePrivatelinkEndpoint(false).
						HasNoTlsTrustedCertificates(),
				),
			},
		},
	})
}

func TestAcc_ApiIntegrationGitRepositoryToken_AllowedSecrets_Update(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	secretId, cleanupSecret := testClient().Secret.CreateRandomPasswordSecret(t)
	t.Cleanup(cleanupSecret)

	withAll := model.ApiIntegrationGitRepositoryToken("t", id.Name(), []string{gitAllowedPrefix}, true).
		WithAllAllowedAuthenticationSecrets(true)
	withNone := model.ApiIntegrationGitRepositoryToken("t", id.Name(), []string{gitAllowedPrefix}, true).
		WithNoAllowedAuthenticationSecrets(true)
	withList := model.ApiIntegrationGitRepositoryToken("t", id.Name(), []string{gitAllowedPrefix}, true).
		WithAllowedAuthenticationSecrets([]string{secretId.FullyQualifiedName()})

	ref := withAll.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ApiIntegrationGitRepositoryToken),
		Steps: []resource.TestStep{
			// Create with ALL
			{
				Config: config.FromModels(t, withAll),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasAllAllowedAuthenticationSecrets(true),
				),
			},
			// ALL → NONE
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
				},
				Config: config.FromModels(t, withNone),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasNoAllowedAuthenticationSecrets(true),
				),
			},
			// NONE → specific list
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
				},
				Config: config.FromModels(t, withList),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasAllowedAuthenticationSecrets(secretId.FullyQualifiedName()),
				),
			},
			// specific list → ALL
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
				},
				Config: config.FromModels(t, withAll),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasAllAllowedAuthenticationSecrets(true),
				),
			},
			// ALL → specific list
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
				},
				Config: config.FromModels(t, withList),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasAllowedAuthenticationSecrets(secretId.FullyQualifiedName()),
				),
			},
			// specific list → NONE
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
				},
				Config: config.FromModels(t, withNone),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasNoAllowedAuthenticationSecrets(true),
				),
			},
			// NONE → ALL
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
				},
				Config: config.FromModels(t, withAll),
				Check: assertThat(
					t,
					resourceassert.ApiIntegrationGitRepositoryTokenResource(t, ref).
						HasAllAllowedAuthenticationSecrets(true),
				),
			},
		},
	})
}
