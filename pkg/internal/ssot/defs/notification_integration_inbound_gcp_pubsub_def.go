package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationInboundGcpPubsubAttrs = struct {
	NotificationProvider      ssot.Attribute
	Direction                 ssot.Attribute
	GcpPubsubSubscriptionName ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("GCP_PUBSUB"),
	Direction:            notificationIntegrationFixedDirection("INBOUND"),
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
//   - The CREATE syntax has no DIRECTION, but Snowflake accepts DIRECTION = INBOUND, so it is sent like the other fixed values.
var NotificationIntegrationInboundGcpPubsub = ssot.Object{
	Name:           "NotificationIntegrationInboundGcpPubsub",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage inbound Google Cloud Pub/Sub notification integrations. For more information, check [inbound Google Cloud Pub/Sub notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-gcp)." +
		" The provider sends `DIRECTION = INBOUND`, which the CREATE page does not list but Snowflake accepts. `gcp_pubsub_subscription_name` cannot be changed, so a change recreates the integration. `gcp_pubsub_service_account` in `describe_output` is the service account to grant access to the subscription. An integration replaced outside of Terraform with one of another direction or provider is recreated. Snowflake ignores `UNSET COMMENT` for queue integrations, so removing `comment` sets it to an empty string. Snowflake does not rename notification integrations, so a change of `name` recreates the integration.",
	DescribeFailRead: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another direction or provider. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationInboundGcpPubsubRecreateWhenProviderChanged",
		"notificationIntegrationInboundGcpPubsubRecreateWhenDirectionChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateInboundGcpPubsubNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "InboundGcpPubsubNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeInboundGcpPubsub"))),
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
		NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
		NotificationIntegrationInboundGcpPubsubAttrs.Direction,
		NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-gcp",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationInboundGcpPubsubAttrs.Direction,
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
			&NotificationIntegrationInboundGcpPubsubAttrs.Direction,
			&NotificationIntegrationInboundGcpPubsubAttrs.NotificationProvider,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationInboundGcpPubsubAttrs.GcpPubsubSubscriptionName,
			&NotificationIntegrationAttrs.GcpPubsubServiceAccount,
		},
	},
}
