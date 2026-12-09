# basic resource
resource "snowflake_notification_integration_outbound_aws_sns" "basic" {
  name              = "notification"
  enabled           = true
  aws_sns_topic_arn = "arn:aws:sns:us-east-2:123456789012:MyTopic"
  aws_sns_role_arn  = "arn:aws:iam::123456789012:role/MyRole"
}

# complete resource
resource "snowflake_notification_integration_outbound_aws_sns" "complete" {
  name              = "notification"
  enabled           = true
  aws_sns_topic_arn = "arn:aws:sns:us-east-2:123456789012:MyTopic"
  aws_sns_role_arn  = "arn:aws:iam::123456789012:role/MyRole"
  comment           = "A notification integration."
}
