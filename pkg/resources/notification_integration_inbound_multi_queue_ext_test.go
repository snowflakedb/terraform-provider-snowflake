package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_notificationIntegrationInboundMultiQueueNewCreateRequestExt(t *testing.T) {
	t.Run("maps the fields of the provider of each queue, ordered by name", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, notificationIntegrationInboundMultiQueueSchema, map[string]any{
			"enabled": true,
			"active":  "b_gcp",
			"queues": []any{
				map[string]any{"name": "c_azure", "azure_storage_queue_primary_uri": "https://a.queue.core.windows.net/q", "azure_tenant_id": "tenant"},
				map[string]any{"name": "a_aws", "aws_sns_topic_arn": "arn:aws:sns:us-east-2:123456789012:MyTopic"},
				map[string]any{"name": "b_gcp", "gcp_pubsub_subscription_name": "projects/p/subscriptions/s"},
			},
		})
		id := sdk.NewAccountObjectIdentifier("integration")

		request, err := notificationIntegrationInboundMultiQueueNewCreateRequestExt(d, id)
		require.NoError(t, err)
		require.Equal(t, "b_gcp", request.Active)
		require.True(t, request.Enabled)
		require.Len(t, request.Queues, 3)

		aws := request.Queues[0].NotificationIntegrationInboundMultiQueueQueues
		require.Equal(t, "a_aws", aws.Name)
		require.Equal(t, "arn:aws:sns:us-east-2:123456789012:MyTopic", aws.AwsSnsQueuesParams.AwsSnsTopicArn)
		gcp := request.Queues[1].NotificationIntegrationInboundMultiQueueQueues
		require.Equal(t, "b_gcp", gcp.Name)
		require.Equal(t, "projects/p/subscriptions/s", gcp.GcpPubsubQueuesParams.GcpPubsubSubscriptionName)
		azure := request.Queues[2].NotificationIntegrationInboundMultiQueueQueues
		require.Equal(t, "c_azure", azure.Name)
		require.Equal(t, "tenant", azure.AzureStorageQueueQueuesParams.AzureTenantId)
	})

	t.Run("a queue without the fields of a provider is an error", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, notificationIntegrationInboundMultiQueueSchema, map[string]any{
			"enabled": true,
			"active":  "q",
			"queues":  []any{map[string]any{"name": "q"}},
		})
		_, err := notificationIntegrationInboundMultiQueueNewCreateRequestExt(d, sdk.NewAccountObjectIdentifier("integration"))
		require.ErrorContains(t, err, `queue "q" has no provider fields`)
	})
}
