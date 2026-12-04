# Simple usage
data "snowflake_maintenance_policies" "simple" {
}

output "simple_output" {
  value = data.snowflake_maintenance_policies.simple.maintenance_policies
}

# Filtering (like)
data "snowflake_maintenance_policies" "like" {
  like = "maintenance-policy-name"
}

output "like_output" {
  value = data.snowflake_maintenance_policies.like.maintenance_policies
}

# Filtering by prefix (like)
data "snowflake_maintenance_policies" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_maintenance_policies.like_prefix.maintenance_policies
}

# Filtering (starts_with)
data "snowflake_maintenance_policies" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_maintenance_policies.starts_with.maintenance_policies
}

# Filtering (limit)
data "snowflake_maintenance_policies" "limit" {
  limit {
    rows = 10
  }
}

output "limit_output" {
  value = data.snowflake_maintenance_policies.limit.maintenance_policies
}

# Filtering (in)
data "snowflake_maintenance_policies" "in_account" {
  in {
    account = true
  }
}

data "snowflake_maintenance_policies" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_maintenance_policies" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_maintenance_policies.in_account.maintenance_policies,
    "database" : data.snowflake_maintenance_policies.in_database.maintenance_policies,
    "schema" : data.snowflake_maintenance_policies.in_schema.maintenance_policies,
  }
}

# Without additional data (to limit the number of calls made for every found maintenance policy)
data "snowflake_maintenance_policies" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE MAINTENANCE POLICY for every maintenance policy found and attaches its output to maintenance_policies.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_maintenance_policies.only_show.maintenance_policies
}

# Ensure the number of maintenance policies is equal to at least one element (with the use of postcondition)
data "snowflake_maintenance_policies" "assert_with_postcondition" {
  like = "maintenance-policy-name%"
  lifecycle {
    postcondition {
      condition     = length(self.maintenance_policies) > 0
      error_message = "there should be at least one maintenance policy"
    }
  }
}

# Ensure the number of maintenance policies is equal to exactly one element (with the use of check block)
check "maintenance_policy_check" {
  data "snowflake_maintenance_policies" "assert_with_check_block" {
    like = "maintenance-policy-name"
  }

  assert {
    condition     = length(data.snowflake_maintenance_policies.assert_with_check_block.maintenance_policies) == 1
    error_message = "maintenance policies filtered by '${data.snowflake_maintenance_policies.assert_with_check_block.like}' returned ${length(data.snowflake_maintenance_policies.assert_with_check_block.maintenance_policies)} maintenance policies where one was expected"
  }
}
