# Simple usage
data "snowflake_data_movement_policies" "simple" {
}

output "simple_output" {
  value = data.snowflake_data_movement_policies.simple.data_movement_policies
}

# Filtering (like)
data "snowflake_data_movement_policies" "like" {
  like = "data-movement-policy-name"
}

output "like_output" {
  value = data.snowflake_data_movement_policies.like.data_movement_policies
}

# Filtering by prefix (like)
data "snowflake_data_movement_policies" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_data_movement_policies.like_prefix.data_movement_policies
}

# Filtering (starts_with)
data "snowflake_data_movement_policies" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_data_movement_policies.starts_with.data_movement_policies
}

# Filtering (limit)
data "snowflake_data_movement_policies" "limit" {
  limit {
    rows = 10
    from = "prefix-"
  }
}

output "limit_output" {
  value = data.snowflake_data_movement_policies.limit.data_movement_policies
}

# Filtering (in)
data "snowflake_data_movement_policies" "in_account" {
  in {
    account = true
  }
}

data "snowflake_data_movement_policies" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_data_movement_policies" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_data_movement_policies.in_account.data_movement_policies,
    "database" : data.snowflake_data_movement_policies.in_database.data_movement_policies,
    "schema" : data.snowflake_data_movement_policies.in_schema.data_movement_policies,
  }
}

# Without additional data (to limit the number of calls made for every found data movement policy)
data "snowflake_data_movement_policies" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE DATA MOVEMENT POLICY for every data movement policy found and attaches its output to data_movement_policies.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_data_movement_policies.only_show.data_movement_policies
}

# Ensure the number of data movement policies is equal to at least one element (with the use of postcondition)
data "snowflake_data_movement_policies" "assert_with_postcondition" {
  like = "data-movement-policy-name%"
  lifecycle {
    postcondition {
      condition     = length(self.data_movement_policies) > 0
      error_message = "there should be at least one data movement policy"
    }
  }
}

# Ensure the number of data movement policies is equal to exactly one element (with the use of check block)
check "data_movement_policy_check" {
  data "snowflake_data_movement_policies" "assert_with_check_block" {
    like = "data-movement-policy-name"
  }

  assert {
    condition     = length(data.snowflake_data_movement_policies.assert_with_check_block.data_movement_policies) == 1
    error_message = "data movement policies filtered by '${data.snowflake_data_movement_policies.assert_with_check_block.like}' returned ${length(data.snowflake_data_movement_policies.assert_with_check_block.data_movement_policies)} data movement policies where one was expected"
  }
}
