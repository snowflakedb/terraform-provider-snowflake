## Minimal
resource "snowflake_data_movement_rule" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "data_movement_rule_name"
  type     = "COPY_INTO_EXTERNAL_STAGE"
  max_rows = "(100)"
}

## Complete
resource "snowflake_data_movement_rule" "complete" {
  database = "database_name"
  schema   = "schema_name"
  name     = "data_movement_rule_name"
  type     = "COPY_INTO_EXTERNAL_STAGE"
  max_rows = "CASE WHEN SYS_CONTEXT('SNOWFLAKE$SESSION', 'ROLE') = 'ADMIN_ROLE' THEN NULL ELSE 0 END"
  comment  = "My data movement rule"
}
