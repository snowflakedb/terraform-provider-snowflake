package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationInboundAzureStorageQueueAttrs = struct {
	NotificationProvider        ssot.Attribute
	AzureStorageQueuePrimaryUri ssot.Attribute
	AzureTenantId               ssot.Attribute
	UsePrivatelinkEndpoint      ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("AZURE_STORAGE_QUEUE"),
	AzureStorageQueuePrimaryUri: ssot.Attribute{
		Name:        "azure_storage_queue_primary_uri",
		Type:        ssot.AttrString,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the URL of the Azure Queue Storage queue that receives the Event Grid notifications, in the format `https://<storage_queue_account>.queue.core.windows.net/<storage_queue_name>`. One integration supports one queue.",
	},
	AzureTenantId: ssot.Attribute{
		Name:        "azure_tenant_id",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the ID of the Azure Active Directory tenant that Snowflake uses to generate the consent URL for the Event Grid subscription.",
	},
	UsePrivatelinkEndpoint: ssot.Attribute{
		Name:          "use_privatelink_endpoint",
		Type:          ssot.AttrBool,
		ForceNew:      true,
		ServerDefault: true,
		Description:   "Specifies whether to use private connectivity to the queue.",
	},
}

// NotificationIntegrationInboundAzureStorageQueue:
//   - ALTER SET AZURE_TENANT_ID is accepted and not documented. SET AZURE_STORAGE_QUEUE_PRIMARY_URI and USE_PRIVATELINK_ENDPOINT are rejected (001420).
//   - USE_PRIVATELINK_ENDPOINT = TRUE fails on the default account (0A000) and on the Azure account (000005, privatelink not provisioned).
//   - ALTER UNSET ENABLED and UNSET COMMENT succeed and do not change the value.
//   - CREATE rejects DIRECTION (001420), so the direction is not sent. The inbound direction is implied by the provider.
var NotificationIntegrationInboundAzureStorageQueue = ssot.Object{
	Name:           "NotificationIntegrationInboundAzureStorageQueue",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage inbound Azure Storage Queue notification integrations. For more information, check [inbound Azure Storage Queue notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-azure)." +
		" `azure_storage_queue_primary_uri` and `use_privatelink_endpoint` cannot be changed, so a change recreates the integration; `use_privatelink_endpoint = true` needs a private link endpoint and has not been tested. `azure_tenant_id` is updated in place, which the ALTER page does not list but Snowflake accepts, and DESCRIBE does not return it, so it is read from the consent URL. `azure_consent_url` and `azure_multi_tenant_app_name` in `describe_output` are the values for granting access to the queue. An integration replaced outside of Terraform with one of another provider is recreated. Snowflake ignores `UNSET COMMENT` for queue integrations, so removing `comment` sets it to an empty string. Snowflake does not rename notification integrations, so a change of `name` recreates the integration.",
	DescribeFailRead: true,
	// DESCRIBE does not return the tenant, so it is read from the consent URL. An imported integration has no azure_tenant_id in the state when the URL cannot be read, which the extension suppresses.
	AttributesModification: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another provider. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationInboundAzureStorageQueueRecreateWhenProviderChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateInboundAzureStorageQueueNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "InboundAzureStorageQueueNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeInboundAzureStorageQueue"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	// TODO [next PRs]: derive AlterUnsetInSdk and HandleExternalChanges as omitted when the ALTER spec has no UNSET clause and nothing needs external changes, so the variants do not list them. HandleExternalChangesInDescribe is omitted by default.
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
		ssot.WithSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Omitted()),
		ssot.WithHandleExternalChangesInDescribe(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
		NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
		NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
		NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-inbound-azure",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
			&notificationIntegrationQueueComment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-inbound-azure",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureTenantId,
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
			&NotificationIntegrationInboundAzureStorageQueueAttrs.NotificationProvider,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.AzureStorageQueuePrimaryUri,
			&NotificationIntegrationInboundAzureStorageQueueAttrs.UsePrivatelinkEndpoint,
			&NotificationIntegrationAttrs.AzureConsentUrl,
			&NotificationIntegrationAttrs.AzureMultiTenantAppName,
		},
	},
}
