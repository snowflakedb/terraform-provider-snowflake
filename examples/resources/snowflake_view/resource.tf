# basic resource
resource "snowflake_view" "view" {
  database  = "database"
  schema    = "schema"
  name      = "view"
  statement = <<-SQL
    select * from foo;
SQL
}

# recursive view
resource "snowflake_view" "view" {
  database     = "database"
  schema       = "schema"
  name         = "view"
  is_recursive = "true"
  statement    = <<-SQL
    select * from foo;
SQL
}
# resource with attached policies, columns and data metric functions
resource "snowflake_view" "test" {
  database        = "database"
  schema          = "schema"
  name            = "view"
  comment         = "comment"
  is_secure       = "true"
  change_tracking = "true"
  is_temporary    = "true"
  column {
    column_name = "id"
    comment     = "column comment"
  }
  column {
    column_name = "address"
    projection_policy {
      policy_name = "database.schema.projection_policy"
    }
    masking_policy {
      policy_name = snowflake_masking_policy.example.fully_qualified_name
      using       = ["address"]
    }
  }
  row_access_policy {
    policy_name = snowflake_row_access_policy.example.fully_qualified_name
    on          = ["id"]
  }
  aggregation_policy {
    policy_name = "database.schema.aggregation_policy"
    entity_key  = ["id"]
  }
  data_metric_function {
    function_name   = "database.schema.data_metric_function"
    on              = ["id"]
    schedule_status = "STARTED"
  }
  data_metric_schedule {
    using_cron = "15 * * * * UTC"
  }
  statement = <<-SQL
    SELECT id, address FROM TABLE;
SQL
}
