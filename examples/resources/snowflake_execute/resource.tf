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
