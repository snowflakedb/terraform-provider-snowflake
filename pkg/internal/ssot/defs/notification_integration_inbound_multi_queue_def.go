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
	Name:                        ssot.Attribute{Name: "name", Type: ssot.AttrString, Required: true, ForceNew: true, Description: "Specifies the name of the queue. `active` refers to it.", CreateSql: ssot.StringParameter(ssot.Required())},
	AwsSnsTopicArn:              ssot.Attribute{Name: "aws_sns_topic_arn", Type: ssot.AttrString, Required: true, ForceNew: true, Description: "Specifies the ARN of the Amazon SNS topic that receives the S3 event notifications."},
	GcpPubsubSubscriptionName:   ssot.Attribute{Name: "gcp_pubsub_subscription_name", Type: ssot.AttrString, Required: true, ForceNew: true, Description: "Specifies the ID of the Pub/Sub subscription."},
	AzureStorageQueuePrimaryUri: ssot.Attribute{Name: "azure_storage_queue_primary_uri", Type: ssot.AttrString, Required: true, ForceNew: true, Description: "Specifies the URL of the Azure Queue Storage queue."},
	AzureTenantId:               ssot.Attribute{Name: "azure_tenant_id", Type: ssot.AttrString, Required: true, ForceNew: true, Description: "Specifies the ID of the Microsoft Entra ID tenant."},
}

// notificationIntegrationInboundMultiQueueFixedType is the type that the resource always creates. SHOW reports it in the type column.
var notificationIntegrationInboundMultiQueueFixedType = ssot.Attribute{
	Name:        "type",
	Type:        ssot.AttrString,
	FixedValue:  "MULTI_QUEUE",
	Description: "Specifies the type of the notification integration. This field is used for checking the type of an imported integration.",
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
		Type:        ssot.AttrSet,
		Required:    true,
		ForceNew:    true,
		SkipCreate:  true,
		Description: "Specifies the queues of the integration, usually one for each storage location of the multi-location storage integration. The queues can use different cloud providers. By default, at most two queues are allowed. The queues cannot be changed in place: adding, removing, or changing a queue replaces the integration, which invalidates every pipe that uses it. Every value is compared exactly with the one Snowflake returns, so a value that Snowflake returns in another form also replaces the integration. A replacement of the integration made outside of Terraform with the same queues is not detected. The private link setting that Snowflake returns for a queue is not managed, because a queue cannot set it.",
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
		Name:     "active",
		Type:     ssot.AttrString,
		Required: true,
		// Snowflake rejects every SET without ACTIVE, so the SET always carries it.
		// TODO(SNOW-4663124): make it optional in SET once Snowflake accepts a SET without it.
		SetSql:      ssot.StringParameter(ssot.Required()),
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
//   - The queues are ForceNew and compared exactly, so a value that Snowflake normalizes is a permanent replacement (not seen with the values of the tests). A replacement made outside of Terraform with the same queues is not detected.
//   - A queue accepts only its name and the fields of its provider, but DESCRIBE returns USE_PRIVATELINK_ENDPOINT for it. The resource does not model it, so a queue that has it enabled (not seen) would lose it when the integration is recreated.
//   - ALTER SET without ACTIVE is rejected (394234), also for ENABLED and COMMENT alone.
//   - ALTER UNSET COMMENT and UNSET ENABLED succeed and do not change the value, although the page has no UNSET.
//   - DESCRIBE returns QUEUES as a list of maps in an order that is not the one of CREATE, so the resource models the queues as a set. An Azure queue also has AZURE_TENANT_ID, USE_PRIVATELINK_ENDPOINT, AZURE_CONSENT_URL, and AZURE_MULTI_TENANT_APP_NAME.
var NotificationIntegrationInboundMultiQueue = ssot.Object{
	Name:           "NotificationIntegrationInboundMultiQueue",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage inbound multi-queue notification integrations, which pair the queues of every storage location of a multi-location storage integration. For more information, check [multi-queue notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-multi-queue)." +
		" The `queues` cannot be changed: adding, removing, or changing a queue replaces the integration, which invalidates every pipe that uses it. They are compared with what Snowflake returns, so a value that Snowflake returns in another form also replaces the integration, and a replacement made outside of Terraform with the same queues is not detected. `active` has to be the name of one of the queues, including the case. It can be changed in place, and Snowflake rejects every change without it, so the provider sends it with every update. By default, at most two queues are allowed. Snowflake ignores `UNSET COMMENT` for queue integrations, so removing `comment` sets it to an empty string. Snowflake does not rename notification integrations, so a change of `name` recreates the integration.",
	DescribeFailRead: true,
	// The queue of each provider has its own fields, and a queue has exactly one provider. The schema and the validation of the queues are in the extension.
	AttributesModification: true,
	// The provider fields of a queue are validated in the extension. Replacing the integration outside of Terraform with one of another type is detected by the queues, which are ForceNew and read from DESCRIBE.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationInboundMultiQueueValidateQueues",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateInboundMultiQueueNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "InboundMultiQueueNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithAllGenerators(
			ssot.WithModel(ssot.ModelRequestType(&NotificationIntegrationInboundMultiQueueAttrs.Queues, "[]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest")),
			ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe(ssot.SchemaDescribeManualFields(&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues))),
			ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeInboundMultiQueue"), ssot.ObjectAssertDescribeNestedField(&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues))),
		),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails(ssot.SdkDescribeDetailsNestedField(&NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues)))),
	},
	// TODO [after the provider registration]: derive AlterUnsetInSdk and HandleExternalChanges as omitted when the ALTER spec has no UNSET clause and nothing needs external changes, so the variants do not list them.
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.ExtCall()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithSetDescribeOutput(ssot.Generated()),
		ssot.WithDescribeOutputSet(ssot.ExtCall()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		notificationIntegrationInboundMultiQueueFixedType,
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
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-multi-queue",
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
