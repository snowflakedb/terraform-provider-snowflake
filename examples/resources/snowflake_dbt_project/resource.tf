## Minimal (internal named stage)
resource "snowflake_dbt_project" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  # The source of the dbt project files. Set exactly one of stage, git_repository, workspace, or dbt_project.
  from {
    stage {
      id = "\"database_name\".\"schema_name\".\"stage_name\""
    }
  }
}

## Internal named stage with a path to the project
resource "snowflake_dbt_project" "stage_with_path" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    stage {
      id = "\"database_name\".\"schema_name\".\"stage_name\""
      # Without a slash at the beginning or at the end.
      path = "project"
    }
  }
}

## Git repository
resource "snowflake_dbt_project" "git_repository" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    git_repository {
      id = "\"database_name\".\"schema_name\".\"git_repository_name\""
      # Snowflake accepts only a branch. A branch name with a slash has to be quoted, for example `branches/\"feat/my-branch\"/project`.
      path = "branches/main/project"
    }
  }
}

## Workspace
resource "snowflake_dbt_project" "workspace" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    workspace {
      id = "\"database_name\".\"schema_name\".\"workspace_name\""
      # head, last, live, or a committed version like version$2. The project keeps the version it was deployed from.
      # A version that is committed later does not change the plan. To deploy it, set its number, or change head to last or the other way.
      version = "version$2"
      path    = "project"
    }
  }
}

## Existing dbt project
resource "snowflake_dbt_project" "dbt_project" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    dbt_project {
      id      = "\"database_name\".\"schema_name\".\"other_dbt_project_name\""
      version = "live"
    }
  }
}

## Complete
resource "snowflake_dbt_project" "complete" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    stage {
      id   = "\"database_name\".\"schema_name\".\"stage_name\""
      path = "project"
    }
  }
  dbt_version                  = "1.10.15"
  default_target               = "prod"
  default_environment          = "dev"
  external_access_integrations = ["external_access_integration_name"]
  # Snowflake compiles the project on create, and the create fails when the compile fails. Turn it off to skip the compile.
  auto_compile      = false
  default_writeback = false
  comment           = "My dbt project"
}
