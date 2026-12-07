## Minimal
resource "snowflake_privacy_policy" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "privacy_policy_name"
  body     = "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"
}

## Complete
resource "snowflake_privacy_policy" "complete" {
  database = "database_name"
  schema   = "schema_name"
  name     = "privacy_policy_name"
  body     = "CASE WHEN CURRENT_ROLE() = 'ADMIN' THEN NO_PRIVACY_POLICY() ELSE PRIVACY_BUDGET(BUDGET_NAME => 'analysts', BUDGET_LIMIT => 50) END"
  comment  = "My privacy policy"
}
