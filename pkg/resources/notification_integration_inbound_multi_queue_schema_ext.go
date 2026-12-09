package resources

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The queue of each provider has its own fields, and a queue has exactly one provider, so the provider fields of a queue are optional in the schema.
// Which of them are set is checked in notificationIntegrationInboundMultiQueueValidateQueues, because Terraform cannot relate the fields of the elements of a set.
func notificationIntegrationInboundMultiQueueAttributesModificationExt(s map[string]*schema.Schema) map[string]*schema.Schema {
	queue := s["queues"].Elem.(*schema.Resource).Schema
	for _, field := range []string{"aws_sns_topic_arn", "gcp_pubsub_subscription_name", "azure_storage_queue_primary_uri", "azure_tenant_id"} {
		queue[field].Required = false
		queue[field].Optional = true
	}
	return s
}
