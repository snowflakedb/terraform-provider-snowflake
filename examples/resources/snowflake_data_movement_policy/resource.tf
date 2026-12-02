## Minimal
resource "snowflake_data_movement_policy" "basic" {
  database = "DATABASE_NAME"
  schema   = "SCHEMA_NAME"
  name     = "DATA_MOVEMENT_POLICY_NAME"
}

## Complete
# Rule names have to be upper-case to be used in a data movement policy.
resource "snowflake_data_movement_rule" "enforce_rule" {
  database = "DATABASE_NAME"
  schema   = "SCHEMA_NAME"
  name     = "ENFORCE_RULE_NAME"
  type     = "COPY_INTO_EXTERNAL_STAGE"
  max_rows = "(100)"
}

resource "snowflake_data_movement_rule" "alert_rule" {
  database = "DATABASE_NAME"
  schema   = "SCHEMA_NAME"
  name     = "ALERT_RULE_NAME"
  type     = "COPY_INTO_INTERNAL_STAGE"
  max_rows = "(100)"
}

resource "snowflake_data_movement_policy" "complete" {
  database      = "DATABASE_NAME"
  schema        = "SCHEMA_NAME"
  name          = "DATA_MOVEMENT_POLICY_NAME"
  enforce_rules = [snowflake_data_movement_rule.enforce_rule.fully_qualified_name]
  alert_rules   = [snowflake_data_movement_rule.alert_rule.fully_qualified_name]
  comment       = "My data movement policy"
}
