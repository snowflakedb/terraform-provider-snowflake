package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationOutboundGcpPubsubAttrs = struct {
	NotificationProvider ssot.Attribute
	Direction            ssot.Attribute
	GcpPubsubTopicName   ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("GCP_PUBSUB"),
	Direction:            notificationIntegrationFixedDirection("OUTBOUND"),
	GcpPubsubTopicName: ssot.Attribute{
		Name:        "gcp_pubsub_topic_name",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the ID of the Pub/Sub topic that Snowflake sends the notifications to.",
	},
}

// NotificationIntegrationOutboundGcpPubsub:
//   - The ALTER syntax lists GCP_PUBSUB_SUBSCRIPTION_NAME in SET, which Snowflake rejects (001420). GCP_PUBSUB_TOPIC_NAME is accepted.
var NotificationIntegrationOutboundGcpPubsub = ssot.Object{
	Name:       "NotificationIntegrationOutboundGcpPubsub",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeOutboundGcpPubsub"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationOutboundGcpPubsubAttrs.NotificationProvider,
		NotificationIntegrationOutboundGcpPubsubAttrs.Direction,
		NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-gcp",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationOutboundGcpPubsubAttrs.Direction,
			&NotificationIntegrationOutboundGcpPubsubAttrs.NotificationProvider,
			&NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
			&notificationIntegrationQueueComment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-outbound-gcp",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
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
			&NotificationIntegrationOutboundGcpPubsubAttrs.Direction,
			&NotificationIntegrationOutboundGcpPubsubAttrs.NotificationProvider,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
			&NotificationIntegrationAttrs.GcpPubsubServiceAccount,
		},
	},
}
