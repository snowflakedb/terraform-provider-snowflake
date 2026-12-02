package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (notificationIntegrationInboundMultiQueueDetailsToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"queues": notificationIntegrationQueuesDescribeSchema,
	}
}

func (notificationIntegrationInboundMultiQueueDetailsToSchemaMapper) additionalToSchema(src *sdk.NotificationIntegrationInboundMultiQueueDetails, dst map[string]any) {
	dst["queues"] = notificationIntegrationQueuesToSchema(src.Queues)
}
