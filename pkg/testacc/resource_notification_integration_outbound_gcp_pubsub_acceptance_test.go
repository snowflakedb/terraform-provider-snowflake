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
	outboundGcpPubsubTopicName      = "projects/project-1234/topics/top2"
	outboundGcpPubsubOtherTopicName = "projects/project-1234/topics/top3"
)

// Outbound Google Cloud Pub/Sub integrations can be created only on a Google Cloud account, so the tests use its profile.
func checkDestroyOutboundGcpPubsub(t *testing.T) resource.TestCheckFunc {
	t.Helper()
	return func(state *terraform.State) error {
		for _, rs := range state.RootModule().Resources {
			if rs.Type != resources.NotificationIntegrationOutboundGcpPubsub.String() {
				continue
			}
			id, err := sdk.ParseAccountObjectIdentifier(rs.Primary.ID)
			if err != nil {
				return err
			}
			if _, err := gcpTestClient().NotificationIntegration.Show(t, id); err == nil || !errors.Is(err, sdk.ErrObjectNotFound) {
				return fmt.Errorf("notification integration %s still exists on the Google Cloud account or could not be checked: %v", id.Name(), err)
			}
		}
		return nil
	}
}

func TestAcc_NotificationIntegrationOutboundGcpPubsub_BasicUseCase(t *testing.T) {
	id := gcpTestClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()
	externalComment := random.Comment()

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Gcp)
	basic := model.NotificationIntegrationOutboundGcpPubsub("t", id.Name(), true, outboundGcpPubsubTopicName)
	// The topic can be changed with ALTER, so it is changed together with the optionals.
	complete := model.NotificationIntegrationOutboundGcpPubsub("t", id.Name(), false, outboundGcpPubsubOtherTopicName).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	assertBundle := func(enabled bool, topic string, comment string) []assert.TestCheckFuncProvider {
		resourceAssert := resourceassert.NotificationIntegrationOutboundGcpPubsubResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(enabled).
			HasGcpPubsubTopicName(topic).
			HasDirection(string(sdk.NotificationIntegrationDirectionOutbound)).
			HasNotificationProvider(string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))
		if comment == "" {
			resourceAssert.HasCommentEmpty()
		} else {
			resourceAssert.HasComment(comment)
		}
		return []assert.TestCheckFuncProvider{
			resourceAssert,
			resourceshowoutputassert.NotificationIntegrationOutboundGcpPubsubShowOutput(t, ref).
				HasName(id.Name()).
				HasType("QUEUE - GCP_PUBSUB").
				HasCategory("NOTIFICATION").
				HasEnabled(enabled).
				HasComment(comment).
				HasDirection(sdk.NotificationIntegrationDirectionOutbound).
				HasCreatedOnNotEmpty(),
			resourceshowoutputassert.NotificationIntegrationOutboundGcpPubsubDescribeOutput(t, ref).
				HasId(id).
				HasEnabled(enabled).
				HasDirection(sdk.NotificationIntegrationDirectionOutbound).
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderGcpPubsub).
				HasComment(comment).
				HasGcpPubsubTopicName(topic),
			objectassert.NotificationIntegration(t, id).
				HasName(id.Name()).
				HasType("QUEUE - GCP_PUBSUB").
				HasEnabled(enabled).
				HasComment(comment),
			objectassert.NotificationIntegrationOutboundGcpPubsubDetails(t, id).
				HasEnabled(enabled).
				HasComment(comment).
				HasGcpPubsubTopicName(topic).
				HasGcpPubsubServiceAccountNotEmpty(),
		}
	}
	assertBasic := assertBundle(true, outboundGcpPubsubTopicName, "")
	assertComplete := assertBundle(false, outboundGcpPubsubOtherTopicName, comment)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkDestroyOutboundGcpPubsub(t),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, basic),
				Check:                    assertThatGcpAccount(t, assertBasic...),
			},
			// 2. Update - set optionals (and change the topic)
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "gcp_pubsub_topic_name", tfjson.ActionUpdate, sdk.String(outboundGcpPubsubTopicName), sdk.String(outboundGcpPubsubOtherTopicName)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatGcpAccount(t, assertComplete...),
			},
			// 3. Import - with optionals
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImportGcpAccount(t,
					resourceassert.ImportedNotificationIntegrationOutboundGcpPubsubResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasGcpPubsubTopicName(outboundGcpPubsubOtherTopicName).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationOutboundGcpPubsubShowOutput(t, resourceId).
						HasName(id.Name()).
						HasEnabled(false).
						HasComment(comment),
				),
			},
			// 4. Update - unset optionals (the comment is removed with SET COMMENT = '', because UNSET does not change it)
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
						planchecks.ExpectChange(ref, "gcp_pubsub_topic_name", tfjson.ActionUpdate, sdk.String(outboundGcpPubsubOtherTopicName), sdk.String(outboundGcpPubsubTopicName)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, providerModel, basic),
				Check:  assertThatGcpAccount(t, assertBasic...),
			},
			// 5. Destroy
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, basic),
				Destroy:                  true,
			},
			// 6. Create - with optionals (the state equals the one reached by the update)
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				PreConfig: func() {
					_, err := gcpTestClient().NotificationIntegration.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatGcpAccount(t, assertComplete...),
			},
			// 7. Update - external changes
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				PreConfig: func() {
					gcpTestClient().NotificationIntegration.AlterOutboundGcpPubsub(t, sdk.NewAlterOutboundGcpPubsubNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationOutboundGcpPubsubSetRequest().
							WithEnabled(true).
							WithGcpPubsubTopicName(outboundGcpPubsubTopicName).
							WithComment(sdk.StringAllowEmpty{Value: externalComment})))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "gcp_pubsub_topic_name", sdk.String(outboundGcpPubsubOtherTopicName), sdk.String(outboundGcpPubsubTopicName)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "gcp_pubsub_topic_name", tfjson.ActionUpdate, sdk.String(outboundGcpPubsubTopicName), sdk.String(outboundGcpPubsubOtherTopicName)),
						planchecks.ExpectNoChangeOnField(ref, "direction"),
						planchecks.ExpectNoChangeOnField(ref, "notification_provider"),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatGcpAccount(t, assertComplete...),
			},
			// 8. Update - the integration is replaced outside of Terraform with one of another direction, so it is recreated
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				PreConfig: func() {
					gcpTestClient().NotificationIntegration.ReplaceWithInboundGcpPubsub(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "direction", sdk.String(string(sdk.NotificationIntegrationDirectionOutbound)), sdk.String(string(sdk.NotificationIntegrationDirectionInbound))),
					},
				},
				Config: config.FromModels(t, providerModel, complete),
				Check:  assertThatGcpAccount(t, assertComplete...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationOutboundGcpPubsub_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := gcpTestClient().NotificationIntegration.CreateMinimalOutboundGcpPubsub(t, outboundGcpPubsubTopicName)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Gcp)
	basic := model.NotificationIntegrationOutboundGcpPubsub("t", id.Name(), true, outboundGcpPubsubTopicName)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkDestroyOutboundGcpPubsub(t),
		Steps: []resource.TestStep{
			// Import - without optionals (enforcing mode: the Snowflake values are imported)
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateId:            resourceId,
				ImportStatePersist:       true,
			},
			// The Snowflake value of the comment is empty, so the plan after the import is empty
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, providerModel, basic),
				Check: assertThatGcpAccount(t,
					resourceassert.NotificationIntegrationOutboundGcpPubsubResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasGcpPubsubTopicName(outboundGcpPubsubTopicName).
						HasCommentEmpty(),
					objectassert.NotificationIntegrationOutboundGcpPubsubDetails(t, id).
						HasComment(""),
				),
			},
		},
	})
}
