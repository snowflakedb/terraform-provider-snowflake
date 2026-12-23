# basic
resource "snowflake_procedure_javascript" "basic" {
  database = "Database"
  schema   = "Schema"
  name     = "Name"
  arguments {
    arg_data_type = "VARCHAR(100)"
    arg_name      = "x"
  }
  returns {
    result_data_type = "VARCHAR(100)"
  }
  procedure_definition = <<EOT
  if (x == 0) {
    return 1;
  } else {
    return 2;
  }
EOT
}

# complete
resource "snowflake_procedure_javascript" "complete" {
  database = "Database"
  schema   = "Schema"
  name     = "Name"
  arguments {
    arg_data_type     = "VARCHAR(100)"
    arg_name          = "x"
    arg_default_value = "'default'"
  }
  returns {
    result_data_type = "VARCHAR(100)"
    not_null         = "true"
  }
  secure               = "false"
  null_input_behavior  = "CALLED ON NULL INPUT"
  execute_as           = "CALLER"
  comment              = "Example JavaScript procedure"
  log_level            = "INFO"
  procedure_definition = <<EOT
  return x;
EOT
}
