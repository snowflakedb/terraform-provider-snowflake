//go:build non_account_level_tests

package testacc

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testprofiles"
	resourcehelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

const (
	outboundAzureEventGridTopicEndpoint      = "https://apim-hello-world.azure-api.net/dev"
	outboundAzureEventGridOtherTopicEndpoint = "https://apim-hello-world.azure-api.net/prod"
	outboundAzureEventGridTenantId           = "00000000-0000-0000-0000-000000000000"
	outboundAzureEventGridOtherTenantId      = "11111111-1111-1111-1111-111111111111"
)

// Outbound Azure Event Grid integrations can be created only on an Azure account, so the tests use its profile.
func checkDestroyOutboundAzureEventGrid(t *testing.T) resource.TestCheckFunc {
	t.Helper()
	return func(state *terraform.State) error {
		for _, rs := range state.RootModule().Resources {
			if rs.Type != resources.NotificationIntegrationOutboundAzureEventGrid.String() {
				continue
			}
			id, err := sdk.ParseAccountObjectIdentifier(rs.Primary.ID)
			if err != nil {
				return err
			}
			if _, err := azureTestClient().NotificationIntegration.Show(t, id); err == nil || !errors.Is(err, sdk.ErrObjectNotFound) {
				return fmt.Errorf("notification integration %s still exists on the Azure account or could not be checked: %v", id.Name(), err)
			}
		}
		return nil
	}
}

