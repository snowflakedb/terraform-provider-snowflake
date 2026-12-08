## Minimal
resource "snowflake_dbt_project" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  # The location of the dbt project files: an internal stage, a workspace, a Git repository, or an existing dbt project.
  from = "@\"database_name\".\"schema_name\".\"stage_name\""
}

## Complete
resource "snowflake_dbt_project" "complete" {
  database                     = "database_name"
  schema                       = "schema_name"
  name                         = "dbt_project_name"
  from                         = "@\"database_name\".\"schema_name\".\"stage_name\"/project"
  dbt_version                  = "1.10.15"
  default_target               = "prod"
  default_environment          = "dev"
  external_access_integrations = ["external_access_integration_name"]
  # Snowflake compiles the project on create, and the create fails when the compile fails. Turn it off to skip the compile.
  auto_compile      = false
  default_writeback = false
  comment           = "My dbt project"
}
