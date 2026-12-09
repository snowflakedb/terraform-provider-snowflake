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
//   - DIRECTION = OUTBOUND is required in CREATE. The outbound variant exists only on an Azure account on prod.
//   - DESCRIBE has AZURE_CONSENT_URL and AZURE_MULTI_TENANT_APP_NAME, and does not return AZURE_TENANT_ID.
var NotificationIntegrationOutboundAzureEventGrid = ssot.Object{
	Name:           "NotificationIntegrationOutboundAzureEventGrid",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage outbound Azure Event Grid notification integrations. For more information, check [outbound Azure Event Grid notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-azure)." +
		" In production, Snowflake creates it only on an account hosted on Azure, and rejects it on an account hosted on another cloud. `azure_consent_url` and `azure_multi_tenant_app_name` in `describe_output` are the values for granting access to the topic. DESCRIBE does not return the tenant, so `azure_tenant_id` is read from the consent URL. The direction and the provider cannot be changed, so an integration replaced outside of Terraform with one of another direction or provider is recreated. Snowflake ignores `UNSET COMMENT` for queue integrations, so removing `comment` sets it to an empty string. Snowflake does not rename notification integrations, so a change of `name` recreates the integration.",
	DescribeFailRead: true,
	// DESCRIBE does not return the tenant, so it is read from the consent URL. An imported integration has no azure_tenant_id in the state when the URL cannot be read, which the extension suppresses.
	AttributesModification: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another direction or provider. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationOutboundAzureEventGridRecreateWhenProviderChanged",
		"notificationIntegrationOutboundAzureEventGridRecreateWhenDirectionChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateOutboundAzureEventGridNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "OutboundAzureEventGridNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeOutboundAzureEventGrid"))),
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
		ssot.WithSetStateToValuesFromConfig(ssot.Omitted()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Omitted()),
		ssot.WithHandleExternalChangesInDescribe(ssot.ExtCall()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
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
