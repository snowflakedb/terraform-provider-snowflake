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
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	resourcehelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const (
	inboundGcpPubsubSubscriptionName      = "projects/project-1234/subscriptions/sub2"
	inboundGcpPubsubOtherSubscriptionName = "projects/project-1234/subscriptions/sub3"
)

func TestAcc_NotificationIntegrationInboundGcpPubsub_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()
	externalComment := random.Comment()

	basic := model.NotificationIntegrationInboundGcpPubsub("t", id.Name(), true, inboundGcpPubsubSubscriptionName)
	withOptionals := model.NotificationIntegrationInboundGcpPubsub("t", id.Name(), false, inboundGcpPubsubSubscriptionName).
		WithComment(comment)
	// The subscription cannot be changed with ALTER, so it is changed together with the optionals in the complete configuration.
	complete := model.NotificationIntegrationInboundGcpPubsub("t", id.Name(), false, inboundGcpPubsubOtherSubscriptionName).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	assertBundle := func(enabled bool, subscription string, comment string) []assert.TestCheckFuncProvider {
		resourceAssert := resourceassert.NotificationIntegrationInboundGcpPubsubResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(enabled).
			HasGcpPubsubSubscriptionName(subscription).
			HasDirection(string(sdk.NotificationIntegrationDirectionInbound)).
			HasNotificationProvider(string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))
		if comment == "" {
			resourceAssert.HasCommentEmpty()
		} else {
			resourceAssert.HasComment(comment)
		}
		return []assert.TestCheckFuncProvider{
			resourceAssert,
			resourceshowoutputassert.NotificationIntegrationInboundGcpPubsubShowOutput(t, ref).
				HasName(id.Name()).
				HasType("QUEUE - GCP_PUBSUB").
				HasCategory("NOTIFICATION").
				HasEnabled(enabled).
				HasComment(comment).
				HasDirection(sdk.NotificationIntegrationDirectionInbound).
				HasCreatedOnNotEmpty(),
			resourceshowoutputassert.NotificationIntegrationInboundGcpPubsubDescribeOutput(t, ref).
				HasId(id).
				HasEnabled(enabled).
				HasDirection(sdk.NotificationIntegrationDirectionInbound).
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderGcpPubsub).
				HasComment(comment).
				HasGcpPubsubSubscriptionName(subscription),
			objectassert.NotificationIntegration(t, id).
				HasName(id.Name()).
				HasType("QUEUE - GCP_PUBSUB").
				HasEnabled(enabled).
				HasComment(comment),
			objectassert.NotificationIntegrationInboundGcpPubsubDetails(t, id).
				HasEnabled(enabled).
				HasComment(comment).
				HasGcpPubsubSubscriptionName(subscription).
				HasGcpPubsubServiceAccountNotEmpty(),
		}
	}
	assertBasic := assertBundle(true, inboundGcpPubsubSubscriptionName, "")
	assertWithOptionals := assertBundle(false, inboundGcpPubsubSubscriptionName, comment)
	assertComplete := assertBundle(false, inboundGcpPubsubOtherSubscriptionName, comment)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundGcpPubsub),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// 2. Update - set optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectNoChangeOnField(ref, "gcp_pubsub_subscription_name"),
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
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedNotificationIntegrationInboundGcpPubsubResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasGcpPubsubSubscriptionName(inboundGcpPubsubSubscriptionName).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationInboundGcpPubsubShowOutput(t, resourceId).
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
			// 5. Update - change the ForceNew subscription, so the integration is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "gcp_pubsub_subscription_name", tfjson.ActionDelete, sdk.String(inboundGcpPubsubSubscriptionName), sdk.String(inboundGcpPubsubOtherSubscriptionName)),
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
			},
			// 7. Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterInboundGcpPubsub(t, sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationInboundGcpPubsubSetRequest().
							WithEnabled(true).
							WithComment(sdk.StringAllowEmpty{Value: externalComment})))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 8. Update - the integration is replaced outside of Terraform with one of another direction and provider, so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithOutboundAwsSns(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "direction", sdk.String(string(sdk.NotificationIntegrationDirectionInbound)), sdk.String(string(sdk.NotificationIntegrationDirectionOutbound))),
						planchecks.ExpectDrift(ref, "notification_provider", sdk.String(string(sdk.NotificationIntegrationNotificationProviderGcpPubsub)), sdk.String(string(sdk.NotificationIntegrationNotificationProviderAwsSns))),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationInboundGcpPubsub_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalInboundGcpPubsub(t, inboundGcpPubsubSubscriptionName)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	basic := model.NotificationIntegrationInboundGcpPubsub("t", id.Name(), true, inboundGcpPubsubSubscriptionName)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundGcpPubsub),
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
			// The Snowflake value of the comment is empty, so the plan after the import is empty
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.NotificationIntegrationInboundGcpPubsubResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasGcpPubsubSubscriptionName(inboundGcpPubsubSubscriptionName).
						HasCommentEmpty(),
					objectassert.NotificationIntegrationInboundGcpPubsubDetails(t, id).
						HasComment(""),
				),
			},
		},
	})
}
