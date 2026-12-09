//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"strconv"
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
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const (
	inboundMultiQueueAwsQueueName        = "q_aws"
	inboundMultiQueueGcpQueueName        = "q_gcp"
	inboundMultiQueueAzureQueueName      = "q_azure"
	inboundMultiQueueAwsTopicArn         = "arn:aws:sns:us-east-2:123456789012:MyTopic"
	inboundMultiQueueOtherAwsTopicArn    = "arn:aws:sns:us-east-2:123456789012:MyOtherTopic"
	inboundMultiQueueGcpSubscriptionName = "projects/project-1234/subscriptions/sub2"
	inboundMultiQueueAzureQueueUri       = "azure://great-bucket/great-path/"
	inboundMultiQueueAzureTenantId       = "00000000-0000-0000-0000-000000000000"
)

func inboundMultiQueueAwsQueue(name string, topicArn string) sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest {
	return *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(name).
		WithAwsSnsQueuesParams(*sdk.NewAwsSnsQueuesParamsRequest(topicArn)))
}

func inboundMultiQueueGcpQueue(name string) sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest {
	return *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(name).
		WithGcpPubsubQueuesParams(*sdk.NewGcpPubsubQueuesParamsRequest(inboundMultiQueueGcpSubscriptionName)))
}

func inboundMultiQueueAzureQueue(name string) sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest {
	return *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(name).
		WithAzureStorageQueueQueuesParams(*sdk.NewAzureStorageQueueQueuesParamsRequest(inboundMultiQueueAzureQueueUri, inboundMultiQueueAzureTenantId)))
}

// inboundMultiQueueCheck is a queue as Terraform has it in the state and as Snowflake returns it. DESCRIBE returns the queues in an order that is not the one of CREATE, so the queue is found by its name.
type inboundMultiQueueCheck struct {
	state   assert.TestCheckFuncProvider
	name    string
	details *objectassert.NotificationIntegrationInboundMultiQueueQueueDetailsAssert
}

func inboundMultiQueueAwsCheck(ref string, name string, topicArn string) inboundMultiQueueCheck {
	return inboundMultiQueueCheck{
		state: assert.Check(resource.TestCheckTypeSetElemNestedAttrs(ref, "queues.*", map[string]string{"name": name, "aws_sns_topic_arn": topicArn})),
		name:  name,
		details: objectassert.NewNotificationIntegrationQueueDetailsAssert().
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
			HasAwsSnsTopicArn(topicArn),
	}
}

func inboundMultiQueueGcpCheck(ref string, name string) inboundMultiQueueCheck {
	return inboundMultiQueueCheck{
		state: assert.Check(resource.TestCheckTypeSetElemNestedAttrs(ref, "queues.*", map[string]string{"name": name, "gcp_pubsub_subscription_name": inboundMultiQueueGcpSubscriptionName})),
		name:  name,
		details: objectassert.NewNotificationIntegrationQueueDetailsAssert().
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderGcpPubsub).
			HasGcpPubsubSubscriptionName(inboundMultiQueueGcpSubscriptionName).
			HasGcpPubsubServiceAccountNotEmpty(),
	}
}

func inboundMultiQueueAzureCheck(ref string, name string) inboundMultiQueueCheck {
	return inboundMultiQueueCheck{
		state: assert.Check(resource.TestCheckTypeSetElemNestedAttrs(ref, "queues.*", map[string]string{"name": name, "azure_storage_queue_primary_uri": inboundMultiQueueAzureQueueUri, "azure_tenant_id": inboundMultiQueueAzureTenantId})),
		name:  name,
		details: objectassert.NewNotificationIntegrationQueueDetailsAssert().
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue).
			HasAzureStorageQueuePrimaryUri(inboundMultiQueueAzureQueueUri).
			HasAzureTenantId(inboundMultiQueueAzureTenantId).
			HasAzureConsentUrlNotEmpty(),
	}
}

// inboundMultiQueueQueuesAssert checks the number of the queues and each of them in Snowflake.
func inboundMultiQueueQueuesAssert(details *objectassert.NotificationIntegrationInboundMultiQueueDetailsAssert, checks []inboundMultiQueueCheck) *objectassert.NotificationIntegrationInboundMultiQueueDetailsAssert {
	queueAsserts := make([]*objectassert.NotificationIntegrationInboundMultiQueueQueueDetailsAssert, len(checks))
	for i := range queueAsserts {
		queueAsserts[i] = objectassert.NewNotificationIntegrationQueueDetailsAssert().HasNameNotEmpty()
	}
	details.HasQueuesWith(queueAsserts...)
	for _, check := range checks {
		details.HasQueueNamed(check.name, check.details)
	}
	return details
}

