## Minimal
resource "snowflake_feature_policy" "basic" {
  database                          = "database_name"
  schema                            = "schema_name"
  name                              = "feature_policy_name"
  blocked_object_types_for_creation = ["TASKS"]
}

## Complete
resource "snowflake_feature_policy" "complete" {
  database                          = "database_name"
  schema                            = "schema_name"
  name                              = "feature_policy_name"
  blocked_object_types_for_creation = ["TASKS", "VIEWS"]
  comment                           = "My feature policy"
  policy_definition                 = <<-EOT
    blocked_creation_rules:
      - object_type: TABLE
        block_when: "$IS_TEMPORARY"
  EOT
}
