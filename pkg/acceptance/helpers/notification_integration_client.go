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

func (c *NotificationIntegrationClient) CreateMinimalEmail(t *testing.T) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateEmailNotificationIntegrationRequest(id, true)

	return c.createAndShow(t, id, c.client().CreateEmail(ctx, request))
}

func (c *NotificationIntegrationClient) CreateInboundAzureStorageQueue(t *testing.T) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateInboundAzureStorageQueueNotificationIntegrationRequest(id, true, "azure://great-bucket/great-path/", "00000000-0000-0000-0000-000000000000")

	return c.createAndShow(t, id, c.client().CreateInboundAzureStorageQueue(ctx, request))
}

func (c *NotificationIntegrationClient) CreateInboundMultiQueue(t *testing.T) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	queue := *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest("q_aws").
		WithAwsSnsQueuesParams(*sdk.NewAwsSnsQueuesParamsRequest("arn:aws:sns:us-east-2:123456789012:MyTopic")))
	request := sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(id, true, []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest{queue}, "q_aws")

	return c.createAndShow(t, id, c.client().CreateInboundMultiQueue(ctx, request))
}

func (c *NotificationIntegrationClient) createAndShow(t *testing.T, id sdk.AccountObjectIdentifier, createErr error) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, createErr)

	integration, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return integration, c.DropFunc(t, id)
}

func (c *NotificationIntegrationClient) Show(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegration, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().ShowByID(ctx, id)
}

