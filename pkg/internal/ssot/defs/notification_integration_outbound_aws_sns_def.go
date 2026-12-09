package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var NotificationIntegrationOutboundAwsSnsAttrs = struct {
	NotificationProvider ssot.Attribute
	Direction            ssot.Attribute
	AwsSnsTopicArn       ssot.Attribute
	AwsSnsRoleArn        ssot.Attribute
}{
	NotificationProvider: notificationIntegrationFixedNotificationProvider("AWS_SNS"),
	Direction:            notificationIntegrationFixedDirection("OUTBOUND"),
	AwsSnsTopicArn: ssot.Attribute{
		Name:        "aws_sns_topic_arn",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the ARN of the Amazon SNS topic that Snowflake sends the notifications to.",
	},
	AwsSnsRoleArn: ssot.Attribute{
		Name:        "aws_sns_role_arn",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the ARN of the IAM role that is allowed to publish to the topic. The value is case-sensitive.",
	},
}

// NotificationIntegrationOutboundAwsSns:
//   - The ALTER syntax shows AWS_SNS_TOPIC_ARN and AWS_SNS_ROLE_ARN as required, but Snowflake accepts each alone.
var NotificationIntegrationOutboundAwsSns = ssot.Object{
	Name:           "NotificationIntegrationOutboundAwsSns",
	NamePlural:     "NotificationIntegrations",
	Variant:        &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true, ShowOutputShowRowFromBase: true},
	IdType:         "AccountObjectIdentifier",
	PreviewFeature: true,
	ResourceDescription: "Resource used to manage outbound Amazon SNS notification integrations. For more information, check [outbound Amazon SNS notification integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-aws)." +
		" `aws_sns_iam_user_arn` and `aws_sns_external_id` in `describe_output` are the values for the trust policy of the IAM role. The direction and the provider cannot be changed, so an integration replaced outside of Terraform with one of another direction or provider is recreated. Snowflake ignores `UNSET COMMENT` for queue integrations, so removing `comment` sets it to an empty string. Snowflake does not rename notification integrations, so a change of `name` recreates the integration.",
	DescribeFailRead: true,
	// The integration is recreated when it is replaced outside of Terraform with one of another direction or provider. Listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"notificationIntegrationOutboundAwsSnsRecreateWhenProviderChanged",
		"notificationIntegrationOutboundAwsSnsRecreateWhenDirectionChanged",
	},
	// The CREATE request of a variant is named after the variant first, as in CreateOutboundAwsSnsNotificationIntegrationRequest.
	SdkCreateRequestObjectName: "OutboundAwsSnsNotificationIntegration",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeOutboundAwsSns"))),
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
		NotificationIntegrationOutboundAwsSnsAttrs.NotificationProvider,
		NotificationIntegrationOutboundAwsSnsAttrs.Direction,
		NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsTopicArn,
		NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsRoleArn,
		notificationIntegrationQueueComment,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration-queue-outbound-aws",
		Clauses: []*ssot.Attribute{
			&NotificationIntegrationAttrs.Enabled,
			&notificationIntegrationTypeQueue,
			&NotificationIntegrationOutboundAwsSnsAttrs.Direction,
			&NotificationIntegrationOutboundAwsSnsAttrs.NotificationProvider,
			&NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsTopicArn,
			&NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsRoleArn,
			&notificationIntegrationQueueComment,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-notification-integration-queue-outbound-aws",
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&NotificationIntegrationAttrs.Enabled,
				&NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsTopicArn,
				&NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsRoleArn,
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
			&NotificationIntegrationOutboundAwsSnsAttrs.Direction,
			&NotificationIntegrationOutboundAwsSnsAttrs.NotificationProvider,
			&notificationIntegrationQueueComment,
			&NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsTopicArn,
			&NotificationIntegrationOutboundAwsSnsAttrs.AwsSnsRoleArn,
			&NotificationIntegrationAttrs.AwsSnsIamUserArn,
			&NotificationIntegrationAttrs.AwsSnsExternalId,
		},
	},
}
