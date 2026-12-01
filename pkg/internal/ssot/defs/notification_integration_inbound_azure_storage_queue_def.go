package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationInboundAzureStorageQueueAttrs = struct {
	NotificationProvider        ssot.Attribute
	AzureStorageQueuePrimaryUri ssot.Attribute
	AzureTenantId               ssot.Attribute
	UsePrivatelinkEndpoint      ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("AZURE_STORAGE_QUEUE"),
	AzureStorageQueuePrimaryUri: ssot.Attribute{
		Name:        "azure_storage_queue_primary_uri",
		Type:        ssot.AttrString,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the URL of the Azure Queue Storage queue that receives the Event Grid notifications, in the format `https://<storage_queue_account>.queue.core.windows.net/<storage_queue_name>`. One integration supports one queue.",
	},
	AzureTenantId: ssot.Attribute{
		Name:        "azure_tenant_id",
		Type:        ssot.AttrString,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the ID of the Azure Active Directory tenant that Snowflake uses to generate the consent URL for the Event Grid subscription.",
	},
	UsePrivatelinkEndpoint: ssot.Attribute{
		Name:        "use_privatelink_endpoint",
		Type:        ssot.AttrBool,
		ForceNew:    true,
		Description: "Specifies whether to use private connectivity to the queue.",
	},
}

// NotificationIntegrationInboundAzureStorageQueue documentation gaps:
//   - The page title and the intro say Azure Event Grid, the syntax says AZURE_STORAGE_QUEUE.
//   - ALTER cannot change the queue URI and the tenant ID, so both are ForceNew.
//   - There is no ALTER UNSET ENABLED, so ENABLED is only set.
//   - The DESCRIBE properties, and whether USE_PRIVATELINK_ENDPOINT is among them, are not documented.
var NotificationIntegrationInboundAzureStorageQueue = ssot.Object{
	Name:       "NotificationIntegrationInboundAzureStorageQueue",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration},
	IdType:     "AccountObjectIdentifier",
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
		NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
		NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
		NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
		NotificationIntegrationAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-azure",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
			&NotificationIntegrationAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-inbound-azure",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationAttrs.Comment,
			),
			ssot.AlterUnset(
				&NotificationIntegrationAttrs.Comment,
			),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
		},
	},
	Show: ssot.OutputSpec{Columns: notificationIntegrationShowColumns},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Id,
			&NotificationIntegrationAttrs.Enabled,
			&NotificationIntegrationAttrs.Direction,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
			&NotificationIntegrationAttrs.Comment,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
		},
	},
}
