package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationEmailAttrs = struct {
	AllowedRecipients ssot.Attribute
	DefaultRecipients ssot.Attribute
	DefaultSubject    ssot.Attribute
}{
	AllowedRecipients: ssot.Attribute{
		Name:        "allowed_recipients",
		Type:        ssot.AttrSet,
		Description: "Specifies the email addresses that can receive emails from this integration. The addresses have to belong to verified users of the current account. At most 50 addresses. When it is not set, any verified email address in the account can receive notifications.",
		Elem:        &ssot.Attribute{Type: ssot.AttrString},
		CreateSql:   ssot.ListParameter("StringListItemWrapper"),
		SetSql:      ssot.ListParameter("StringListItemWrapper"),
	},
	DefaultRecipients: ssot.Attribute{
		Name:        "default_recipients",
		Type:        ssot.AttrSet,
		Description: "Specifies the default recipients of the messages sent through this integration. The addresses have to belong to verified users of the current account.",
		Elem:        &ssot.Attribute{Type: ssot.AttrString},
		CreateSql:   ssot.ListParameter("StringListItemWrapper"),
		SetSql:      ssot.ListParameter("StringListItemWrapper"),
	},
	DefaultSubject: ssot.Attribute{
		Name:          "default_subject",
		Type:          ssot.AttrString,
		Description:   "Specifies the default subject line of the messages sent through this integration.",
		ServerDefault: true,
	},
}

var notificationIntegrationTypeEmail = ssot.Attribute{
	Name:      "type_email",
	SqlOnly:   true,
	CreateSql: ssot.StaticSQL("notificationType", "TYPE = EMAIL"),
}

// NotificationIntegrationEmail:
//   - SHOW and DESCRIBE report DIRECTION = OUTBOUND.
//   - DESCRIBE lists ALLOWED_RECIPIENTS and DEFAULT_RECIPIENTS as comma-separated text.
var NotificationIntegrationEmail = ssot.Object{
	Name:       "NotificationIntegrationEmail",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeEmail"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		NotificationIntegrationEmailAttrs.AllowedRecipients,
		NotificationIntegrationEmailAttrs.DefaultRecipients,
		NotificationIntegrationEmailAttrs.DefaultSubject,
		NotificationIntegrationAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-email",
		Clauses: []*ssot.Attribute{
			&notificationIntegrationTypeEmail,
			&NotificationIntegrationAttrs.Enabled,
			&NotificationIntegrationEmailAttrs.AllowedRecipients,
			&NotificationIntegrationEmailAttrs.DefaultRecipients,
			&NotificationIntegrationEmailAttrs.DefaultSubject,
			&NotificationIntegrationAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-email",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationEmailAttrs.AllowedRecipients,
				&NotificationIntegrationEmailAttrs.DefaultRecipients,
				&NotificationIntegrationEmailAttrs.DefaultSubject,
				&NotificationIntegrationAttrs.Comment,
			),
			ssot.AlterUnset(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationEmailAttrs.AllowedRecipients,
				&NotificationIntegrationEmailAttrs.DefaultRecipients,
				&NotificationIntegrationEmailAttrs.DefaultSubject,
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
			&NotificationIntegrationEmailAttrs.AllowedRecipients,
			&NotificationIntegrationEmailAttrs.DefaultRecipients,
			&NotificationIntegrationEmailAttrs.DefaultSubject,
		},
	},
}