func TestAcc_NotificationIntegrationOutboundAzureEventGrid_BasicUseCase(t *testing.T) {
	id := azureTestClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()
	externalComment := random.Comment()

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Azure)
	basic := model.NotificationIntegrationOutboundAzureEventGrid("t", id.Name(), outboundAzureEventGridTopicEndpoint, outboundAzureEventGridTenantId, true)
	// The endpoint and the tenant can be changed with ALTER, so they are changed together with the optionals.
	complete := model.NotificationIntegrationOutboundAzureEventGrid("t", id.Name(), outboundAzureEventGridOtherTopicEndpoint, outboundAzureEventGridOtherTenantId, false).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	assertBundle := func(enabled bool, endpoint string, tenantId string, comment string) []assert.TestCheckFuncProvider {
		resourceAssert := resourceassert.NotificationIntegrationOutboundAzureEventGridResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(enabled).
			HasAzureEventGridTopicEndpoint(endpoint).
			HasAzureTenantId(tenantId).
			HasDirection(string(sdk.NotificationIntegrationDirectionOutbound)).
			HasNotificationProvider(string(sdk.NotificationIntegrationNotificationProviderAzureEventGrid))
		if comment == "" {
			resourceAssert.HasCommentEmpty()
		} else {
			resourceAssert.HasComment(comment)
		}
		return []assert.TestCheckFuncProvider{
			resourceAssert,
			resourceshowoutputassert.NotificationIntegrationOutboundAzureEventGridShowOutput(t, ref).
				HasName(id.Name()).
				HasType("QUEUE - AZURE_EVENT_GRID").
				HasCategory("NOTIFICATION").
				HasEnabled(enabled).
				HasComment(comment).
				HasDirection(sdk.NotificationIntegrationDirectionOutbound).
				HasCreatedOnNotEmpty(),
			resourceshowoutputassert.NotificationIntegrationOutboundAzureEventGridDescribeOutput(t, ref).
				HasId(id).
				HasEnabled(enabled).
				HasDirection(sdk.NotificationIntegrationDirectionOutbound).
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureEventGrid).
				HasComment(comment).
				HasAzureEventGridTopicEndpoint(endpoint),
			objectassert.NotificationIntegration(t, id).
				HasName(id.Name()).
				HasType("QUEUE - AZURE_EVENT_GRID").
				HasEnabled(enabled).
				HasComment(comment),
			objectassert.NotificationIntegrationOutboundAzureEventGridDetails(t, id).
				HasEnabled(enabled).
				HasComment(comment).
				HasAzureEventGridTopicEndpoint(endpoint).
				HasAzureConsentUrlNotEmpty().
				HasAzureMultiTenantAppNameNotEmpty(),
		}
	}
	assertBasic := assertBundle(true, outboundAzureEventGridTopicEndpoint, outboundAzureEventGridTenantId, "")
	assertComplete := assertBundle(false, outboundAzureEventGridOtherTopicEndpoint, outboundAzureEventGridOtherTenantId, comment)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkDestroyOutboundAzureEventGrid(t),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, basic),
				Check:                    assertThatAzureAccount(t, assertBasic...),
			},
			// 2. Update - set optionals (and change the required fields)
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "azure_event_grid_topic_endpoint", tfjson.ActionUpdate, sdk.String(outboundAzureEventGridTopicEndpoint), sdk.String(outboundAzureEventGridOtherTopicEndpoint)),
						planchecks.ExpectChange(ref, "azure_tenant_id", tfjson.ActionUpdate, sdk.String(outboundAzureEventGridTenantId), sdk.String(outboundAzureEventGridOtherTenantId)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatAzureAccount(t, assertComplete...),
			},
			// 3. Import - with optionals
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImportAzureAccount(t,
					resourceassert.ImportedNotificationIntegrationOutboundAzureEventGridResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasAzureEventGridTopicEndpoint(outboundAzureEventGridOtherTopicEndpoint).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationOutboundAzureEventGridShowOutput(t, resourceId).
						HasName(id.Name()).
						HasEnabled(false).
						HasComment(comment),
				),
			},
			// 4. Update - unset optionals (the comment is removed with SET COMMENT = '', because UNSET does not change it)
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
						planchecks.ExpectChange(ref, "azure_event_grid_topic_endpoint", tfjson.ActionUpdate, sdk.String(outboundAzureEventGridOtherTopicEndpoint), sdk.String(outboundAzureEventGridTopicEndpoint)),
						planchecks.ExpectChange(ref, "azure_tenant_id", tfjson.ActionUpdate, sdk.String(outboundAzureEventGridOtherTenantId), sdk.String(outboundAzureEventGridTenantId)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, providerModel, basic),
				Check:  assertThatAzureAccount(t, assertBasic...),
			},
			// 5. Destroy
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, basic),
				Destroy:                  true,
			},
			// 6. Create - with optionals (the state equals the one reached by the update)
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				PreConfig: func() {
					_, err := azureTestClient().NotificationIntegration.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatAzureAccount(t, assertComplete...),
			},
			// 7. Update - external changes
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				PreConfig: func() {
					azureTestClient().NotificationIntegration.AlterOutboundAzureEventGrid(t, sdk.NewAlterOutboundAzureEventGridNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationOutboundAzureEventGridSetRequest().
							WithEnabled(true).
							WithAzureEventGridTopicEndpoint(outboundAzureEventGridTopicEndpoint).
							WithAzureTenantId(outboundAzureEventGridTenantId).
							WithComment(sdk.StringAllowEmpty{Value: externalComment})))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "azure_event_grid_topic_endpoint", sdk.String(outboundAzureEventGridOtherTopicEndpoint), sdk.String(outboundAzureEventGridTopicEndpoint)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "azure_event_grid_topic_endpoint", tfjson.ActionUpdate, sdk.String(outboundAzureEventGridTopicEndpoint), sdk.String(outboundAzureEventGridOtherTopicEndpoint)),
						planchecks.ExpectChange(ref, "azure_tenant_id", tfjson.ActionUpdate, sdk.String(outboundAzureEventGridTenantId), sdk.String(outboundAzureEventGridOtherTenantId)),
						planchecks.ExpectNoChangeOnField(ref, "direction"),
						planchecks.ExpectNoChangeOnField(ref, "notification_provider"),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatAzureAccount(t, assertComplete...),
			},
			// 8. Update - the integration is replaced outside of Terraform with one of another direction and provider, so it is recreated
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				PreConfig: func() {
					azureTestClient().NotificationIntegration.ReplaceWithInboundAzureStorageQueue(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "direction", sdk.String(string(sdk.NotificationIntegrationDirectionOutbound)), sdk.String(string(sdk.NotificationIntegrationDirectionInbound))),
						planchecks.ExpectDrift(ref, "notification_provider", sdk.String(string(sdk.NotificationIntegrationNotificationProviderAzureEventGrid)), sdk.String(string(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue))),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatAzureAccount(t, assertComplete...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationOutboundAzureEventGrid_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := azureTestClient().NotificationIntegration.CreateMinimalOutboundAzureEventGrid(t, outboundAzureEventGridTopicEndpoint, outboundAzureEventGridTenantId)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Azure)
	basic := model.NotificationIntegrationOutboundAzureEventGrid("t", id.Name(), outboundAzureEventGridTopicEndpoint, outboundAzureEventGridTenantId, true)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkDestroyOutboundAzureEventGrid(t),
		Steps: []resource.TestStep{
			// Import - without optionals (enforcing mode: the Snowflake values are imported)
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateId:            resourceId,
				ImportStatePersist:       true,
			},
			// The Snowflake value of the comment is empty and the tenant is read from the consent URL, so the plan after the import is empty
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, providerModel, basic),
				Check: assertThatAzureAccount(t,
					resourceassert.NotificationIntegrationOutboundAzureEventGridResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasAzureEventGridTopicEndpoint(outboundAzureEventGridTopicEndpoint).
						HasCommentEmpty(),
					objectassert.NotificationIntegrationOutboundAzureEventGridDetails(t, id).
						HasComment(""),
				),
			},
		},
	})
}
