package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// notificationIntegrationMultiQueueQueue are the fields of one queue. The queue of each cloud provider has its own fields.
var notificationIntegrationMultiQueueQueue = struct {
	Name                        ssot.Attribute
	AwsSnsTopicArn              ssot.Attribute
	GcpPubsubSubscriptionName   ssot.Attribute
	AzureStorageQueuePrimaryUri ssot.Attribute
	AzureTenantId               ssot.Attribute
}{
	Name:                        ssot.Attribute{Name: "name", Type: ssot.AttrString, Required: true, Description: "Specifies the name of the queue. `active` refers to it.", CreateSql: ssot.StringParameter(ssot.Required())},
	AwsSnsTopicArn:              ssot.Attribute{Name: "aws_sns_topic_arn", Type: ssot.AttrString, Required: true, Description: "Specifies the ARN of the Amazon SNS topic that receives the S3 event notifications."},
	GcpPubsubSubscriptionName:   ssot.Attribute{Name: "gcp_pubsub_subscription_name", Type: ssot.AttrString, Required: true, Description: "Specifies the ID of the Pub/Sub subscription."},
	AzureStorageQueuePrimaryUri: ssot.Attribute{Name: "azure_storage_queue_primary_uri", Type: ssot.AttrString, Required: true, Description: "Specifies the URL of the Azure Queue Storage queue."},
	AzureTenantId:               ssot.Attribute{Name: "azure_tenant_id", Type: ssot.AttrString, Required: true, Description: "Specifies the ID of the Microsoft Entra ID tenant."},
}

var NotificationIntegrationInboundMultiQueueAttrs = struct {
	Direction ssot.Attribute
	Queues    ssot.Attribute
	Active    ssot.Attribute
	// DescribeQueues is the QUEUES property of DESCRIBE. The elements are parsed from the property text of DESCRIBE.
	DescribeQueues ssot.Attribute
}{
	Direction: notificationIntegrationFixedDirection("INBOUND"),
	Queues: ssot.Attribute{
		Name:        "queues",
		Type:        ssot.AttrList,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the queues of the integration, usually one for each storage location of the multi-location storage integration. The queues can use different cloud providers. By default, at most two queues are allowed.",
		Elem: &ssot.Attribute{
			Type: ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(
				ssot.Parentheses(),
				ssot.WithVariants(
					ssot.Variant("AwsSns", &notificationIntegrationMultiQueueProviderAwsSns, &notificationIntegrationMultiQueueQueue.AwsSnsTopicArn),
					ssot.Variant("GcpPubsub", &notificationIntegrationMultiQueueProviderGcpPubsub, &notificationIntegrationMultiQueueQueue.GcpPubsubSubscriptionName),
					ssot.Variant("AzureStorageQueue", &notificationIntegrationMultiQueueProviderAzureStorageQueue, &notificationIntegrationMultiQueueQueue.AzureStorageQueuePrimaryUri, &notificationIntegrationMultiQueueQueue.AzureTenantId),
				),
			),
			Children: []ssot.Attribute{
				notificationIntegrationMultiQueueQueue.Name,
				notificationIntegrationMultiQueueQueue.AwsSnsTopicArn,
				notificationIntegrationMultiQueueQueue.GcpPubsubSubscriptionName,
				notificationIntegrationMultiQueueQueue.AzureStorageQueuePrimaryUri,
				notificationIntegrationMultiQueueQueue.AzureTenantId,
			},
		},
	},
	Active: ssot.Attribute{
		Name:        "active",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the name of the queue that is active in the current account. It has to match the name of one of the `queues`, including the case. Changing it rebinds every auto-ingest pipe that uses the integration.",
	},
	DescribeQueues: ssot.Attribute{Name: "describe_queues", ShowName: "queues", Type: ssot.AttrList, Readonly: true, Elem: &ssot.Attribute{Type: ssot.AttrString}},
}

var (
	notificationIntegrationMultiQueueProviderAwsSns            = ssot.Attribute{Name: "notification_provider_aws_sns", SqlOnly: true, CreateSql: ssot.StaticSQL("notificationProvider", "NOTIFICATION_PROVIDER = AWS_SNS")}
	notificationIntegrationMultiQueueProviderGcpPubsub         = ssot.Attribute{Name: "notification_provider_gcp_pubsub", SqlOnly: true, CreateSql: ssot.StaticSQL("notificationProvider", "NOTIFICATION_PROVIDER = GCP_PUBSUB")}
	notificationIntegrationMultiQueueProviderAzureStorageQueue = ssot.Attribute{Name: "notification_provider_azure_storage_queue", SqlOnly: true, CreateSql: ssot.StaticSQL("notificationProvider", "NOTIFICATION_PROVIDER = AZURE_STORAGE_QUEUE")}
	notificationIntegrationTypeMultiQueue                      = ssot.Attribute{Name: "type_multi_queue", SqlOnly: true, CreateSql: ssot.StaticSQL("notificationType", "TYPE = MULTI_QUEUE")}
)

// NotificationIntegrationInboundMultiQueue documentation gaps:
//   - ALTER requires ACTIVE in every SET that changes the integration, but not in SET TAG. The SDK cannot require an
//     attribute of a SET, so a SET without ACTIVE is rejected by Snowflake only.
//   - ALTER has no UNSET, and no rename.
//   - QUEUES and DIRECTION cannot be changed after creation.
//   - The DESCRIBE properties are not documented, only that the QUEUES row has the values to grant access on Google
//     Cloud and Azure.
//   - The SHOW type string of this variant is not documented.
//   - The queue has a NAME, a provider, and the provider fields, but how DESCRIBE shows them is unknown.
var NotificationIntegrationInboundMultiQueue = ssot.Object{
	Name:       "NotificationIntegrationInboundMultiQueue",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration},
	IdType:     "AccountObjectIdentifier",
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundMultiQueueAttrs.Direction,
		NotificationIntegrationInboundMultiQueueAttrs.Queues,
		NotificationIntegrationInboundMultiQueueAttrs.Active,
		NotificationIntegrationAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-multi-queue",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeMultiQueue,
			&NotificationIntegrationInboundMultiQueueAttrs.Direction,
			&NotificationIntegrationInboundMultiQueueAttrs.Queues,
			&NotificationIntegrationInboundMultiQueueAttrs.Active,
			&NotificationIntegrationAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-multi-queue",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationInboundMultiQueueAttrs.Active,
				&NotificationIntegrationAttrs.Enabled,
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
			&NotificationIntegrationInboundMultiQueueAttrs.Direction,
			&NotificationIntegrationAttrs.Comment,
			&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues,
			&NotificationIntegrationInboundMultiQueueAttrs.Active,
		},
	},
}
