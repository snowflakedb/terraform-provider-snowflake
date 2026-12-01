package sdk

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
			"CREATE NOTIFICATION INTEGRATION %s ENABLED = true TYPE = QUEUE NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '%s'",
			id.FullyQualifiedName(), gcpPubsubSubscriptionName,
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_CreateInboundGcpPubsub_all,
			func(opts *CreateInboundGcpPubsubNotificationIntegrationOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new("some comment")
			},
			"CREATE NOTIFICATION INTEGRATION IF NOT EXISTS %s ENABLED = true TYPE = QUEUE NOTIFICATION_PROVIDER = GCP_PUBSUB GCP_PUBSUB_SUBSCRIPTION_NAME = '%s' COMMENT = 'some comment'",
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

	notificationIntegrationsTests.Alter.
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Alter_Set,
			func(opts *AlterNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationSet{
					Enabled: new(true),
					Comment: new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true COMMENT = 'some comment'",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Alter_UnsetEmailParams,
			func(opts *AlterNotificationIntegrationOptions) {
				opts.UnsetEmailParams = &NotificationIntegrationUnsetEmailParams{
					Comment: new(true),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s UNSET COMMENT",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Alter_UnsetWebhookParams,
			func(opts *AlterNotificationIntegrationOptions) {
				opts.UnsetWebhookParams = &NotificationIntegrationUnsetWebhookParams{
					WebhookSecret:       new(true),
					WebhookBodyTemplate: new(true),
					WebhookHeaders:      new(true),
					Comment:             new(true),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s UNSET WEBHOOK_SECRET, WEBHOOK_BODY_TEMPLATE, WEBHOOK_HEADERS, COMMENT",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Alter_SetTags,
			func(opts *AlterNotificationIntegrationOptions) {
				opts.SetTags = []TagAssociation{
					{Name: NewAccountObjectIdentifier("name"), Value: "value"},
					{Name: NewAccountObjectIdentifier("second-name"), Value: "second-value"},
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET TAG "name" = 'value', "second-name" = 'second-value'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_NotificationIntegrations_sql_Alter_UnsetTags,
			func(opts *AlterNotificationIntegrationOptions) {
				opts.UnsetTags = []ObjectIdentifier{
					NewAccountObjectIdentifier("name"),
					NewAccountObjectIdentifier("second-name"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s UNSET TAG "name", "second-name"`,
			id.FullyQualifiedName(),
		)

	notificationIntegrationsTests.Alter.
		withAdditionalSqlCasef(
			"sql_Alter_Set_pushAmazon",
			func(opts *AlterNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationSet{
					Enabled: new(true),
					SetPushParams: &SetPushParams{
						SetAmazonPush: &SetAmazonPush{
							AwsSnsTopicArn: awsSnsTopicArn,
							AwsSnsRoleArn:  apiAwsRoleArn,
						},
					},
					Comment: new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true AWS_SNS_TOPIC_ARN = '%s' AWS_SNS_ROLE_ARN = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), awsSnsTopicArn, apiAwsRoleArn,
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_pushGoogle",
			func(opts *AlterNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationSet{
					Enabled: new(true),
					SetPushParams: &SetPushParams{
						SetGooglePush: &SetGooglePush{
							GcpPubsubSubscriptionName: gcpPubsubSubscriptionName,
						},
					},
					Comment: new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true GCP_PUBSUB_SUBSCRIPTION_NAME = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), gcpPubsubSubscriptionName,
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_pushAzure",
			func(opts *AlterNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationSet{
					Enabled: new(true),
					SetPushParams: &SetPushParams{
						SetAzurePush: &SetAzurePush{
							AzureStorageQueuePrimaryUri: azureStorageQueuePrimaryUri,
							AzureTenantId:               azureTenantId,
						},
					},
					Comment: new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true AZURE_STORAGE_QUEUE_PRIMARY_URI = '%s' AZURE_TENANT_ID = '%s' COMMENT = 'some comment'",
			id.FullyQualifiedName(), azureStorageQueuePrimaryUri, azureTenantId,
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_email",
			func(opts *AlterNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationSet{
					Enabled: new(true),
					SetEmailParams: &SetEmailParams{
						AllowedRecipients: []NotificationIntegrationAllowedRecipient{
							{Email: email},
							{Email: otherEmail},
						},
					},
					Comment: new("some comment"),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true ALLOWED_RECIPIENTS = ('%s', '%s') COMMENT = 'some comment'",
			id.FullyQualifiedName(), email, otherEmail,
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_webhook",
			func(opts *AlterNotificationIntegrationOptions) {
				opts.Set = &NotificationIntegrationSet{
					Enabled: new(true),
					SetWebhookParams: &SetWebhookParams{
						WebhookUrl:          new(webhookUrl),
						WebhookSecret:       &secretId,
						WebhookBodyTemplate: new("SNOWFLAKE_WEBHOOK_MESSAGE"),
						WebhookHeaders: []WebhookHeader{
							{Header: "Content-Type", Value: "application/json"},
						},
					},
					Comment: new("some comment"),
				}
			},
			`ALTER NOTIFICATION INTEGRATION %s SET ENABLED = true WEBHOOK_URL = '%s' WEBHOOK_SECRET = %s WEBHOOK_BODY_TEMPLATE = 'SNOWFLAKE_WEBHOOK_MESSAGE' WEBHOOK_HEADERS = ('Content-Type' = 'application/json') COMMENT = 'some comment'`,
			id.FullyQualifiedName(), webhookUrl, secretId.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_UnsetEmailParams_multiple",
			func(opts *AlterNotificationIntegrationOptions) {
				opts.UnsetEmailParams = &NotificationIntegrationUnsetEmailParams{
					AllowedRecipients: new(true),
					Comment:           new(true),
				}
			},
			"ALTER NOTIFICATION INTEGRATION %s UNSET ALLOWED_RECIPIENTS, COMMENT",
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
