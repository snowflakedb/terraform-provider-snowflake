# Simple usage
data "snowflake_dbt_projects" "simple" {
}

output "simple_output" {
  value = data.snowflake_dbt_projects.simple.dbt_projects
}

# Filtering (like)
data "snowflake_dbt_projects" "like" {
  like = "dbt-project-name"
}

output "like_output" {
  value = data.snowflake_dbt_projects.like.dbt_projects
}

# Filtering by prefix (like)
data "snowflake_dbt_projects" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_dbt_projects.like_prefix.dbt_projects
}

# Filtering (starts_with)
data "snowflake_dbt_projects" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_dbt_projects.starts_with.dbt_projects
}

# Filtering (limit)
data "snowflake_dbt_projects" "limit" {
  limit {
    rows = 10
    from = "prefix-"
  }
}

output "limit_output" {
  value = data.snowflake_dbt_projects.limit.dbt_projects
}

# Filtering (in)
data "snowflake_dbt_projects" "in_account" {
  in {
    account = true
  }
}

data "snowflake_dbt_projects" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_dbt_projects" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_dbt_projects.in_account.dbt_projects,
    "database" : data.snowflake_dbt_projects.in_database.dbt_projects,
    "schema" : data.snowflake_dbt_projects.in_schema.dbt_projects,
  }
}

# Without additional data (to limit the number of calls made for every found dbt project)
data "snowflake_dbt_projects" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE DBT PROJECT for every dbt project found and attaches its output to dbt_projects.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_dbt_projects.only_show.dbt_projects
}

# Ensure the number of dbt projects is equal to at least one element (with the use of postcondition)
data "snowflake_dbt_projects" "assert_with_postcondition" {
  like = "dbt-project-name%"
  lifecycle {
    postcondition {
      condition     = length(self.dbt_projects) > 0
      error_message = "there should be at least one dbt project"
    }
  }
}

# Ensure the number of dbt projects is equal to exactly one element (with the use of check block)
check "dbt_project_check" {
  data "snowflake_dbt_projects" "assert_with_check_block" {
    like = "dbt-project-name"
  }

  assert {
    condition     = length(data.snowflake_dbt_projects.assert_with_check_block.dbt_projects) == 1
    error_message = "dbt projects filtered by '${data.snowflake_dbt_projects.assert_with_check_block.like}' returned ${length(data.snowflake_dbt_projects.assert_with_check_block.dbt_projects)} dbt projects where one was expected"
  }
}
