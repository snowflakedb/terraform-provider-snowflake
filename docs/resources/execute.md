---
page_title: "snowflake_execute Resource - terraform-provider-snowflake"
subcategory: "Stable"
description: |-
  Resource allowing execution of ANY SQL statement.
---

# snowflake_execute (Resource)

!> **Warning** This is a dangerous resource that allows executing **ANY** SQL statement. It may destroy resources if used incorrectly. It may behave incorrectly combined with other resources. Use at your own risk.

!> **Warning** This resource does not detect drifts. The provider only runs the `execute` statement on creation and the `revert` statement on destruction; it never checks whether the effects of `execute` still exist in Snowflake. If the object (or grant, setting, etc.) created by `execute` is modified or dropped outside of Terraform, `terraform plan` will show no changes. To re-run the statements, recreate the resource (e.g. with `terraform apply -replace`).

~> **Note** Consider writing idempotent statements (e.g. `CREATE ... IF NOT EXISTS` and `DROP ... IF EXISTS`) to make recreation and retries safe.

!> **Warning** Do not run `USE ROLE ...` or `USE WAREHOUSE ...` statements as they will cause the provider to produce inconsistent results. We also do not recommend altering the session (e.g. with `ALTER SESSION SET ...` or `ALTER SESSION UNSET ...`), as it may change the behavior of subsequent operations performed by the provider. Use [provider aliases](https://developer.hashicorp.com/terraform/language/providers/configuration#alias-multiple-provider-configurations) with different roles instead (see the [provider alias example](#example-usage) below).

!> **Sensitive values** This resource's `execute`, `query`, `revert` and `query_results` fields are not marked as sensitive in the provider. Ensure that no personal data, sensitive data, export-controlled data, or other regulated data is entered as metadata when using the provider. If you use one of these fields, they may be present in logs, so ensure that the provider logs are properly restricted. For more information, see [Sensitive values limitations](../#sensitive-values-limitations) and [Metadata fields in Snowflake](https://docs.snowflake.com/en/sql-reference/metadata).

~> **Note** It can be theoretically used to manage resources that are not (yet) supported by the provider. This is risky and may break other resources if used incorrectly.

~> **Note** Use `query` parameter with caution. It will fetch **ALL** the results returned by the query provided. Try to limit the number of results by writing query with filters. Query failure does not stop resource creation; it simply results in `query_results` being empty.

-> **Note** Default timeout is set to 60 minutes for each Terraform operation.

Resource allowing execution of ANY SQL statement.

## Example Usage

```terraform
##################################
### simple use cases
##################################

# create and destroy resource
resource "snowflake_execute" "create_and_destroy" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
}

# create and destroy resource using qualified name
resource "snowflake_execute" "qualified_name" {
  execute = "CREATE DATABASE IF NOT EXISTS \"abc\""
  revert  = "DROP DATABASE IF EXISTS \"abc\""
}

# with query
resource "snowflake_execute" "with_query" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
  query   = "SHOW DATABASES LIKE '%ABC%'"
}

# using query_results in other places
# query_results is a list of rows, each row is a map of column names (as returned by Snowflake) to string values
resource "snowflake_execute" "with_query_results" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
  query   = "SHOW DATABASES LIKE 'ABC'"
}

output "database_name" {
  value = snowflake_execute.with_query_results.query_results[0]["name"]
}

##################################
### running with a different role
##################################

# Do not use `USE ROLE ...` in the execute statement; use a provider alias with the required role instead.
provider "snowflake" {
  alias = "accountadmin"
  role  = "ACCOUNTADMIN"
}

resource "snowflake_execute" "with_accountadmin" {
  provider = snowflake.accountadmin

  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
}

##################################
### grants example
##################################

# grant and revoke privilege USAGE to ROLE on database
resource "snowflake_execute" "grant_usage" {
  execute = "GRANT USAGE ON DATABASE ABC TO ROLE XYZ"
  revert  = "REVOKE USAGE ON DATABASE ABC FROM ROLE XYZ"
}

# grant and revoke with for_each
variable "database_grants" {
  type = list(object({
    database_name = string
    role_id       = string
    privileges    = list(string)
  }))
}

resource "snowflake_execute" "grant_with_for_each" {
  for_each = { for index, db_grant in var.database_grants : index => db_grant }
  execute  = "GRANT ${join(",", each.value.privileges)} ON DATABASE ${each.value.database_name} TO ROLE ${each.value.role_id}"
  revert   = "REVOKE ${join(",", each.value.privileges)} ON DATABASE ${each.value.database_name} FROM ROLE ${each.value.role_id}"
}

##################################
### fixing bad configuration
##################################

# bad revert
# 1 - resource created with a bad revert; it is constructed, revert is not validated before destroy happens
resource "snowflake_execute" "bad_revert" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "SELECT 1"
}

# 2 - fix the revert first (same resource, changed in place); resource won't be recreated
resource "snowflake_execute" "bad_revert" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
}

# bad query
# 1 - resource will be created; query_results will be empty
resource "snowflake_execute" "bad_query" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
  query   = "bad query"
}

# 2 - fix the query (same resource, changed in place); query_results will be calculated; resource won't be recreated
resource "snowflake_execute" "bad_query" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
  query   = "SHOW DATABASES LIKE '%ABC%'"
}

# timeouts
resource "snowflake_execute" "with_timeouts" {
  execute = "CREATE DATABASE IF NOT EXISTS ABC"
  revert  = "DROP DATABASE IF EXISTS ABC"
  query   = "SHOW DATABASES LIKE '%ABC%'"

  timeouts {
    create = "10m"
    read   = "10m"
    update = "10m"
    delete = "10m"
  }
}
```

-> **Note** If a field has a default value, it is shown next to the type in the schema.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `execute` (String) SQL statement to execute. Run only on resource creation. Changing it forces recreation of the resource: the previous `revert` statement is run, then the new `execute` statement.
- `revert` (String) SQL statement to revert the execute statement. Invoked when resource is being destroyed. Changing it does not recreate the resource; the latest value is used on destroy.

### Optional

- `query` (String) Optional SQL statement used only to populate `query_results`; it does not re-run `execute` or detect drifts. Invoked on every resource refresh and every time it is changed. Changing it does not recreate the resource.
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))

### Read-Only

- `id` (String) The ID of this resource.
- `query_results` (List of Map of String) List of key-value maps (text to text) retrieved after executing read query. Will be empty if the query results in an error.

<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `create` (String)
- `delete` (String)
- `read` (String)
- `update` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import snowflake_execute.example '<random_uuid>'
```

~> **Note** Import is a no-op: it only stores the given ID in the state and does not run any SQL statement in Snowflake. The `execute` and `revert` statements are not run by the import, nor by the first `terraform apply` after it, which only fills the state with the values from your configuration (the `query`, if configured, is run then to populate `query_results`).
