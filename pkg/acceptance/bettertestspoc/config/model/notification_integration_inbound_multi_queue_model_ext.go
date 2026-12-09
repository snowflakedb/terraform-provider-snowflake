package model

import (
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// WithQueues writes the queues as the elements of the queues set, each with the fields of its provider.
// The queues attribute type is a nested block, so WithQueues can't be generated.
func (n *NotificationIntegrationInboundMultiQueueModel) WithQueues(queues []sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest) *NotificationIntegrationInboundMultiQueueModel {
	maps := make([]tfconfig.Variable, len(queues))
	for i, queue := range queues {
		v := queue.NotificationIntegrationInboundMultiQueueQueues
		m := map[string]tfconfig.Variable{"name": tfconfig.StringVariable(v.Name)}
		switch {
		case v.AwsSnsQueuesParams != nil:
			m["aws_sns_topic_arn"] = tfconfig.StringVariable(v.AwsSnsQueuesParams.AwsSnsTopicArn)
		case v.GcpPubsubQueuesParams != nil:
			m["gcp_pubsub_subscription_name"] = tfconfig.StringVariable(v.GcpPubsubQueuesParams.GcpPubsubSubscriptionName)
		case v.AzureStorageQueueQueuesParams != nil:
			m["azure_storage_queue_primary_uri"] = tfconfig.StringVariable(v.AzureStorageQueueQueuesParams.AzureStorageQueuePrimaryUri)
			m["azure_tenant_id"] = tfconfig.StringVariable(v.AzureStorageQueueQueuesParams.AzureTenantId)
		}
		maps[i] = tfconfig.MapVariable(m)
	}
	n.Queues = tfconfig.SetVariable(maps...)
	return n
}
