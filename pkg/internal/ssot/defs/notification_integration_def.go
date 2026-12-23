package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationDirection = ssot.NewEnum(
	"NotificationIntegrationDirection", "NotificationIntegrationDirections",
	"INBOUND", "OUTBOUND",
)

var NotificationIntegrationNotificationProvider = ssot.NewEnum(
	"NotificationIntegrationNotificationProvider", "NotificationIntegrationNotificationProviders",
	"AWS_SNS", "GCP_PUBSUB", "AZURE_STORAGE_QUEUE", "AZURE_EVENT_GRID",
)

// NotificationIntegrationAttrs are the fields that every notification integration variant has. The variants point at them,
// so SHOW and DESCRIBE Columns of every variant are the same definitions.
var NotificationIntegrationAttrs = struct {
	Enabled   ssot.Attribute
	Comment   ssot.Attribute
	Id        ssot.Attribute
	Name      ssot.Attribute
	Type      ssot.Attribute
	Category  ssot.Attribute
	CreatedOn ssot.Attribute
	Direction ssot.Attribute
	// NotificationProvider is a DESCRIBE property of the queue variants.
	NotificationProvider ssot.Attribute
	// The access values that Snowflake generates for the integration. They are only in DESCRIBE.
	AwsSnsIamUserArn        ssot.Attribute
	AwsSnsExternalId        ssot.Attribute
	AzureConsentUrl         ssot.Attribute
	AzureMultiTenantAppName ssot.Attribute
	GcpPubsubServiceAccount ssot.Attribute
}{
	// TODO(SNOW-4663123): ENABLED is required in CREATE although the docs give it a default, and UNSET ENABLED does not reset it on the queue variants.
	Enabled: ssot.Attribute{
		Name:        "enabled",
		Type:        ssot.AttrBool,
		Required:    true,
		Description: "Specifies whether the notification integration is enabled. `false` suspends it, and every integration between Snowflake and a third-party service that uses it fails until it is enabled again.",
	},
	Comment: ssot.Attribute{
		Name:         "comment",
		Type:         ssot.AttrString,
		Description:  "Specifies a comment for the notification integration.",
		OptionalInDb: true,
	},
	Id:        ssot.Attribute{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", Readonly: true},
	Name:      ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	Type:      ssot.Attribute{Name: "type", Type: ssot.AttrString, Readonly: true},
	Category:  ssot.Attribute{Name: "category", Type: ssot.AttrString, Readonly: true},
	CreatedOn: ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Direction: ssot.Attribute{
		Name:     "direction",
		Type:     ssot.AttrEnum,
		Enum:     NotificationIntegrationDirection,
		Readonly: true,
	},
	NotificationProvider: ssot.Attribute{
		Name:     "notification_provider",
		Type:     ssot.AttrEnum,
		Enum:     NotificationIntegrationNotificationProvider,
		Readonly: true,
	},
	AwsSnsIamUserArn:        ssot.Attribute{Name: "aws_sns_iam_user_arn", Type: ssot.AttrString, Readonly: true},
	AwsSnsExternalId:        ssot.Attribute{Name: "aws_sns_external_id", Type: ssot.AttrString, Readonly: true},
	AzureConsentUrl:         ssot.Attribute{Name: "azure_consent_url", Type: ssot.AttrString, Readonly: true},
	AzureMultiTenantAppName: ssot.Attribute{Name: "azure_multi_tenant_app_name", Type: ssot.AttrString, Readonly: true},
	GcpPubsubServiceAccount: ssot.Attribute{Name: "gcp_pubsub_service_account", Type: ssot.AttrString, Readonly: true},
}

// notificationIntegrationDescribeRowAttrs are the columns of a DESCRIBE row. Snowflake describes every notification
// integration as a list of properties, which the details of each variant are parsed from.
var notificationIntegrationDescribeRowAttrs = struct {
	Property        ssot.Attribute
	PropertyType    ssot.Attribute
	PropertyValue   ssot.Attribute
	PropertyDefault ssot.Attribute
}{
	Property:        ssot.Attribute{Name: "property", Type: ssot.AttrString, Readonly: true},
	PropertyType:    ssot.Attribute{Name: "property_type", Type: ssot.AttrString, Readonly: true},
	PropertyValue:   ssot.Attribute{Name: "property_value", Type: ssot.AttrString, Readonly: true},
	PropertyDefault: ssot.Attribute{Name: "property_default", Type: ssot.AttrString, Readonly: true},
}

// The fixed texts of the queue variants. TYPE is not a fixed attribute because its SHOW value differs from the one that CREATE sends.
var (
	notificationIntegrationTypeQueue = ssot.Attribute{Name: "type_queue", SqlOnly: true, CreateSql: ssot.StaticSQL("notificationType", "TYPE = QUEUE")}
)

// notificationIntegrationFixedDirection is the DIRECTION that a variant always sends.
func notificationIntegrationFixedDirection(value string) ssot.Attribute {
	return ssot.Attribute{
		Name:        "direction",
		Type:        ssot.AttrEnum,
		Enum:        NotificationIntegrationDirection,
		FixedValue:  value,
		Description: "Specifies the direction of the notifications. This field is used for checking external changes and recreating the resource if needed.",
	}
}

// notificationIntegrationFixedNotificationProvider is the NOTIFICATION_PROVIDER that a variant always sends.
func notificationIntegrationFixedNotificationProvider(value string) ssot.Attribute {
	return ssot.Attribute{
		Name:        "notification_provider",
		Type:        ssot.AttrEnum,
		Enum:        NotificationIntegrationNotificationProvider,
		FixedValue:  value,
		Description: "Specifies the notification provider. This field is used for checking external changes and recreating the resource if needed.",
	}
}

// notificationIntegrationQueueComment is the comment of the queue variants. Their ALTER UNSET COMMENT succeeds and does not
// change the comment, and neither does UNSET ENABLED, so the comment is removed with SET COMMENT = ”.
// TODO(SNOW-4663121): use UNSET COMMENT once Snowflake applies it for queue notification integrations.
var notificationIntegrationQueueComment = ssot.Attribute{
	Name:          "comment",
	Type:          ssot.AttrString,
	Description:   "Specifies a comment for the notification integration.",
	OptionalInDb:  true,
	UpdateMapping: ssot.StringAttributeUpdateSetOnly,
	SetSql:        ssot.StringParameter(ssot.AllowEmpty()),
}

// notificationIntegrationShowColumns are the SHOW columns of the variants, which are the same for every one of them.
var notificationIntegrationShowColumns = []*ssot.Attribute{
	&NotificationIntegrationAttrs.Name,
	&NotificationIntegrationAttrs.Type,
	&NotificationIntegrationAttrs.Category,
	&NotificationIntegrationAttrs.Enabled,
	&NotificationIntegrationAttrs.Comment,
	&NotificationIntegrationAttrs.CreatedOn,
	&NotificationIntegrationAttrs.Direction,
}

// notificationIntegrationDescribeColumns are the DESCRIBE columns of the base: the union of the columns of the variants.
// Each is the attribute of a variant.
var notificationIntegrationDescribeColumns = struct {
	Enabled                     ssot.Attribute
	Comment                     ssot.Attribute
	AllowedRecipients           ssot.Attribute
	DefaultRecipients           ssot.Attribute
	DefaultSubject              ssot.Attribute
	WebhookUrl                  ssot.Attribute
	WebhookSecret               ssot.Attribute
	WebhookBodyTemplate         ssot.Attribute
	WebhookHeaders              ssot.Attribute
	AzureStorageQueuePrimaryUri ssot.Attribute
	UsePrivatelinkEndpoint      ssot.Attribute
	GcpPubsubSubscriptionName   ssot.Attribute
	GcpPubsubTopicName          ssot.Attribute
	AwsSnsTopicArn              ssot.Attribute
	AwsSnsRoleArn               ssot.Attribute
	AzureEventGridTopicEndpoint ssot.Attribute
	Queues                      ssot.Attribute
	Active                      ssot.Attribute
}{
	Enabled:                     readonlyColumn(NotificationIntegrationAttrs.Enabled),
	Comment:                     readonlyColumn(NotificationIntegrationAttrs.Comment),
	AllowedRecipients:           readonlyColumn(NotificationIntegrationEmailAttrs.AllowedRecipients),
	DefaultRecipients:           readonlyColumn(NotificationIntegrationEmailAttrs.DefaultRecipients),
	DefaultSubject:              readonlyColumn(NotificationIntegrationEmailAttrs.DefaultSubject),
	WebhookUrl:                  readonlyColumn(NotificationIntegrationWebhookAttrs.WebhookUrl),
	WebhookSecret:               readonlyColumn(NotificationIntegrationWebhookAttrs.WebhookSecret),
	WebhookBodyTemplate:         readonlyColumn(NotificationIntegrationWebhookAttrs.WebhookBodyTemplate),
	WebhookHeaders:              readonlyColumn(NotificationIntegrationWebhookAttrs.DescribeWebhookHeaders),
	AzureStorageQueuePrimaryUri: readonlyColumn(NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri),
	UsePrivatelinkEndpoint:      readonlyColumn(NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint),
	GcpPubsubSubscriptionName:   readonlyColumn(NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName),
	GcpPubsubTopicName:          readonlyColumn(NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName),
	AwsSnsTopicArn:              readonlyColumn(NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsTopicArn),
	AwsSnsRoleArn:               readonlyColumn(NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsRoleArn),
	AzureEventGridTopicEndpoint: readonlyColumn(NotificationIntegrationOutboundAzureEventGridAttrs.AzureEventGridTopicEndpoint),
	Queues:                      readonlyColumn(NotificationIntegrationInboundMultiQueueAttrs.DescribeQueues),
	Active:                      readonlyColumn(NotificationIntegrationInboundMultiQueueAttrs.Active),
}

// NotificationIntegration is the base of the notification integration variants. All of them are the same Snowflake object,
// NOTIFICATION INTEGRATION, and share one SDK interface, which is built from this object.
//
// TODO(SNOW-1016561): all integrations reuse almost the same show, drop, and describe. For now each definition copies them. Consider reusing.
//
// ALTER RENAME TO is rejected for every variant (001003).
// ALTER UNSET ENABLED resets it on email and webhook only. The other variants accept it and keep the value.
var NotificationIntegration = ssot.Object{
	Name:        "NotificationIntegration",
	NamePlural:  "NotificationIntegrations",
	IdType:      "AccountObjectIdentifier",
	BaseVariant: &ssot.BaseVariant{NotResource: true},
	// The data source reads the integrations of every variant, and its DESCRIBE output is the union of their properties.
	PreviewFeature: true,
	Generators: []ssot.GeneratorOption{
		ssot.WithAllGenerators(
			ssot.WithDataSource(
				ssot.DataSourceInProductionProvider(),
				ssot.DataSourceAdditionalDescribeOutputDescription("The output is the union of the DESCRIBE properties of all notification integration types, so a property that a type does not have is empty. `notification_provider` is empty for Google Cloud Pub/Sub integrations, because Snowflake does not return it. The webhook URL and headers can contain secrets, so they are not in the output."),
			),
			ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe(ssot.ShowOutputDescribeSkipFields(&notificationIntegrationDescribeColumns.WebhookHeaders, &notificationIntegrationDescribeColumns.Queues))),
			ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe(ssot.SchemaDescribeManualFields(&notificationIntegrationDescribeColumns.Queues))),
			ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeMethod("DescribeDetails"), ssot.ObjectAssertDescribeNestedField(&notificationIntegrationDescribeColumns.WebhookHeaders), ssot.ObjectAssertDescribeNestedField(&notificationIntegrationDescribeColumns.Queues))),
		),
		ssot.WithSdk(
			ssot.SdkCreateForVariants(),
			ssot.SdkAlterForVariants(),
			ssot.SdkShow(ssot.SdkShowOptionalLike()),
			ssot.SdkDrop(ssot.SdkDropDoc("https://docs.snowflake.com/en/sql-reference/sql/drop-integration")),
			ssot.SdkDescribe(ssot.SdkDescribeDetailsForVariants(), ssot.SdkDescribeDetails(
				ssot.SdkDescribeDetailsMethod(),
				ssot.SdkDescribeDetailsNestedField(&notificationIntegrationDescribeColumns.WebhookHeaders, &notificationIntegrationDescribeColumns.Queues),
				// Snowflake can add DESCRIBE properties without a provider release.
				ssot.SdkDescribeDetailsParseIgnoreUnknown(),
				ssot.SdkDescribeDetailsParse(
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.Enabled, "ENABLED"),
					ssot.DescribePropertyParsed(&NotificationIntegrationAttrs.Direction, "DIRECTION"),
					ssot.DescribePropertyParsed(&NotificationIntegrationAttrs.NotificationProvider, "NOTIFICATION_PROVIDER"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.Comment, "COMMENT"),
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.AllowedRecipients, "ALLOWED_RECIPIENTS"),
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.DefaultRecipients, "DEFAULT_RECIPIENTS"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.DefaultSubject, "DEFAULT_SUBJECT"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.WebhookUrl, "WEBHOOK_URL"),
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.WebhookSecret, "WEBHOOK_SECRET"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.WebhookBodyTemplate, "WEBHOOK_BODY_TEMPLATE"),
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.WebhookHeaders, "WEBHOOK_HEADERS"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.AzureStorageQueuePrimaryUri, "AZURE_STORAGE_QUEUE_PRIMARY_URI"),
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.UsePrivatelinkEndpoint, "USE_PRIVATELINK_ENDPOINT"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.GcpPubsubSubscriptionName, "GCP_PUBSUB_SUBSCRIPTION_NAME"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.GcpPubsubTopicName, "GCP_PUBSUB_TOPIC_NAME"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.AwsSnsTopicArn, "AWS_SNS_TOPIC_ARN"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.AwsSnsRoleArn, "AWS_SNS_ROLE_ARN"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.AzureEventGridTopicEndpoint, "AZURE_EVENT_GRID_TOPIC_ENDPOINT"),
					ssot.DescribePropertyParsed(&notificationIntegrationDescribeColumns.Queues, "QUEUES"),
					ssot.DescribeProperty(&notificationIntegrationDescribeColumns.Active, "ACTIVE"),
					ssot.DescribeProperty(&NotificationIntegrationAttrs.AwsSnsIamUserArn, "SF_AWS_IAM_USER_ARN"),
					ssot.DescribeProperty(&NotificationIntegrationAttrs.AwsSnsExternalId, "SF_AWS_EXTERNAL_ID"),
					ssot.DescribeProperty(&NotificationIntegrationAttrs.AzureConsentUrl, "AZURE_CONSENT_URL"),
					ssot.DescribeProperty(&NotificationIntegrationAttrs.AzureMultiTenantAppName, "AZURE_MULTI_TENANT_APP_NAME"),
					ssot.DescribeProperty(&NotificationIntegrationAttrs.GcpPubsubServiceAccount, "GCP_PUBSUB_SERVICE_ACCOUNT"),
				),
			)),
			ssot.SdkDefineFromSsot(),
		),
	},
	AdditionalEnums: []*ssot.Enum{
		NotificationIntegrationDirection,
		NotificationIntegrationNotificationProvider,
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Name,
			&NotificationIntegrationAttrs.Type,
			&NotificationIntegrationAttrs.Category,
			&notificationIntegrationDescribeColumns.Enabled,
			&notificationIntegrationDescribeColumns.Comment,
			&NotificationIntegrationAttrs.CreatedOn,
			&NotificationIntegrationAttrs.Direction,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Id,
			&notificationIntegrationDescribeColumns.Enabled,
			&NotificationIntegrationAttrs.Direction,
			&NotificationIntegrationAttrs.NotificationProvider,
			&notificationIntegrationDescribeColumns.Comment,
			&notificationIntegrationDescribeColumns.AllowedRecipients,
			&notificationIntegrationDescribeColumns.DefaultRecipients,
			&notificationIntegrationDescribeColumns.DefaultSubject,
			&notificationIntegrationDescribeColumns.WebhookUrl,
			&notificationIntegrationDescribeColumns.WebhookSecret,
			&notificationIntegrationDescribeColumns.WebhookBodyTemplate,
			&notificationIntegrationDescribeColumns.WebhookHeaders,
			&notificationIntegrationDescribeColumns.AzureStorageQueuePrimaryUri,
			&notificationIntegrationDescribeColumns.UsePrivatelinkEndpoint,
			&notificationIntegrationDescribeColumns.GcpPubsubSubscriptionName,
			&notificationIntegrationDescribeColumns.GcpPubsubTopicName,
			&notificationIntegrationDescribeColumns.AwsSnsTopicArn,
			&notificationIntegrationDescribeColumns.AwsSnsRoleArn,
			&notificationIntegrationDescribeColumns.AzureEventGridTopicEndpoint,
			&notificationIntegrationDescribeColumns.Queues,
			&notificationIntegrationDescribeColumns.Active,
			&NotificationIntegrationAttrs.AwsSnsIamUserArn,
			&NotificationIntegrationAttrs.AwsSnsExternalId,
			&NotificationIntegrationAttrs.AzureConsentUrl,
			&NotificationIntegrationAttrs.AzureMultiTenantAppName,
			&NotificationIntegrationAttrs.GcpPubsubServiceAccount,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&notificationIntegrationDescribeRowAttrs.Property,
			&notificationIntegrationDescribeRowAttrs.PropertyType,
			&notificationIntegrationDescribeRowAttrs.PropertyValue,
			&notificationIntegrationDescribeRowAttrs.PropertyDefault,
		},
	},
}
