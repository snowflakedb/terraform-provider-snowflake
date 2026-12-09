//go:build non_account_level_tests

package testacc

import (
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
	resourcehelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const (
	inboundAzureStorageQueuePrimaryUri      = "azure://great-bucket/great-path/"
	inboundAzureStorageQueueOtherPrimaryUri = "azure://great-bucket/other-path/"
	inboundAzureStorageQueueTenantId        = "00000000-0000-0000-0000-000000000000"
	inboundAzureStorageQueueOtherTenantId   = "11111111-1111-1111-1111-111111111111"
)

func TestAcc_NotificationIntegrationInboundAzureStorageQueue_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()
	externalComment := random.Comment()

	// Snowflake rejects USE_PRIVATELINK_ENDPOINT = TRUE without a provisioned private link endpoint, which no test account has, and the default account rejects FALSE as well, so the field is left out.
	basic := model.NotificationIntegrationInboundAzureStorageQueue("t", id.Name(), inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueTenantId, true)
	// The tenant is the only required field that can be changed with ALTER.
	withOptionals := model.NotificationIntegrationInboundAzureStorageQueue("t", id.Name(), inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueOtherTenantId, false).
		WithComment(comment)
	// The queue URI cannot be changed with ALTER, so the integration is recreated in the complete configuration.
	complete := model.NotificationIntegrationInboundAzureStorageQueue("t", id.Name(), inboundAzureStorageQueueOtherPrimaryUri, inboundAzureStorageQueueOtherTenantId, false).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	assertBundle := func(enabled bool, primaryUri string, tenantId string, usePrivatelinkEndpoint string, comment string) []assert.TestCheckFuncProvider {
		resourceAssert := resourceassert.NotificationIntegrationInboundAzureStorageQueueResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(enabled).
			HasAzureStorageQueuePrimaryUri(primaryUri).
			HasAzureTenantId(tenantId).
			HasUsePrivatelinkEndpoint(usePrivatelinkEndpoint).
			HasNotificationProvider(string(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue))
		if comment == "" {
			resourceAssert.HasCommentEmpty()
		} else {
			resourceAssert.HasComment(comment)
		}
		return []assert.TestCheckFuncProvider{
			resourceAssert,
			resourceshowoutputassert.NotificationIntegrationInboundAzureStorageQueueShowOutput(t, ref).
				HasName(id.Name()).
				HasType("QUEUE - AZURE_STORAGE_QUEUE").
				HasCategory("NOTIFICATION").
				HasEnabled(enabled).
				HasComment(comment).
				HasDirection(sdk.NotificationIntegrationDirectionInbound).
				HasCreatedOnNotEmpty(),
			resourceshowoutputassert.NotificationIntegrationInboundAzureStorageQueueDescribeOutput(t, ref).
				HasId(id).
				HasEnabled(enabled).
				HasDirection(sdk.NotificationIntegrationDirectionInbound).
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue).
				HasComment(comment).
				HasAzureStorageQueuePrimaryUri(primaryUri).
				HasUsePrivatelinkEndpoint(false),
			objectassert.NotificationIntegration(t, id).
				HasName(id.Name()).
				HasType("QUEUE - AZURE_STORAGE_QUEUE").
				HasEnabled(enabled).
				HasComment(comment),
			objectassert.NotificationIntegrationInboundAzureStorageQueueDetails(t, id).
				HasEnabled(enabled).
				HasComment(comment).
				HasAzureStorageQueuePrimaryUri(primaryUri).
				HasUsePrivatelinkEndpoint(false).
				HasAzureConsentUrlNotEmpty().
				HasAzureMultiTenantAppNameNotEmpty(),
		}
	}
	assertBasic := assertBundle(true, inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueTenantId, r.BooleanDefault, "")
	assertWithOptionals := assertBundle(false, inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueOtherTenantId, r.BooleanDefault, comment)
	assertComplete := assertBundle(false, inboundAzureStorageQueueOtherPrimaryUri, inboundAzureStorageQueueOtherTenantId, r.BooleanDefault, comment)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundAzureStorageQueue),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// 1b. Import - without optionals (permissive mode: the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// 2. Update - set optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectChange(ref, "azure_tenant_id", tfjson.ActionUpdate, sdk.String(inboundAzureStorageQueueTenantId), sdk.String(inboundAzureStorageQueueOtherTenantId)),
						planchecks.ExpectNoChangeOnField(ref, "azure_storage_queue_primary_uri"),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 3. Import - with optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				// The configuration leaves the privatelink flag default, and the import writes the Snowflake value.
				ImportStateVerifyIgnore: []string{"use_privatelink_endpoint"},
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedNotificationIntegrationInboundAzureStorageQueueResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasAzureStorageQueuePrimaryUri(inboundAzureStorageQueuePrimaryUri).
						HasUsePrivatelinkEndpoint(r.BooleanFalse).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationInboundAzureStorageQueueShowOutput(t, resourceId).
						HasName(id.Name()).
						HasEnabled(false).
						HasComment(comment),
				),
			},
			// 4. Update - unset optionals (the comment is removed with SET COMMENT = '', because UNSET does not change it)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// 5. Update - change the ForceNew queue URI, so the integration is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "azure_storage_queue_primary_uri", tfjson.ActionDelete, sdk.String(inboundAzureStorageQueuePrimaryUri), sdk.String(inboundAzureStorageQueueOtherPrimaryUri)),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 6. Import - with all fields
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				// The configuration leaves the privatelink flag default, and the import writes the Snowflake value.
				ImportStateVerifyIgnore: []string{"use_privatelink_endpoint"},
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedNotificationIntegrationInboundAzureStorageQueueResource(t, resourceId).
						HasUsePrivatelinkEndpoint(r.BooleanFalse),
				),
			},
			// 6b. Import - with all fields (permissive mode: the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// 7. Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterInboundAzureStorageQueue(t, sdk.NewAlterInboundAzureStorageQueueNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationInboundAzureStorageQueueSetRequest().
							WithEnabled(true).
							WithAzureTenantId(inboundAzureStorageQueueTenantId).
							WithComment(sdk.StringAllowEmpty{Value: externalComment})))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "azure_tenant_id", tfjson.ActionUpdate, sdk.String(inboundAzureStorageQueueTenantId), sdk.String(inboundAzureStorageQueueOtherTenantId)),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 8. Update - the integration is replaced outside of Terraform with one of another provider, so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithInboundGcpPubsub(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "notification_provider", sdk.String(string(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue)), sdk.String(string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationInboundAzureStorageQueue_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalInboundAzureStorageQueue(t, inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueTenantId)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	basic := model.NotificationIntegrationInboundAzureStorageQueue("t", id.Name(), inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueTenantId, true)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundAzureStorageQueue),
		Steps: []resource.TestStep{
			// Import - without optionals (enforcing mode: the Snowflake values are imported)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateId:            resourceId,
				ImportStatePersist:       true,
			},
			// The imported Snowflake value of the privatelink flag (false) differs from the default, so the integration is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "use_privatelink_endpoint", tfjson.ActionDelete, sdk.String(r.BooleanFalse), sdk.String(r.BooleanDefault)),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.NotificationIntegrationInboundAzureStorageQueueResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasAzureStorageQueuePrimaryUri(inboundAzureStorageQueuePrimaryUri).
						HasUsePrivatelinkEndpoint(r.BooleanDefault).
						HasCommentEmpty(),
					objectassert.NotificationIntegrationInboundAzureStorageQueueDetails(t, id).
						HasComment(""),
				),
			},
		},
	})
}
