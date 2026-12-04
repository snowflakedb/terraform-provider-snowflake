## Minimal
resource "snowflake_maintenance_policy" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "maintenance_policy_name"
  schedule = "USING CRON 0 2 * * SAT UTC"
}

## Complete
resource "snowflake_maintenance_policy" "complete" {
  database = "database_name"
  schema   = "schema_name"
  name     = "maintenance_policy_name"
  schedule = "USING CRON 0 3 * * SUN America/Los_Angeles"
  comment  = "My maintenance policy"
}