func (c *NotificationIntegrationClient) Describe(t *testing.T, id sdk.AccountObjectIdentifier) ([]sdk.NotificationIntegrationProperty, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().Describe(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeDetails(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeEmail(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationEmailDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeEmailDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeWebhook(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationWebhookDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeWebhookDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeInboundAzureStorageQueue(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationInboundAzureStorageQueueDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeInboundAzureStorageQueueDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeInboundGcpPubsub(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationInboundGcpPubsubDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeInboundGcpPubsubDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeInboundMultiQueue(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationInboundMultiQueueDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeInboundMultiQueueDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeOutboundAwsSns(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundAwsSnsDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeOutboundAwsSnsDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeOutboundAzureEventGrid(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundAzureEventGridDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeOutboundAzureEventGridDetails(ctx, id)
}

func (c *NotificationIntegrationClient) DescribeOutboundGcpPubsub(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundGcpPubsubDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeOutboundGcpPubsubDetails(ctx, id)
}

func (c *NotificationIntegrationClient) AlterEmail(t *testing.T, request *sdk.AlterEmailNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterEmail(ctx, request))
}

func (c *NotificationIntegrationClient) AlterWebhook(t *testing.T, request *sdk.AlterWebhookNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterWebhook(ctx, request))
}

func (c *NotificationIntegrationClient) CreateMinimalOutboundAwsSns(t *testing.T, topicArn string, roleArn string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateOutboundAwsSnsNotificationIntegrationRequest(id, true, topicArn, roleArn)

	return c.createAndShow(t, id, c.client().CreateOutboundAwsSns(ctx, request))
}

func (c *NotificationIntegrationClient) AlterOutboundAwsSns(t *testing.T, request *sdk.AlterOutboundAwsSnsNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterOutboundAwsSns(ctx, request))
}

func (c *NotificationIntegrationClient) CreateMinimalInboundGcpPubsub(t *testing.T, subscriptionName string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateInboundGcpPubsubNotificationIntegrationRequest(id, true, subscriptionName)

	return c.createAndShow(t, id, c.client().CreateInboundGcpPubsub(ctx, request))
}

func (c *NotificationIntegrationClient) AlterInboundGcpPubsub(t *testing.T, request *sdk.AlterInboundGcpPubsubNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterInboundGcpPubsub(ctx, request))
}

func (c *NotificationIntegrationClient) CreateMinimalInboundAzureStorageQueue(t *testing.T, primaryUri string, tenantId string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateInboundAzureStorageQueueNotificationIntegrationRequest(id, true, primaryUri, tenantId)

	return c.createAndShow(t, id, c.client().CreateInboundAzureStorageQueue(ctx, request))
}

func (c *NotificationIntegrationClient) AlterInboundAzureStorageQueue(t *testing.T, request *sdk.AlterInboundAzureStorageQueueNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterInboundAzureStorageQueue(ctx, request))
}

func (c *NotificationIntegrationClient) CreateMinimalOutboundGcpPubsub(t *testing.T, topicName string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateOutboundGcpPubsubNotificationIntegrationRequest(id, true, topicName)

	return c.createAndShow(t, id, c.client().CreateOutboundGcpPubsub(ctx, request))
}

func (c *NotificationIntegrationClient) AlterOutboundGcpPubsub(t *testing.T, request *sdk.AlterOutboundGcpPubsubNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterOutboundGcpPubsub(ctx, request))
}

func (c *NotificationIntegrationClient) CreateMinimalOutboundAzureEventGrid(t *testing.T, topicEndpoint string, tenantId string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateOutboundAzureEventGridNotificationIntegrationRequest(id, true, topicEndpoint, tenantId)

	return c.createAndShow(t, id, c.client().CreateOutboundAzureEventGrid(ctx, request))
}

func (c *NotificationIntegrationClient) AlterOutboundAzureEventGrid(t *testing.T, request *sdk.AlterOutboundAzureEventGridNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterOutboundAzureEventGrid(ctx, request))
}

// ReplaceWithInboundAzureStorageQueue replaces the integration with an inbound Azure storage queue one of the same name.
func (c *NotificationIntegrationClient) ReplaceWithInboundAzureStorageQueue(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	request := sdk.NewCreateInboundAzureStorageQueueNotificationIntegrationRequest(id, true, "azure://great-bucket/great-path/", "00000000-0000-0000-0000-000000000000").WithOrReplace(true)
	require.NoError(t, c.client().CreateInboundAzureStorageQueue(ctx, request))
}

func (c *NotificationIntegrationClient) CreateMinimalInboundMultiQueue(t *testing.T, queues []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest, active string) (*sdk.NotificationIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(id, true, queues, active)

	return c.createAndShow(t, id, c.client().CreateInboundMultiQueue(ctx, request))
}

func (c *NotificationIntegrationClient) AlterInboundMultiQueue(t *testing.T, request *sdk.AlterInboundMultiQueueNotificationIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, c.client().AlterInboundMultiQueue(ctx, request))
}

// ReplaceWithInboundMultiQueue replaces the integration with an inbound multi-queue one of the same name and the given queues.
func (c *NotificationIntegrationClient) ReplaceWithInboundMultiQueue(t *testing.T, id sdk.AccountObjectIdentifier, queues []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest, active string) {
	t.Helper()
	ctx := context.Background()

	request := sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(id, true, queues, active).WithOrReplace(true)
	require.NoError(t, c.client().CreateInboundMultiQueue(ctx, request))
}

// ReplaceWithOutboundAwsSns replaces the integration with an outbound AWS SNS one of the same name.
func (c *NotificationIntegrationClient) ReplaceWithOutboundAwsSns(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	request := sdk.NewCreateOutboundAwsSnsNotificationIntegrationRequest(id, true, "arn:aws:sns:us-east-2:123456789012:MyTopic", "arn:aws:iam::000000000001:/role/test").WithOrReplace(true)
	require.NoError(t, c.client().CreateOutboundAwsSns(ctx, request))
}

// ReplaceWithInboundGcpPubsub replaces the integration with an inbound GCP Pub/Sub one of the same name.
func (c *NotificationIntegrationClient) ReplaceWithInboundGcpPubsub(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	request := sdk.NewCreateInboundGcpPubsubNotificationIntegrationRequest(id, true, "projects/project-1234/subscriptions/sub2").WithOrReplace(true)
	require.NoError(t, c.client().CreateInboundGcpPubsub(ctx, request))
}

func (c *NotificationIntegrationClient) DropFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		// assert instead of require, so that a failed drop does not abort the remaining cleanups
		assert.NoError(t, c.client().DropSafely(ctx, id))
	}
}
