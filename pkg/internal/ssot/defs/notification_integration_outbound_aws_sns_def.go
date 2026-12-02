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
	Name:       "NotificationIntegrationOutboundAwsSns",
	NamePlural: "NotificationIntegrations",
	Variant:    &ssot.ObjectVariant{Of: &NotificationIntegration, SchemaShowFromBase: true, ObjectAssertShowRowFromBase: true},
	IdType:     "AccountObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe(ssot.ObjectAssertDescribeFromBase("DescribeOutboundAwsSns"))),
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("NOTIFICATION INTEGRATION"), ssot.SdkDescribeDetails())),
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
