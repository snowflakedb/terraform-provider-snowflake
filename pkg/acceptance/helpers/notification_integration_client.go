package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TODO [SNOW-1017580]: replace with real value
const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"

const VerifiedEmail = "admin@example.com"

type NotificationIntegrationClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewNotificationIntegrationClient(context *TestClientContext, idsGenerator *IdsGenerator) *NotificationIntegrationClient {
	return &NotificationIntegrationClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *NotificationIntegrationClient) client() sdk.NotificationIntegrations {
	return c.context.client.NotificationIntegrations
}

func (c *NotificationIntegrationClient) CreateWithAmazonPush(t *testing.T) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateOutboundAwsSnsNotificationIntegrationRequest(
		id,
		true,
		"arn:aws:sns:us-east-2:123456789012:MyTopic",
		"arn:aws:iam::000000000001:/role/test",
	)

	return c.createAndShow(t, id, c.client().CreateOutboundAwsSns(ctx, request))
}

func (c *NotificationIntegrationClient) CreateWithGcpPubSub(t *testing.T) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateInboundGcpPubsubNotificationIntegrationRequest(id, true, gcpPubsubSubscriptionName)

	return c.createAndShow(t, id, c.client().CreateInboundGcpPubsub(ctx, request))
}

func (c *NotificationIntegrationClient) CreateWebhook(t *testing.T, webhookUrl string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateWebhookNotificationIntegrationRequest(id, true, webhookUrl)

	return c.createAndShow(t, id, c.client().CreateWebhook(ctx, request))
}

func (c *NotificationIntegrationClient) Create(t *testing.T) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateEmailNotificationIntegrationRequest(id, true).
		WithAllowedRecipients([]sdk.StringListItemWrapper{{Value: VerifiedEmail}}).
		WithDefaultRecipients([]sdk.StringListItemWrapper{{Value: VerifiedEmail}}).
		WithDefaultSubject("Snowflake Email Notification")

	return c.createAndShow(t, id, c.client().CreateEmail(ctx, request))
}

func (c *NotificationIntegrationClient) createAndShow(t *testing.T, id sdk.AccountObjectIdentifier, createErr error) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, createErr)

	integration, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return integration, c.DropFunc(t, id)
}

func (c *NotificationIntegrationClient) DropFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		// assert instead of require, so that a failed drop does not abort the remaining cleanups
		assert.NoError(t, c.client().DropSafely(ctx, id))
	}
}
