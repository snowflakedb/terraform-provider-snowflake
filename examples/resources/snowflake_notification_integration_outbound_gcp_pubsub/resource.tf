# basic resource
resource "snowflake_notification_integration_outbound_gcp_pubsub" "basic" {
  name                  = "notification"
  enabled               = true
  gcp_pubsub_topic_name = "projects/project-1234/topics/topic"
}

# complete resource
resource "snowflake_notification_integration_outbound_gcp_pubsub" "complete" {
  name                  = "notification"
  enabled               = true
  gcp_pubsub_topic_name = "projects/project-1234/topics/topic"
  comment               = "A notification integration."
}
