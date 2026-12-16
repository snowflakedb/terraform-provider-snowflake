## Minimal
resource "snowflake_packages_policy" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "packages_policy_name"
}

## Complete
resource "snowflake_packages_policy" "complete" {
  database                      = "database_name"
  schema                        = "schema_name"
  name                          = "packages_policy_name"
  allowlist                     = ["numpy", "pandas==1.2.3"]
  blocklist                     = ["numpy==1.2.3"]
  additional_creation_blocklist = ["scipy"]
  comment                       = "My packages policy"
}
