//go:build account_level_tests

package testacc

import (
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	resourcehelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func saml2MetadataUrlModel(id sdk.AccountObjectIdentifier, metadataUrl, acsURL, issuerURL string) *model.Saml2SecurityIntegrationModel {
	return model.Saml2SecurityIntegrationWithMetadataUrl("test", id.Name(), metadataUrl).
		WithEnabled(r.BooleanTrue).
		WithSaml2EnableSpInitiated(r.BooleanTrue).
		WithSaml2SignRequest(r.BooleanTrue).
		WithSaml2ForceAuthn(r.BooleanTrue).
		WithSaml2SnowflakeAcsUrl(acsURL).
		WithSaml2SnowflakeIssuerUrl(issuerURL)
}

func TestAcc_Saml2Integration_metadataUrl(t *testing.T) {
	metadataUrl := helpers.Saml2MetadataUrl

	id := testClient().Ids.RandomAccountObjectIdentifier()
	issuer := testClient().Ids.Alpha()
	cert := random.GenerateX509(t)
	validUrl := "https://example.com"
	acsURL := testClient().Context.ACSURL(t)
	issuerURL := testClient().Context.IssuerURL(t)

	temporaryVariableName := "saml2_x509_cert"
	temporaryVariableModel, configVariables := accconfig.SecretStringVariableModelWithConfigVariables(temporaryVariableName, cert)

	metadataModel := saml2MetadataUrlModel(id, metadataUrl, acsURL, issuerURL)
	manualModel := model.Saml2SecurityIntegrationVar("test", id.Name(), issuer, string(sdk.Saml2SecurityIntegrationSaml2ProviderOptionCustom), validUrl, temporaryVariableName)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Saml2SecurityIntegration),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, metadataModel),
				Check: resource.ComposeAggregateTestCheckFunc(
					assertThat(t, resourceassert.Saml2SecurityIntegrationResource(t, metadataModel.ResourceReference()).
						HasNameString(id.Name()).
						HasMetadataUrlString(metadataUrl).
						HasEnabledString(r.BooleanTrue).
						HasSaml2IssuerEmpty().
						HasSaml2SsoUrlEmpty().
						HasSaml2ProviderEmpty().
						HasSaml2X509CertEmpty(),
						resourceshowoutputassert.Saml2SecurityIntegrationDescOutput(t, metadataModel.ResourceReference()).
							HasSaml2Issuer(helpers.Saml2MetadataUrlIssuer).
							HasSaml2SsoUrl(helpers.Saml2MetadataUrlSsoUrl).
							HasSaml2Provider(helpers.Saml2MetadataUrlProvider),
					),
				),
			},
			{
				Config:       accconfig.FromModels(t, metadataModel),
				ResourceName: metadataModel.ResourceReference(),
				ImportState:  true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedSaml2SecurityIntegrationResource(t, resourcehelpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasMetadataUrlString(metadataUrl).
						HasEnabledString(r.BooleanTrue).
						HasSaml2IssuerEmpty().
						HasSaml2SsoUrlEmpty().
						HasSaml2ProviderEmpty().
						HasSaml2X509CertEmpty(),
				),
			},
			{
				// Import cannot target a resource that is already in state, so clear the state first.
				// This step also drops the integration.
				Config:  accconfig.FromModels(t, metadataModel),
				Destroy: true,
			},
			{
				PreConfig: func() {
					_, cleanup := testClient().SecurityIntegration.CreateSaml2WithRequest(t,
						sdk.NewCreateSaml2SecurityIntegrationRequest(id, *sdk.NewSaml2IdpConfigRequest().WithMetadataUrl(metadataUrl)).
							WithEnabled(true).
							WithSaml2EnableSpInitiated(true).
							WithSaml2SignRequest(true).
							WithSaml2ForceAuthn(true).
							WithSaml2SnowflakeAcsUrl(acsURL).
							WithSaml2SnowflakeIssuerUrl(issuerURL),
					)
					t.Cleanup(cleanup)
				},
				Config:             accconfig.FromModels(t, metadataModel),
				ResourceName:       metadataModel.ResourceReference(),
				ImportState:        true,
				ImportStateId:      id.FullyQualifiedName(),
				ImportStatePersist: true,
			},
			{
				Config: accconfig.FromModels(t, metadataModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config:          accconfig.FromModels(t, manualModel, temporaryVariableModel),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(manualModel.ResourceReference(), plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					assertThat(t, resourceassert.Saml2SecurityIntegrationResource(t, manualModel.ResourceReference()).
						HasSaml2IssuerString(issuer).
						HasSaml2SsoUrlString(validUrl).
						HasSaml2ProviderString(string(sdk.Saml2SecurityIntegrationSaml2ProviderOptionCustom)).
						HasMetadataUrlEmpty()),
				),
			},
			{
				Config: accconfig.FromModels(t, metadataModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(metadataModel.ResourceReference(), plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					assertThat(t, resourceassert.Saml2SecurityIntegrationResource(t, metadataModel.ResourceReference()).
						HasNameString(id.Name()).
						HasMetadataUrlString(metadataUrl).
						HasEnabledString(r.BooleanTrue).
						HasSaml2IssuerEmpty().
						HasSaml2SsoUrlEmpty().
						HasSaml2ProviderEmpty().
						HasSaml2X509CertEmpty()),
				),
			},
		},
	})
}

func TestAcc_Saml2Integration_metadataUrlUpdate(t *testing.T) {
	metadataUrl := helpers.Saml2MetadataUrl
	updatedMetadataUrl := helpers.Saml2MetadataUrlUpdated

	id := testClient().Ids.RandomAccountObjectIdentifier()
	acsURL := testClient().Context.ACSURL(t)
	issuerURL := testClient().Context.IssuerURL(t)

	metadataModel := saml2MetadataUrlModel(id, metadataUrl, acsURL, issuerURL)
	updatedMetadataModel := saml2MetadataUrlModel(id, updatedMetadataUrl, acsURL, issuerURL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Saml2SecurityIntegration),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, metadataModel),
				Check: resource.ComposeAggregateTestCheckFunc(
					assertThat(t, resourceassert.Saml2SecurityIntegrationResource(t, metadataModel.ResourceReference()).
						HasNameString(id.Name()).
						HasMetadataUrlString(metadataUrl).
						HasEnabledString(r.BooleanTrue).
						HasSaml2IssuerEmpty().
						HasSaml2SsoUrlEmpty().
						HasSaml2ProviderEmpty().
						HasSaml2X509CertEmpty()),
				),
			},
			{
				Config: accconfig.FromModels(t, updatedMetadataModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(updatedMetadataModel.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					assertThat(t, resourceassert.Saml2SecurityIntegrationResource(t, updatedMetadataModel.ResourceReference()).
						HasMetadataUrlString(updatedMetadataUrl).
						HasSaml2IssuerEmpty().
						HasSaml2SsoUrlEmpty().
						HasSaml2ProviderEmpty().
						HasSaml2X509CertEmpty()),
				),
			},
		},
	})
}
