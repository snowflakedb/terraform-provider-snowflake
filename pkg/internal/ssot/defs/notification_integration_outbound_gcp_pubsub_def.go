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
		ForceNew:    true,
		Description: "Specifies the ID of the Pub/Sub topic that Snowflake sends the notifications to.",
	},
}

// NotificationIntegrationOutboundGcpPubsub documentation gaps:
//   - The ALTER syntax block has GCP_PUBSUB_SUBSCRIPTION_NAME, which belongs to the inbound variant, and the parameter
//     description names GCP_PUBSUB_TOPIC_NAME. The topic is treated as not alterable (ForceNew) until a probe shows otherwise.
//   - The feature is limited to Snowflake accounts hosted on Google Cloud.
var NotificationIntegrationOutboundGcpPubsub = ssot.Object{
	Name:       "NotificationIntegrationOutboundGcpPubsub",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration},
	IdType:     "AccountObjectIdentifier",
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationOutboundGcpPubsubAttrs.NotificationProvider,
		NotificationIntegrationOutboundGcpPubsubAttrs.Direction,
		NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
		NotificationIntegrationAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-gcp",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationOutboundGcpPubsubAttrs.Direction,
			&NotificationIntegrationOutboundGcpPubsubAttrs.NotificationProvider,
			&NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
			&NotificationIntegrationAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-outbound-gcp",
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
			&NotificationIntegrationOutboundGcpPubsubAttrs.Direction,
			&NotificationIntegrationOutboundGcpPubsubAttrs.NotificationProvider,
			&NotificationIntegrationAttrs.Comment,
			&NotificationIntegrationOutboundGcpPubsubAttrs.GcpPubsubTopicName,
		},
	},
}
