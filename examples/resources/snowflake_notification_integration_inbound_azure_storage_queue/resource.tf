# basic resource
resource "snowflake_notification_integration_inbound_azure_storage_queue" "basic" {
  name                            = "notification"
  enabled                         = true
  azure_storage_queue_primary_uri = "https://example.queue.core.windows.net/queue"
  azure_tenant_id                 = "00000000-0000-0000-0000-000000000000"
}

# complete resource
resource "snowflake_notification_integration_inbound_azure_storage_queue" "complete" {
  name                            = "notification"
  enabled                         = true
  azure_storage_queue_primary_uri = "https://example.queue.core.windows.net/queue"
  azure_tenant_id                 = "00000000-0000-0000-0000-000000000000"
  use_privatelink_endpoint        = "false"
  comment                         = "A notification integration."
}
