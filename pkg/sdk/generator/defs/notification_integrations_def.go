package defs

import (
	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
)

var NotificationIntegrationWebhookHeaderDef = g.NewQueryStruct("WebhookHeader").
	Text("Header", g.KeywordOptions().SingleQuotes().Required()).
	SQLWithCustomFieldName("equals", "=").
	Text("Value", g.KeywordOptions().SingleQuotes().Required())

// TODO [SNOW-1016561]: all integrations reuse almost the same show, drop, and describe. For now we are copying it. Consider reusing in linked issue.
var notificationIntegrationsDef = g.NewInterface(
	"NotificationIntegrations",
	"NotificationIntegration",
	g.KindOfT[sdkcommons.AccountObjectIdentifier](),
).
	CreateVariantOperationsFromObject(
		ssotdefs.NotificationIntegration,
	).
	AlterOperation(
		"https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration",
		g.NewQueryStruct("AlterNotificationIntegration").
			Alter().
			SQL("NOTIFICATION INTEGRATION").
			IfExists().
			Name().
			OptionalQueryStructField(
				"Set",
				g.NewQueryStruct("NotificationIntegrationSet").
					OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
					OptionalQueryStructField(
						"SetPushParams",
						g.NewQueryStruct("SetPushParams").
							OptionalQueryStructField(
								"SetAmazonPush",
								g.NewQueryStruct("SetAmazonPush").
									TextAssignment("AWS_SNS_TOPIC_ARN", g.ParameterOptions().SingleQuotes().Required()).
									TextAssignment("AWS_SNS_ROLE_ARN", g.ParameterOptions().SingleQuotes().Required()),
								g.KeywordOptions(),
							).
							OptionalQueryStructField(
								"SetGooglePush",
								g.NewQueryStruct("SetGooglePush").
									TextAssignment("GCP_PUBSUB_SUBSCRIPTION_NAME", g.ParameterOptions().SingleQuotes().Required()),
								g.KeywordOptions(),
							).
							OptionalQueryStructField(
								"SetAzurePush",
								g.NewQueryStruct("SetAzurePush").
									TextAssignment("AZURE_STORAGE_QUEUE_PRIMARY_URI", g.ParameterOptions().SingleQuotes().Required()).
									TextAssignment("AZURE_TENANT_ID", g.ParameterOptions().SingleQuotes().Required()),
								g.KeywordOptions(),
							).
							WithValidation(g.ExactlyOneValueSet, "SetAmazonPush", "SetGooglePush", "SetAzurePush"),
						g.KeywordOptions(),
					).
					OptionalQueryStructField(
						"SetEmailParams",
						g.NewQueryStruct("SetEmailParams").
							ListAssignment("ALLOWED_RECIPIENTS", "NotificationIntegrationAllowedRecipient", g.ParameterOptions().Parentheses().Required()).
							WithValidation(g.ValidateValueSet, "AllowedRecipients"),
						g.KeywordOptions(),
					).
					OptionalQueryStructField(
						"SetWebhookParams",
						g.NewQueryStruct("SetWebhookParams").
							OptionalTextAssignment("WEBHOOK_URL", g.ParameterOptions().SingleQuotes()).
							OptionalIdentifier("WebhookSecret", g.KindOfTPointer[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().Equals().SQL("WEBHOOK_SECRET")).
							OptionalTextAssignment("WEBHOOK_BODY_TEMPLATE", g.ParameterOptions().SingleQuotes()).
							ListQueryStructField("WebhookHeaders", NotificationIntegrationWebhookHeaderDef, g.ParameterOptions().SQL("WEBHOOK_HEADERS").Parentheses()),
						g.KeywordOptions(),
					).
					OptionalComment().
					WithValidation(g.MoreThanOneValueSet, "SetPushParams", "SetEmailParams", "SetWebhookParams").
					WithValidation(g.AtLeastOneValueSet, "Enabled", "SetPushParams", "SetEmailParams", "SetWebhookParams", "Comment"),
				g.KeywordOptions().SQL("SET"),
			).
			// UNSET is supported only for the email notifications
			OptionalQueryStructField(
				"UnsetEmailParams",
				g.NewQueryStruct("NotificationIntegrationUnsetEmailParams").
					OptionalSQL("ALLOWED_RECIPIENTS").
					OptionalSQL("COMMENT").
					WithValidation(g.AtLeastOneValueSet, "AllowedRecipients", "Comment"),
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).
			OptionalQueryStructField(
				"UnsetWebhookParams",
				g.NewQueryStruct("NotificationIntegrationUnsetWebhookParams").
					OptionalSQL("WEBHOOK_SECRET").
					OptionalSQL("WEBHOOK_BODY_TEMPLATE").
					OptionalSQL("WEBHOOK_HEADERS").
					OptionalSQL("COMMENT").
					WithValidation(g.AtLeastOneValueSet, "WebhookSecret", "WebhookBodyTemplate", "WebhookHeaders", "Comment"),
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).
			OptionalSetTags().
			OptionalUnsetTags().
			WithValidation(g.ValidIdentifier, "name").
			WithValidation(g.ExactlyOneValueSet, "Set", "UnsetEmailParams", "UnsetWebhookParams", "SetTags", "UnsetTags"),
	).
	DropOperationFromObject(
		ssotdefs.NotificationIntegration,
	).
	ShowOperationFromObject(
		ssotdefs.NotificationIntegration,
	).
	DescribeOperationWithPairedStructs(
		g.DescriptionMappingKindSlice,
		"https://docs.snowflake.com/en/sql-reference/sql/desc-integration",
		g.StructPair("descNotificationIntegrationsDbRow", "NotificationIntegrationProperty").
			Text("property", g.WithPlainFieldName("Name")).
			Text("property_type", g.WithPlainFieldName("Type")).
			Text("property_value", g.WithPlainFieldName("Value")).
			Text("property_default", g.WithPlainFieldName("Default")),
		g.NewQueryStruct("DescribeNotificationIntegration").
			Describe().
			SQL("NOTIFICATION INTEGRATION").
			Name().
			WithValidation(g.ValidIdentifier, "name"),
	).
	WithEnums(ssotdefs.NotificationIntegrationDirection).
	WithShowObjectType("Integration")
