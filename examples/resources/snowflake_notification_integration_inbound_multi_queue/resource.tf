# basic resource
resource "snowflake_notification_integration_inbound_multi_queue" "basic" {
  name    = "notification"
  enabled = true

  # the name of one of the queues, including the case
  active = "us-west-1"

  queues {
    name              = "us-west-1"
    aws_sns_topic_arn = "arn:aws:sns:us-west-1:123456789012:west"
  }
}

# complete resource: queues of different providers (changing the queues replaces the integration)
resource "snowflake_notification_integration_inbound_multi_queue" "complete" {
  name    = "notification"
  enabled = true
  active  = "us-west-1"

  queues {
    name              = "us-west-1"
    aws_sns_topic_arn = "arn:aws:sns:us-west-1:123456789012:west"
  }
  queues {
    name                         = "gcp-europe"
    gcp_pubsub_subscription_name = "projects/project-1234/subscriptions/subscription"
  }
  queues {
    name                            = "azure-west"
    azure_storage_queue_primary_uri = "https://example.queue.core.windows.net/queue"
    azure_tenant_id                 = "00000000-0000-0000-0000-000000000000"
  }

  comment = "A notification integration."
}
