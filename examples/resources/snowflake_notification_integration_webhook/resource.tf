# basic resource
resource "snowflake_notification_integration_webhook" "basic" {
  name        = "notification"
  enabled     = true
  webhook_url = "<webhook_url>"
}

# complete resource
resource "snowflake_notification_integration_webhook" "complete" {
  name        = "notification"
  enabled     = true
  webhook_url = "https://hooks.slack.com/services/T00000000/B00000000/SNOWFLAKE_WEBHOOK_SECRET"

  # the secret that replaces the SNOWFLAKE_WEBHOOK_SECRET placeholder
  webhook_secret = snowflake_secret_with_generic_string.example.fully_qualified_name

  # the template has to contain the SNOWFLAKE_WEBHOOK_MESSAGE placeholder and needs the Content-Type header
  webhook_body_template = "{\"text\": \"SNOWFLAKE_WEBHOOK_MESSAGE\"}"
  webhook_headers {
    header = "Content-Type"
    value  = "application/json"
  }

  comment = "A notification integration."
}
