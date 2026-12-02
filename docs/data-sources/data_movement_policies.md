---
page_title: "snowflake_data_movement_policies Data Source - terraform-provider-snowflake"
subcategory: "Preview"
description: |-
  Data source used to get details of filtered data movement policies. Filtering is aligned with the current possibilities for SHOW DATA MOVEMENT POLICIES https://docs.snowflake.com/en/sql-reference/sql/show-data-movement-policies query. The results of SHOW and DESCRIBE are encapsulated in one output collection data_movement_policies.
---

!> **Caution: Preview Feature** This feature is considered a preview feature in the provider, regardless of the state of the resource in Snowflake. We do not guarantee its stability. It will be reworked and marked as a stable feature in future releases. Breaking changes are expected, even without bumping the major version. To use this feature, add the relevant feature name to `preview_features_enabled` field in the [provider configuration](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs#schema). Please always refer to the [Getting Help](https://github.com/snowflakedb/terraform-provider-snowflake?tab=readme-ov-file#getting-help) section in our Github repo to best determine how to get help for your questions.

# snowflake_data_movement_policies (Data Source)

Data source used to get details of filtered data movement policies. Filtering is aligned with the current possibilities for [SHOW DATA MOVEMENT POLICIES](https://docs.snowflake.com/en/sql-reference/sql/show-data-movement-policies) query. The results of SHOW and DESCRIBE are encapsulated in one output collection `data_movement_policies`.

## Example Usage

```terraform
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
```

-> **Note** If a field has a default value, it is shown next to the type in the schema.

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `in` (Block List, Max: 1) IN clause to filter the list of objects (see [below for nested schema](#nestedblock--in))
- `like` (String) Filters the output with **case-insensitive** pattern, with support for SQL wildcard characters (`%` and `_`).
- `limit` (Block List, Max: 1) Limits the number of rows returned. If the `limit.from` is set, then the limit will start from the first element matched by the expression. The expression is only used to match with the first element, later on the elements are not matched by the prefix, but you can enforce a certain pattern with `starts_with` or `like`. (see [below for nested schema](#nestedblock--limit))
- `starts_with` (String) Filters the output with **case-sensitive** characters indicating the beginning of the object name.
- `with_describe` (Boolean) (Default: `true`) Runs DESC DATA MOVEMENT POLICY for each data movement policy returned by SHOW DATA MOVEMENT POLICIES. The output of describe is saved to the describe_output field. By default this value is set to true.

### Read-Only

- `data_movement_policies` (List of Object) Holds the aggregated output of all data movement policy details queries. (see [below for nested schema](#nestedatt--data_movement_policies))
- `id` (String) The ID of this resource.

<a id="nestedblock--in"></a>
### Nested Schema for `in`

Optional:

- `account` (Boolean) Returns records for the entire account.
- `database` (String) Returns records for the current database in use or for a specified database.
- `schema` (String) Returns records for the current schema in use or a specified schema. Use fully qualified name.


<a id="nestedblock--limit"></a>
### Nested Schema for `limit`

Required:

- `rows` (Number) The maximum number of rows to return.

Optional:

- `from` (String) Specifies a **case-sensitive** pattern that is used to match object name. After the first match, the limit on the number of rows will be applied.


<a id="nestedatt--data_movement_policies"></a>
### Nested Schema for `data_movement_policies`

Read-Only:

- `describe_output` (List of Object) (see [below for nested schema](#nestedobjatt--data_movement_policies--describe_output))
- `show_output` (List of Object) (see [below for nested schema](#nestedobjatt--data_movement_policies--show_output))

<a id="nestedobjatt--data_movement_policies--describe_output"></a>
### Nested Schema for `data_movement_policies.describe_output`

Read-Only:

- `alert_rules` (List of String)
- `comment` (String)
- `enforce_rules` (List of String)


<a id="nestedobjatt--data_movement_policies--show_output"></a>
### Nested Schema for `data_movement_policies.show_output`

Read-Only:

- `comment` (String)
- `created_on` (String)
- `database_name` (String)
- `kind` (String)
- `name` (String)
- `options` (String)
- `owner` (String)
- `owner_role_type` (String)
- `schema_name` (String)
