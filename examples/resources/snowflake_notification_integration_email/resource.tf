# basic resource
resource "snowflake_notification_integration_email" "basic" {
  name    = "notification"
  enabled = true
}

# complete resource
resource "snowflake_notification_integration_email" "complete" {
  name    = "notification"
  enabled = true

  # the recipients have to be verified email addresses of the account
  allowed_recipients = ["john.doe@example.com"]
  default_recipients = ["john.doe@example.com"]
  default_subject    = "Snowflake notification"
  comment            = "A notification integration."
}
