package sdk

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func init() {
	id := notificationIntegrationsTestIdAccountObjectIdentifier
	secretId := NewSchemaObjectIdentifier("metrics_catalog", "metric_config", "slack_integration_webhook")

	apiAwsRoleArn := "arn:aws:iam::000000000001:/role/test"
	azureTenantId := "00000000-0000-0000-0000-000000000000"
	gcpPubsubSubscriptionName := "projects/project-1234/subscriptions/sub2"
	gcpPubsubTopicName := "projects/project-1234/topics/top2"
	azureStorageQueuePrimaryUri := "azure://great-bucket/great-path/"
	azureEventGridTopicEndpoint := "https://apim-hello-world.azure-api.net/dev"
	awsSnsTopicArn := "arn:aws:sns:us-east-2:123456789012:MyTopic"
	webhookUrl := "https://hooks.slack.com/services/SNOWFLAKE_WEBHOOK_SECRET"
	email := "some.email@some.com"
	otherEmail := "some.other.email@some.com"

	notificationIntegrationsTests.CreateEmail.
		withDefaultOpts(func() *CreateEmailNotificationIntegrationOptions {
			return &CreateEmailNotificationIntegrationOptions{
				name:    id,
				Enabled: true,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateEmail_basic,
			"CREATE NOTIFICATION INTEGRATION %s TYPE = EMAIL ENABLED = true",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateEmail_all,
			func(opts *CreateEmailNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.AllowedRecipients = []StringListItemWrapper{{Value: email}, {Value: otherEmail}}
				opts.DefaultRecipients = []StringListItemWrapper{{Value: email}}
				opts.DefaultSubject = new("Snowflake Email Notification")
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s TYPE = EMAIL ENABLED = true ALLOWED_RECIPIENTS = ('%s', '%s') DEFAULT_RECIPIENTS = ('%s') DEFAULT_SUBJECT = 'Snowflake Email Notification' COMMENT = 'some comment'",
			id.FullyQualifiedName(), email, otherEmail, email,
		).
		withAdditionalSqlCasef(
			"sql_CreateEmail_orReplace",
			func(opts *CreateEmailNotificationIntegrationOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE NOTIFICATION INTEGRATION %s TYPE = EMAIL ENABLED = true",
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.CreateWebhook.
		withDefaultOpts(func() *CreateWebhookNotificationIntegrationOptions {
			return &CreateWebhookNotificationIntegrationOptions{
				name:       id,
				Enabled:    true,
				WebhookUrl: webhookUrl,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateWebhook_basic,
			"CREATE NOTIFICATION INTEGRATION %s TYPE = WEBHOOK ENABLED = true WEBHOOK_URL = '%s'",
			id.FullyQualifiedName(), webhookUrl,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateWebhook_all,
			func(opts *CreateWebhookNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.WebhookSecret = &secretId
				opts.WebhookBodyTemplate = new("SNOWFLAKE_WEBHOOK_MESSAGE")
				opts.WebhookHeaders = []WebhookHeader{
					{Header: "Content-Type", Value: "application/json"},
				}
				opts.Comment = new("slack webhook")
			},
			`CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s TYPE = WEBHOOK ENABLED = true WEBHOOK_URL = '%s' WEBHOOK_SECRET = %s WEBHOOK_BODY_TEMPLATE = 'SNOWFLAKE_WEBHOOK_MESSAGE' WEBHOOK_HEADERS = ('Content-Type' = 'application/json') COMMENT = 'slack webhook'`,
			id.FullyQualifiedName(), webhookUrl, secretId.FullyQualifiedName(),
		)

	notificationIntegrationsTests.CreateInboundAzureStorageQueue.
		withDefaultOpts(func() *CreateInboundAzureStorageQueueNotificationIntegrationOptions {
			return &CreateInboundAzureStorageQueueNotificationIntegrationOptions{
				name:                        id,
				Enabled:                     true,
				AzureStorageQueuePrimaryUri: azureStorageQueuePrimaryUri,
				AzureTenantId:               azureTenantId,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundAzureStorageQueue_basic,
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = QUEUE NOTIFICATION_PROVIDER = AZURE_STORAGE_QUEUE AZURE_STORAGE_QUEUE_PRIMARY_URI = '%s' AZURE_TENANT_ID = '%s'",
			id.FullyQualifiedName(), azureStorageQueuePrimaryUri, azureTenantId,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundAzureStorageQueue_all,
			func(opts *CreateInboundAzureStorageQueueNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.UsePrivatelinkEndpoint = new(true)
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = QUEUE NOTIFICATION_PROVIDER = AZURE_STORAGE_QUEUE AZURE_STORAGE_QUEUE_PRIMARY_URI = '%s' AZURE_TENANT_ID = '%s' USE_PRIVATELINK_ENDPOINT = true COMMENT = 'some comment'",
			id.FullyQualifiedName(), azureStorageQueuePrimaryUri, azureTenantId,
		)

	notificationIntegrationsTests.CreateInboundGcpPubsub.
		withDefaultOpts(func() *CreateInboundGcpPubsubNotificationIntegrationOptions {
			return &CreateInboundGcpPubsubNotificationIntegrationOptions{
				name:                      id,
				Enabled:                   true,
				GcpPubsubSubscriptionName: gcpPubsubSubscriptionName,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundGcpPubsub_basic,
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = QUEUE DIRECTION = INBOUND NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '%s'",
			id.FullyQualifiedName(), gcpPubsubSubscriptionName,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundGcpPubsub_all,
			func(opts *CreateInboundGcpPubsubNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = QUEUE DIRECTION = INBOUND NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), gcpPubsubSubscriptionName,
		)

	notificationIntegrationsTests.CreateInboundMultiQueue.
		withDefaultOpts(func() *CreateInboundMultiQueueNotificationIntegrationOptions {
			return &CreateInboundMultiQueueNotificationIntegrationOptions{
				name:    id,
				Enabled: true,
				Queues: []NotificationIntegrationInboundMultiQueueQueuesItem{
					{NotificationIntegrationInboundMultiQueueQueues: NotificationIntegrationInboundMultiQueueQueues{
						Name:               "queue_aws",
						AwsSnsQueuesParams: &AwsSnsQueuesParams{AwsSnsTopicArn: awsSnsTopicArn},
					}},
					{NotificationIntegrationInboundMultiQueueQueues: NotificationIntegrationInboundMultiQueueQueues{
						Name:                  "queue_gcp",
						GcpPubsubQueuesParams: &GcpPubsubQueuesParams{GcpPubsubSubscriptionName: gcpPubsubSubscriptionName},
					}},
				},
				Active: "queue_aws",
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundMultiQueue_basic,
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = MULTI_QUEUE DIRECTION = INBOUND QUEUES = ((NAME = 'queue_aws' NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '%s'), (NAME = 'queue_gcp' NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '%s')) ACTIVE = 'queue_aws'",
			id.FullyQualifiedName(), awsSnsTopicArn, gcpPubsubSubscriptionName,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundMultiQueue_all,
			func(opts *CreateInboundMultiQueueNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.Queues = append(opts.Queues, NotificationIntegrationInboundMultiQueueQueuesItem{
					NotificationIntegrationInboundMultiQueueQueues: NotificationIntegrationInboundMultiQueueQueues{
						Name: "queue_azure",
						AzureStorageQueueQueuesParams: &AzureStorageQueueQueuesParams{
							AzureStorageQueuePrimaryUri: azureStorageQueuePrimaryUri,
							AzureTenantId:               azureTenantId,
						},
					},
				})
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = MULTI_QUEUE DIRECTION = INBOUND QUEUES = ((NAME = 'queue_aws' NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '%s'), (NAME = 'queue_gcp' NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '%s'), (NAME = 'queue_azure' NOTIFICATION_PROVIDER = AZURE_STORAGE_QUEUE AZURE_STORAGE_QUEUE_PRIMARY_URI = '%s' AZURE_TENANT_ID = '%s')) ACTIVE = 'queue_aws' COMMENT = 'some comment'",
			id.FullyQualifiedName(), awsSnsTopicArn, gcpPubsubSubscriptionName, azureStorageQueuePrimaryUri, azureTenantId,
		)

	notificationIntegrationsTests.CreateOutboundAwsSns.
		withDefaultOpts(func() *CreateOutboundAwsSnsNotificationIntegrationOptions {
			return &CreateOutboundAwsSnsNotificationIntegrationOptions{
				name:           id,
				Enabled:        true,
				AwsSnsTopicArn: awsSnsTopicArn,
				AwsSnsRoleArn:  apiAwsRoleArn,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateOutboundAwsSns_basic,
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '%s' AWS_SNS_ROLE_ARN = '%s'",
			id.FullyQualifiedName(), awsSnsTopicArn, apiAwsRoleArn,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateOutboundAwsSns_all,
			func(opts *CreateOutboundAwsSnsNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = AWS_SNS AWS_SNS_TOPIC_ARN = '%s' AWS_SNS_ROLE_ARN = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), awsSnsTopicArn, apiAwsRoleArn,
		)

	notificationIntegrationsTests.CreateOutboundAzureEventGrid.
		withDefaultOpts(func() *CreateOutboundAzureEventGridNotificationIntegrationOptions {
			return &CreateOutboundAzureEventGridNotificationIntegrationOptions{
				name:                        id,
				Enabled:                     true,
				AzureEventGridTopicEndpoint: azureEventGridTopicEndpoint,
				AzureTenantId:               azureTenantId,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateOutboundAzureEventGrid_basic,
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = AZURE_EVENT_GRID AZURE_EVENT_GRID_TOPIC_ENDPOINT = '%s' AZURE_TENANT_ID = '%s'",
			id.FullyQualifiedName(), azureEventGridTopicEndpoint, azureTenantId,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateOutboundAzureEventGrid_all,
			func(opts *CreateOutboundAzureEventGridNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = AZURE_EVENT_GRID AZURE_EVENT_GRID_TOPIC_ENDPOINT = '%s' AZURE_TENANT_ID = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), azureEventGridTopicEndpoint, azureTenantId,
		)

	notificationIntegrationsTests.CreateOutboundGcpPubsub.
		withDefaultOpts(func() *CreateOutboundGcpPubsubNotificationIntegrationOptions {
			return &CreateOutboundGcpPubsubNotificationIntegrationOptions{
				name:               id,
				Enabled:            true,
				GcpPubsubTopicName: gcpPubsubTopicName,
			}
		}).
		withExpectedSqlf(
			case_NotificationIntegrations_sql_CreateOutboundGcpPubsub_basic,
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_TOPIC_NAME = '%s'",
			id.FullyQualifiedName(), gcpPubsubTopicName,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateOutboundGcpPubsub_all,
			func(opts *CreateOutboundGcpPubsubNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = QUEUE DIRECTION = OUTBOUND NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_TOPIC_NAME = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), gcpPubsubTopicName,
		)

	notificationIntegrationsTests.AlterEmail.
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterEmail_Set,
			func(opts *AlterEmailNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationEmailSet{
					Enabled:           new(true),
					AllowedRecipients: []StringListItemWrapper{{Value: email}, {Value: otherEmail}},
					DefaultRecipients: []StringListItemWrapper{{Value: email}},
					DefaultSubject:    new("Snowflake Email Notification"),
					Comment:           new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true ALLOWED_RECIPIENTS = ('%s', '%s') DEFAULT_RECIPIENTS = ('%s') DEFAULT_SUBJECT = 'Snowflake Email Notification' COMMENT = 'some comment'",
			id.FullyQualifiedName(), email, otherEmail, email,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterEmail_Unset,
			func(opts *AlterEmailNotificationIntegrationOptions) {
				opts.Unset = &NotificationIntegrationEmailUnset{
					Enabled:           new(true),
					AllowedRecipients: new(true),
					DefaultRecipients: new(true),
					DefaultSubject:    new(true),
					Comment:           new(true),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s UNSET ENABLED, ALLOWED_RECIPIENTS, DEFAULT_RECIPIENTS, DEFAULT_SUBJECT, COMMENT",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterEmail_SetTags,
			func(opts *AlterEmailNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterEmail_UnsetTags,
			func(opts *AlterEmailNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterWebhook.
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterWebhook_Set,
			func(opts *AlterWebhookNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationWebhookSet{
					Enabled:             new(true),
					WebhookUrl:          new(webhookUrl),
					WebhookSecret:       &secretId,
					WebhookBodyTemplate: new("SNOWFLAKE_WEBHOOK_MESSAGE"),
					WebhookHeaders:      []WebhookHeader{{Header: "Content-Type", Value: "application/json"}},
					Comment:             new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true WEBHOOK_URL = '%s' WEBHOOK_SECRET = %s WEBHOOK_BODY_TEMPLATE = 'SNOWFLAKE_WEBHOOK_MESSAGE' WEBHOOK_HEADERS = ('Content-Type' = 'application/json') COMMENT = 'some comment'",
			id.FullyQualifiedName(), webhookUrl, secretId.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterWebhook_Unset,
			func(opts *AlterWebhookNotificationIntegrationOptions) {
				opts.Unset = &NotificationIntegrationWebhookUnset{
					Enabled:             new(true),
					WebhookSecret:       new(true),
					WebhookBodyTemplate: new(true),
					WebhookHeaders:      new(true),
					Comment:             new(true),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s UNSET ENABLED, WEBHOOK_SECRET, WEBHOOK_BODY_TEMPLATE, WEBHOOK_HEADERS, COMMENT",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterWebhook_SetTags,
			func(opts *AlterWebhookNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterWebhook_UnsetTags,
			func(opts *AlterWebhookNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterInboundAzureStorageQueue.
		withModify(case_NotificationIntegrations_validation_AlterInboundAzureStorageQueue_opts_ExactlyOneValueSet_MoreThanOneSet, func(opts *AlterInboundAzureStorageQueueNotificationIntegrationOptions) {
			opts.Set = &NotificationIntegrationInboundAzureStorageQueueSet{}
			opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("name"), Value: "value"}}
		}).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundAzureStorageQueue_Set,
			func(opts *AlterInboundAzureStorageQueueNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationInboundAzureStorageQueueSet{
					Enabled:       new(true),
					AzureTenantId: new(azureTenantId),
					Comment:       &StringAllowEmpty{Value: "some comment"},
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true AZURE_TENANT_ID = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), azureTenantId,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundAzureStorageQueue_SetTags,
			func(opts *AlterInboundAzureStorageQueueNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundAzureStorageQueue_UnsetTags,
			func(opts *AlterInboundAzureStorageQueueNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterInboundGcpPubsub.
		withModify(case_NotificationIntegrations_validation_AlterInboundGcpPubsub_opts_ExactlyOneValueSet_MoreThanOneSet, func(opts *AlterInboundGcpPubsubNotificationIntegrationOptions) {
			opts.Set = &NotificationIntegrationInboundGcpPubsubSet{}
			opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("name"), Value: "value"}}
		}).
		withAdditionalSqlCasef(
			"sql_AlterInboundGcpPubsub_SetEmptyComment",
			func(opts *AlterInboundGcpPubsubNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationInboundGcpPubsubSet{Comment: &StringAllowEmpty{Value: ""}}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET COMMENT = ''",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundGcpPubsub_Set,
			func(opts *AlterInboundGcpPubsubNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationInboundGcpPubsubSet{
					Enabled: new(true),
					Comment: &StringAllowEmpty{Value: "some comment"},
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true COMMENT = 'some comment'",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundGcpPubsub_SetTags,
			func(opts *AlterInboundGcpPubsubNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundGcpPubsub_UnsetTags,
			func(opts *AlterInboundGcpPubsubNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterInboundMultiQueue.
		withAdditionalValidationCase(
			"validation_AlterInboundMultiQueue_Set_Active_required",
			func(opts *AlterInboundMultiQueueNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationInboundMultiQueueSet{Enabled: new(true)}
			},
			errNotSet("NotificationIntegrationInboundMultiQueueSet", "Active"),
		).
		withModify(case_NotificationIntegrations_validation_AlterInboundMultiQueue_opts_ExactlyOneValueSet_MoreThanOneSet, func(opts *AlterInboundMultiQueueNotificationIntegrationOptions) {
			opts.Set = &NotificationIntegrationInboundMultiQueueSet{}
			opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("name"), Value: "value"}}
		}).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundMultiQueue_Set,
			func(opts *AlterInboundMultiQueueNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationInboundMultiQueueSet{
					Active:  new("queue_aws"),
					Enabled: new(true),
					Comment: &StringAllowEmpty{Value: "some comment"},
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ACTIVE = 'queue_aws' ENABLED = true COMMENT = 'some comment'",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundMultiQueue_SetTags,
			func(opts *AlterInboundMultiQueueNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterInboundMultiQueue_UnsetTags,
			func(opts *AlterInboundMultiQueueNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterOutboundAwsSns.
		withModify(case_NotificationIntegrations_validation_AlterOutboundAwsSns_opts_ExactlyOneValueSet_MoreThanOneSet, func(opts *AlterOutboundAwsSnsNotificationIntegrationOptions) {
			opts.Set = &NotificationIntegrationOutboundAwsSnsSet{}
			opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("name"), Value: "value"}}
		}).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundAwsSns_Set,
			func(opts *AlterOutboundAwsSnsNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationOutboundAwsSnsSet{
					Enabled:        new(true),
					AwsSnsTopicArn: new(awsSnsTopicArn),
					AwsSnsRoleArn:  new(apiAwsRoleArn),
					Comment:        &StringAllowEmpty{Value: "some comment"},
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true AWS_SNS_TOPIC_ARN = '%s' AWS_SNS_ROLE_ARN = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), awsSnsTopicArn, apiAwsRoleArn,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundAwsSns_SetTags,
			func(opts *AlterOutboundAwsSnsNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundAwsSns_UnsetTags,
			func(opts *AlterOutboundAwsSnsNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterOutboundAzureEventGrid.
		withModify(case_NotificationIntegrations_validation_AlterOutboundAzureEventGrid_opts_ExactlyOneValueSet_MoreThanOneSet, func(opts *AlterOutboundAzureEventGridNotificationIntegrationOptions) {
			opts.Set = &NotificationIntegrationOutboundAzureEventGridSet{}
			opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("name"), Value: "value"}}
		}).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundAzureEventGrid_Set,
			func(opts *AlterOutboundAzureEventGridNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationOutboundAzureEventGridSet{
					Enabled:                     new(true),
					AzureEventGridTopicEndpoint: new(azureEventGridTopicEndpoint),
					AzureTenantId:               new(azureTenantId),
					Comment:                     &StringAllowEmpty{Value: "some comment"},
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true AZURE_EVENT_GRID_TOPIC_ENDPOINT = '%s' AZURE_TENANT_ID = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), azureEventGridTopicEndpoint, azureTenantId,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundAzureEventGrid_SetTags,
			func(opts *AlterOutboundAzureEventGridNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundAzureEventGrid_UnsetTags,
			func(opts *AlterOutboundAzureEventGridNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.AlterOutboundGcpPubsub.
		withModify(case_NotificationIntegrations_validation_AlterOutboundGcpPubsub_opts_ExactlyOneValueSet_MoreThanOneSet, func(opts *AlterOutboundGcpPubsubNotificationIntegrationOptions) {
			opts.Set = &NotificationIntegrationOutboundGcpPubsubSet{}
			opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("name"), Value: "value"}}
		}).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundGcpPubsub_Set,
			func(opts *AlterOutboundGcpPubsubNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationOutboundGcpPubsubSet{
					Enabled:            new(true),
					GcpPubsubTopicName: new(gcpPubsubTopicName),
					Comment:            &StringAllowEmpty{Value: "some comment"},
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true GCP_PUBSUB_TOPIC_NAME = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), gcpPubsubTopicName,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundGcpPubsub_SetTags,
			func(opts *AlterOutboundGcpPubsubNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_AlterOutboundGcpPubsub_UnsetTags,
			func(opts *AlterOutboundGcpPubsubNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.Drop.
		withExpectedSqlf(
			case_NotificationIntegrations_sql_Drop_basic,
			"DROP NOTIFICATION INTEGRATION %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Drop_all,
			func(opts *DropNotificationIntegrationOptions) { opts.IfExists = new(true) },
			"DROP NOTIFICATION INTEGRATION IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.Show.
		withExpectedSql(case_NotificationIntegrations_sql_Show_basic, "SHOW NOTIFICATION INTEGRATIONS").
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Show_all,
			func(opts *ShowNotificationIntegrationOptions) {
				opts.Like = &Like{Pattern: new(id.Name())}
			},
			"SHOW NOTIFICATION INTEGRATIONS LIKE '%s'",
			id.Name(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Show_Like,
			func(opts *ShowNotificationIntegrationOptions) {
				opts.Like = &Like{Pattern: new(id.Name())}
			},
			"SHOW NOTIFICATION INTEGRATIONS LIKE '%s'",
			id.Name(),
		)

	notificationIntegrationsTests.Describe.
		withExpectedSqlf(
			case_NotificationIntegrations_sql_Describe_basic,
			"DESCRIBE NOTIFICATION INTEGRATION %s",
			id.FullyQualifiedName(),
		)
}

func notificationIntegrationProperties(rows ...[2]string) []NotificationIntegrationProperty {
	properties := make([]NotificationIntegrationProperty, len(rows))
	for i, row := range rows {
		properties[i] = NotificationIntegrationProperty{Property: row[0], PropertyValue: row[1]}
	}
	return properties
}

func TestParseNotificationIntegrationDescribed(t *testing.T) {
	t.Run("email", func(t *testing.T) {
		details, err := ParseNotificationIntegrationEmailDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "false"},
			[2]string{"DIRECTION", "OUTBOUND"},
			[2]string{"ALLOWED_RECIPIENTS", "a@example.com,b@example.com"},
			[2]string{"DEFAULT_RECIPIENTS", ""},
			[2]string{"DEFAULT_SUBJECT", "subject"},
			[2]string{"COMMENT", "comment"},
		))
		require.NoError(t, err)
		require.Equal(t, NotificationIntegrationEmailDetails{
			Enabled:           false,
			Direction:         NotificationIntegrationDirectionOutbound,
			Comment:           "comment",
			AllowedRecipients: []string{"a@example.com", "b@example.com"},
			DefaultSubject:    "subject",
		}, details)
	})

	t.Run("webhook", func(t *testing.T) {
		details, err := ParseNotificationIntegrationWebhookDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"DIRECTION", "OUTBOUND"},
			[2]string{"WEBHOOK_URL", "https://hooks.slack.com/services/a/b/c"},
			[2]string{"WEBHOOK_SECRET", ""},
			[2]string{"WEBHOOK_BODY_TEMPLATE", `{"text": "SNOWFLAKE_WEBHOOK_MESSAGE"}`},
			[2]string{"WEBHOOK_HEADERS", "{Content-Type=application/json, Custom-Header=custom-value}"},
			[2]string{"COMMENT", ""},
		))
		require.NoError(t, err)
		require.Equal(t, []NotificationIntegrationWebhookWebhookHeaderDetails{
			{Header: "Content-Type", Value: "application/json"},
			{Header: "Custom-Header", Value: "custom-value"},
		}, details.WebhookHeaders)
		require.JSONEq(t, `{"text": "SNOWFLAKE_WEBHOOK_MESSAGE"}`, details.WebhookBodyTemplate)

		require.Nil(t, details.WebhookSecret)

		details, err = ParseNotificationIntegrationWebhookDescribed(notificationIntegrationProperties([2]string{"WEBHOOK_HEADERS", "{}"}))
		require.NoError(t, err)
		require.Empty(t, details.WebhookHeaders)

		details, err = ParseNotificationIntegrationWebhookDescribed(notificationIntegrationProperties([2]string{"WEBHOOK_HEADERS", ""}))
		require.NoError(t, err)
		require.Empty(t, details.WebhookHeaders)
	})

	t.Run("webhook with a secret and a header value with a comma and an equals sign", func(t *testing.T) {
		details, err := ParseNotificationIntegrationWebhookDescribed(notificationIntegrationProperties(
			[2]string{"WEBHOOK_SECRET", `MY_DB.PUBLIC."lower_secret"`},
			[2]string{"WEBHOOK_HEADERS", "{Content-Type=application/json, X-One=a,b=c, X-Two=plain}"},
		))
		require.NoError(t, err)
		require.Equal(t, NewSchemaObjectIdentifier("MY_DB", "PUBLIC", "lower_secret"), *details.WebhookSecret)
		require.Equal(t, []NotificationIntegrationWebhookWebhookHeaderDetails{
			{Header: "Content-Type", Value: "application/json"},
			{Header: "X-One", Value: "a,b=c"},
			{Header: "X-Two", Value: "plain"},
		}, details.WebhookHeaders)

		_, err = ParseNotificationIntegrationWebhookDescribed(notificationIntegrationProperties([2]string{"WEBHOOK_SECRET", "not_qualified"}))
		require.Error(t, err)
	})

	t.Run("inbound azure storage queue without the provider property and with an empty comment", func(t *testing.T) {
		details, err := ParseNotificationIntegrationInboundAzureStorageQueueDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"DIRECTION", "INBOUND"},
			[2]string{"COMMENT", ""},
			[2]string{"AZURE_STORAGE_QUEUE_PRIMARY_URI", "https://account.queue.core.windows.net/queue"},
			[2]string{"USE_PRIVATELINK_ENDPOINT", "false"},
			[2]string{"AZURE_CONSENT_URL", "https://login.microsoftonline.com/tenant/oauth2/authorize"},
			[2]string{"AZURE_MULTI_TENANT_APP_NAME", "app_name"},
		))
		require.NoError(t, err)
		require.Equal(t, NotificationIntegrationNotificationProviderAzureStorageQueue, details.NotificationProvider)
		require.Equal(t, NotificationIntegrationDirectionInbound, details.Direction)
		require.Empty(t, details.Comment)
		require.False(t, details.UsePrivatelinkEndpoint)
		require.Equal(t, "https://account.queue.core.windows.net/queue", details.AzureStorageQueuePrimaryUri)
		require.Equal(t, "app_name", details.AzureMultiTenantAppName)

		_, err = ParseNotificationIntegrationInboundAzureStorageQueueDescribed(notificationIntegrationProperties([2]string{"USE_PRIVATELINK_ENDPOINT", "not_a_bool"}))
		require.Error(t, err)
	})

	t.Run("azure tenant from the consent url", func(t *testing.T) {
		tenantId, err := ParseNotificationIntegrationAzureTenantIdFromConsentUrl("https://login.microsoftonline.com/00000000-0000-0000-0000-000000000000/oauth2/authorize?client_id=22222222-2222-2222-2222-222222222222&response_type=code")
		require.NoError(t, err)
		require.Equal(t, "00000000-0000-0000-0000-000000000000", tenantId)

		for _, consentUrl := range []string{"", "not a url", "https://login.microsoftonline.com/", "https://login.microsoftonline.com/oauth2/authorize", "https://login.microsoftonline.com/tenant/other/authorize", "https://login.microsoftonline.com/tenant/oauth2/authorize/more", "%"} {
			_, err = ParseNotificationIntegrationAzureTenantIdFromConsentUrl(consentUrl)
			require.Error(t, err, consentUrl)
		}
	})

	t.Run("inbound gcp pubsub without the provider property", func(t *testing.T) {
		details, err := ParseNotificationIntegrationInboundGcpPubsubDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"DIRECTION", "INBOUND"},
			[2]string{"GCP_PUBSUB_SUBSCRIPTION_NAME", "projects/project-1234/subscriptions/sub2"},
			[2]string{"GCP_PUBSUB_SERVICE_ACCOUNT", "account@example.iam.gserviceaccount.com"},
		))
		require.NoError(t, err)
		require.Equal(t, NotificationIntegrationNotificationProviderGcpPubsub, details.NotificationProvider)
		require.Equal(t, NotificationIntegrationDirectionInbound, details.Direction)
		require.Equal(t, "account@example.iam.gserviceaccount.com", details.GcpPubsubServiceAccount)
	})

	t.Run("outbound gcp pubsub without the provider property", func(t *testing.T) {
		details, err := ParseNotificationIntegrationOutboundGcpPubsubDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"DIRECTION", "OUTBOUND"},
			[2]string{"GCP_PUBSUB_TOPIC_NAME", "projects/project-1234/topics/top2"},
			[2]string{"GCP_PUBSUB_SERVICE_ACCOUNT", "account@example.iam.gserviceaccount.com"},
		))
		require.NoError(t, err)
		require.Equal(t, NotificationIntegrationNotificationProviderGcpPubsub, details.NotificationProvider)
		require.Equal(t, NotificationIntegrationDirectionOutbound, details.Direction)
		require.Equal(t, "projects/project-1234/topics/top2", details.GcpPubsubTopicName)
		require.Equal(t, "account@example.iam.gserviceaccount.com", details.GcpPubsubServiceAccount)
	})

	t.Run("outbound azure event grid without the provider property", func(t *testing.T) {
		details, err := ParseNotificationIntegrationOutboundAzureEventGridDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"DIRECTION", "OUTBOUND"},
			[2]string{"AZURE_EVENT_GRID_TOPIC_ENDPOINT", "https://apim-hello-world.azure-api.net/dev"},
			[2]string{"AZURE_CONSENT_URL", "https://login.microsoftonline.com/tenant/oauth2/authorize"},
			[2]string{"AZURE_MULTI_TENANT_APP_NAME", "app_name"},
		))
		require.NoError(t, err)
		require.Equal(t, NotificationIntegrationNotificationProviderAzureEventGrid, details.NotificationProvider)
		require.Equal(t, NotificationIntegrationDirectionOutbound, details.Direction)
		require.Equal(t, "https://apim-hello-world.azure-api.net/dev", details.AzureEventGridTopicEndpoint)
		require.Equal(t, "https://login.microsoftonline.com/tenant/oauth2/authorize", details.AzureConsentUrl)
		require.Equal(t, "app_name", details.AzureMultiTenantAppName)
	})

	t.Run("outbound aws sns", func(t *testing.T) {
		details, err := ParseNotificationIntegrationOutboundAwsSnsDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"NOTIFICATION_PROVIDER", "AWS_SNS"},
			[2]string{"DIRECTION", "OUTBOUND"},
			[2]string{"AWS_SNS_TOPIC_ARN", "arn:aws:sns:us-east-2:123456789012:MyTopic"},
			[2]string{"AWS_SNS_ROLE_ARN", "arn:aws:iam::000000000001:/role/test"},
			[2]string{"SF_AWS_IAM_USER_ARN", "arn:aws:iam::783764593936:user/user"},
			[2]string{"SF_AWS_EXTERNAL_ID", "external-id"},
		))
		require.NoError(t, err)
		require.Equal(t, "arn:aws:iam::783764593936:user/user", details.AwsSnsIamUserArn)
		require.Equal(t, "external-id", details.AwsSnsExternalId)
	})

	t.Run("inbound multi queue", func(t *testing.T) {
		details, err := ParseNotificationIntegrationInboundMultiQueueDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "true"},
			[2]string{"DIRECTION", "INBOUND"},
			[2]string{"ACTIVE", "q_aws"},
			[2]string{"QUEUES", "[{NOTIFICATION_PROVIDER=GCP_PUBSUB, GCP_PUBSUB_SUBSCRIPTION_NAME=projects/p/subscriptions/s, GCP_PUBSUB_SERVICE_ACCOUNT=a@b.com, NAME=q_gcp}, {NOTIFICATION_PROVIDER=AWS_SNS, AWS_SNS_TOPIC_ARN=arn:aws:sns:us-east-2:123456789012:MyTopic, NAME=q_aws}]"},
		))
		require.NoError(t, err)
		require.Equal(t, "q_aws", details.Active)
		require.Equal(t, []NotificationIntegrationInboundMultiQueueQueueDetails{
			{
				Name:                      "q_gcp",
				NotificationProvider:      NotificationIntegrationNotificationProviderGcpPubsub,
				GcpPubsubSubscriptionName: "projects/p/subscriptions/s",
				GcpPubsubServiceAccount:   "a@b.com",
			},
			{
				Name:                 "q_aws",
				NotificationProvider: NotificationIntegrationNotificationProviderAwsSns,
				AwsSnsTopicArn:       "arn:aws:sns:us-east-2:123456789012:MyTopic",
			},
		}, details.Queues)
	})

	t.Run("inbound multi queue with an azure queue", func(t *testing.T) {
		details, err := ParseNotificationIntegrationInboundMultiQueueDescribed(notificationIntegrationProperties(
			[2]string{"QUEUES", "[{NOTIFICATION_PROVIDER=AWS_SNS, AWS_SNS_TOPIC_ARN=arn:aws:sns:us-east-2:123456789012:MyTopic, NAME=q_aws}, {USE_PRIVATELINK_ENDPOINT=false, AZURE_STORAGE_QUEUE_PRIMARY_URI=azure://great-bucket/great-path/, AZURE_TENANT_ID=00000000-0000-0000-0000-000000000000, AZURE_CONSENT_URL=https://login.microsoftonline.com/t/adminconsent?client_id=c, AZURE_MULTI_TENANT_APP_NAME=App_1, NOTIFICATION_PROVIDER=AZURE_STORAGE_QUEUE, NAME=q_azure}]"},
		))
		require.NoError(t, err)
		require.Len(t, details.Queues, 2)
		require.Equal(t, NotificationIntegrationQueueDetails{
			Name:                        "q_azure",
			NotificationProvider:        NotificationIntegrationNotificationProviderAzureStorageQueue,
			AzureStorageQueuePrimaryUri: "azure://great-bucket/great-path/",
			AzureTenantId:               "00000000-0000-0000-0000-000000000000",
			AzureConsentUrl:             "https://login.microsoftonline.com/t/adminconsent?client_id=c",
			AzureMultiTenantAppName:     "App_1",
		}, details.Queues[1])
	})

	t.Run("invalid values", func(t *testing.T) {
		_, err := ParseNotificationIntegrationDescribed(notificationIntegrationProperties(
			[2]string{"ENABLED", "maybe"},
			[2]string{"DIRECTION", "SIDEWAYS"},
		))
		require.Error(t, err)
	})

	t.Run("unknown property is skipped", func(t *testing.T) {
		_, err := ParseNotificationIntegrationDescribed(notificationIntegrationProperties([2]string{"SOMETHING_NEW", "value"}))
		require.NoError(t, err)
	})
}
