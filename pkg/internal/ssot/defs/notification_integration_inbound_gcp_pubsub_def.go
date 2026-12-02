package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationInboundGcpPubsubAttrs = struct {
	NotificationProvider      ssot.Attribute
	GcpPubsubSubscriptionName ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("GCP_PUBSUB"),
	GcpPubsubSubscriptionName: ssot.Attribute{
		Name:        "gcp_pubsub_subscription_name",
		Type:        ssot.AttrString,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the ID of the Pub/Sub topic subscription that Snowflake reads the event messages from. One integration supports one subscription.",
	},
}

// NotificationIntegrationInboundGcpPubsub:
//   - The ALTER syntax lists GCP_PUBSUB_SUBSCRIPTION_NAME in SET, but Snowflake rejects it (001420).
var NotificationIntegrationInboundGcpPubsub = ssot.Object{
	Name:       "NotificationIntegrationInboundGcpPubsub",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeInboundGcpPubsub"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
		NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-gcp",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
			&NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
			&notificationIntegrationQueueComment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-inbound-gcp",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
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
			&NotificationIntegrationAttrs.Direction,
			&NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
			&NotificationIntegrationAttrs.GcpPubsubServiceAccount,
		},
	},
}
