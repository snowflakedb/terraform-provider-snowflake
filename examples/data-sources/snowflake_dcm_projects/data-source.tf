# Simple usage
data "snowflake_dcm_projects" "simple" {
}

output "simple_output" {
  value = data.snowflake_dcm_projects.simple.dcm_projects
}

# Filtering (like)
data "snowflake_dcm_projects" "like" {
  like = "dcm-project-name"
}

output "like_output" {
  value = data.snowflake_dcm_projects.like.dcm_projects
}

# Filtering by prefix (like)
data "snowflake_dcm_projects" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_dcm_projects.like_prefix.dcm_projects
}

# Filtering (starts_with)
data "snowflake_dcm_projects" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_dcm_projects.starts_with.dcm_projects
}

# Filtering (limit)
data "snowflake_dcm_projects" "limit" {
  limit {
    rows = 10
    from = "prefix-"
  }
}

output "limit_output" {
  value = data.snowflake_dcm_projects.limit.dcm_projects
}

# Filtering (in)
data "snowflake_dcm_projects" "in_account" {
  in {
    account = true
  }
}

data "snowflake_dcm_projects" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_dcm_projects" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_dcm_projects.in_account.dcm_projects,
    "database" : data.snowflake_dcm_projects.in_database.dcm_projects,
    "schema" : data.snowflake_dcm_projects.in_schema.dcm_projects,
  }
}

# Without additional data (to limit the number of calls made for every found DCM project)
data "snowflake_dcm_projects" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE DCM PROJECT for every DCM project found and attaches its output to dcm_projects.*.describe_output field
  with_describe = false
  # with_parameters is turned on by default and it calls SHOW PARAMETERS IN DCM PROJECT for every DCM project found and attaches its output to dcm_projects.*.parameters field
  with_parameters = false
}

output "only_show_output" {
  value = data.snowflake_dcm_projects.only_show.dcm_projects
}

# Ensure the number of DCM projects is equal to at least one element (with the use of postcondition)
data "snowflake_dcm_projects" "assert_with_postcondition" {
  like = "dcm-project-name%"
  lifecycle {
    postcondition {
      condition     = length(self.dcm_projects) > 0
      error_message = "there should be at least one DCM project"
    }
  }
}

# Ensure the number of DCM projects is equal to exactly one element (with the use of check block)
check "dcm_project_check" {
  data "snowflake_dcm_projects" "assert_with_check_block" {
    like = "dcm-project-name"
  }

  assert {
    condition     = length(data.snowflake_dcm_projects.assert_with_check_block.dcm_projects) == 1
    error_message = "DCM projects filtered by '${data.snowflake_dcm_projects.assert_with_check_block.like}' returned ${length(data.snowflake_dcm_projects.assert_with_check_block.dcm_projects)} DCM projects where one was expected"
  }
}
