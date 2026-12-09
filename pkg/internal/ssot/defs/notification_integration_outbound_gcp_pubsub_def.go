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
//   - DIRECTION = OUTBOUND is required in CREATE. The outbound variant exists only on a Google Cloud account on prod.
var NotificationIntegrationOutboundGcpPubsub = ssot.Object{
	Name:           "NotificationIntegrationOutboundGcpPubsub",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage outbound Google Cloud Pub/Sub notification integrations. For more information, check [outbound Google Cloud Pub/Sub notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-gcp)." +
		" In production, Snowflake creates it only on an account hosted on Google Cloud, and rejects it on an account hosted on another cloud. `gcp_pubsub_service_account` in `describe_output` is the service account to grant access to the topic. The direction and the provider cannot be changed, so an integration replaced outside of Terraform with one of another direction or provider is recreated. Snowflake ignores `UNSET COMMENT` for queue integrations, so removing `comment` sets it to an empty string. Snowflake does not rename notification integrations, so a change of `name` recreates the integration.",
	DescribeFailRead: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another direction or provider. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationOutboundGcpPubsubRecreateWhenProviderChanged",
		"notificationIntegrationOutboundGcpPubsubRecreateWhenDirectionChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateOutboundGcpPubsubNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "OutboundGcpPubsubNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeOutboundGcpPubsub"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.ExtCall()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.ExtCall()),
		ssot.WithSetDescribeOutput(ssot.Generated()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Omitted()),
		ssot.WithHandleExternalChangesInDescribe(ssot.Omitted()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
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
