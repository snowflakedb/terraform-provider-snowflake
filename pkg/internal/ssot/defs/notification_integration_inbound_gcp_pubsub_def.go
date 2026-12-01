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
		Description: "Specifies the ID of the Pub/Sub topic subscription that Snowflake reads the event messages from. One integration supports one subscription.",
	},
}

// NotificationIntegrationInboundGcpPubsub documentation gaps:
//   - The ALTER syntax block has GCP_PUBSUB_SUBSCRIPTION_NAME in SET, but the parameter description names GCP_PUBSUB_TOPIC_NAME.
//     The syntax is followed, and a probe has to confirm that the subscription can be changed.
var NotificationIntegrationInboundGcpPubsub = ssot.Object{
	Name:       "NotificationIntegrationInboundGcpPubsub",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration},
	IdType:     "AccountObjectIdentifier",
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
		NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
		NotificationIntegrationAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-gcp",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
			&NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
			&NotificationIntegrationAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-inbound-gcp",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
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
			&NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
			&NotificationIntegrationAttrs.Comment,
			&NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
		},
	},
}
