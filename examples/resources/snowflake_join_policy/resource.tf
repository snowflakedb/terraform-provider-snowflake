## Minimal
resource "snowflake_join_policy" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "join_policy_name"
  body     = "JOIN_CONSTRAINT(JOIN_REQUIRED => TRUE)"
}

## Complete
resource "snowflake_join_policy" "complete" {
  database = "database_name"
  schema   = "schema_name"
  name     = "join_policy_name"
  body     = "JOIN_CONSTRAINT(JOIN_REQUIRED => FALSE)"
  comment  = "My join policy"
}