func inboundMultiQueueStates(checks []inboundMultiQueueCheck) []assert.TestCheckFuncProvider {
	states := make([]assert.TestCheckFuncProvider, len(checks))
	for i, check := range checks {
		states[i] = check.state
	}
	return states
}

func TestAcc_NotificationIntegrationInboundMultiQueue_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	comment := random.Comment()
	externalComment := random.Comment()

	basicQueues := []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{
		inboundMultiQueueAwsQueue(inboundMultiQueueAwsQueueName, inboundMultiQueueAwsTopicArn),
		inboundMultiQueueGcpQueue(inboundMultiQueueGcpQueueName),
	}
	// The queues cannot be changed with ALTER, so they are changed in the complete configuration, which recreates the integration.
	completeQueues := []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{
		inboundMultiQueueAwsQueue(inboundMultiQueueAwsQueueName, inboundMultiQueueOtherAwsTopicArn),
		inboundMultiQueueAzureQueue(inboundMultiQueueAzureQueueName),
	}

	basic := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, basicQueues)
	withOptionals := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueGcpQueueName, false, basicQueues).
		WithComment(comment)
	complete := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAzureQueueName, false, completeQueues).
		WithComment(comment)
	// Only the comment differs from basic. Snowflake rejects a SET without ACTIVE, so the update has to send the unchanged active queue.
	basicWithComment := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, basicQueues).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	awsCheck := func(topicArn string) inboundMultiQueueCheck {
		return inboundMultiQueueAwsCheck(ref, inboundMultiQueueAwsQueueName, topicArn)
	}
	gcpCheck := inboundMultiQueueGcpCheck(ref, inboundMultiQueueGcpQueueName)
	azureCheck := inboundMultiQueueAzureCheck(ref, inboundMultiQueueAzureQueueName)

	assertBundle := func(enabled bool, active string, comment string, queueChecks ...inboundMultiQueueCheck) []assert.TestCheckFuncProvider {
		resourceAssert := resourceassert.NotificationIntegrationInboundMultiQueueResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(enabled).
			HasActive(active).
			HasDirection(string(sdk.NotificationIntegrationDirectionInbound))
		if comment == "" {
			resourceAssert.HasCommentEmpty()
		} else {
			resourceAssert.HasComment(comment)
		}
		return append([]assert.TestCheckFuncProvider{
			resourceAssert,
			assert.Check(resource.TestCheckResourceAttr(ref, "queues.#", "2")),
			resourceshowoutputassert.NotificationIntegrationInboundMultiQueueShowOutput(t, ref).
				HasName(id.Name()).
				HasType("MULTI_QUEUE").
				HasCategory("NOTIFICATION").
				HasEnabled(enabled).
				HasComment(comment).
				HasDirection(sdk.NotificationIntegrationDirectionInbound).
				HasCreatedOnNotEmpty(),
			resourceshowoutputassert.NotificationIntegrationInboundMultiQueueDescribeOutput(t, ref).
				HasId(id).
				HasEnabled(enabled).
				HasDirection(sdk.NotificationIntegrationDirectionInbound).
				HasComment(comment).
				HasActive(active),
			objectassert.NotificationIntegration(t, id).
				HasName(id.Name()).
				HasType("MULTI_QUEUE").
				HasEnabled(enabled).
				HasComment(comment),
			inboundMultiQueueQueuesAssert(
				objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
					HasEnabled(enabled).
					HasComment(comment).
					HasActive(active),
				queueChecks),
		}, inboundMultiQueueStates(queueChecks)...)
	}
	assertBasic := assertBundle(true, inboundMultiQueueAwsQueueName, "", awsCheck(inboundMultiQueueAwsTopicArn), gcpCheck)
	assertBasicWithComment := assertBundle(true, inboundMultiQueueAwsQueueName, comment, awsCheck(inboundMultiQueueAwsTopicArn), gcpCheck)
	assertWithOptionals := assertBundle(false, inboundMultiQueueGcpQueueName, comment, awsCheck(inboundMultiQueueAwsTopicArn), gcpCheck)
	assertComplete := assertBundle(false, inboundMultiQueueAzureQueueName, comment, awsCheck(inboundMultiQueueOtherAwsTopicArn), azureCheck)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundMultiQueue),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// 2. Update - set optionals (and change the active queue)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "active", tfjson.ActionUpdate, sdk.String(inboundMultiQueueAwsQueueName), sdk.String(inboundMultiQueueGcpQueueName)),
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
					resourceassert.ImportedNotificationIntegrationInboundMultiQueueResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasActive(inboundMultiQueueGcpQueueName).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationInboundMultiQueueShowOutput(t, resourceId).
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
						planchecks.ExpectChange(ref, "active", tfjson.ActionUpdate, sdk.String(inboundMultiQueueGcpQueueName), sdk.String(inboundMultiQueueAwsQueueName)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// 5. Update - change only the comment (the active queue is sent unchanged, because every SET needs it)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectNoChangeOnField(ref, "enabled"),
						planchecks.ExpectNoChangeOnField(ref, "active"),
					},
				},
				Config: config.FromModels(t, basicWithComment),
				Check:  assertThat(t, assertBasicWithComment...),
			},
			// 6. Update - change the ForceNew queues, so the integration is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 7. Import - with all fields
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
			},
			// 8. Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterInboundMultiQueue(t, sdk.NewAlterInboundMultiQueueNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationInboundMultiQueueSetRequest().
							WithActive(inboundMultiQueueAwsQueueName).
							WithEnabled(true).
							WithComment(sdk.StringAllowEmpty{Value: externalComment})))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "active", sdk.String(inboundMultiQueueAzureQueueName), sdk.String(inboundMultiQueueAwsQueueName)),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "active", tfjson.ActionUpdate, sdk.String(inboundMultiQueueAwsQueueName), sdk.String(inboundMultiQueueAzureQueueName)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 9. Update - the integration is replaced outside of Terraform with one of another type, so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithOutboundAwsSns(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "direction", sdk.String(string(sdk.NotificationIntegrationDirectionInbound)), sdk.String(string(sdk.NotificationIntegrationDirectionOutbound))),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationInboundMultiQueue_BasicUseCase_Import(t *testing.T) {
	queues := []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{inboundMultiQueueAwsQueue(inboundMultiQueueAwsQueueName, inboundMultiQueueAwsTopicArn)}
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalInboundMultiQueue(t, queues, inboundMultiQueueAwsQueueName)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	basic := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, queues)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundMultiQueue),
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
					resourceassert.NotificationIntegrationInboundMultiQueueResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasActive(inboundMultiQueueAwsQueueName).
						HasCommentEmpty(),
					objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
						HasComment(""),
				),
			},
		},
	})
}

