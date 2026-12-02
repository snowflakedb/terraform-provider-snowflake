package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationOutboundAzureEventGridAttrs = struct {
	NotificationProvider        ssot.Attribute
	Direction                   ssot.Attribute
	AzureEventGridTopicEndpoint ssot.Attribute
	AzureTenantId               ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("AZURE_EVENT_GRID"),
	Direction:            notificationIntegrationFixedDirection("OUTBOUND"),
	AzureEventGridTopicEndpoint: ssot.Attribute{
		Name:        "azure_event_grid_topic_endpoint",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the endpoint of the Event Grid topic that Snowflake sends the notifications to.",
	},
	AzureTenantId: ssot.Attribute{
		Name:        "azure_tenant_id",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the ID of the Azure Active Directory tenant that Snowflake uses to generate the consent URL for the topic.",
	},
}

// NotificationIntegrationOutboundAzureEventGrid:
//   - The CREATE syntax block has a semicolon before COMMENT.
//   - DESCRIBE has AZURE_CONSENT_URL and AZURE_MULTI_TENANT_APP_NAME, and does not return AZURE_TENANT_ID.
var NotificationIntegrationOutboundAzureEventGrid = ssot.Object{
	Name:       "NotificationIntegrationOutboundAzureEventGrid",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeOutboundAzureEventGrid"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationOutboundAzureEventGridAttrs.NotificationProvider,
		NotificationIntegrationOutboundAzureEventGridAttrs.Direction,
		NotificationIntegrationOutboundAzureEventGridAttrs.AzureEventGridTopicEndpoint,
		NotificationIntegrationOutboundAzureEventGridAttrs.AzureTenantId,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-azure",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationOutboundAzureEventGridAttrs.Direction,
			&NotificationIntegrationOutboundAzureEventGridAttrs.NotificationProvider,
			&NotificationIntegrationOutboundAzureEventGridAttrs.AzureEventGridTopicEndpoint,
			&NotificationIntegrationOutboundAzureEventGridAttrs.AzureTenantId,
			&notificationIntegrationQueueComment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-outbound-azure",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationOutboundAzureEventGridAttrs.AzureEventGridTopicEndpoint,
				&NotificationIntegrationOutboundAzureEventGridAttrs.AzureTenantId,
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
			&NotificationIntegrationOutboundAzureEventGridAttrs.Direction,
			&NotificationIntegrationOutboundAzureEventGridAttrs.NotificationProvider,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationOutboundAzureEventGridAttrs.AzureEventGridTopicEndpoint,
			&NotificationIntegrationAttrs.AzureConsentUrl,
			&NotificationIntegrationAttrs.AzureMultiTenantAppName,
		},
	},
}
