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
}{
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
	AzureTenantId               ssot.Attribute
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
	AzureTenantId:               readonlyColumn(NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId),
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
// The documentation gaps are in the definitions of the variants.
var NotificationIntegration = ssot.Object{
	Name:        "NotificationIntegration",
	NamePlural:  "NotificationIntegrations",
	IdType:      "AccountObjectIdentifier",
	BaseVariant: &ssot.BaseVariant{NotResource: true},
	Generators: []ssot.GeneratorOption{
		ssot.WithSdk(
			ssot.SdkCreateForVariants(),
			ssot.SdkShow(ssot.SdkShowOptionalLike()),
			ssot.SdkDrop(ssot.SdkDropDoc("https://docs.snowflake.com/en/sql-reference/sql/drop-integration")),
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
			&notificationIntegrationDescribeColumns.AzureTenantId,
			&notificationIntegrationDescribeColumns.UsePrivatelinkEndpoint,
			&notificationIntegrationDescribeColumns.GcpPubsubSubscriptionName,
			&notificationIntegrationDescribeColumns.GcpPubsubTopicName,
			&notificationIntegrationDescribeColumns.AwsSnsTopicArn,
			&notificationIntegrationDescribeColumns.AwsSnsRoleArn,
			&notificationIntegrationDescribeColumns.AzureEventGridTopicEndpoint,
			&notificationIntegrationDescribeColumns.Queues,
			&notificationIntegrationDescribeColumns.Active,
		},
	},
}
