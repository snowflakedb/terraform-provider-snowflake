# basic resource
resource "snowflake_notification_integration_inbound_gcp_pubsub" "basic" {
  name                         = "notification"
  enabled                      = true
  gcp_pubsub_subscription_name = "projects/project-1234/subscriptions/subscription"
}

# complete resource
resource "snowflake_notification_integration_inbound_gcp_pubsub" "complete" {
  name                         = "notification"
  enabled                      = true
  gcp_pubsub_subscription_name = "projects/project-1234/subscriptions/subscription"
  comment                      = "A notification integration."
}
