package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var notificationIntegrationQueuesDescribeSchema = &schema.Schema{
	Type:     schema.TypeList,
	Computed: true,
	Elem: &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name":                            {Type: schema.TypeString, Computed: true},
			"notification_provider":           {Type: schema.TypeString, Computed: true},
			"aws_sns_topic_arn":               {Type: schema.TypeString, Computed: true},
			"gcp_pubsub_subscription_name":    {Type: schema.TypeString, Computed: true},
			"gcp_pubsub_service_account":      {Type: schema.TypeString, Computed: true},
			"azure_storage_queue_primary_uri": {Type: schema.TypeString, Computed: true},
			"azure_tenant_id":                 {Type: schema.TypeString, Computed: true},
			"use_privatelink_endpoint":        {Type: schema.TypeBool, Computed: true},
			"azure_consent_url":               {Type: schema.TypeString, Computed: true},
			"azure_multi_tenant_app_name":     {Type: schema.TypeString, Computed: true},
		},
	},
}

func notificationIntegrationQueuesToSchema(queues []sdk.NotificationIntegrationQueueDetails) []map[string]any {
	result := make([]map[string]any, len(queues))
	for i, queue := range queues {
		result[i] = map[string]any{
			"name":                            queue.Name,
			"notification_provider":           string(queue.NotificationProvider),
			"aws_sns_topic_arn":               queue.AwsSnsTopicArn,
			"gcp_pubsub_subscription_name":    queue.GcpPubsubSubscriptionName,
			"gcp_pubsub_service_account":      queue.GcpPubsubServiceAccount,
			"azure_storage_queue_primary_uri": queue.AzureStorageQueuePrimaryUri,
			"azure_tenant_id":                 queue.AzureTenantId,
			"use_privatelink_endpoint":        queue.UsePrivatelinkEndpoint,
			"azure_consent_url":               queue.AzureConsentUrl,
			"azure_multi_tenant_app_name":     queue.AzureMultiTenantAppName,
		}
	}
	return result
}

func (notificationIntegrationDetailsToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"queues": notificationIntegrationQueuesDescribeSchema,
	}
}

func (notificationIntegrationDetailsToSchemaMapper) additionalToSchema(src *sdk.NotificationIntegrationDetails, dst map[string]any) {
	dst["queues"] = notificationIntegrationQueuesToSchema(src.Queues)
}
