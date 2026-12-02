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

// NotificationIntegrationInboundMultiQueue:
//   - ALTER SET without ACTIVE is rejected (394234), also for ENABLED and COMMENT alone.
//   - ALTER UNSET COMMENT and UNSET ENABLED succeed and do not change the value, although the page has no UNSET.
//   - DESCRIBE returns QUEUES as a list of maps in an order that is not the one of CREATE. An Azure queue also has AZURE_TENANT_ID, USE_PRIVATELINK_ENDPOINT, AZURE_CONSENT_URL, and AZURE_MULTI_TENANT_APP_NAME.
var NotificationIntegrationInboundMultiQueue = ssot.Object{
	Name:       "NotificationIntegrationInboundMultiQueue",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe(ssot.SchemaDescribeManualFields(&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues))),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeInboundMultiQueue"), ssot.ObjectAssertDescribeNestedField(&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails(ssot.SdkDescribeDetailsNestedField(&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues)))),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundMultiQueueAttrs.Direction,
		NotificationIntegrationInboundMultiQueueAttrs.Queues,
		NotificationIntegrationInboundMultiQueueAttrs.Active,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-multi-queue",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeMultiQueue,
			&NotificationIntegrationInboundMultiQueueAttrs.Direction,
			&NotificationIntegrationInboundMultiQueueAttrs.Queues,
			&NotificationIntegrationInboundMultiQueueAttrs.Active,
			&notificationIntegrationQueueComment,
		},
	},
	// TODO [next PRs]: support an ALTER attribute that every SET has to send (ACTIVE here), instead of the hand-written
	// additional validation of the SET struct and the resource sending the current value on every update.
	// TODO(SNOW-4663124): drop both once Snowflake accepts a SET without ACTIVE.
	Alter: ssot.AlterSpec{
		Doc:                      "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-multi-queue",
		SetAdditionalValidations: true,
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationInboundMultiQueueAttrs.Active,
				&NotificationIntegrationAttrs.Enabled,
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
			&NotificationIntegrationInboundMultiQueueAttrs.Direction,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues,
			&NotificationIntegrationInboundMultiQueueAttrs.Active,
		},
	},
}
