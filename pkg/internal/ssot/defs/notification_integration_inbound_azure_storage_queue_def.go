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
		Description: "Specifies the ID of the Azure Active Directory tenant that Snowflake uses to generate the consent URL for the Event Grid subscription.",
	},
	UsePrivatelinkEndpoint: ssot.Attribute{
		Name:        "use_privatelink_endpoint",
		Type:        ssot.AttrBool,
		ForceNew:    true,
		Description: "Specifies whether to use private connectivity to the queue.",
	},
}

// NotificationIntegrationInboundAzureStorageQueue:
//   - ALTER SET AZURE_TENANT_ID is accepted and not documented. SET AZURE_STORAGE_QUEUE_PRIMARY_URI and USE_PRIVATELINK_ENDPOINT are rejected (001420).
//   - USE_PRIVATELINK_ENDPOINT = TRUE fails on the default account (0A000) and on the Azure account (000005, privatelink not provisioned).
//   - ALTER UNSET ENABLED and UNSET COMMENT succeed and do not change the value.
var NotificationIntegrationInboundAzureStorageQueue = ssot.Object{
	Name:       "NotificationIntegrationInboundAzureStorageQueue",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeInboundAzureStorageQueue"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
		NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
		NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
		NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
		notificationIntegrationQueueComment,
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
			&notificationIntegrationQueueComment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-inbound-azure",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
				&notificationIntegrationQueueComment,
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
			&notificationIntegrationQueueComment,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
			&NotificationIntegrationAttrs.AzureConsentUrl,
			&NotificationIntegrationAttrs.AzureMultiTenantAppName,
		},
	},
}
