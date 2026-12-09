package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationWebhookAttrs = struct {
	WebhookUrl          ssot.Attribute
	WebhookSecret       ssot.Attribute
	WebhookBodyTemplate ssot.Attribute
	WebhookHeaders      ssot.Attribute
	// DescribeWebhookHeaders is the WEBHOOK_HEADERS property of DESCRIBE. The elements are parsed from the property text of DESCRIBE.
	DescribeWebhookHeaders ssot.Attribute
}{
	// webhook_url (a Slack URL contains the token) and the header values (they can hold a token) are left out of the DESCRIBE
	// schemas: the SDK cannot mark a field of describe_output sensitive. webhook_secret is only the name of a secret.
	WebhookUrl: ssot.Attribute{
		Name:         "webhook_url",
		Type:         ssot.AttrString,
		Required:     true,
		Sensitive:    true,
		SkipInSchema: true,
		Description:  "Specifies the URL of the webhook. It has to use HTTPS and match one of the supported services (Slack, Microsoft Teams, PagerDuty, Jira automation, ServiceNow). A secret in the URL can be replaced with the `SNOWFLAKE_WEBHOOK_SECRET` placeholder.",
	},
	WebhookSecret: ssot.Attribute{
		Name:           "webhook_secret",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "SchemaObjectIdentifier",
		OptionalInShow: true,
		CreateSql:      ssot.IdentifierKeyword("SchemaObjectIdentifier", ssot.Equals()),
		SetSql:         ssot.IdentifierKeyword("SchemaObjectIdentifier", ssot.Equals()),
		CreateMapping:  ssot.AttributeMappedValueCreate("sdk.ParseSchemaObjectIdentifier"),
		UpdateMapping:  ssot.AttributeMappedValueUpdate("sdk.ParseSchemaObjectIdentifier"),
		Description:    "Specifies the secret that replaces the `SNOWFLAKE_WEBHOOK_SECRET` placeholder in the URL, the body template, and the headers.",
	},
	WebhookBodyTemplate: ssot.Attribute{
		Name:        "webhook_body_template",
		Type:        ssot.AttrString,
		Description: "Specifies the template of the HTTP request body. `SNOWFLAKE_WEBHOOK_MESSAGE` is replaced with the text of the notification and `SNOWFLAKE_WEBHOOK_SECRET` with the secret. When it is set, `webhook_headers` has to set a matching `Content-Type`.",
	},
	WebhookHeaders: ssot.Attribute{
		Name:          "webhook_headers",
		Type:          ssot.AttrSet,
		Description:   "Specifies the HTTP headers sent with the request. `SNOWFLAKE_WEBHOOK_SECRET` in a value is replaced with the secret.",
		CreateSql:     ssot.ListOfObjects(ssot.Parentheses(), ssot.StructName("WebhookHeader")),
		UpdateMapping: ssot.SetValueUpdate("toNotificationIntegrationWebhookWebhookHeaders"),
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(),
			Children: []ssot.Attribute{
				{Name: "header", Type: ssot.AttrString, Required: true, Description: "Specifies the name of the header.", CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
				{Name: "header_value_separator", SqlOnly: true, CreateSql: ssot.StaticSQL("equals", "=")},
				{Name: "value", Type: ssot.AttrString, Required: true, Sensitive: true, Description: "Specifies the value of the header.", CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
			},
		},
	},
	DescribeWebhookHeaders: ssot.Attribute{Name: "describe_webhook_headers", ShowName: "webhook_headers", Type: ssot.AttrList, Readonly: true, SkipInSchema: true, Elem: &ssot.Attribute{Type: ssot.AttrString}},
}

// notificationIntegrationWebhookFixedType is the type that the resource always creates. SHOW reports it in the type column.
var notificationIntegrationWebhookFixedType = ssot.Attribute{
	Name:        "type",
	Type:        ssot.AttrString,
	FixedValue:  "WEBHOOK",
	Description: "Specifies the type of the notification integration. This field is used for checking external changes and recreating the resource if needed.",
}

var notificationIntegrationTypeWebhook = ssot.Attribute{
	Name:      "type_webhook",
	SqlOnly:   true,
	CreateSql: ssot.StaticSQL("notificationType", "TYPE = WEBHOOK"),
}

// NotificationIntegrationWebhook:
//   - The ALTER page does not list SET TAG and UNSET TAG.
//   - SHOW and DESCRIBE report DIRECTION = OUTBOUND.
//   - DESCRIBE returns WEBHOOK_HEADERS as a map sorted by header name, not in the order of CREATE, and without escaping, so a value with ", " cannot be told from the next entry.
//   - DESCRIBE returns WEBHOOK_SECRET as the fully qualified name, with a quoted name kept quoted, and empty when it is not set.
var NotificationIntegrationWebhook = ssot.Object{
	Name:           "NotificationIntegrationWebhook",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage webhook notification integrations. For more information, check [webhook notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-webhooks)." +
		" The URL and the headers can contain secrets, so they are not available in `show_output` and `describe_output`. The `SNOWFLAKE_WEBHOOK_SECRET` placeholder in the URL, the body template, and the headers is replaced with the value of the secret in `webhook_secret`. Snowflake requires a `Content-Type` header when `webhook_body_template` is set, and the template has to contain the `SNOWFLAKE_WEBHOOK_MESSAGE` placeholder. Snowflake does not rename notification integrations, so a change of `name` recreates the integration. An integration replaced outside of Terraform with one of another type is recreated.",
	DescribeFailRead: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another type. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationWebhookRecreateWhenTypeChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateWebhookNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "WebhookNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe(ssot.ShowOutputDescribeSkipFields(&NotificationIntegrationWebhookAttrs.WebhookUrl, &NotificationIntegrationWebhookAttrs.DescribeWebhookHeaders))),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeWebhook"), ssot.ObjectAssertDescribeNestedField(&NotificationIntegrationWebhookAttrs.DescribeWebhookHeaders))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails(ssot.SdkDescribeDetailsNestedField(&NotificationIntegrationWebhookAttrs.DescribeWebhookHeaders)))),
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
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChangesInDescribe(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		notificationIntegrationWebhookFixedType,
		NotificationIntegrationWebhookAttrs.WebhookUrl,
		NotificationIntegrationWebhookAttrs.WebhookSecret,
		NotificationIntegrationWebhookAttrs.WebhookBodyTemplate,
		NotificationIntegrationWebhookAttrs.WebhookHeaders,
		NotificationIntegrationAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-webhooks",
		Clauses: []*ssot.Attribute{
			&notificationIntegrationTypeWebhook,
			&NotificationIntegrationAttrs.Enabled,
			&NotificationIntegrationWebhookAttrs.WebhookUrl,
			&NotificationIntegrationWebhookAttrs.WebhookSecret,
			&NotificationIntegrationWebhookAttrs.WebhookBodyTemplate,
			&NotificationIntegrationWebhookAttrs.WebhookHeaders,
			&NotificationIntegrationAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-webhooks",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationWebhookAttrs.WebhookUrl,
				&NotificationIntegrationWebhookAttrs.WebhookSecret,
				&NotificationIntegrationWebhookAttrs.WebhookBodyTemplate,
				&NotificationIntegrationWebhookAttrs.WebhookHeaders,
				&NotificationIntegrationAttrs.Comment,
			),
			ssot.AlterUnset(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationWebhookAttrs.WebhookSecret,
				&NotificationIntegrationWebhookAttrs.WebhookBodyTemplate,
				&NotificationIntegrationWebhookAttrs.WebhookHeaders,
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
			&NotificationIntegrationAttrs.Comment,
			&NotificationIntegrationWebhookAttrs.WebhookUrl,
			&NotificationIntegrationWebhookAttrs.WebhookSecret,
			&NotificationIntegrationWebhookAttrs.WebhookBodyTemplate,
			&NotificationIntegrationWebhookAttrs.DescribeWebhookHeaders,
		},
	},
}
