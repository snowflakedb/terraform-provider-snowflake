# Simple usage
data "snowflake_ingress_policies" "simple" {
}

output "simple_output" {
  value = data.snowflake_ingress_policies.simple.ingress_policies
}

# Filtering (like)
data "snowflake_ingress_policies" "like" {
  like = "ingress-policy-name"
}

output "like_output" {
  value = data.snowflake_ingress_policies.like.ingress_policies
}

# Filtering by prefix (like)
data "snowflake_ingress_policies" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_ingress_policies.like_prefix.ingress_policies
}

# Filtering (starts_with)
data "snowflake_ingress_policies" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_ingress_policies.starts_with.ingress_policies
}

# Filtering (limit)
data "snowflake_ingress_policies" "limit" {
  limit {
    rows = 10
  }
}

output "limit_output" {
  value = data.snowflake_ingress_policies.limit.ingress_policies
}

# Filtering (in)
data "snowflake_ingress_policies" "in_account" {
  in {
    account = true
  }
}

data "snowflake_ingress_policies" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_ingress_policies" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_ingress_policies.in_account.ingress_policies,
    "database" : data.snowflake_ingress_policies.in_database.ingress_policies,
    "schema" : data.snowflake_ingress_policies.in_schema.ingress_policies,
  }
}

# Without additional data (to limit the number of calls made for every found ingress policy)
data "snowflake_ingress_policies" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE INGRESS POLICY for every ingress policy found and attaches its output to ingress_policies.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_ingress_policies.only_show.ingress_policies
}

# Ensure the number of ingress policies is equal to at least one element (with the use of postcondition)
data "snowflake_ingress_policies" "assert_with_postcondition" {
  like = "ingress-policy-name%"
  lifecycle {
    postcondition {
      condition     = length(self.ingress_policies) > 0
      error_message = "there should be at least one ingress policy"
    }
  }
}

# Ensure the number of ingress policies is equal to exactly one element (with the use of check block)
check "ingress_policy_check" {
  data "snowflake_ingress_policies" "assert_with_check_block" {
    like = "ingress-policy-name"
  }

  assert {
    condition     = length(data.snowflake_ingress_policies.assert_with_check_block.ingress_policies) == 1
    error_message = "ingress policies filtered by '${data.snowflake_ingress_policies.assert_with_check_block.like}' returned ${length(data.snowflake_ingress_policies.assert_with_check_block.ingress_policies)} ingress policies where one was expected"
  }
}
