# Simple usage
data "snowflake_feature_policies" "simple" {
}

output "simple_output" {
  value = data.snowflake_feature_policies.simple.feature_policies
}

# Filtering (like)
data "snowflake_feature_policies" "like" {
  like = "feature-policy-name"
}

output "like_output" {
  value = data.snowflake_feature_policies.like.feature_policies
}

# Filtering by prefix (like)
data "snowflake_feature_policies" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_feature_policies.like_prefix.feature_policies
}

# Filtering (starts_with)
data "snowflake_feature_policies" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_feature_policies.starts_with.feature_policies
}

# Filtering (limit)
data "snowflake_feature_policies" "limit" {
  limit {
    rows = 10
  }
}

output "limit_output" {
  value = data.snowflake_feature_policies.limit.feature_policies
}

# Filtering (in)
data "snowflake_feature_policies" "in_account" {
  in {
    account = true
  }
}

data "snowflake_feature_policies" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_feature_policies" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_feature_policies.in_account.feature_policies,
    "database" : data.snowflake_feature_policies.in_database.feature_policies,
    "schema" : data.snowflake_feature_policies.in_schema.feature_policies,
  }
}

# Without additional data (to limit the number of calls made for every found feature policy)
data "snowflake_feature_policies" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE FEATURE POLICY for every feature policy found and attaches its output to feature_policies.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_feature_policies.only_show.feature_policies
}

# Ensure the number of feature policies is equal to at least one element (with the use of postcondition)
data "snowflake_feature_policies" "assert_with_postcondition" {
  like = "feature-policy-name%"
  lifecycle {
    postcondition {
      condition     = length(self.feature_policies) > 0
      error_message = "there should be at least one feature policy"
    }
  }
}

# Ensure the number of feature policies is equal to exactly one element (with the use of check block)
check "feature_policy_check" {
  data "snowflake_feature_policies" "assert_with_check_block" {
    like = "feature-policy-name"
  }

  assert {
    condition     = length(data.snowflake_feature_policies.assert_with_check_block.feature_policies) == 1
    error_message = "feature policies filtered by '${data.snowflake_feature_policies.assert_with_check_block.like}' returned ${length(data.snowflake_feature_policies.assert_with_check_block.feature_policies)} feature policies where one was expected"
  }
}
