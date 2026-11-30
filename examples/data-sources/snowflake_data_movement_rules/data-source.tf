# Simple usage
data "snowflake_data_movement_rules" "simple" {
}

output "simple_output" {
  value = data.snowflake_data_movement_rules.simple.data_movement_rules
}

# Filtering (like)
data "snowflake_data_movement_rules" "like" {
  like = "data-movement-rule-name"
}

output "like_output" {
  value = data.snowflake_data_movement_rules.like.data_movement_rules
}

# Filtering by prefix (like)
data "snowflake_data_movement_rules" "like_prefix" {
  like = "prefix%"
}

output "like_prefix_output" {
  value = data.snowflake_data_movement_rules.like_prefix.data_movement_rules
}

# Filtering (limit)
data "snowflake_data_movement_rules" "limit" {
  limit {
    rows = 10
  }
}

output "limit_output" {
  value = data.snowflake_data_movement_rules.limit.data_movement_rules
}

# Filtering (in)
data "snowflake_data_movement_rules" "in_account" {
  in {
    account = true
  }
}

data "snowflake_data_movement_rules" "in_database" {
  in {
    database = "<database_name>"
  }
}

data "snowflake_data_movement_rules" "in_schema" {
  in {
    schema = "\"<database_name>\".\"<schema_name>\""
  }
}

output "in_filtered" {
  value = {
    "account" : data.snowflake_data_movement_rules.in_account.data_movement_rules,
    "database" : data.snowflake_data_movement_rules.in_database.data_movement_rules,
    "schema" : data.snowflake_data_movement_rules.in_schema.data_movement_rules,
  }
}

# Without additional data (to limit the number of calls made for every found data movement rule)
data "snowflake_data_movement_rules" "only_show" {
  # with_describe is turned on by default and it calls DESCRIBE DATA MOVEMENT RULE for every data movement rule found and attaches its output to data_movement_rules.*.describe_output field
  with_describe = false
}

output "only_show_output" {
  value = data.snowflake_data_movement_rules.only_show.data_movement_rules
}

# Ensure the number of data movement rules is equal to at least one element (with the use of postcondition)
data "snowflake_data_movement_rules" "assert_with_postcondition" {
  like = "data-movement-rule-name%"
  lifecycle {
    postcondition {
      condition     = length(self.data_movement_rules) > 0
      error_message = "there should be at least one data movement rule"
    }
  }
}

# Ensure the number of data movement rules is equal to exactly one element (with the use of check block)
check "data_movement_rule_check" {
  data "snowflake_data_movement_rules" "assert_with_check_block" {
    like = "data-movement-rule-name"
  }

  assert {
    condition     = length(data.snowflake_data_movement_rules.assert_with_check_block.data_movement_rules) == 1
    error_message = "data movement rules filtered by '${data.snowflake_data_movement_rules.assert_with_check_block.like}' returned ${length(data.snowflake_data_movement_rules.assert_with_check_block.data_movement_rules)} data movement rules where one was expected"
  }
}