func TestAcc_NotificationIntegrationInboundMultiQueue_Validations(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	queueWith := func(fields map[string]string) tfconfig.Variable {
		m := map[string]tfconfig.Variable{"name": tfconfig.StringVariable("q")}
		for key, value := range fields {
			m[key] = tfconfig.StringVariable(value)
		}
		return tfconfig.SetVariable(tfconfig.MapVariable(m))
	}
	modelWithActive := func(active string, fields map[string]string) *model.NotificationIntegrationInboundMultiQueueModel {
		return model.NotificationIntegrationInboundMultiQueue("t", id.Name(), active, true, nil).WithQueuesValue(queueWith(fields))
	}
	modelWith := func(fields map[string]string) *model.NotificationIntegrationInboundMultiQueueModel {
		return modelWithActive("q", fields)
	}

	noProvider := modelWith(nil)
	twoProviders := modelWith(map[string]string{"aws_sns_topic_arn": inboundMultiQueueAwsTopicArn, "gcp_pubsub_subscription_name": inboundMultiQueueGcpSubscriptionName})
	azureWithoutTenant := modelWith(map[string]string{"azure_storage_queue_primary_uri": inboundMultiQueueAzureQueueUri})
	tenantWithoutAzure := modelWith(map[string]string{"aws_sns_topic_arn": inboundMultiQueueAwsTopicArn, "azure_tenant_id": inboundMultiQueueAzureTenantId})
	activeWithoutQueue := modelWithActive("other", map[string]string{"aws_sns_topic_arn": inboundMultiQueueAwsTopicArn})
	activeWithOtherCase := modelWithActive("Q", map[string]string{"aws_sns_topic_arn": inboundMultiQueueAwsTopicArn})

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, noProvider),
				PlanOnly:                 true,
				ExpectError:              regexp.MustCompile(`queue "q" must set exactly one of .*, got 0`),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, twoProviders),
				PlanOnly:                 true,
				ExpectError:              regexp.MustCompile(`queue "q" must set exactly one of .*, got 2`),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, azureWithoutTenant),
				PlanOnly:                 true,
				ExpectError:              regexp.MustCompile(`azure_tenant_id is required with azure_storage_queue_primary_uri`),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, tenantWithoutAzure),
				PlanOnly:                 true,
				ExpectError:              regexp.MustCompile(`azure_tenant_id can be set only with azure_storage_queue_primary_uri`),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, activeWithoutQueue),
				PlanOnly:                 true,
				ExpectError:              regexp.MustCompile(`active "other" must be the name of one of the queues, including the case: q`),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, activeWithOtherCase),
				PlanOnly:                 true,
				ExpectError:              regexp.MustCompile(`active "Q" must be the name of one of the queues, including the case: q`),
			},
		},
	})
}

