//go:build non_account_level_tests

package testacc

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testprofiles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_NotificationIntegrations_BasicUseCase_DifferentFiltering(t *testing.T) {
	prefix := random.AlphaN(4)
	idOne := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)
	idTwo := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)
	idThree := testClient().Ids.RandomAccountObjectIdentifier()

	// The integrations are of different variants, which is the point of the data source.
	email := model.NotificationIntegrationEmail("test1", idOne.Name(), true)
	webhook := model.NotificationIntegrationWebhook("test2", idTwo.Name(), true, webhookIntegrationUrl)
	awsSns := model.NotificationIntegrationOutboundAwsSns("test3", idThree.Name(), outboundAwsSnsRoleArn, outboundAwsSnsTopicArn, true)

	dependsOn := []string{email.ResourceReference(), webhook.ResourceReference(), awsSns.ResourceReference()}
	likeFirst := datasourcemodel.NotificationIntegrations("test").
		WithWithDescribe(false).
		WithLike(idOne.Name()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.NotificationIntegrations("test").
		WithWithDescribe(false).
		WithLike(prefix + "%").
		WithDependsOn(dependsOn...)
	likePrefixWithDescribe := datasourcemodel.NotificationIntegrations("test").
		WithLike(prefix + "%").
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.NotificationIntegrations("test").
		WithWithDescribe(false).
		WithLike(otherCasePrefix + "%").
		WithDependsOn(dependsOn...)
	likeNoMatch := datasourcemodel.NotificationIntegrations("test").
		WithLike(prefix + "no_such_integration").
		WithDependsOn(dependsOn...)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: ComposeCheckDestroy(t, resources.NotificationIntegrationEmail, resources.NotificationIntegrationWebhook, resources.NotificationIntegrationOutboundAwsSns),
		Steps: []resource.TestStep{
			// like only (exact match)
			{
				Config: config.FromModels(t, email, webhook, awsSns, likeFirst),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likeFirst.DatasourceReference(), "notification_integrations.#", "1"),
				),
			},
			// like only (prefix pattern), without describe
			{
				Config: config.FromModels(t, email, webhook, awsSns, likePrefix),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "notification_integrations.#", "2"),
					resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "notification_integrations.0.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "notification_integrations.1.describe_output.#", "0"),
				),
			},
			// like only (prefix pattern), with describe: every item holds its own show and describe output
			{
				Config: config.FromModels(t, email, webhook, awsSns, likePrefixWithDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(likePrefixWithDescribe.DatasourceReference(), "id", "notification_integrations_read")),
					assert.Check(resource.TestCheckResourceAttr(likePrefixWithDescribe.DatasourceReference(), "notification_integrations.#", "2")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, likePrefixWithDescribe.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefixWithDescribe.DatasourceReference(), "notification_integrations.0.show_output.0.name",
						likePrefixWithDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.id",
					)),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutputOnIdx(t, likePrefixWithDescribe.DatasourceReference(), 1),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefixWithDescribe.DatasourceReference(), "notification_integrations.1.show_output.0.name",
						likePrefixWithDescribe.DatasourceReference(), "notification_integrations.1.describe_output.0.id",
					)),
				),
			},
			// LIKE is case-insensitive
			{
				Config: config.FromModels(t, email, webhook, awsSns, likeOtherCase),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "notification_integrations.#", "2"),
				),
			},
			// like that matches nothing
			{
				Config: config.FromModels(t, email, webhook, awsSns, likeNoMatch),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likeNoMatch.DatasourceReference(), "notification_integrations.#", "0"),
				),
			},
		},
	})
}

