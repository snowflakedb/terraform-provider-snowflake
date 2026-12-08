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
	"github.com/stretchr/testify/require"
)

const (
	outboundAwsSnsTopicArn      = "arn:aws:sns:us-east-2:123456789012:MyTopic"
	outboundAwsSnsOtherTopicArn = "arn:aws:sns:us-east-2:123456789012:MyOtherTopic"
	outboundAwsSnsRoleArn       = "arn:aws:iam::000000000001:/role/test"
	outboundAwsSnsOtherRoleArn  = "arn:aws:iam::000000000001:/role/other"
)

func TestAcc_NotificationIntegrationOutboundAwsSns_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()
	externalComment := random.Comment()

	basic := model.NotificationIntegrationOutboundAwsSns("t", id.Name(), outboundAwsSnsRoleArn, outboundAwsSnsTopicArn, true)
	withOptionals := model.NotificationIntegrationOutboundAwsSns("t", id.Name(), outboundAwsSnsOtherRoleArn, outboundAwsSnsOtherTopicArn, false).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	assertBasic := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationOutboundAwsSnsResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(true).
			HasAwsSnsTopicArn(outboundAwsSnsTopicArn).
			HasAwsSnsRoleArn(outboundAwsSnsRoleArn).
			HasDirection(string(sdk.NotificationIntegrationDirectionOutbound)).
			HasNotificationProvider(string(sdk.NotificationIntegrationNotificationProviderAwsSns)).
			HasCommentEmpty(),
		resourceshowoutputassert.NotificationIntegrationOutboundAwsSnsShowOutput(t, ref).
			HasName(id.Name()).
			HasType("QUEUE - AWS_SNS").
			HasCategory("NOTIFICATION").
			HasEnabled(true).
			HasComment("").
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasCreatedOnNotEmpty(),
		resourceshowoutputassert.NotificationIntegrationOutboundAwsSnsDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
			HasComment("").
			HasAwsSnsTopicArn(outboundAwsSnsTopicArn).
			HasAwsSnsRoleArn(outboundAwsSnsRoleArn),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasType("QUEUE - AWS_SNS").
			HasEnabled(true).
			HasComment(""),
		objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
			HasEnabled(true).
			HasAwsSnsTopicArn(outboundAwsSnsTopicArn).
			HasAwsSnsRoleArn(outboundAwsSnsRoleArn).
			HasAwsSnsIamUserArnNotEmpty().
			HasAwsSnsExternalIdNotEmpty(),
	}

	assertWithOptionals := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationOutboundAwsSnsResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(false).
			HasAwsSnsTopicArn(outboundAwsSnsOtherTopicArn).
			HasAwsSnsRoleArn(outboundAwsSnsOtherRoleArn).
			HasComment(comment),
		resourceshowoutputassert.NotificationIntegrationOutboundAwsSnsShowOutput(t, ref).
			HasName(id.Name()).
			HasType("QUEUE - AWS_SNS").
			HasEnabled(false).
			HasComment(comment),
		resourceshowoutputassert.NotificationIntegrationOutboundAwsSnsDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(false).
			HasComment(comment).
			HasAwsSnsTopicArn(outboundAwsSnsOtherTopicArn).
			HasAwsSnsRoleArn(outboundAwsSnsOtherRoleArn),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasEnabled(false).
			HasComment(comment),
		objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
			HasEnabled(false).
			HasComment(comment).
			HasAwsSnsTopicArn(outboundAwsSnsOtherTopicArn).
			HasAwsSnsRoleArn(outboundAwsSnsOtherRoleArn),
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationOutboundAwsSns),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// 2. Update - set optionals (and change the required fields)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "aws_sns_topic_arn", tfjson.ActionUpdate, sdk.String(outboundAwsSnsTopicArn), sdk.String(outboundAwsSnsOtherTopicArn)),
						planchecks.ExpectChange(ref, "aws_sns_role_arn", tfjson.ActionUpdate, sdk.String(outboundAwsSnsRoleArn), sdk.String(outboundAwsSnsOtherRoleArn)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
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
					resourceassert.ImportedNotificationIntegrationOutboundAwsSnsResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasAwsSnsTopicArn(outboundAwsSnsOtherTopicArn).
						HasAwsSnsRoleArn(outboundAwsSnsOtherRoleArn).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationOutboundAwsSnsShowOutput(t, resourceId).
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
			// 5. Destroy
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Destroy:                  true,
			},
			// 6. Create - with optionals (the state equals the one reached by the update)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					_, err := testClient().NotificationIntegration.Show(t, id)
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
			// 7. Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterOutboundAwsSns(t, sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationOutboundAwsSnsSetRequest().
							WithEnabled(true).
							WithAwsSnsTopicArn(outboundAwsSnsTopicArn).
							WithAwsSnsRoleArn(outboundAwsSnsRoleArn).
							WithComment(sdk.StringAllowEmpty{Value: externalComment})))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "aws_sns_topic_arn", sdk.String(outboundAwsSnsOtherTopicArn), sdk.String(outboundAwsSnsTopicArn)),
						planchecks.ExpectDrift(ref, "aws_sns_role_arn", sdk.String(outboundAwsSnsOtherRoleArn), sdk.String(outboundAwsSnsRoleArn)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "aws_sns_topic_arn", tfjson.ActionUpdate, sdk.String(outboundAwsSnsTopicArn), sdk.String(outboundAwsSnsOtherTopicArn)),
						planchecks.ExpectChange(ref, "aws_sns_role_arn", tfjson.ActionUpdate, sdk.String(outboundAwsSnsRoleArn), sdk.String(outboundAwsSnsOtherRoleArn)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 8. Update - the integration is replaced outside of Terraform with one of another direction and provider, so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithInboundGcpPubsub(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "direction", sdk.String(string(sdk.NotificationIntegrationDirectionOutbound)), sdk.String(string(sdk.NotificationIntegrationDirectionInbound))),
						planchecks.ExpectDrift(ref, "notification_provider", sdk.String(string(sdk.NotificationIntegrationNotificationProviderAwsSns)), sdk.String(string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationOutboundAwsSns_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalOutboundAwsSns(t, outboundAwsSnsTopicArn, outboundAwsSnsRoleArn)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	basic := model.NotificationIntegrationOutboundAwsSns("t", id.Name(), outboundAwsSnsRoleArn, outboundAwsSnsTopicArn, true)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationOutboundAwsSns),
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
					resourceassert.NotificationIntegrationOutboundAwsSnsResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasAwsSnsTopicArn(outboundAwsSnsTopicArn).
						HasAwsSnsRoleArn(outboundAwsSnsRoleArn).
						HasCommentEmpty(),
					objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
						HasComment(""),
				),
			},
		},
	})
}
