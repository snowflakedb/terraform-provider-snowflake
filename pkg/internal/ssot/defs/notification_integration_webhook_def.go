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
	WebhookUrl: ssot.Attribute{
		Name:        "webhook_url",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the URL of the webhook. It has to use HTTPS and match one of the supported services (Slack, Microsoft Teams, PagerDuty, Jira automation, ServiceNow). A secret in the URL can be replaced with the `SNOWFLAKE_WEBHOOK_SECRET` placeholder.",
	},
	WebhookSecret: ssot.Attribute{
		Name:           "webhook_secret",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "SchemaObjectIdentifier",
		CreateSql:      ssot.IdentifierKeyword("SchemaObjectIdentifier", ssot.Equals()),
		SetSql:         ssot.IdentifierKeyword("SchemaObjectIdentifier", ssot.Equals()),
		Description:    "Specifies the secret that replaces the `SNOWFLAKE_WEBHOOK_SECRET` placeholder in the URL, the body template, and the headers.",
		Sensitive:      true,
	},
	WebhookBodyTemplate: ssot.Attribute{
		Name:        "webhook_body_template",
		Type:        ssot.AttrString,
		Description: "Specifies the template of the HTTP request body. `SNOWFLAKE_WEBHOOK_MESSAGE` is replaced with the text of the notification and `SNOWFLAKE_WEBHOOK_SECRET` with the secret. When it is set, `webhook_headers` has to set a matching `Content-Type`.",
	},
	WebhookHeaders: ssot.Attribute{
		Name:        "webhook_headers",
		Type:        ssot.AttrSet,
		Description: "Specifies the HTTP headers sent with the request. `SNOWFLAKE_WEBHOOK_SECRET` in a value is replaced with the secret.",
		CreateSql:   ssot.ListOfObjects(ssot.Parentheses(), ssot.StructName("WebhookHeader")),
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(),
			Children: []ssot.Attribute{
				{Name: "header", Type: ssot.AttrString, Required: true, Description: "Specifies the name of the header.", CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
				{Name: "header_value_separator", SqlOnly: true, CreateSql: ssot.StaticSQL("equals", "=")},
				{Name: "value", Type: ssot.AttrString, Required: true, Description: "Specifies the value of the header.", CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
			},
		},
	},
	DescribeWebhookHeaders: ssot.Attribute{Name: "describe_webhook_headers", ShowName: "webhook_headers", Type: ssot.AttrList, Readonly: true, Elem: &ssot.Attribute{Type: ssot.AttrString}},
}

var notificationIntegrationTypeWebhook = ssot.Attribute{
	Name:      "type_webhook",
	SqlOnly:   true,
	CreateSql: ssot.StaticSQL("notificationType", "TYPE = WEBHOOK"),
}

// NotificationIntegrationWebhook documentation gaps:
//   - ALTER SET WEBHOOK_URL is documented, but UNSET of it is not, and neither is SET TAG, UNSET TAG, or RENAME TO.
//     SET TAG and UNSET TAG are taken from the other variants.
//   - The DESCRIBE properties are not documented. Whether headers and the body template are masked is unknown.
var NotificationIntegrationWebhook = ssot.Object{
	Name:       "NotificationIntegrationWebhook",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration},
	IdType:     "AccountObjectIdentifier",
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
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