// One integration of every variant that can be created on the default account, each read through the same data source.
func TestAcc_NotificationIntegrations_CompleteUseCase(t *testing.T) {
	prefix := random.AlphaN(4)
	comment := random.Comment()

	emailId := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix + "email")
	webhookId := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix + "webhook")
	awsSnsId := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix + "aws")
	gcpId := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix + "gcp")
	azureId := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix + "azure")
	multiQueueId := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix + "mq")

	email := model.NotificationIntegrationEmail("email", emailId.Name(), false).
		WithAllowedRecipients(helpers.VerifiedEmail).
		WithDefaultSubject("some subject").
		WithComment(comment)
	secretId := testClient().Ids.RandomSchemaObjectIdentifier()
	_, secretCleanup := testClient().Secret.CreateWithGenericString(t, secretId, "test_secret_string")
	t.Cleanup(secretCleanup)
	webhook := model.NotificationIntegrationWebhook("webhook", webhookId.Name(), true, webhookIntegrationUrl).
		WithWebhookSecret(secretId.FullyQualifiedName()).
		WithWebhookBodyTemplate(webhookIntegrationBodyTemplate).
		WithWebhookHeaders(sdk.WebhookHeaderRequest{Header: "Content-Type", Value: "application/json"})
	awsSns := model.NotificationIntegrationOutboundAwsSns("aws", awsSnsId.Name(), outboundAwsSnsRoleArn, outboundAwsSnsTopicArn, true)
	gcp := model.NotificationIntegrationInboundGcpPubsub("gcp", gcpId.Name(), true, inboundGcpPubsubSubscriptionName)
	azure := model.NotificationIntegrationInboundAzureStorageQueue("azure", azureId.Name(), inboundAzureStorageQueuePrimaryUri, inboundAzureStorageQueueTenantId, true)
	multiQueue := model.NotificationIntegrationInboundMultiQueue("mq", multiQueueId.Name(), inboundMultiQueueAwsQueueName, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{
		inboundMultiQueueAwsQueue(inboundMultiQueueAwsQueueName, inboundMultiQueueAwsTopicArn),
	})

	dataSourceFor := func(id sdk.AccountObjectIdentifier, withDescribe bool, dependsOn string) *datasourcemodel.NotificationIntegrationsModel {
		return datasourcemodel.NotificationIntegrations("test").
			WithLike(id.Name()).
			WithWithDescribe(withDescribe).
			WithDependsOn(dependsOn)
	}
	emailNoDescribe := dataSourceFor(emailId, false, email.ResourceReference())
	emailDescribe := dataSourceFor(emailId, true, email.ResourceReference())
	webhookDescribe := dataSourceFor(webhookId, true, webhook.ResourceReference())
	awsSnsDescribe := dataSourceFor(awsSnsId, true, awsSns.ResourceReference())
	gcpDescribe := dataSourceFor(gcpId, true, gcp.ResourceReference())
	azureDescribe := dataSourceFor(azureId, true, azure.ResourceReference())
	multiQueueDescribe := dataSourceFor(multiQueueId, true, multiQueue.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: ComposeCheckDestroy(t,
			resources.NotificationIntegrationEmail,
			resources.NotificationIntegrationWebhook,
			resources.NotificationIntegrationOutboundAwsSns,
			resources.NotificationIntegrationInboundGcpPubsub,
			resources.NotificationIntegrationInboundAzureStorageQueue,
			resources.NotificationIntegrationInboundMultiQueue,
		),
		Steps: []resource.TestStep{
			// email with describe (the default)
			{
				Config: config.FromModels(t, email, emailDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(emailDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, emailDescribe.DatasourceReference()).
						HasId(emailId).
						HasEnabled(false).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound).
						HasComment(comment).
						HasDefaultSubject("some subject"),
					assert.Check(resource.TestCheckTypeSetElemAttr(emailDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.allowed_recipients.*", helpers.VerifiedEmail)),
				),
			},
			// email without describe (the toggled-off step)
			{
				Config: config.FromModels(t, email, emailNoDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(emailNoDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, emailNoDescribe.DatasourceReference()).
						HasName(emailId.Name()).
						HasType("EMAIL").
						HasCategory("NOTIFICATION").
						HasEnabled(false).
						HasComment(comment).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound).
						HasCreatedOnNotEmpty(),
					assert.Check(resource.TestCheckResourceAttr(emailNoDescribe.DatasourceReference(), "notification_integrations.0.describe_output.#", "0")),
				),
			},
			// webhook
			{
				Config: config.FromModels(t, webhook, webhookDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(webhookDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, webhookDescribe.DatasourceReference()).
						HasName(webhookId.Name()).
						HasType("WEBHOOK").
						HasEnabled(true).
						HasComment(""),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, webhookDescribe.DatasourceReference()).
						HasId(webhookId).
						HasEnabled(true).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound).
						HasWebhookSecret(secretId).
						HasWebhookBodyTemplate(webhookIntegrationBodyTemplate),
					// The URL can hold a token, so it is not in the output (the headers are not either).
					assert.Check(resource.TestCheckNoResourceAttr(webhookDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.webhook_url")),
					assert.Check(resource.TestCheckNoResourceAttr(webhookDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.webhook_headers.#")),
				),
			},
			// outbound AWS SNS
			{
				Config: config.FromModels(t, awsSns, awsSnsDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(awsSnsDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, awsSnsDescribe.DatasourceReference()).
						HasName(awsSnsId.Name()).
						HasType("QUEUE - AWS_SNS").
						HasEnabled(true).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, awsSnsDescribe.DatasourceReference()).
						HasId(awsSnsId).
						HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
						HasAwsSnsTopicArn(outboundAwsSnsTopicArn).
						HasAwsSnsRoleArn(outboundAwsSnsRoleArn),
				),
			},
			// inbound GCP Pub/Sub
			{
				Config: config.FromModels(t, gcp, gcpDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(gcpDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, gcpDescribe.DatasourceReference()).
						HasName(gcpId.Name()).
						HasType("QUEUE - GCP_PUBSUB").
						HasDirection(sdk.NotificationIntegrationDirectionInbound),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, gcpDescribe.DatasourceReference()).
						HasId(gcpId).
						// DESCRIBE of a GCP Pub/Sub integration has no NOTIFICATION_PROVIDER, so the provider is empty in the union output (the type is in show_output).
						HasNotificationProvider("").
						HasGcpPubsubSubscriptionName(inboundGcpPubsubSubscriptionName),
				),
			},
			// inbound Azure storage queue
			{
				Config: config.FromModels(t, azure, azureDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(azureDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, azureDescribe.DatasourceReference()).
						HasName(azureId.Name()).
						HasType("QUEUE - AZURE_STORAGE_QUEUE").
						HasDirection(sdk.NotificationIntegrationDirectionInbound),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, azureDescribe.DatasourceReference()).
						HasId(azureId).
						HasAzureStorageQueuePrimaryUri(inboundAzureStorageQueuePrimaryUri).
						HasUsePrivatelinkEndpoint(false),
				),
			},
			// inbound multi-queue
			{
				Config: config.FromModels(t, multiQueue, multiQueueDescribe),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(multiQueueDescribe.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, multiQueueDescribe.DatasourceReference()).
						HasName(multiQueueId.Name()).
						HasType("MULTI_QUEUE").
						HasDirection(sdk.NotificationIntegrationDirectionInbound),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, multiQueueDescribe.DatasourceReference()).
						HasId(multiQueueId).
						HasActive(inboundMultiQueueAwsQueueName),
					// The queues are a nested list, which the generated describe builder cannot assert.
					assert.Check(resource.TestCheckResourceAttr(multiQueueDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.queues.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(multiQueueDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.queues.0.name", inboundMultiQueueAwsQueueName)),
					assert.Check(resource.TestCheckResourceAttr(multiQueueDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.queues.0.notification_provider", string(sdk.NotificationIntegrationNotificationProviderAwsSns))),
					assert.Check(resource.TestCheckResourceAttr(multiQueueDescribe.DatasourceReference(), "notification_integrations.0.describe_output.0.queues.0.aws_sns_topic_arn", inboundMultiQueueAwsTopicArn)),
				),
			},
		},
	})
}