// The queues cannot be changed with ALTER, so adding or removing a queue recreates the integration. The queues are a set, so their order is not a change.
func TestAcc_NotificationIntegrationInboundMultiQueue_QueuesTransitions(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	awsQueue := inboundMultiQueueAwsQueue(inboundMultiQueueAwsQueueName, inboundMultiQueueAwsTopicArn)
	gcpQueue := inboundMultiQueueGcpQueue(inboundMultiQueueGcpQueueName)

	oneQueue := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue})
	twoQueues := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue, gcpQueue})
	twoQueuesReordered := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{gcpQueue, awsQueue})
	otherQueue := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueGcpQueueName, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{gcpQueue})
	ref := oneQueue.ResourceReference()

	awsCheck := inboundMultiQueueAwsCheck(ref, inboundMultiQueueAwsQueueName, inboundMultiQueueAwsTopicArn)
	gcpCheck := inboundMultiQueueGcpCheck(ref, inboundMultiQueueGcpQueueName)
	assertQueues := func(active string, queueChecks ...inboundMultiQueueCheck) resource.TestCheckFunc {
		return assertThat(t, append([]assert.TestCheckFuncProvider{
			resourceassert.NotificationIntegrationInboundMultiQueueResource(t, ref).HasActive(active),
			assert.Check(resource.TestCheckResourceAttr(ref, "queues.#", strconv.Itoa(len(queueChecks)))),
			inboundMultiQueueQueuesAssert(objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).HasActive(active), queueChecks),
		}, inboundMultiQueueStates(queueChecks)...)...)
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationInboundMultiQueue),
		Steps: []resource.TestStep{
			// 1. Create - with one queue
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, oneQueue),
				Check:                    assertQueues(inboundMultiQueueAwsQueueName, awsCheck),
			},
			// 2. Update - add a queue, so the integration is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, twoQueues),
				Check:  assertQueues(inboundMultiQueueAwsQueueName, awsCheck, gcpCheck),
			},
			// 3. Update - the same queues in another order are not a change
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, twoQueuesReordered),
				Check:  assertQueues(inboundMultiQueueAwsQueueName, awsCheck, gcpCheck),
			},
			// 4. Update - the integration is replaced outside of Terraform with the same queues in another order, so the plan is empty
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithInboundMultiQueue(t, id, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{gcpQueue, awsQueue}, inboundMultiQueueAwsQueueName)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, twoQueues),
				Check:  assertQueues(inboundMultiQueueAwsQueueName, awsCheck, gcpCheck),
			},
			// 5. Update - remove a queue (and make the other one active), so the integration is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, otherQueue),
				Check:  assertQueues(inboundMultiQueueGcpQueueName, gcpCheck),
			},
			// 6. Update - a queue is added outside of Terraform (the integration is replaced with more queues), so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithInboundMultiQueue(t, id, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue, gcpQueue}, inboundMultiQueueGcpQueueName)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, otherQueue),
				Check:  assertQueues(inboundMultiQueueGcpQueueName, gcpCheck),
			},
			// 7. Update - a queue is removed outside of Terraform (the integration is replaced with fewer queues), so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithInboundMultiQueue(t, id, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue}, inboundMultiQueueAwsQueueName)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, otherQueue),
				Check:  assertQueues(inboundMultiQueueGcpQueueName, gcpCheck),
			},
		},
	})
}

func TestAcc_NotificationIntegrationInboundMultiQueue_Import_AnotherType(t *testing.T) {
	// An integration of another type cannot be imported into this resource.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalOutboundAwsSns(t, outboundAwsSnsTopicArn, outboundAwsSnsRoleArn)
	t.Cleanup(cleanup)
	id := integration.ID()

	basic := model.NotificationIntegrationInboundMultiQueue("t", id.Name(), inboundMultiQueueAwsQueueName, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{inboundMultiQueueAwsQueue(inboundMultiQueueAwsQueueName, inboundMultiQueueAwsTopicArn)})

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				ResourceName:             basic.ResourceReference(),
				ImportState:              true,
				ImportStateId:            resourcehelpers.EncodeResourceIdentifier(id),
				ExpectError:              regexp.MustCompile(`invalid notification integration type, expected MULTI_QUEUE, got QUEUE - AWS_SNS`),
			},
		},
	})
}
