# basic resource
resource "snowflake_notification_integration_outbound_azure_event_grid" "basic" {
  name                            = "notification"
  enabled                         = true
  azure_event_grid_topic_endpoint = "https://example.eventgrid.azure.net/api/events"
  azure_tenant_id                 = "00000000-0000-0000-0000-000000000000"
}

# complete resource
resource "snowflake_notification_integration_outbound_azure_event_grid" "complete" {
  name                            = "notification"
  enabled                         = true
  azure_event_grid_topic_endpoint = "https://example.eventgrid.azure.net/api/events"
  azure_tenant_id                 = "00000000-0000-0000-0000-000000000000"
  comment                         = "A notification integration."
}
