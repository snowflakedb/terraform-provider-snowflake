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
}

func TestInt_NotificationIntegrations(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// TODO [SNOW-1017580]: replace with real values
	const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"
	const gcpPubsubTopicName = "projects/project-1234/topics/top2"
	const azureStorageQueuePrimaryUri = "azure://great-bucket/great-path/"
	const azureTenantId = "00000000-0000-0000-0000-000000000000"
	const azureEventGridTopicEndpoint = "https://apim-hello-world.azure-api.net/dev"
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

	cleanupNotificationIntegrationProvider := func(id sdk.AccountObjectIdentifier) func() {
		return func() {
			err := client.NotificationIntegrations.Drop(ctx, sdk.NewDropNotificationIntegrationRequest(id))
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

	createNotificationIntegrationPushGoogleRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateOutboundGcpPubsub(ctx, sdk.NewCreateOutboundGcpPubsubNotificationIntegrationRequest(id, true, gcpPubsubTopicName))
		}}
	}

	createNotificationIntegrationPushAzureRequest := func(t *testing.T) *notificationIntegrationCreateRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return &notificationIntegrationCreateRequest{id: id, create: func(ctx context.Context) error {
			return client.NotificationIntegrations.CreateOutboundAzureEventGrid(ctx, sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(id, true, azureEventGridTopicEndpoint, azureTenantId))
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

		err := request.create(ctx)
		require.NoError(t, err)
		t.Cleanup(cleanupNotificationIntegrationProvider(id))

		integration, err := client.NotificationIntegrations.ShowByID(ctx, id)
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

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "DIRECTION", Type: "String", Value: "INBOUND", Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "GCP_PUBSUB_SUBSCRIPTION_NAME", Type: "String", Value: gcpPubsubSubscriptionName, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "GCP_PUBSUB_SERVICE_ACCOUNT"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.Value)
	})

	t.Run("create and describe notification integration - auto azure", func(t *testing.T) {
		request := createNotificationIntegrationAutoAzureRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - AZURE_STORAGE_QUEUE", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AZURE_STORAGE_QUEUE_PRIMARY_URI", Type: "String", Value: azureStorageQueuePrimaryUri, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "AZURE_CONSENT_URL"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.Value)

		prop, err = collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "AZURE_MULTI_TENANT_APP_NAME"
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.Value)
	})

	t.Run("create and describe notification integration - push amazon", func(t *testing.T) {
		request := createNotificationIntegrationPushAmazonRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - AWS_SNS", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "NOTIFICATION_PROVIDER", Type: "String", Value: "AWS_SNS", Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "DIRECTION", Type: "String", Value: "OUTBOUND", Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AWS_SNS_TOPIC_ARN", Type: "String", Value: awsSnsTopicArn, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AWS_SNS_ROLE_ARN", Type: "String", Value: awsSnsRoleArn, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})

		prop, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool { return property.Name == "SF_AWS_IAM_USER_ARN" })
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.Value)
		prop, err = collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool { return property.Name == "SF_AWS_EXTERNAL_ID" })
		assert.NoError(t, err)
		assert.NotEmpty(t, prop.Value)
	})

	// TODO [SNOW-1017802]: check the error 001422 (22023): SQL compilation error: invalid value 'OUTBOUND' for property 'Direction'
	t.Run("create and describe notification integration - push google", func(t *testing.T) {
		t.Skip("Skipping because of the error: 001422 (22023): SQL compilation error: invalid value 'OUTBOUND' for property 'Direction'")
		request := createNotificationIntegrationPushGoogleRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - GCP_PUBSUB", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "NOTIFICATION_PROVIDER", Type: "String", Value: "GCP_PUBSUB", Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "DIRECTION", Type: "String", Value: "OUTBOUND", Default: "INBOUND"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "GCP_PUBSUB_TOPIC_NAME", Type: "String", Value: gcpPubsubTopicName, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})
	})

	// TODO [SNOW-1017802]: check the error 001008 (22023): SQL compilation error: invalid value [QUEUE - AZURE_EVENT_GRID] for parameter 'Integration Type'
	t.Run("create and describe notification integration - push azure", func(t *testing.T) {
		t.Skip("Skipping because of the error: 001008 (22023): SQL compilation error: invalid value [QUEUE - AZURE_EVENT_GRID] for parameter 'Integration Type'")
		request := createNotificationIntegrationPushAzureRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "QUEUE - AZURE_EVENT_GRID", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "NOTIFICATION_PROVIDER", Type: "String", Value: "GCP_PUBSUB", Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "DIRECTION", Type: "String", Value: "OUTBOUND", Default: "INBOUND"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AZURE_EVENT_GRID_TOPIC_ENDPOINT", Type: "String", Value: azureEventGridTopicEndpoint, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AZURE_TENANT_ID", Type: "String", Value: azureTenantId, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})
	})

	t.Run("create and describe notification integration - email", func(t *testing.T) {
		request := createNotificationIntegrationEmailRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "EMAIL", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ALLOWED_RECIPIENTS", Type: "List", Value: helpers.VerifiedEmail, Default: "[]"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})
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

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ALLOWED_RECIPIENTS", Type: "List", Value: "", Default: "[]"})
	})

	t.Run("create and describe notification integration - webhook minimal", func(t *testing.T) {
		request := createNotificationIntegrationWebhookMinimalRequest(t)

		integration := createNotificationIntegrationWithRequest(t, request)

		assertNotificationIntegration(t, integration, request.id, "WEBHOOK", "")

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_URL", Type: "String", Value: webhookUrl, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})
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

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "true", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_URL", Type: "String", Value: webhookUrl, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_BODY_TEMPLATE", Type: "String", Value: webhookBodyTemplate, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "slack webhook", Default: ""})

		secretProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "WEBHOOK_SECRET"
		})
		require.NoError(t, err)
		assert.NotEmpty(t, secretProp.Value)

		headersProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "WEBHOOK_HEADERS"
		})
		require.NoError(t, err)
		assert.Contains(t, headersProp.Value, "Content-Type=application/json")
		assert.Contains(t, headersProp.Value, "Custom-Header=custom-value")
	})

	t.Run("alter notification integration: auto", func(t *testing.T) {
		integration := createNotificationIntegrationAutoGoogle(t)

		setRequest := sdk.NewAlterNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationSetRequest().
					WithEnabled(false).
					WithComment("changed comment"),
			)
		err := client.NotificationIntegrations.Alter(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "false", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "changed comment", Default: ""})

		// only SET is tested because UNSET is unsupported: 000002 (0A000): Unsupported feature 'UNSET'
	})

	t.Run("alter notification integration: push amazon", func(t *testing.T) {
		integration := createNotificationIntegrationPushAmazon(t)

		setRequest := sdk.NewAlterNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationSetRequest().
					WithEnabled(false).
					WithSetPushParams(*sdk.NewSetPushParamsRequest().WithSetAmazonPush(*sdk.NewSetAmazonPushRequest(awsSnsOtherTopicArn, awsSnsOtherRoleArn))).
					WithComment("changed comment"),
			)
		err := client.NotificationIntegrations.Alter(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "false", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AWS_SNS_TOPIC_ARN", Type: "String", Value: awsSnsOtherTopicArn, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "AWS_SNS_ROLE_ARN", Type: "String", Value: awsSnsOtherRoleArn, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "changed comment", Default: ""})

		// only SET is tested because UNSET is unsupported: 000002 (0A000): Unsupported feature 'UNSET'
	})

	// TODO [SNOW-1017802]: implement after "create and describe notification integration - push google" succeeds
	t.Run("alter notification integration: push google", func(t *testing.T) {
		t.Skip(`Skipping because "create and describe notification integration - push google" creation test is failing`)
	})

	// TODO [SNOW-1017802]: implement after "create and describe notification integration - push azure" succeeds
	t.Run("alter notification integration: push azure", func(t *testing.T) {
		t.Skip(`Skipping because "create and describe notification integration - push azure" creation test is failing`)
	})

	t.Run("alter notification integration: email", func(t *testing.T) {
		integration := createNotificationIntegrationEmail(t)

		setRequest := sdk.NewAlterNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationSetRequest().
					WithEnabled(false).
					WithSetEmailParams(*sdk.NewSetEmailParamsRequest([]sdk.NotificationIntegrationAllowedRecipient{{Email: helpers.VerifiedEmail}})).
					WithComment("changed comment"),
			)
		err := client.NotificationIntegrations.Alter(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "false", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ALLOWED_RECIPIENTS", Type: "List", Value: helpers.VerifiedEmail, Default: "[]"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "changed comment", Default: ""})

		unsetRequest := sdk.NewAlterNotificationIntegrationRequest(integration.ID()).
			WithUnsetEmailParams(
				*sdk.NewNotificationIntegrationUnsetEmailParamsRequest().
					WithAllowedRecipients(true).
					WithComment(true),
			)
		err = client.NotificationIntegrations.Alter(ctx, unsetRequest)
		require.NoError(t, err)

		details, err = client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "false", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ALLOWED_RECIPIENTS", Type: "List", Value: "", Default: "[]"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})
	})

	t.Run("alter notification integration: webhook", func(t *testing.T) {
		integration := createNotificationIntegrationWebhookMinimal(t)

		secretId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		_, secretCleanup := testClientHelper().Secret.CreateWithGenericString(t, secretId, "test_secret_string")
		t.Cleanup(secretCleanup)

		setRequest := sdk.NewAlterNotificationIntegrationRequest(integration.ID()).
			WithSet(
				*sdk.NewNotificationIntegrationSetRequest().
					WithEnabled(false).
					WithSetWebhookParams(
						*sdk.NewSetWebhookParamsRequest().
							WithWebhookUrl(webhookOtherUrl).
							WithWebhookSecret(secretId).
							WithWebhookBodyTemplate(webhookOtherBodyTemplate).
							WithWebhookHeaders([]sdk.WebhookHeaderRequest{
								{Header: "Content-Type", Value: "application/json"},
								{Header: "Custom-Header", Value: "custom-value"},
							}),
					).
					WithComment("changed comment"),
			)
		err := client.NotificationIntegrations.Alter(ctx, setRequest)
		require.NoError(t, err)

		details, err := client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "false", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_URL", Type: "String", Value: webhookOtherUrl, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_BODY_TEMPLATE", Type: "String", Value: webhookOtherBodyTemplate, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "changed comment", Default: ""})

		headersProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "WEBHOOK_HEADERS"
		})
		require.NoError(t, err)
		assert.Contains(t, headersProp.Value, "Content-Type=application/json")
		assert.Contains(t, headersProp.Value, "Custom-Header=custom-value")

		secretProp, err := collections.FindFirst(details, func(property sdk.NotificationIntegrationProperty) bool {
			return property.Name == "WEBHOOK_SECRET"
		})
		require.NoError(t, err)
		assert.NotEmpty(t, secretProp.Value)

		unsetRequest := sdk.NewAlterNotificationIntegrationRequest(integration.ID()).
			WithUnsetWebhookParams(
				*sdk.NewNotificationIntegrationUnsetWebhookParamsRequest().
					WithWebhookSecret(true).
					WithWebhookBodyTemplate(true).
					WithWebhookHeaders(true).
					WithComment(true),
			)
		err = client.NotificationIntegrations.Alter(ctx, unsetRequest)
		require.NoError(t, err)

		details, err = client.NotificationIntegrations.Describe(ctx, integration.ID())
		require.NoError(t, err)

		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "ENABLED", Type: "Boolean", Value: "false", Default: "true"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_URL", Type: "String", Value: webhookOtherUrl, Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_BODY_TEMPLATE", Type: "String", Value: "", Default: ""})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "WEBHOOK_HEADERS", Type: "Map", Value: "{}", Default: "{}"})
		assert.Contains(t, details, sdk.NotificationIntegrationProperty{Name: "COMMENT", Type: "String", Value: "", Default: ""})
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