// The outbound GCP Pub/Sub integration exists only on a Google Cloud account, so the test uses its profile.
func TestAcc_NotificationIntegrations_OutboundGcpPubsub_GcpAccount(t *testing.T) {
	id := gcpTestClient().Ids.RandomAccountObjectIdentifier()

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Gcp)
	gcp := model.NotificationIntegrationOutboundGcpPubsub("gcp", id.Name(), true, outboundGcpPubsubTopicName)
	dataSource := datasourcemodel.NotificationIntegrations("test").
		WithLike(id.Name()).
		WithDependsOn(gcp.ResourceReference())

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkDestroyOutboundGcpPubsub(t),
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: gcpAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, gcp, dataSource),
				Check: assertThatGcpAccount(t,
					assert.Check(resource.TestCheckResourceAttr(dataSource.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, dataSource.DatasourceReference()).
						HasName(id.Name()).
						HasType("QUEUE - GCP_PUBSUB").
						HasEnabled(true).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, dataSource.DatasourceReference()).
						HasId(id).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound).
						// DESCRIBE of a GCP Pub/Sub integration has no NOTIFICATION_PROVIDER, so the provider is empty in the union output (the type is in show_output).
						HasNotificationProvider("").
						HasGcpPubsubTopicName(outboundGcpPubsubTopicName),
					assert.Check(resource.TestCheckResourceAttrSet(dataSource.DatasourceReference(), "notification_integrations.0.describe_output.0.gcp_pubsub_service_account")),
				),
			},
		},
	})
}

// The outbound Azure Event Grid integration exists only on an Azure account, so the test uses its profile.
func TestAcc_NotificationIntegrations_OutboundAzureEventGrid_AzureAccount(t *testing.T) {
	id := azureTestClient().Ids.RandomAccountObjectIdentifier()

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Azure)
	azure := model.NotificationIntegrationOutboundAzureEventGrid("azure", id.Name(), outboundAzureEventGridTopicEndpoint, outboundAzureEventGridTenantId, true)
	dataSource := datasourcemodel.NotificationIntegrations("test").
		WithLike(id.Name()).
		WithDependsOn(azure.ResourceReference())

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkDestroyOutboundAzureEventGrid(t),
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: azureAccountProviderFactory,
				Config:                   config.FromModels(t, providerModel, azure, dataSource),
				Check: assertThatAzureAccount(t,
					assert.Check(resource.TestCheckResourceAttr(dataSource.DatasourceReference(), "notification_integrations.#", "1")),
					resourceshowoutputassert.NotificationIntegrationsDatasourceShowOutput(t, dataSource.DatasourceReference()).
						HasName(id.Name()).
						HasType("QUEUE - AZURE_EVENT_GRID").
						HasEnabled(true).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound),
					resourceshowoutputassert.NotificationIntegrationsDatasourceDescribeOutput(t, dataSource.DatasourceReference()).
						HasId(id).
						HasDirection(sdk.NotificationIntegrationDirectionOutbound).
						HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureEventGrid).
						HasAzureEventGridTopicEndpoint(outboundAzureEventGridTopicEndpoint),
					assert.Check(resource.TestCheckResourceAttrSet(dataSource.DatasourceReference(), "notification_integrations.0.describe_output.0.azure_consent_url")),
					assert.Check(resource.TestCheckResourceAttrSet(dataSource.DatasourceReference(), "notification_integrations.0.describe_output.0.azure_multi_tenant_app_name")),
				),
			},
		},
	})
}
