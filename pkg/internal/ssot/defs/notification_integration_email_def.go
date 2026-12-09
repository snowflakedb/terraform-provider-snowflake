package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationEmailAttrs = struct {
	AllowedRecipients ssot.Attribute
	DefaultRecipients ssot.Attribute
	DefaultSubject    ssot.Attribute
}{
	AllowedRecipients: ssot.Attribute{
		Name:          "allowed_recipients",
		Type:          ssot.AttrSet,
		Description:   "Specifies the email addresses that can receive emails from this integration. The addresses have to belong to verified users of the current account. At most 50 addresses. When it is not set, any verified email address in the account can receive notifications.",
		Elem:          &ssot.Attribute{Type: ssot.AttrString},
		CreateSql:     ssot.ListParameter("StringListItemWrapper"),
		SetSql:        ssot.ListParameter("StringListItemWrapper"),
		UpdateMapping: ssot.SetValueUpdate("toNotificationIntegrationEmailAllowedRecipients"),
	},
	DefaultRecipients: ssot.Attribute{
		Name:          "default_recipients",
		Type:          ssot.AttrSet,
		Description:   "Specifies the default recipients of the messages sent through this integration. The addresses have to belong to verified users of the current account.",
		Elem:          &ssot.Attribute{Type: ssot.AttrString},
		CreateSql:     ssot.ListParameter("StringListItemWrapper"),
		SetSql:        ssot.ListParameter("StringListItemWrapper"),
		UpdateMapping: ssot.SetValueUpdate("toNotificationIntegrationEmailDefaultRecipients"),
	},
	DefaultSubject: ssot.Attribute{
		Name:          "default_subject",
		Type:          ssot.AttrString,
		Description:   "Specifies the default subject line of the messages sent through this integration.",
		ServerDefault: true,
	},
}

// notificationIntegrationEmailFixedType is the type that the resource always creates. SHOW reports it in the type column.
var notificationIntegrationEmailFixedType = ssot.Attribute{
	Name:        "type",
	Type:        ssot.AttrString,
	FixedValue:  "EMAIL",
	Description: "Specifies the type of the notification integration. This field is used for checking external changes and recreating the resource if needed.",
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
	Name:           "NotificationIntegrationEmail",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage email notification integrations. For more information, check [email notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-email)." +
		" The recipients have to be verified email addresses of the current account, and an empty list is the same as an omitted one. Snowflake keeps `default_subject` empty until it is set, and reports `Snowflake Email Notification` after it is removed from the configuration, which does not cause a diff. Snowflake does not rename notification integrations, so a change of `name` recreates the integration. An integration replaced outside of Terraform with one of another type is recreated.",
	DescribeFailRead: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another type. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationEmailRecreateWhenTypeChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateEmailNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "EmailNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeEmail"))),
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
		ssot.WithSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChangesInDescribe(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		NotificationIntegrationAttrs.Enabled,
		notificationIntegrationEmailFixedType,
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
