# Simple usage
data "snowflake_packages_policies" "simple" {
}

output "simple_output" {
  value = data.snowflake_packages_policies.simple.packages_policies
}

# Filtering (like)
data "snowflake_packages_policies" "like" {
  like = "packages-policy-name"
}

output "like_output" {
  value = data.snowflake_packages_policies.like.packages_policies
}

# Filtering by prefix (like)
data "snowflake_packages_policies" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_packages_policies.like_prefix.packages_policies
}

# Filtering (starts_with)
data "snowflake_packages_policies" "starts_with" {
  starts_with = "prefix-"
}

output "starts_with_output" {
  value = data.snowflake_packages_policies.starts_with.packages_policies
}

# Filtering (limit)
# Snowflake applies the limit before like and starts_with, so a limit combined with them can return fewer packages policies than match.
# Snowflake also ignores limit.from for packages policies.
data "snowflake_packages_policies" "limit" {
  limit {
    rows = 10
  }
}

output "limit_output" {
  value = data.snowflake_packages_policies.limit.packages_policies
}

# Filtering (in)
data "snowflake_packages_policies" "in_account" {
  in {
    account = true
  }
}

data "snowflake_packages_policies" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_packages_policies" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_packages_policies.in_account.packages_policies,
    "database" : data.snowflake_packages_policies.in_database.packages_policies,
    "schema" : data.snowflake_packages_policies.in_schema.packages_policies,
  }
}

# Without additional data (to limit the number of calls made for every found packages policy)
data "snowflake_packages_policies" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE PACKAGES POLICY for every packages policy found and attaches its output to packages_policies.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_packages_policies.only_show.packages_policies
}

# Ensure the number of packages policies is equal to at least one element (with the use of postcondition)
data "snowflake_packages_policies" "assert_with_postcondition" {
  like = "packages-policy-name%"
  lifecycle {
    postcondition {
      condition     = length(self.packages_policies) > 0
      error_message = "there should be at least one packages policy"
    }
  }
}

# Ensure the number of packages policies is equal to exactly one element (with the use of check block)
check "packages_policy_check" {
  data "snowflake_packages_policies" "assert_with_check_block" {
    like = "packages-policy-name"
  }

  assert {
    condition     = length(data.snowflake_packages_policies.assert_with_check_block.packages_policies) == 1
    error_message = "packages policies filtered by '${data.snowflake_packages_policies.assert_with_check_block.like}' returned ${length(data.snowflake_packages_policies.assert_with_check_block.packages_policies)} packages policies where one was expected"
  }
}
