## Minimal
resource "snowflake_dcm_project" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dcm_project_name"
}

## Complete
resource "snowflake_dcm_project" "complete" {
  database  = "database_name"
  schema    = "schema_name"
  name      = "dcm_project_name"
  comment   = "My DCM project"
  log_level = "INFO"
}
