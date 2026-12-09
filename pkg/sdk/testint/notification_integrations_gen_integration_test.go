//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"

	bpassert "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// notificationIntegrationCloud is the account that an integration is created on. Some variants exist only on one cloud.
type notificationIntegrationCloud struct {
	client     *sdk.Client
	helper     *helpers.TestClient
	assertThat func(t *testing.T, objectAssert bpassert.InPlaceAssertionVerifier)
}

func TestInt_NotificationIntegrations(t *testing.T) {
	ctx := testContext(t)

	// TODO [SNOW-1017580]: replace with real values
	const (
		gcpPubsubSubscriptionName        = "projects/project-1234/subscriptions/sub2"
		gcpPubsubTopicName               = "projects/project-1234/topics/top2"
		gcpPubsubOtherTopicName          = "projects/project-1234/topics/top3"
		azureStorageQueuePrimaryUri      = "azure://great-bucket/great-path/"
		azureTenantId                    = "00000000-0000-0000-0000-000000000000"
		azureOtherTenantId               = "11111111-1111-1111-1111-111111111111"
		azureEventGridTopicEndpoint      = "https://apim-hello-world.azure-api.net/dev"
		azureEventGridOtherTopicEndpoint = "https://apim-hello-world.azure-api.net/prod"
		awsSnsTopicArn                   = "arn:aws:sns:us-east-2:123456789012:MyTopic"
		awsSnsOtherTopicArn              = "arn:aws:sns:us-east-2:123456789012:MyOtherTopic"
		awsSnsRoleArn                    = "arn:aws:iam::000000000001:/role/test"
		awsSnsOtherRoleArn               = "arn:aws:iam::000000000001:/role/other"
		// Snowflake validates the format of the webhook URL per service. The URL is a fully formed Slack one.
		webhookUrl      = "https://hooks.slack.com/services/T00000000/B00000000/AAAAAAAAAAAAAAAAAAAAAAAA"
		webhookOtherUrl = "https://hooks.slack.com/services/T11111111/B11111111/BBBBBBBBBBBBBBBBBBBBBBBB"
		// Snowflake requires the body template to contain the placeholder SNOWFLAKE_WEBHOOK_MESSAGE.
		webhookBodyTemplate      = `{"text": "SNOWFLAKE_WEBHOOK_MESSAGE"}`
		webhookOtherBodyTemplate = `{"message": "SNOWFLAKE_WEBHOOK_MESSAGE", "channel": "#other"}`
		defaultEmailSubject      = "Snowflake Email Notification"
	)

	defaultCloud := func(t *testing.T) notificationIntegrationCloud {
		t.Helper()
		return notificationIntegrationCloud{client: testClient(t), helper: testClientHelper(), assertThat: assertThatObject}
	}
	azureCloud := func(t *testing.T) notificationIntegrationCloud {
		t.Helper()
		return notificationIntegrationCloud{client: testAzureClient(t), helper: azureTestClientHelper(), assertThat: assertThatObjectAzure}
	}
	gcpCloud := func(t *testing.T) notificationIntegrationCloud {
		t.Helper()
		return notificationIntegrationCloud{client: testGcpClient(t), helper: gcpTestClientHelper(), assertThat: assertThatObjectGcp}
	}

	// assertShow checks the SHOW row that every variant has in common.
	assertShow := func(t *testing.T, c notificationIntegrationCloud, id sdk.AccountObjectIdentifier, notificationType string, direction sdk.NotificationIntegrationDirection, enabled bool, comment string) {
		t.Helper()
		c.assertThat(t, objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasType(notificationType).
			HasCategory("NOTIFICATION").
			HasEnabled(enabled).
			HasComment(comment).
			HasDirection(direction).
			HasCreatedOnNotEmpty())
	}

	createEmail := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateEmailNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateEmail(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createWebhook := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateWebhookNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateWebhook(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createInboundAzureStorageQueue := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateInboundAzureStorageQueueNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateInboundAzureStorageQueue(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createInboundGcpPubsub := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateInboundGcpPubsubNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateInboundGcpPubsub(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createInboundMultiQueue := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateInboundMultiQueueNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateInboundMultiQueue(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createOutboundAwsSns := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateOutboundAwsSnsNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateOutboundAwsSns(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createOutboundAzureEventGrid := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateOutboundAzureEventGridNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateOutboundAzureEventGrid(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}
	createOutboundGcpPubsub := func(t *testing.T, c notificationIntegrationCloud, request *sdk.CreateOutboundGcpPubsubNotificationIntegrationRequest) sdk.AccountObjectIdentifier {
		t.Helper()
		require.NoError(t, c.client.NotificationIntegrations.CreateOutboundGcpPubsub(ctx, request))
		t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, request.GetName()))
		return request.GetName()
	}

	// The shortest valid integration of each variant, for the tests that need one.
	basicEmail := func(t *testing.T) sdk.AccountObjectIdentifier {
		t.Helper()
		c := defaultCloud(t)
		return createEmail(t, c, sdk.NewCreateEmailNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true))
	}
	basicWebhook := func(t *testing.T) sdk.AccountObjectIdentifier {
		t.Helper()
		c := defaultCloud(t)
		return createWebhook(t, c, sdk.NewCreateWebhookNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, webhookUrl))
	}
	basicInboundAzureStorageQueue := func(t *testing.T) sdk.AccountObjectIdentifier {
		t.Helper()
		c := defaultCloud(t)
		return createInboundAzureStorageQueue(t, c, sdk.NewCreateInboundAzureStorageQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, azureStorageQueuePrimaryUri, azureTenantId))
	}
	basicInboundGcpPubsub := func(t *testing.T) sdk.AccountObjectIdentifier {
		t.Helper()
		c := defaultCloud(t)
		return createInboundGcpPubsub(t, c, sdk.NewCreateInboundGcpPubsubNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, gcpPubsubSubscriptionName))
	}
	basicOutboundAwsSns := func(t *testing.T) sdk.AccountObjectIdentifier {
		t.Helper()
		c := defaultCloud(t)
		return createOutboundAwsSns(t, c, sdk.NewCreateOutboundAwsSnsNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, awsSnsTopicArn, awsSnsRoleArn))
	}

	// Queues of a multi-queue integration.
	awsQueue := func(name string) sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest {
		return *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(name).
			WithAwsSnsQueuesParams(*sdk.NewAwsSnsQueuesParamsRequest(awsSnsTopicArn)))
	}
	gcpQueue := func(name string) sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest {
		return *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(name).
			WithGcpPubsubQueuesParams(*sdk.NewGcpPubsubQueuesParamsRequest(gcpPubsubSubscriptionName)))
	}
	azureQueue := func(name string) sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest {
		return *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(name).
			WithAzureStorageQueueQueuesParams(*sdk.NewAzureStorageQueueQueuesParamsRequest(azureStorageQueuePrimaryUri, azureTenantId)))
	}

	// ---- email ----

	t.Run("create notification integration: email basic", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicEmail(t)

		assertShow(t, c, id, "EMAIL", sdk.NotificationIntegrationDirectionOutbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationEmailDetails(t, id).
			HasId(id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasComment("").
			HasNoAllowedRecipients().
			HasNoDefaultRecipients().
			HasDefaultSubject(""))
	})

	t.Run("create notification integration: email all options", func(t *testing.T) {
		c := defaultCloud(t)
		id := createEmail(t, c, sdk.NewCreateEmailNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false).
			WithIfNotExists(true).
			WithAllowedRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
			WithDefaultRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
			WithDefaultSubject("custom subject").
			WithComment("some comment"))

		assertShow(t, c, id, "EMAIL", sdk.NotificationIntegrationDirectionOutbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationEmailDetails(t, id).
			HasEnabled(false).
			HasComment("some comment").
			HasAllowedRecipients(helpers.VerifiedEmail).
			HasDefaultRecipients(helpers.VerifiedEmail).
			HasDefaultSubject("custom subject"))
	})

	t.Run("create notification integration: email with empty allowed recipients", func(t *testing.T) {
		c := defaultCloud(t)
		id := createEmail(t, c, sdk.NewCreateEmailNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true).
			WithAllowedRecipients([]sdk.StringListItemWrapper{}))

		c.assertThat(t, objectassert.NotificationIntegrationEmailDetails(t, id).HasNoAllowedRecipients())
	})

	t.Run("create notification integration: or replace", func(t *testing.T) {
		c := defaultCloud(t)
		id := createEmail(t, c, sdk.NewCreateEmailNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true).WithComment("before"))

		require.NoError(t, c.client.NotificationIntegrations.CreateEmail(ctx, sdk.NewCreateEmailNotificationIntegrationRequest(id, false).
			WithOrReplace(true).
			WithComment("after")))

		assertShow(t, c, id, "EMAIL", sdk.NotificationIntegrationDirectionOutbound, false, "after")
	})

	t.Run("alter notification integration: email set and unset", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicEmail(t)

		require.NoError(t, c.client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationEmailSetRequest().
				WithEnabled(false).
				WithAllowedRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
				WithDefaultRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
				WithDefaultSubject("changed subject").
				WithComment("changed comment"))))

		assertShow(t, c, id, "EMAIL", sdk.NotificationIntegrationDirectionOutbound, false, "changed comment")
		c.assertThat(t, objectassert.NotificationIntegrationEmailDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment").
			HasAllowedRecipients(helpers.VerifiedEmail).
			HasDefaultRecipients(helpers.VerifiedEmail).
			HasDefaultSubject("changed subject"))

		require.NoError(t, c.client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(id).
			WithUnset(*sdk.NewNotificationIntegrationEmailUnsetRequest().
				WithEnabled(true).
				WithAllowedRecipients(true).
				WithDefaultRecipients(true).
				WithDefaultSubject(true).
				WithComment(true))))

		c.assertThat(t, objectassert.NotificationIntegrationEmailDetails(t, id).
			HasEnabled(true).
			HasComment("").
			HasNoAllowedRecipients().
			HasNoDefaultRecipients().
			HasDefaultSubject(defaultEmailSubject))
	})

	// ---- webhook ----

	t.Run("create notification integration: webhook basic", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicWebhook(t)

		assertShow(t, c, id, "WEBHOOK", sdk.NotificationIntegrationDirectionOutbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationWebhookDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasComment("").
			HasWebhookUrl(webhookUrl).
			HasNoWebhookSecret().
			HasWebhookBodyTemplate("").
			HasNoWebhookHeaders())
	})

	t.Run("create notification integration: webhook all options", func(t *testing.T) {
		c := defaultCloud(t)
		secretId := c.helper.Ids.RandomSchemaObjectIdentifier()
		_, secretCleanup := c.helper.Secret.CreateWithGenericString(t, secretId, "test_secret_string")
		t.Cleanup(secretCleanup)

		id := createWebhook(t, c, sdk.NewCreateWebhookNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false, webhookUrl).
			WithIfNotExists(true).
			WithWebhookSecret(secretId).
			WithWebhookBodyTemplate(webhookBodyTemplate).
			// DESCRIBE returns the headers sorted by name, whatever the order of CREATE is
			WithWebhookHeaders([]sdk.WebhookHeaderRequest{
				{Header: "Custom-Header", Value: "custom-value"},
				{Header: "Content-Type", Value: "application/json"},
			}).
			WithComment("slack webhook"))

		assertShow(t, c, id, "WEBHOOK", sdk.NotificationIntegrationDirectionOutbound, false, "slack webhook")
		c.assertThat(t, objectassert.NotificationIntegrationWebhookDetails(t, id).
			HasEnabled(false).
			HasComment("slack webhook").
			HasWebhookUrl(webhookUrl).
			HasWebhookSecret(secretId).
			HasWebhookBodyTemplate(webhookBodyTemplate).
			HasWebhookHeadersWith(
				objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Content-Type").HasValue("application/json"),
				objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Custom-Header").HasValue("custom-value"),
			))
	})

	t.Run("alter notification integration: webhook set and unset", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicWebhook(t)
		secretId := c.helper.Ids.RandomSchemaObjectIdentifier()
		_, secretCleanup := c.helper.Secret.CreateWithGenericString(t, secretId, "test_secret_string")
		t.Cleanup(secretCleanup)

		require.NoError(t, c.client.NotificationIntegrations.AlterWebhook(ctx, sdk.NewAlterWebhookNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationWebhookSetRequest().
				WithEnabled(false).
				WithWebhookUrl(webhookOtherUrl).
				WithWebhookSecret(secretId).
				WithWebhookBodyTemplate(webhookOtherBodyTemplate).
				WithWebhookHeaders([]sdk.WebhookHeaderRequest{
					{Header: "Custom-Header", Value: "custom-value"},
					{Header: "Content-Type", Value: "application/json"},
				}).
				WithComment("changed comment"))))

		c.assertThat(t, objectassert.NotificationIntegrationWebhookDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment").
			HasWebhookUrl(webhookOtherUrl).
			HasWebhookSecret(secretId).
			HasWebhookBodyTemplate(webhookOtherBodyTemplate).
			HasWebhookHeadersWith(
				objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Content-Type").HasValue("application/json"),
				objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Custom-Header").HasValue("custom-value"),
			))

		// WEBHOOK_URL cannot be unset
		require.NoError(t, c.client.NotificationIntegrations.AlterWebhook(ctx, sdk.NewAlterWebhookNotificationIntegrationRequest(id).
			WithUnset(*sdk.NewNotificationIntegrationWebhookUnsetRequest().
				WithEnabled(true).
				WithWebhookSecret(true).
				WithWebhookBodyTemplate(true).
				WithWebhookHeaders(true).
				WithComment(true))))

		c.assertThat(t, objectassert.NotificationIntegrationWebhookDetails(t, id).
			HasEnabled(true).
			HasComment("").
			HasWebhookUrl(webhookOtherUrl).
			HasNoWebhookSecret().
			HasWebhookBodyTemplate("").
			HasNoWebhookHeaders())
	})

	// ---- inbound Azure Storage Queue ----
	// USE_PRIVATELINK_ENDPOINT = TRUE needs a provisioned private link endpoint, which no test account has.

	t.Run("create notification integration: inbound azure storage queue basic", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicInboundAzureStorageQueue(t)

		assertShow(t, c, id, "QUEUE - AZURE_STORAGE_QUEUE", sdk.NotificationIntegrationDirectionInbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationInboundAzureStorageQueueDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionInbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue).
			HasComment("").
			HasAzureStorageQueuePrimaryUri(azureStorageQueuePrimaryUri).
			HasUsePrivatelinkEndpoint(false).
			HasAzureConsentUrlNotEmpty().
			HasAzureMultiTenantAppNameNotEmpty())
	})

	t.Run("create notification integration: inbound azure storage queue all options", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundAzureStorageQueue(t, c, sdk.NewCreateInboundAzureStorageQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false, azureStorageQueuePrimaryUri, azureTenantId).
			WithIfNotExists(true).
			WithComment("some comment"))

		assertShow(t, c, id, "QUEUE - AZURE_STORAGE_QUEUE", sdk.NotificationIntegrationDirectionInbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationInboundAzureStorageQueueDetails(t, id).
			HasEnabled(false).
			HasComment("some comment"))
	})

	t.Run("alter notification integration: inbound azure storage queue set", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicInboundAzureStorageQueue(t)

		require.NoError(t, c.client.NotificationIntegrations.AlterInboundAzureStorageQueue(ctx, sdk.NewAlterInboundAzureStorageQueueNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundAzureStorageQueueSetRequest().
				WithEnabled(false).
				WithAzureTenantId(azureOtherTenantId).
				WithComment(sdk.StringAllowEmpty{Value: "changed comment"}))))

		c.assertThat(t, objectassert.NotificationIntegrationInboundAzureStorageQueueDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment"))

		// UNSET COMMENT and UNSET ENABLED do not change the value of a queue integration, so the comment is set to an empty string
		require.NoError(t, c.client.NotificationIntegrations.AlterInboundAzureStorageQueue(ctx, sdk.NewAlterInboundAzureStorageQueueNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundAzureStorageQueueSetRequest().
				WithEnabled(true).
				WithComment(sdk.StringAllowEmpty{Value: ""}))))

		c.assertThat(t, objectassert.NotificationIntegrationInboundAzureStorageQueueDetails(t, id).
			HasEnabled(true).
			HasComment(""))
	})

	t.Run("describe notification integration: inbound azure storage queue consent url has the tenant", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicInboundAzureStorageQueue(t)

		details, err := c.client.NotificationIntegrations.DescribeInboundAzureStorageQueueDetails(ctx, id)
		require.NoError(t, err)
		require.Contains(t, details.AzureConsentUrl, "/"+azureTenantId+"/")

		require.NoError(t, c.client.NotificationIntegrations.AlterInboundAzureStorageQueue(ctx, sdk.NewAlterInboundAzureStorageQueueNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundAzureStorageQueueSetRequest().WithAzureTenantId(azureOtherTenantId))))

		details, err = c.client.NotificationIntegrations.DescribeInboundAzureStorageQueueDetails(ctx, id)
		require.NoError(t, err)
		require.Contains(t, details.AzureConsentUrl, "/"+azureOtherTenantId+"/")
	})

	// ---- inbound GCP Pub/Sub ----

	t.Run("create notification integration: inbound gcp pubsub basic", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicInboundGcpPubsub(t)

		assertShow(t, c, id, "QUEUE - GCP_PUBSUB", sdk.NotificationIntegrationDirectionInbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationInboundGcpPubsubDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionInbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderGcpPubsub).
			HasComment("").
			HasGcpPubsubSubscriptionName(gcpPubsubSubscriptionName).
			HasGcpPubsubServiceAccountNotEmpty())
	})

	t.Run("create notification integration: inbound gcp pubsub all options", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundGcpPubsub(t, c, sdk.NewCreateInboundGcpPubsubNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false, gcpPubsubSubscriptionName).
			WithIfNotExists(true).
			WithComment("some comment"))

		assertShow(t, c, id, "QUEUE - GCP_PUBSUB", sdk.NotificationIntegrationDirectionInbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationInboundGcpPubsubDetails(t, id).
			HasEnabled(false).
			HasComment("some comment"))
	})

	t.Run("alter notification integration: inbound gcp pubsub set", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicInboundGcpPubsub(t)

		require.NoError(t, c.client.NotificationIntegrations.AlterInboundGcpPubsub(ctx, sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundGcpPubsubSetRequest().
				WithEnabled(false).
				WithComment(sdk.StringAllowEmpty{Value: "changed comment"}))))

		c.assertThat(t, objectassert.NotificationIntegrationInboundGcpPubsubDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment"))

		require.NoError(t, c.client.NotificationIntegrations.AlterInboundGcpPubsub(ctx, sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundGcpPubsubSetRequest().
				WithEnabled(true).
				WithComment(sdk.StringAllowEmpty{Value: ""}))))

		c.assertThat(t, objectassert.NotificationIntegrationInboundGcpPubsubDetails(t, id).
			HasEnabled(true).
			HasComment(""))
	})

	// ---- inbound multi queue ----
	// DESCRIBE returns the queues in an order that is not the one of CREATE, so the queues are compared only for a single queue.

	t.Run("create notification integration: inbound multi queue basic", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true,
			[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue("q_aws")}, "q_aws"))

		assertShow(t, c, id, "MULTI_QUEUE", sdk.NotificationIntegrationDirectionInbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionInbound).
			HasComment("").
			HasActive("q_aws").
			HasQueuesWith(objectassert.NewNotificationIntegrationQueueDetailsAssert().
				HasName("q_aws").
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
				HasAwsSnsTopicArn(awsSnsTopicArn)))
	})

	t.Run("create notification integration: inbound multi queue with a gcp queue", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true,
			[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{gcpQueue("q_gcp")}, "q_gcp"))

		c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
			HasActive("q_gcp").
			HasQueuesWith(objectassert.NewNotificationIntegrationQueueDetailsAssert().
				HasName("q_gcp").
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderGcpPubsub).
				HasGcpPubsubSubscriptionName(gcpPubsubSubscriptionName).
				HasGcpPubsubServiceAccountNotEmpty()))
	})

	t.Run("create notification integration: inbound multi queue with an azure queue", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true,
			[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{azureQueue("q_azure")}, "q_azure"))

		c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
			HasActive("q_azure").
			HasQueuesWith(objectassert.NewNotificationIntegrationQueueDetailsAssert().
				HasName("q_azure").
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue).
				HasAzureStorageQueuePrimaryUri(azureStorageQueuePrimaryUri).
				HasAzureTenantId(azureTenantId).
				HasUsePrivatelinkEndpoint(false).
				HasAzureConsentUrlNotEmpty().
				HasAzureMultiTenantAppNameNotEmpty()))
	})

	t.Run("create notification integration: inbound multi queue all options", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false,
			[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{azureQueue("q_azure"), gcpQueue("q_gcp")}, "q_gcp").
			WithIfNotExists(true).
			WithComment("some comment"))

		assertShow(t, c, id, "MULTI_QUEUE", sdk.NotificationIntegrationDirectionInbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
			HasEnabled(false).
			HasComment("some comment").
			HasActive("q_gcp").
			HasQueuesWith(
				objectassert.NewNotificationIntegrationQueueDetailsAssert().HasNameNotEmpty(),
				objectassert.NewNotificationIntegrationQueueDetailsAssert().HasNameNotEmpty(),
			))
	})

	t.Run("alter notification integration: inbound multi queue set", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true,
			[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue("q_aws"), gcpQueue("q_gcp")}, "q_aws"))

		require.NoError(t, c.client.NotificationIntegrations.AlterInboundMultiQueue(ctx, sdk.NewAlterInboundMultiQueueNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundMultiQueueSetRequest().
				WithActive("q_gcp").
				WithEnabled(false).
				WithComment(sdk.StringAllowEmpty{Value: "changed comment"}))))

		c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
			HasActive("q_gcp").
			HasEnabled(false).
			HasComment("changed comment"))

		// every SET has to contain ACTIVE
		require.NoError(t, c.client.NotificationIntegrations.AlterInboundMultiQueue(ctx, sdk.NewAlterInboundMultiQueueNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationInboundMultiQueueSetRequest().
				WithActive("q_gcp").
				WithEnabled(true).
				WithComment(sdk.StringAllowEmpty{Value: ""}))))

		c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).
			HasActive("q_gcp").
			HasEnabled(true).
			HasComment(""))
	})

	// ---- outbound AWS SNS ----

	t.Run("create notification integration: outbound aws sns basic", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicOutboundAwsSns(t)

		assertShow(t, c, id, "QUEUE - AWS_SNS", sdk.NotificationIntegrationDirectionOutbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
			HasComment("").
			HasAwsSnsTopicArn(awsSnsTopicArn).
			HasAwsSnsRoleArn(awsSnsRoleArn).
			HasAwsSnsIamUserArnNotEmpty().
			HasAwsSnsExternalIdNotEmpty())
	})

	t.Run("create notification integration: outbound aws sns all options", func(t *testing.T) {
		c := defaultCloud(t)
		id := createOutboundAwsSns(t, c, sdk.NewCreateOutboundAwsSnsNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false, awsSnsTopicArn, awsSnsRoleArn).
			WithIfNotExists(true).
			WithComment("some comment"))

		assertShow(t, c, id, "QUEUE - AWS_SNS", sdk.NotificationIntegrationDirectionOutbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
			HasEnabled(false).
			HasComment("some comment"))
	})

	t.Run("alter notification integration: outbound aws sns set", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicOutboundAwsSns(t)

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundAwsSns(ctx, sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundAwsSnsSetRequest().
				WithEnabled(false).
				WithAwsSnsTopicArn(awsSnsOtherTopicArn).
				WithAwsSnsRoleArn(awsSnsOtherRoleArn).
				WithComment(sdk.StringAllowEmpty{Value: "changed comment"}))))

		c.assertThat(t, objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment").
			HasAwsSnsTopicArn(awsSnsOtherTopicArn).
			HasAwsSnsRoleArn(awsSnsOtherRoleArn))

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundAwsSns(ctx, sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundAwsSnsSetRequest().
				WithEnabled(true).
				WithComment(sdk.StringAllowEmpty{Value: ""}))))

		c.assertThat(t, objectassert.NotificationIntegrationOutboundAwsSnsDetails(t, id).
			HasEnabled(true).
			HasComment(""))
	})

	// ---- outbound Azure Event Grid (Azure account) ----

	t.Run("create notification integration: outbound azure event grid basic", func(t *testing.T) {
		c := azureCloud(t)
		id := createOutboundAzureEventGrid(t, c, sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, azureEventGridTopicEndpoint, azureTenantId))

		assertShow(t, c, id, "QUEUE - AZURE_EVENT_GRID", sdk.NotificationIntegrationDirectionOutbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationOutboundAzureEventGridDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAzureEventGrid).
			HasComment("").
			HasAzureEventGridTopicEndpoint(azureEventGridTopicEndpoint).
			HasAzureConsentUrlNotEmpty().
			HasAzureMultiTenantAppNameNotEmpty())
	})

	t.Run("create notification integration: outbound azure event grid all options", func(t *testing.T) {
		c := azureCloud(t)
		id := createOutboundAzureEventGrid(t, c, sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false, azureEventGridTopicEndpoint, azureTenantId).
			WithIfNotExists(true).
			WithComment("some comment"))

		assertShow(t, c, id, "QUEUE - AZURE_EVENT_GRID", sdk.NotificationIntegrationDirectionOutbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationOutboundAzureEventGridDetails(t, id).
			HasEnabled(false).
			HasComment("some comment"))
	})

	t.Run("alter notification integration: outbound azure event grid set", func(t *testing.T) {
		c := azureCloud(t)
		id := createOutboundAzureEventGrid(t, c, sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, azureEventGridTopicEndpoint, azureTenantId))

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundAzureEventGrid(ctx, sdk.NewAlterOutboundAzureEventGridNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundAzureEventGridSetRequest().
				WithEnabled(false).
				WithAzureEventGridTopicEndpoint(azureEventGridOtherTopicEndpoint).
				WithAzureTenantId(azureOtherTenantId).
				WithComment(sdk.StringAllowEmpty{Value: "changed comment"}))))

		c.assertThat(t, objectassert.NotificationIntegrationOutboundAzureEventGridDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment").
			HasAzureEventGridTopicEndpoint(azureEventGridOtherTopicEndpoint))

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundAzureEventGrid(ctx, sdk.NewAlterOutboundAzureEventGridNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundAzureEventGridSetRequest().
				WithEnabled(true).
				WithComment(sdk.StringAllowEmpty{Value: ""}))))

		c.assertThat(t, objectassert.NotificationIntegrationOutboundAzureEventGridDetails(t, id).
			HasEnabled(true).
			HasComment(""))
	})

	t.Run("describe notification integration: outbound azure event grid consent url has the tenant", func(t *testing.T) {
		c := azureCloud(t)
		id := createOutboundAzureEventGrid(t, c, sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, azureEventGridTopicEndpoint, azureTenantId))

		details, err := c.client.NotificationIntegrations.DescribeOutboundAzureEventGridDetails(ctx, id)
		require.NoError(t, err)
		require.Contains(t, details.AzureConsentUrl, "/"+azureTenantId+"/")
		tenantId, err := sdk.ParseNotificationIntegrationAzureTenantIdFromConsentUrl(details.AzureConsentUrl)
		require.NoError(t, err)
		require.Equal(t, azureTenantId, tenantId)

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundAzureEventGrid(ctx, sdk.NewAlterOutboundAzureEventGridNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundAzureEventGridSetRequest().WithAzureTenantId(azureOtherTenantId))))

		details, err = c.client.NotificationIntegrations.DescribeOutboundAzureEventGridDetails(ctx, id)
		require.NoError(t, err)
		tenantId, err = sdk.ParseNotificationIntegrationAzureTenantIdFromConsentUrl(details.AzureConsentUrl)
		require.NoError(t, err)
		require.Equal(t, azureOtherTenantId, tenantId)
	})

	// ---- outbound GCP Pub/Sub (Google Cloud account) ----

	t.Run("create notification integration: outbound gcp pubsub basic", func(t *testing.T) {
		c := gcpCloud(t)
		id := createOutboundGcpPubsub(t, c, sdk.NewCreateOutboundGcpPubsubNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, gcpPubsubTopicName))

		assertShow(t, c, id, "QUEUE - GCP_PUBSUB", sdk.NotificationIntegrationDirectionOutbound, true, "")
		c.assertThat(t, objectassert.NotificationIntegrationOutboundGcpPubsubDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderGcpPubsub).
			HasComment("").
			HasGcpPubsubTopicName(gcpPubsubTopicName).
			HasGcpPubsubServiceAccountNotEmpty())
	})

	t.Run("create notification integration: outbound gcp pubsub all options", func(t *testing.T) {
		c := gcpCloud(t)
		id := createOutboundGcpPubsub(t, c, sdk.NewCreateOutboundGcpPubsubNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), false, gcpPubsubTopicName).
			WithIfNotExists(true).
			WithComment("some comment"))

		assertShow(t, c, id, "QUEUE - GCP_PUBSUB", sdk.NotificationIntegrationDirectionOutbound, false, "some comment")
		c.assertThat(t, objectassert.NotificationIntegrationOutboundGcpPubsubDetails(t, id).
			HasEnabled(false).
			HasComment("some comment"))
	})

	t.Run("alter notification integration: outbound gcp pubsub set", func(t *testing.T) {
		c := gcpCloud(t)
		id := createOutboundGcpPubsub(t, c, sdk.NewCreateOutboundGcpPubsubNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, gcpPubsubTopicName))

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundGcpPubsub(ctx, sdk.NewAlterOutboundGcpPubsubNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundGcpPubsubSetRequest().
				WithEnabled(false).
				WithGcpPubsubTopicName(gcpPubsubOtherTopicName).
				WithComment(sdk.StringAllowEmpty{Value: "changed comment"}))))

		c.assertThat(t, objectassert.NotificationIntegrationOutboundGcpPubsubDetails(t, id).
			HasEnabled(false).
			HasComment("changed comment").
			HasGcpPubsubTopicName(gcpPubsubOtherTopicName))

		require.NoError(t, c.client.NotificationIntegrations.AlterOutboundGcpPubsub(ctx, sdk.NewAlterOutboundGcpPubsubNotificationIntegrationRequest(id).
			WithSet(*sdk.NewNotificationIntegrationOutboundGcpPubsubSetRequest().
				WithEnabled(true).
				WithComment(sdk.StringAllowEmpty{Value: ""}))))

		c.assertThat(t, objectassert.NotificationIntegrationOutboundGcpPubsubDetails(t, id).
			HasEnabled(true).
			HasComment(""))
	})

	// ---- variants cannot be converted ----
	// Snowflake fixes the type, the direction, and the notification provider at creation, so every combination is its own variant.

	t.Run("alter notification integration: variants cannot be converted", func(t *testing.T) {
		c := defaultCloud(t)

		multiQueueId := func(t *testing.T) sdk.AccountObjectIdentifier {
			t.Helper()
			return createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true,
				[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue("q_aws")}, "q_aws"))
		}

		testCases := []struct {
			name            string
			create          func(t *testing.T) sdk.AccountObjectIdentifier
			set             string
			invalidProp     string
			assertUnchanged func(t *testing.T, id sdk.AccountObjectIdentifier)
		}{
			{
				name:        "email to webhook type",
				create:      basicEmail,
				set:         "TYPE = WEBHOOK",
				invalidProp: "TYPE",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "EMAIL", sdk.NotificationIntegrationDirectionOutbound, true, "")
				},
			},
			{
				name:        "email to webhook url",
				create:      basicEmail,
				set:         "WEBHOOK_URL = '" + webhookUrl + "'",
				invalidProp: "WEBHOOK_URL",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "EMAIL", sdk.NotificationIntegrationDirectionOutbound, true, "")
				},
			},
			{
				name:        "webhook to queue type",
				create:      basicWebhook,
				set:         "TYPE = QUEUE",
				invalidProp: "TYPE",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "WEBHOOK", sdk.NotificationIntegrationDirectionOutbound, true, "")
				},
			},
			{
				name:        "inbound gcp to outbound direction",
				create:      basicInboundGcpPubsub,
				set:         "DIRECTION = OUTBOUND",
				invalidProp: "DIRECTION",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "QUEUE - GCP_PUBSUB", sdk.NotificationIntegrationDirectionInbound, true, "")
				},
			},
			{
				name:        "inbound gcp to aws sns provider",
				create:      basicInboundGcpPubsub,
				set:         "NOTIFICATION_PROVIDER = AWS_SNS",
				invalidProp: "NOTIFICATION_PROVIDER",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "QUEUE - GCP_PUBSUB", sdk.NotificationIntegrationDirectionInbound, true, "")
				},
			},
			{
				name:        "outbound aws sns to inbound direction",
				create:      basicOutboundAwsSns,
				set:         "DIRECTION = INBOUND",
				invalidProp: "DIRECTION",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "QUEUE - AWS_SNS", sdk.NotificationIntegrationDirectionOutbound, true, "")
				},
			},
			{
				name:        "inbound azure to gcp provider",
				create:      basicInboundAzureStorageQueue,
				set:         "NOTIFICATION_PROVIDER = GCP_PUBSUB",
				invalidProp: "NOTIFICATION_PROVIDER",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					assertShow(t, c, id, "QUEUE - AZURE_STORAGE_QUEUE", sdk.NotificationIntegrationDirectionInbound, true, "")
				},
			},
			{
				name:        "multi queue to queue type",
				create:      multiQueueId,
				set:         "ACTIVE = 'q_aws' TYPE = QUEUE",
				invalidProp: "TYPE",
				assertUnchanged: func(t *testing.T, id sdk.AccountObjectIdentifier) {
					t.Helper()
					c.assertThat(t, objectassert.NotificationIntegrationInboundMultiQueueDetails(t, id).HasActive("q_aws"))
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				id := tc.create(t)

				_, err := c.client.ExecUnsafe(ctx, "ALTER NOTIFICATION INTEGRATION "+id.FullyQualifiedName()+" SET "+tc.set)
				require.ErrorContains(t, err, "invalid property '"+tc.invalidProp+"'")

				tc.assertUnchanged(t, id)
			})
		}
	})

	// ---- direction in create ----
	// The documentation lists DIRECTION in CREATE only for the multi-queue and the outbound variants. This is what Snowflake does with the
	// clause for every variant: an empty outcome means the statement succeeds and the integration has the wanted direction, and any other
	// is the part of the error that Snowflake returns. The inbound GCP variant accepts DIRECTION = INBOUND although the documentation does not list it.

	t.Run("create notification integration: direction clause per variant", func(t *testing.T) {
		const (
			invalidDirection   = "invalid property 'DIRECTION'"
			missingDirection   = "Missing option(s): DIRECTION"
			noDirectionClause  = ""
			inboundDirection   = "DIRECTION = INBOUND"
			outboundDirection  = "DIRECTION = OUTBOUND"
			gcpTopicCombo      = "invalid property combination 'DIRECTION'='INBOUND' and 'GCP_PUBSUB_TOPIC_NAME'"
			gcpMissingTopic    = "Missing option(s): GCP_PUBSUB_TOPIC_NAME"
			multiQueueOutbound = "OUTBOUND not supported"
			awsInboundRoleArn  = "invalid value 'arn:aws:iam::000000000001:/role/test' for property 'AWS_SNS_ROLE_ARN'"
			azureGridInbound   = "Property DIRECTION with value INBOUND is not supported"
		)

		testCases := []struct {
			variant string
			cloud   func(t *testing.T) notificationIntegrationCloud
			// sql has the integration name as its first verb and the DIRECTION clause (or nothing) as its second.
			sql           string
			wantType      string
			wantDirection sdk.NotificationIntegrationDirection
			// outcomes is the error text of each clause, or an empty text when the clause is accepted.
			outcomes map[string]string
		}{
			{
				variant:       "email",
				cloud:         defaultCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s TYPE = EMAIL ENABLED = TRUE %s",
				wantType:      "EMAIL",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
				outcomes:      map[string]string{noDirectionClause: "", inboundDirection: invalidDirection, outboundDirection: invalidDirection},
			},
			{
				variant:       "webhook",
				cloud:         defaultCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s TYPE = WEBHOOK ENABLED = TRUE WEBHOOK_URL = '" + webhookUrl + "' %s",
				wantType:      "WEBHOOK",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
				outcomes:      map[string]string{noDirectionClause: "", inboundDirection: invalidDirection, outboundDirection: invalidDirection},
			},
			{
				variant:       "inbound azure storage queue",
				cloud:         defaultCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE %s NOTIFICATION_PROVIDER = AZURE_STORAGE_QUEUE AZURE_STORAGE_QUEUE_PRIMARY_URI = '" + azureStorageQueuePrimaryUri + "' AZURE_TENANT_ID = '" + azureTenantId + "'",
				wantType:      "QUEUE - AZURE_STORAGE_QUEUE",
				wantDirection: sdk.NotificationIntegrationDirectionInbound,
				outcomes:      map[string]string{noDirectionClause: "", inboundDirection: invalidDirection, outboundDirection: invalidDirection},
			},
			{
				variant:       "inbound gcp pubsub",
				cloud:         gcpCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE %s NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '" + gcpPubsubSubscriptionName + "'",
				wantType:      "QUEUE - GCP_PUBSUB",
				wantDirection: sdk.NotificationIntegrationDirectionInbound,
				outcomes:      map[string]string{noDirectionClause: "", inboundDirection: "", outboundDirection: gcpMissingTopic},
			},
			{
				variant:       "inbound multi queue",
				cloud:         defaultCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = MULTI_QUEUE %s QUEUES = ((NAME = 'q_aws' NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '" + awsSnsTopicArn + "')) ACTIVE = 'q_aws'",
				wantType:      "MULTI_QUEUE",
				wantDirection: sdk.NotificationIntegrationDirectionInbound,
				outcomes:      map[string]string{noDirectionClause: missingDirection, inboundDirection: "", outboundDirection: multiQueueOutbound},
			},
			{
				variant:       "outbound aws sns",
				cloud:         defaultCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE %s NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '" + awsSnsTopicArn + "' AWS_SNS_ROLE_ARN = '" + awsSnsRoleArn + "'",
				wantType:      "QUEUE - AWS_SNS",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
				outcomes:      map[string]string{noDirectionClause: missingDirection, inboundDirection: awsInboundRoleArn, outboundDirection: ""},
			},
			{
				variant:       "outbound azure event grid",
				cloud:         azureCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE %s NOTIFICATION_PROVIDER = AZURE_EVENT_GRID AZURE_EVENT_GRID_TOPIC_ENDPOINT = '" + azureEventGridTopicEndpoint + "' AZURE_TENANT_ID = '" + azureTenantId + "'",
				wantType:      "QUEUE - AZURE_EVENT_GRID",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
				outcomes:      map[string]string{noDirectionClause: missingDirection, inboundDirection: azureGridInbound, outboundDirection: ""},
			},
			{
				variant:       "outbound gcp pubsub",
				cloud:         gcpCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE %s NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_TOPIC_NAME = '" + gcpPubsubTopicName + "'",
				wantType:      "QUEUE - GCP_PUBSUB",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
				outcomes:      map[string]string{noDirectionClause: gcpTopicCombo, inboundDirection: gcpTopicCombo, outboundDirection: ""},
			},
		}

		for _, tc := range testCases {
			for _, clause := range []string{noDirectionClause, inboundDirection, outboundDirection} {
				name := tc.variant + ": " + clause
				if clause == noDirectionClause {
					name = tc.variant + ": no direction"
				}
				t.Run(name, func(t *testing.T) {
					c := tc.cloud(t)
					id := c.helper.Ids.RandomAccountObjectIdentifier()
					t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, id))

					_, err := c.client.ExecUnsafe(ctx, fmt.Sprintf(tc.sql, id.FullyQualifiedName(), clause))
					if outcome := tc.outcomes[clause]; outcome == "" {
						require.NoError(t, err)
						assertShow(t, c, id, tc.wantType, tc.wantDirection, true, "")
					} else {
						require.ErrorContains(t, err, outcome)
					}
				})
			}
		}
	})

	// The errors above come from the direction together with the other options of the variant. Changing those options shows what is really wrong.
	t.Run("create notification integration: direction clause with the other options changed", func(t *testing.T) {
		testCases := []struct {
			name  string
			cloud func(t *testing.T) notificationIntegrationCloud
			sql   string
			// wantType, wantDirection are set when the statement is accepted. outcome is the error text of a rejected one.
			wantType      string
			wantDirection sdk.NotificationIntegrationDirection
			outcome       string
		}{
			{
				// An inbound queue with the AWS SNS provider exists without the role arn. Its DESCRIBE has only the topic arn.
				name:          "AWS_SNS with DIRECTION = INBOUND and no role arn is accepted",
				cloud:         defaultCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE DIRECTION = INBOUND NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '" + awsSnsTopicArn + "'",
				wantType:      "QUEUE - AWS_SNS",
				wantDirection: sdk.NotificationIntegrationDirectionInbound,
			},
			{
				// The subscription is the inbound option, so adding the topic is not enough.
				name:    "GCP_PUBSUB with DIRECTION = OUTBOUND, the subscription and the topic is rejected",
				cloud:   gcpCloud,
				sql:     "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '" + gcpPubsubSubscriptionName + "' GCP_PUBSUB_TOPIC_NAME = '" + gcpPubsubTopicName + "'",
				outcome: "invalid property combination 'DIRECTION'='OUTBOUND' and 'GCP_PUBSUB_SUBSCRIPTION_NAME'",
			},
			{
				name:          "GCP_PUBSUB with DIRECTION = OUTBOUND and the topic is accepted",
				cloud:         gcpCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_TOPIC_NAME = '" + gcpPubsubTopicName + "'",
				wantType:      "QUEUE - GCP_PUBSUB",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
			},
			{
				name:          "AZURE_EVENT_GRID with DIRECTION = OUTBOUND is accepted",
				cloud:         azureCloud,
				sql:           "CREATE NOTIFICATION INTEGRATION %s ENABLED = TRUE TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = AZURE_EVENT_GRID AZURE_EVENT_GRID_TOPIC_ENDPOINT = '" + azureEventGridTopicEndpoint + "' AZURE_TENANT_ID = '" + azureTenantId + "'",
				wantType:      "QUEUE - AZURE_EVENT_GRID",
				wantDirection: sdk.NotificationIntegrationDirectionOutbound,
			},
		}
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				c := tc.cloud(t)
				id := c.helper.Ids.RandomAccountObjectIdentifier()
				t.Cleanup(c.helper.NotificationIntegration.DropFunc(t, id))

				_, err := c.client.ExecUnsafe(ctx, fmt.Sprintf(tc.sql, id.FullyQualifiedName()))
				if tc.outcome != "" {
					require.ErrorContains(t, err, tc.outcome)
					return
				}
				require.NoError(t, err)
				assertShow(t, c, id, tc.wantType, tc.wantDirection, true, "")
			})
		}
	})

	// ---- alter, drop ----

	t.Run("alter notification integration: non-existing", func(t *testing.T) {
		c := defaultCloud(t)

		err := c.client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(NonExistingAccountObjectIdentifier).
			WithSet(*sdk.NewNotificationIntegrationEmailSetRequest().WithEnabled(true)))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter notification integration: non-existing with if exists option", func(t *testing.T) {
		c := defaultCloud(t)

		err := c.client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(NonExistingAccountObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewNotificationIntegrationEmailSetRequest().WithEnabled(true)))
		require.NoError(t, err)
	})

	t.Run("drop notification integration: existing", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicEmail(t)

		require.NoError(t, c.client.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(id)))

		_, err := c.client.NotificationIntegrations.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop notification integration: non-existing", func(t *testing.T) {
		c := defaultCloud(t)

		err := c.client.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(NonExistingAccountObjectIdentifier))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop notification integration: non-existing with if exists option", func(t *testing.T) {
		c := defaultCloud(t)

		err := c.client.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(NonExistingAccountObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	// ---- show ----

	t.Run("show notification integration: default", func(t *testing.T) {
		c := defaultCloud(t)
		email := basicEmail(t)
		webhook := basicWebhook(t)
		inboundAzure := basicInboundAzureStorageQueue(t)
		inboundGcp := basicInboundGcpPubsub(t)
		outboundAws := basicOutboundAwsSns(t)

		returnedIntegrations, err := c.client.NotificationIntegrations.Show(ctx, sdk.NewShowNotificationIntegrationRequest())
		require.NoError(t, err)

		returnedIds := collections.Map(returnedIntegrations, func(integration sdk.NotificationIntegration) sdk.AccountObjectIdentifier { return integration.ID() })
		assert.Contains(t, returnedIds, email)
		assert.Contains(t, returnedIds, webhook)
		assert.Contains(t, returnedIds, inboundAzure)
		assert.Contains(t, returnedIds, inboundGcp)
		assert.Contains(t, returnedIds, outboundAws)
	})

	t.Run("show notification integration: with like option", func(t *testing.T) {
		c := defaultCloud(t)
		email := basicEmail(t)
		webhook := basicWebhook(t)

		returnedIntegrations, err := c.client.NotificationIntegrations.Show(ctx, sdk.NewShowNotificationIntegrationRequest().WithLike(sdk.Like{Pattern: sdk.Pointer(email.Name())}))
		require.NoError(t, err)

		returnedIds := collections.Map(returnedIntegrations, func(integration sdk.NotificationIntegration) sdk.AccountObjectIdentifier { return integration.ID() })
		assert.Contains(t, returnedIds, email)
		assert.NotContains(t, returnedIds, webhook)
	})

	t.Run("show notification integration: non-existing by id", func(t *testing.T) {
		c := defaultCloud(t)

		_, err := c.client.NotificationIntegrations.ShowByID(ctx, NonExistingAccountObjectIdentifier)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	// ---- describe ----

	t.Run("describe notification integration: raw properties", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicEmail(t)

		properties, err := c.client.NotificationIntegrations.Describe(ctx, id)
		require.NoError(t, err)

		for _, name := range []string{"ENABLED", "DIRECTION", "COMMENT"} {
			_, err := collections.FindFirst(properties, func(property sdk.NotificationIntegrationProperty) bool { return property.Property == name })
			require.NoError(t, err, "property %s", name)
		}
	})

	t.Run("describe notification integration: union details", func(t *testing.T) {
		c := defaultCloud(t)
		id := basicOutboundAwsSns(t)

		c.assertThat(t, objectassert.NotificationIntegrationDetails(t, id).
			HasId(id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
			HasAwsSnsTopicArn(awsSnsTopicArn).
			HasAwsSnsRoleArn(awsSnsRoleArn).
			HasNoAllowedRecipients().
			HasNoWebhookHeaders())
	})

	t.Run("describe notification integration: union details of an email", func(t *testing.T) {
		c := defaultCloud(t)
		id := createEmail(t, c, sdk.NewCreateEmailNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true).
			WithAllowedRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
			WithDefaultRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
			WithDefaultSubject("custom subject"))

		c.assertThat(t, objectassert.NotificationIntegrationDetails(t, id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasAllowedRecipients(helpers.VerifiedEmail).
			HasDefaultRecipients(helpers.VerifiedEmail).
			HasDefaultSubject("custom subject").
			HasNoWebhookHeaders().
			HasNoQueues())
	})

	t.Run("describe notification integration: union details of a webhook", func(t *testing.T) {
		c := defaultCloud(t)
		secretId := c.helper.Ids.RandomSchemaObjectIdentifier()
		_, secretCleanup := c.helper.Secret.CreateWithGenericString(t, secretId, "test_secret_string")
		t.Cleanup(secretCleanup)
		id := createWebhook(t, c, sdk.NewCreateWebhookNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true, webhookUrl).
			WithWebhookSecret(secretId).
			WithWebhookBodyTemplate(webhookBodyTemplate).
			WithWebhookHeaders([]sdk.WebhookHeaderRequest{{Header: "Content-Type", Value: "application/json"}}))

		c.assertThat(t, objectassert.NotificationIntegrationDetails(t, id).
			HasWebhookUrl(webhookUrl).
			HasWebhookSecret(secretId).
			HasWebhookBodyTemplate(webhookBodyTemplate).
			HasWebhookHeadersWith(objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Content-Type").HasValue("application/json")).
			HasNoAllowedRecipients().
			HasNoQueues())
	})

	t.Run("describe notification integration: union details of a multi queue", func(t *testing.T) {
		c := defaultCloud(t)
		id := createInboundMultiQueue(t, c, sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(c.helper.Ids.RandomAccountObjectIdentifier(), true,
			[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{awsQueue("q_aws")}, "q_aws"))

		c.assertThat(t, objectassert.NotificationIntegrationDetails(t, id).
			HasDirection(sdk.NotificationIntegrationDirectionInbound).
			HasActive("q_aws").
			HasQueuesWith(objectassert.NewNotificationIntegrationQueueDetailsAssert().
				HasName("q_aws").
				HasNotificationProvider(sdk.NotificationIntegrationNotificationProviderAwsSns).
				HasAwsSnsTopicArn(awsSnsTopicArn)).
			HasNoWebhookHeaders())
	})

	t.Run("describe notification integration: non-existing", func(t *testing.T) {
		c := defaultCloud(t)

		_, err := c.client.NotificationIntegrations.Describe(ctx, NonExistingAccountObjectIdentifier)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)

		_, err = c.client.NotificationIntegrations.DescribeDetails(ctx, NonExistingAccountObjectIdentifier)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})
}
