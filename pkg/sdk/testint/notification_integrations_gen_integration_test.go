//go:build non_account_level_tests

package testint

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type notificationIntegrationCreateRequest struct {
	id     sdk.AccountObjectIdentifier
	create func(ctx context.Context) error
	// client is the client of the account the integration is created on. Nil is the default account.
	client *sdk.Client
}

func TestInt_NotificationIntegrations(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// TODO [SNOW-1017580]: replace with real values
	const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"
	const gcpPubsubTopicName = "projects/project-1234/topics/top2"
	const gcpPubsubOtherTopicName = "projects/project-1234/topics/top3"
	const azureStorageQueuePrimaryUri = "azure://great-bucket/great-path/"
	const azureTenantId = "00000000-0000-0000-0000-000000000000"
	const azureEventGridTopicEndpoint = "https://apim-hello-world.azure-api.net/dev"
	const azureEventGridOtherTopicEndpoint = "https://apim-hello-world.azure-api.net/prod"
	const azureOtherTenantId = "11111111-1111-1111-1111-111111111111"
	const awsSnsTopicArn = "arn:aws:sns:us-east-2:123456789012:MyTopic"
	const awsSnsOtherTopicArn = "arn:aws:sns:us-east-2:123456789012:MyOtherTopic"
	const awsSnsRoleArn = "arn:aws:iam::000000000001:/role/test"
	const awsSnsOtherRoleArn = "arn:aws:iam::000000000001:/role/other"
	// Slack-format webhook URLs (Snowflake validates URL format per provider).
	// Last path segment is normally a per-channel token; for tests we use a
	// fully-formed URL that does not depend on Snowflake secret substitution.
	const webhookUrl = "https://hooks.slack.com/services/T00000000/B00000000/AAAAAAAAAAAAAAAAAAAAAAAA"
	const webhookOtherUrl = "https://hooks.slack.com/services/T11111111/B11111111/BBBBBBBBBBBBBBBBBBBBBBBB"
	// Snowflake requires the body template to contain the literal placeholder
	// SNOWFLAKE_WEBHOOK_MESSAGE somewhere in the string.
	const webhookBodyTemplate = `{"text": "SNOWFLAKE_WEBHOOK_MESSAGE"}`
	const webhookOtherBodyTemplate = `{"message": "SNOWFLAKE_WEBHOOK_MESSAGE", "channel": "#other"}`

	assertNotificationIntegration := func(t *testing.T, s *sdk.NotificationIntegration, name sdk.AccountObjectIdentifier, notificationType string, comment string) {
		t.Helper()
		assert.Equal(t, name.Name(), s.Name)
		assert.True(t, s.Enabled)
		assert.Equal(t, notificationType, s.Type)
		assert.Equal(t, "NOTIFICATION", s.Category)
		assert.Equal(t, comment, s.Comment)
	}

	cleanupNotificationIntegrationProvider := func(c *sdk.Client, id sdk.AccountObjectIdentifier) func() {
		return func() {
			err := c.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(id))
			require.NoError(t, err)
		}
	}

	createNotificationIntegrationAutoGoogleRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateInboundGcpPubsub(ctx, sdk.NewCreateInboundGcpPubsubNotificationIntegrationRequest(id, true, gcpPubsubSubscriptionName))
		}}
	}

	createNotificationIntegrationAutoAzureRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateInboundAzureStorageQueue(ctx, sdk.NewCreateInboundAzureStorageQueueNotificationIntegrationRequest(id, true, azureStorageQueuePrimaryUri, azureTenantId))
		}}
	}

	createNotificationIntegrationPushAmazonRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateOutboundAwsSns(ctx, sdk.NewCreateOutboundAwsSnsNotificationIntegrationRequest(id, true, awsSnsTopicArn, awsSnsRoleArn))
		}}
	}

	// Outbound Google Cloud Pub/Sub integrations can be created only on a Google Cloud account.
	createNotificationIntegrationPushGoogleRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		gcpClient := testGcpClient(t)
		id := gcpTestClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, client: gcpClient, create: func(ctx context.Context) error {
			return gcpClient.NotificationIntegrations.CreateOutboundGcpPubsub(ctx, sdk.NewCreateOutboundGcpPubsubNotificationIntegrationRequest(id, true, gcpPubsubTopicName))
		}}
	}

	// Outbound Azure Event Grid integrations can be created only on an Azure account.
	createNotificationIntegrationPushAzureRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		azureClient := testAzureClient(t)
		id := azureTestClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, client: azureClient, create: func(ctx context.Context) error {
			return azureClient.NotificationIntegrations.CreateOutboundAzureEventGrid(ctx, sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(id, true, azureEventGridTopicEndpoint, azureTenantId))
		}}
	}

	createNotificationIntegrationEmailRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateEmail(ctx, sdk.NewCreateEmailNotificationIntegrationRequest(id, true).
				WithAllowedRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}))
		}}
	}

	createNotificationIntegrationWebhookMinimalRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateWebhook(ctx, sdk.NewCreateWebhookNotificationIntegrationRequest(id, true, webhookUrl))
		}}
	}

	createNotificationIntegrationWebhookCompleteRequest := func(t *testing.T, secretId sdk.SchemaObjectIdentifier) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateWebhook(ctx, sdk.NewCreateWebhookNotificationIntegrationRequest(id, true, webhookUrl).
				WithWebhookSecret(secretId).
				WithWebhookBodyTemplate(webhookBodyTemplate).
				WithWebhookHeaders([]sdk.WebhookHeaderRequest{
					{Header: "Content-Type", Value: "application/json"},
					{Header: "Custom-Header", Value: "custom-value"},
				}).
				WithComment("slack webhook"))
		}}
	}

	createNotificationIntegrationWithRequest := func(t *testing.T, request *notificationIntegrationCreateRequest) *sdk.NotificationIntegration {
		t.Helper()
		id := request.id
		c := client
		if request.client != nil {
			c = request.client
		}

		err := request.create(ctx)
		require.NoError(t, err)
		t.Cleanup(cleanupNotificationIntegrationProvider(c, id))

		integration, err := c.NotificationIntegrations.ShowByID(ctx, id)
		require.NoError(t, err)

		return integration
	}

	createNotificationIntegrationAutoGoogle := func(t *testing.T) *sdk.NotificationIntegration {
		t.Helper()
		return createNotificationIntegrationWithRequest(t, createNotificationIntegrationAutoGoogleRequest(t))
	}

	createNotificationIntegrationAutoAzure := func(t *testing.T) *sdk.NotificationIntegration {
		t.Helper()
		return createNotificationIntegrationWithRequest(t, createNotificationIntegrationAutoAzureRequest(t))
	}

	createNotificationIntegrationPushAmazon := func(t *testing.T) *sdk.NotificationIntegration {
		t.Helper()
		return createNotificationIntegrationWithRequest(t, createNotificationIntegrationPushAmazonRequest(t))
	}

	createNotificationIntegrationEmail := func(t *testing.T) *sdk.NotificationIntegration {
		t.Helper()
		return createNotificationIntegrationWithRequest(t, createNotificationIntegrationEmailRequest(t))
	}

	createNotificationIntegrationWebhookMinimal := func(t *testing.T) *sdk.NotificationIntegration {
		t.Helper()
		return createNotificationIntegrationWithRequest(t, createNotificationIntegrationWebhookMinimalRequest(t))
	}

	t.Run("create and describe notification integration - auto google", func(t *testing.T) {
		request := createNotificationIntegrationAutoGoogleRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - GCP_PUBSUB", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "DIRECTION", PropertyType: "String", PropertyValue: "INBOUND", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "GCP_PUBSUB_SUBSCRIPTION_NAME", PropertyType: "String", PropertyValue: gcpPubsubSubscriptionName, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "GCP_PUBSUB_SERVICE_ACCOUNT"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.PropertyValue)
	})

	t.Run("create and describe notification integration - auto azure", func(t *testing.T) {
		request := createNotificationIntegrationAutoAzureRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - AZURE_STORAGE_QUEUE", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AZURE_STORAGE_QUEUE_PRIMARY_URI", PropertyType: "String", PropertyValue: azureStorageQueuePrimaryUri, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "AZURE_CONSENT_URL"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.PropertyValue)

		prop, err = collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "AZURE_MULTI_TENANT_APP_NAME"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.PropertyValue)
	})

	t.Run("create and describe notification integration - push amazon", func(t *testing.T) {
		request := createNotificationIntegrationPushAmazonRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - AWS_SNS", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "NOTIFICATION_PROVIDER", PropertyType: "String", PropertyValue: "AWS_SNS", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "DIRECTION", PropertyType: "String", PropertyValue: "OUTBOUND", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AWS_SNS_TOPIC_ARN", PropertyType: "String", PropertyValue: awsSnsTopicArn, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AWS_SNS_ROLE_ARN", PropertyType: "String", PropertyValue: awsSnsRoleArn, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "SF_AWS_IAM_USER_ARN"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.PropertyValue)
		prop, err = collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "SF_AWS_EXTERNAL_ID"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.PropertyValue)
	})

	t.Run("create and describe notification integration - push google", func(t *testing.T) {
		request := createNotificationIntegrationPushGoogleRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - GCP_PUBSUB", "")

		details, err := request.client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "DIRECTION", PropertyType: "String", PropertyValue: "OUTBOUND", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "GCP_PUBSUB_TOPIC_NAME", PropertyType: "String", PropertyValue: gcpPubsubTopicName, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "GCP_PUBSUB_SERVICE_ACCOUNT"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.PropertyValue)
	})

	t.Run("create and describe notification integration - push azure", func(t *testing.T) {
		request := createNotificationIntegrationPushAzureRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - AZURE_EVENT_GRID", "")

		details, err := request.client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "NOTIFICATION_PROVIDER", PropertyType: "String", PropertyValue: "AZURE_EVENT_GRID", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "DIRECTION", PropertyType: "String", PropertyValue: "OUTBOUND", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AZURE_EVENT_GRID_TOPIC_ENDPOINT", PropertyType: "String", PropertyValue: azureEventGridTopicEndpoint, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})

		for _, name := range []string{"AZURE_CONSENT_URL", "AZURE_MULTI_TENANT_APP_NAME"} {
			prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool { return property.Property == name })
			assert.NoError(t, err)
			assert.NotEmpty(t, prop.PropertyValue)
		}
	})

	t.Run("create and describe notification integration - email", func(t *testing.T) {
		request := createNotificationIntegrationEmailRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "EMAIL", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ALLOWED_RECIPIENTS", PropertyType: "List", PropertyValue: helpers.VerifiedEmail, PropertyDefault: "[]"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})
	})

	t.Run("create and describe notification integration - email, with empty allowed recipients", func(t *testing.T) {
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		request := &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateEmail(ctx, sdk.NewCreateEmailNotificationIntegrationRequest(id, true).
				WithAllowedRecipients([]sdk.StringListItemWrapper{}))
		}}

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "EMAIL", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ALLOWED_RECIPIENTS", PropertyType: "List", PropertyValue: "", PropertyDefault: "[]"})
	})

	t.Run("create and describe notification integration - webhook minimal", func(t *testing.T) {
		request := createNotificationIntegrationWebhookMinimalRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "WEBHOOK", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_URL", PropertyType: "String", PropertyValue: webhookUrl, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})
	})

	t.Run("create and describe notification integration - webhook with secret, body template, and headers", func(t *testing.T) {
		secretId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		_, secretCleanup := testClientHelper().Secret.CreateWithGenericString(t, secretId, "test_secret_string")
		t.Cleanup(secretCleanup)

		request := createNotificationIntegrationWebhookCompleteRequest(t, secretId)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "WEBHOOK", "slack webhook")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "true", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_URL", PropertyType: "String", PropertyValue: webhookUrl, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_BODY_TEMPLATE", PropertyType: "String", PropertyValue: webhookBodyTemplate, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "slack webhook", PropertyDefault: ""})

		secretProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "WEBHOOK_SECRET"
		})
		require.NoError(t, err)
		assert.NotEmpty(t, secretProp.PropertyValue)

		headersProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "WEBHOOK_HEADERS"
		})
		require.NoError(t, err)
		assert.Contains(t, headersProp.PropertyValue, "Content-Type=application/json")
		assert.Contains(t, headersProp.PropertyValue, "Custom-Header=custom-value")
	})

	t.Run("alter notification integration: auto", func(t *testing.T) {
		integration := createNotificationIntegrationAutoGoogle(t)

		setRequest := sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationInboundGcpPubsubSetRequest().
					WithEnabled(false).
					WithComment(sdk.StringAllowEmpty{Value: "changed comment"}),
			)
		err := client.NotificationIntegrations.AlterInboundGcpPubsub(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "changed comment", PropertyDefault: ""})

		// only SET is tested because UNSET is unsupported: 000002 (0A000): Unsupported feature 'UNSET'
	})

	t.Run("alter notification integration: push amazon", func(t *testing.T) {
		integration := createNotificationIntegrationPushAmazon(t)

		setRequest := sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationOutboundAwsSnsSetRequest().
					WithEnabled(false).
					WithAwsSnsTopicArn(awsSnsOtherTopicArn).
					WithAwsSnsRoleArn(awsSnsOtherRoleArn).
					WithComment(sdk.StringAllowEmpty{Value: "changed comment"}),
			)
		err := client.NotificationIntegrations.AlterOutboundAwsSns(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AWS_SNS_TOPIC_ARN", PropertyType: "String", PropertyValue: awsSnsOtherTopicArn, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AWS_SNS_ROLE_ARN", PropertyType: "String", PropertyValue: awsSnsOtherRoleArn, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "changed comment", PropertyDefault: ""})

		// only SET is tested because UNSET is unsupported: 000002 (0A000): Unsupported feature 'UNSET'
	})

	t.Run("alter notification integration: push google", func(t *testing.T) {
		request := createNotificationIntegrationPushGoogleRequest(t)
		integration := createNotificationIntegrationWithRequest(t, request)

		setRequest := sdk.NewAlterOutboundGcpPubsubNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationOutboundGcpPubsubSetRequest().
					WithEnabled(false).
					WithGcpPubsubTopicName(gcpPubsubOtherTopicName).
					WithComment(sdk.StringAllowEmpty{Value: "changed comment"}),
			)
		err := request.client.NotificationIntegrations.AlterOutboundGcpPubsub(ctx, setRequest)
		require.NoError(t, err)

		details, err := request.client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "GCP_PUBSUB_TOPIC_NAME", PropertyType: "String", PropertyValue: gcpPubsubOtherTopicName, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "changed comment", PropertyDefault: ""})

		err = request.client.NotificationIntegrations.AlterOutboundGcpPubsub(ctx, sdk.NewAlterOutboundGcpPubsubNotificationIntegrationRequest(integration.ID()).
			WithSet(*sdk.NewNotificationIntegrationOutboundGcpPubsubSetRequest().WithComment(sdk.StringAllowEmpty{Value: ""})))
		require.NoError(t, err)

		details, err = request.client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})
	})

	t.Run("alter notification integration: push azure", func(t *testing.T) {
		request := createNotificationIntegrationPushAzureRequest(t)
		integration := createNotificationIntegrationWithRequest(t, request)

		setRequest := sdk.NewAlterOutboundAzureEventGridNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationOutboundAzureEventGridSetRequest().
					WithEnabled(false).
					WithAzureEventGridTopicEndpoint(azureEventGridOtherTopicEndpoint).
					WithAzureTenantId(azureOtherTenantId).
					WithComment(sdk.StringAllowEmpty{Value: "changed comment"}),
			)
		err := request.client.NotificationIntegrations.AlterOutboundAzureEventGrid(ctx, setRequest)
		require.NoError(t, err)

		details, err := request.client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "AZURE_EVENT_GRID_TOPIC_ENDPOINT", PropertyType: "String", PropertyValue: azureEventGridOtherTopicEndpoint, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "changed comment", PropertyDefault: ""})
	})

	t.Run("alter notification integration: email", func(t *testing.T) {
		integration := createNotificationIntegrationEmail(t)

		setRequest := sdk.NewAlterEmailNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationEmailSetRequest().
					WithEnabled(false).
					WithAllowedRecipients([]sdk.StringListItemWrapper{{Value: helpers.VerifiedEmail}}).
					WithComment("changed comment"),
			)
		err := client.NotificationIntegrations.AlterEmail(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ALLOWED_RECIPIENTS", PropertyType: "List", PropertyValue: helpers.VerifiedEmail, PropertyDefault: "[]"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "changed comment", PropertyDefault: ""})

		unsetRequest := sdk.NewAlterEmailNotificationIntegrationRequest(integration.ID()).
			WithUnset(
				*sdk.NewNotificationIntegrationEmailUnsetRequest().
					WithAllowedRecipients(true).
					WithComment(true),
			)
		err = client.NotificationIntegrations.AlterEmail(ctx, unsetRequest)
		require.NoError(t, err)

		details, err = client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ALLOWED_RECIPIENTS", PropertyType: "List", PropertyValue: "", PropertyDefault: "[]"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})
	})

	t.Run("alter notification integration: webhook", func(t *testing.T) {
		integration := createNotificationIntegrationWebhookMinimal(t)

		secretId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		_, secretCleanup := testClientHelper().Secret.CreateWithGenericString(t, secretId, "test_secret_string")
		t.Cleanup(secretCleanup)

		setRequest := sdk.NewAlterWebhookNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationWebhookSetRequest().
					WithEnabled(false).
					WithWebhookUrl(webhookOtherUrl).
					WithWebhookSecret(secretId).
					WithWebhookBodyTemplate(webhookOtherBodyTemplate).
					WithWebhookHeaders([]sdk.WebhookHeaderRequest{
						{Header: "Content-Type", Value: "application/json"},
						{Header: "Custom-Header", Value: "custom-value"},
					}).
					WithComment("changed comment"),
			)
		err := client.NotificationIntegrations.AlterWebhook(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_URL", PropertyType: "String", PropertyValue: webhookOtherUrl, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_BODY_TEMPLATE", PropertyType: "String", PropertyValue: webhookOtherBodyTemplate, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "changed comment", PropertyDefault: ""})

		headersProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "WEBHOOK_HEADERS"
		})
		require.NoError(t, err)
		assert.Contains(t, headersProp.PropertyValue, "Content-Type=application/json")
		assert.Contains(t, headersProp.PropertyValue, "Custom-Header=custom-value")

		secretProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Property == "WEBHOOK_SECRET"
		})
		require.NoError(t, err)
		assert.NotEmpty(t, secretProp.PropertyValue)

		unsetRequest := sdk.NewAlterWebhookNotificationIntegrationRequest(integration.ID()).
			WithUnset(
				*sdk.NewNotificationIntegrationWebhookUnsetRequest().
					WithWebhookSecret(true).
					WithWebhookBodyTemplate(true).
					WithWebhookHeaders(true).
					WithComment(true),
			)
		err = client.NotificationIntegrations.AlterWebhook(ctx, unsetRequest)
		require.NoError(t, err)

		details, err = client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "ENABLED", PropertyType: "Boolean", PropertyValue: "false", PropertyDefault: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_URL", PropertyType: "String", PropertyValue: webhookOtherUrl, PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_BODY_TEMPLATE", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "WEBHOOK_HEADERS", PropertyType: "Map", PropertyValue: "{}", PropertyDefault: "{}"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Property: "COMMENT", PropertyType: "String", PropertyValue: "", PropertyDefault: ""})
	})

	t.Run("drop notification integration: existing", func(t *testing.T) {
		request := createNotificationIntegrationEmailRequest(t)
		id := request.id

		err := request.create(ctx)
		require.NoError(t, err)

		err = client.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(id))
		require.NoError(t, err)

		_, err = client.NotificationIntegrations.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop notification integration: non-existing", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		err := client.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(id))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	// TODO [SNOW-1017802]: Add missing integrations
	t.Run("show notification integration: default", func(t *testing.T) {
		notificationAutoGoogle := createNotificationIntegrationAutoGoogle(t)
		notificationAutoAzure := createNotificationIntegrationAutoAzure(t)
		notificationPushAmazon := createNotificationIntegrationPushAmazon(t)
		notificationEmail := createNotificationIntegrationEmail(t)
		notificationWebhook := createNotificationIntegrationWebhookMinimal(t)

		showRequest := sdk.NewShowNotificationIntegrationRequest()
		returnedIntegrations, err := client.NotificationIntegrations.Show(ctx, showRequest)
		require.NoError(t, err)

		assert.Contains(t, returnedIntegrations, *notificationAutoGoogle)
		assert.Contains(t, returnedIntegrations, *notificationAutoAzure)
		assert.Contains(t, returnedIntegrations, *notificationPushAmazon)
		assert.Contains(t, returnedIntegrations, *notificationEmail)
		assert.Contains(t, returnedIntegrations, *notificationWebhook)
	})

	t.Run("show notification integration: with options", func(t *testing.T) {
		notificationAutoGoogle := createNotificationIntegrationAutoGoogle(t)
		notificationAutoAzure := createNotificationIntegrationAutoAzure(t)

		showRequest := sdk.NewShowNotificationIntegrationRequest().
			WithLike(sdk.Like{Pattern: &notificationAutoGoogle.Name})
		returnedIntegrations, err := client.NotificationIntegrations.Show(ctx, showRequest)
		require.NoError(t, err)

		assert.Contains(t, returnedIntegrations, *notificationAutoGoogle)
		assert.NotContains(t, returnedIntegrations, *notificationAutoAzure)
	})

	t.Run("describe notification integration: non-existing", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		_, err := client.NotificationIntegrations.Describe(ctx, id)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})
}
