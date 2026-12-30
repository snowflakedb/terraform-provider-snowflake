---
page_title: "snowflake_semantic_view Resource - terraform-provider-snowflake"
subcategory: "Preview"
description: |-
  Resource used to manage semantic views. For more information, check semantic views documentation https://docs.snowflake.com/en/sql-reference/sql/create-semantic-view.
---

!> **Caution: Preview Feature** This feature is considered a preview feature in the provider, regardless of the state of the resource in Snowflake. We do not guarantee its stability. It will be reworked and marked as a stable feature in future releases. Breaking changes are expected, even without bumping the major version. To use this feature, add the relevant feature name to `preview_features_enabled` field in the [provider configuration](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs#schema). Please always refer to the [Getting Help](https://github.com/snowflakedb/terraform-provider-snowflake?tab=readme-ov-file#getting-help) section in our Github repo to best determine how to get help for your questions.

!> **Case-sensitive names** Object names, column names, and aliases are case-sensitive. The provider would wrap them in double quotes when running SQL on Snowflake. Keep it in mind when defining the semantic view (check the [example usage](#example-usage)).

-> **Note** The [`ALTER SEMANTIC VIEW`](https://docs.snowflake.com/en/sql-reference/sql/alter-semantic-view) does not currently handle changes to `dimensions`, `facts`, `metrics`, `relationships`, and `tables`. It means that all changes to these attributes will be handled as destroy and recreate.

-> **Note** External changes for `dimensions`, `facts`, `metrics`, `relationships`, and `tables` are not currently handled. Support for this functionality will be added in the next versions of the provider before moving this resource out of preview.

-> **Note** `PRIVATE`/`PUBLIC` qualifiers are supported for facts and metrics through the `is_private` field. For dimensions, they are not currently supported, and dimensions are treated as `PUBLIC` by default. Support for this functionality will be added in the future.

-> **Note** Excluding dimensions in `window_function:over_clause:partition_by` clause is not currently supported. Support for this functionality will be added in the next versions of the provider before moving this resource out of preview.

-> **Note** The `window_function:over_clause:order_by` clause must be a complete SQL expression, including any `[ ASC | DESC ] [ NULLS { FIRST | LAST } ]` modifiers. It will be broken down in the next versions of the provider before moving this resource out of preview.

-> **Note** `COPY GRANTS` and `OR REPLACE` are not currently supported.

-> **Note** Output from the [`DESCRIBE SEMANTIC VIEW`](https://docs.snowflake.com/en/sql-reference/sql/desc-semantic-view) is not currently available.

# snowflake_semantic_view (Resource)

Resource used to manage semantic views. For more information, check [semantic views documentation](https://docs.snowflake.com/en/sql-reference/sql/create-semantic-view).

## Example Usage

```terraform
# basic resource
resource "snowflake_semantic_view" "basic" {
  database = "DATABASE"
  schema   = "SCHEMA"
  name     = "SEMANTIC_VIEW"

  metrics {
    semantic_expression {
      qualified_expression_name = "\"lt1\".\"m1\""
      sql_expression            = "SUM(\"lt1\".\"a1\")"
    }
  }

  tables {
    table_alias = "lt1"
    table_name  = snowflake_table.test.fully_qualified_name
  }
}

# complete resource
resource "snowflake_semantic_view" "complete" {
  database = "DATABASE"
  schema   = "SCHEMA"
  name     = "SEMANTIC_VIEW"
  comment  = "comment"

  dimensions {
    comment                   = "dimension comment"
    qualified_expression_name = "\"lt1\".\"d2\""
    sql_expression            = "\"lt1\".\"a2\""
    synonym                   = ["dim2"]
  }

  facts {
    is_private                = "true"
    comment                   = "fact comment"
    qualified_expression_name = "\"lt1\".\"f2\""
    sql_expression            = "\"lt1\".\"a1\""
    synonym                   = ["fact2"]
  }

  metrics {
    is_private = "true"
    semantic_expression {
      comment                   = "semantic expression comment"
      qualified_expression_name = "\"lt1\".\"m1\""
      sql_expression            = "SUM(\"lt1\".\"a1\")"
      synonym                   = ["sem1", "baseSem"]
    }
  }

  metrics {
    is_private = "false"
    window_function {
      over_clause {
        partition_by = "\"lt1\".\"d2\""
      }
      qualified_expression_name = "\"lt1\".\"wf1\""
      sql_expression            = "SUM(\"lt1\".\"m1\")"
    }
  }

  relationships {
    referenced_relationship_columns = ["a1", "a2"]
    referenced_table_name_or_alias {
      table_alias = "lt1"
    }
    relationship_columns    = ["a1", "a2"]
    relationship_identifier = "r2"
    table_name_or_alias {
      table_alias = "lt2"
    }
  }

  tables {
    comment     = "logical table 1 comment"
    primary_key = ["a1"]
    synonym     = ["orders", "sales"]
    table_alias = "lt1"
    table_name  = snowflake_table.test.fully_qualified_name
    unique {
      values = ["a2"]
    }
    unique {
      values = ["a3", "a4"]
    }
  }
  tables {
    comment     = "logical table 2 comment"
    primary_key = ["a1"]
    table_alias = "lt2"
    table_name  = snowflake_table.test2.fully_qualified_name
  }
}
```
-> **Note** Instead of using fully_qualified_name, you can reference objects managed outside Terraform by constructing a correct ID, consult [identifiers guide](../guides/identifiers_rework_design_decisions#new-computed-fully-qualified-name-field-in-resources).
<!-- TODO(SNOW-1634854): include an example showing both methods-->

-> **Note** If a field has a default value, it is shown next to the type in the schema.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `database` (String) The database in which to create the semantic view. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.
- `name` (String) Specifies the identifier for the semantic view; must be unique within the schema. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.
- `schema` (String) The schema in which to create the semantic view. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.
- `tables` (Block List, Min: 1) The list of logical tables in the semantic view. External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using "terraform taint". (see [below for nested schema](#nestedblock--tables))

### Optional

- `comment` (String) Specifies a comment for the semantic view.
- `dimensions` (Block List) The list of dimensions in the semantic view. External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using "terraform taint". (see [below for nested schema](#nestedblock--dimensions))
- `facts` (Block List) The list of facts in the semantic view. External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using "terraform taint". (see [below for nested schema](#nestedblock--facts))
- `metrics` (Block List) Specify a list of metrics for the semantic view. Each metric can have either a semantic expression or a window function in its definition. External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using "terraform taint". (see [below for nested schema](#nestedblock--metrics))
- `relationships` (Block List) The list of relationships between the logical tables in the semantic view. External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using "terraform taint". (see [below for nested schema](#nestedblock--relationships))
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))

### Read-Only

- `fully_qualified_name` (String) Fully qualified name of the resource. For more information, see [object name resolution](https://docs.snowflake.com/en/sql-reference/name-resolution).
- `id` (String) The ID of this resource.
- `show_output` (List of Object) Outputs the result of `SHOW SEMANTIC VIEWS` for the given semantic view. (see [below for nested schema](#nestedatt--show_output))

<a id="nestedblock--tables"></a>
### Nested Schema for `tables`

Required:

- `table_alias` (String) Specifies an alias for a logical table in the semantic view. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.
- `table_name` (String) Specifies an identifier for the logical table. Example: `"\"<db_name>\".\"<schema_name>\".\"<table_name>\""`. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.

Optional:

- `comment` (String) Specifies a comment for the logical table.
- `primary_key` (List of String) Definitions of primary keys in the logical table. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.
- `synonym` (Set of String) List of synonyms for the logical table.
- `unique` (Block List) Definitions of unique key combinations in the logical table. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake. (see [below for nested schema](#nestedblock--tables--unique))

<a id="nestedblock--tables--unique"></a>
### Nested Schema for `tables.unique`

Required:

- `values` (List of String) Unique key combinations in the logical table.



<a id="nestedblock--dimensions"></a>
### Nested Schema for `dimensions`

Required:

- `qualified_expression_name` (String) Specifies a qualified name for the dimension, including the table name and a unique identifier for the dimension: `<table_alias>.<semantic_expression_name>`. Remember to wrap each part in double quotes like `"\"<table_alias>\".\"<semantic_expression_name>\""`.
- `sql_expression` (String) The SQL expression used to compute the dimension.

Optional:

- `comment` (String) Specifies a comment for the dimension.
- `synonym` (Set of String) List of synonyms for the dimension.


<a id="nestedblock--facts"></a>
### Nested Schema for `facts`

Required:

- `qualified_expression_name` (String) Specifies a qualified name for the fact, including the table name and a unique identifier for the fact: `<table_alias>.<semantic_expression_name>`. Remember to wrap each part in double quotes like `"\"<table_alias>\".\"<semantic_expression_name>\""`.
- `sql_expression` (String) The SQL expression used to compute the fact.

Optional:

- `comment` (String) Specifies a comment for the fact.
- `is_private` (String) (Default: fallback to Snowflake default - uses special value that cannot be set in the configuration manually (`default`)) Specifies whether the fact is private.
- `synonym` (Set of String) List of synonyms for the fact.


<a id="nestedblock--metrics"></a>
### Nested Schema for `metrics`

Optional:

- `is_private` (String) (Default: fallback to Snowflake default - uses special value that cannot be set in the configuration manually (`default`)) Specifies whether the metric is private.
- `semantic_expression` (Block List, Max: 1) Specifies a semantic expression for a metric definition. Cannot be used in combination with a window function. (see [below for nested schema](#nestedblock--metrics--semantic_expression))
- `window_function` (Block List, Max: 1) Specifies a window function for a metric definition. Cannot be used in combination with a semantic expression. (see [below for nested schema](#nestedblock--metrics--window_function))

<a id="nestedblock--metrics--semantic_expression"></a>
### Nested Schema for `metrics.semantic_expression`

Required:

- `qualified_expression_name` (String) Specifies a qualified name for the metric: `<table_alias>.<semantic_expression_name>`. Remember to wrap each part in double quotes like `"\"<table_alias>\".\"<semantic_expression_name>\""`. For the [derived metric](https://docs.snowflake.com/en/user-guide/views-semantic/sql#label-semantic-views-create-derived-metrics) omit the `<table_alias>.` part but still wrap in double quotes, e.g. `"\"<semantic_expression_name>\""`.
- `sql_expression` (String) The SQL expression used to compute the metric.

Optional:

- `comment` (String) Specifies a comment for the semantic expression.
- `synonym` (Set of String) List of synonyms for this semantic expression.


<a id="nestedblock--metrics--window_function"></a>
### Nested Schema for `metrics.window_function`

Required:

- `over_clause` (Block List, Min: 1, Max: 1) Specify the partition by, order by or frame over which the window function is to be computed. (see [below for nested schema](#nestedblock--metrics--window_function--over_clause))
- `qualified_expression_name` (String) Specifies a qualified name for the metric: `<table_alias>.<semantic_expression_name>`. Remember to wrap each part in double quotes like `"\"<table_alias>\".\"<semantic_expression_name>\""`. For the [derived metric](https://docs.snowflake.com/en/user-guide/views-semantic/sql#label-semantic-views-create-derived-metrics) omit the `<table_alias>.` part but still wrap in double quotes, e.g. `"\"<semantic_expression_name>\""`.
- `sql_expression` (String) The SQL expression used to compute the metric following the `<window_function>(<metric>)` format.

<a id="nestedblock--metrics--window_function--over_clause"></a>
### Nested Schema for `metrics.window_function.over_clause`

Optional:

- `order_by` (String) Specifies an order by clause. It must be a complete SQL expression, including any `[ ASC | DESC ] [ NULLS { FIRST | LAST } ]` modifiers.
- `partition_by` (String) Specifies a partition by clause.
- `window_frame_clause` (String) Specifies a window frame clause.




<a id="nestedblock--relationships"></a>
### Nested Schema for `relationships`

Required:

- `referenced_table_name_or_alias` (Block List, Min: 1, Max: 1) Specifies the other logical table and one or more of its columns that are referred to by the first logical table. Each referenced table can have either a `table_name` or a `table_alias`, not both. (see [below for nested schema](#nestedblock--relationships--referenced_table_name_or_alias))
- `relationship_columns` (List of String) Specifies one or more columns in the first logical table that refers to columns in another logical table. Column names in this list are case-sensitive - the provider uses double quotes to wrap each of them when sending the SQL to Snowflake.
- `table_name_or_alias` (Block List, Min: 1, Max: 1) Specifies one of the logical tables that refers to columns in another logical table. Each table can have either a `table_name` or a `table_alias`, not both. (see [below for nested schema](#nestedblock--relationships--table_name_or_alias))

Optional:

- `referenced_relationship_columns` (List of String) Specifies one or more columns in the second logical table that are referred to by the first logical table. Column names in this list are case-sensitive - the provider uses double quotes to wrap each of them when sending the SQL to Snowflake.
- `relationship_identifier` (String) Specifies an optional identifier for the relationship. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.

<a id="nestedblock--relationships--referenced_table_name_or_alias"></a>
### Nested Schema for `relationships.referenced_table_name_or_alias`

Optional:

- `table_alias` (String) The alias used for the logical table, cannot be used in combination with the `table_name`. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.
- `table_name` (String) The name of the logical table, cannot be used in combination with the `table_alias`. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.


<a id="nestedblock--relationships--table_name_or_alias"></a>
### Nested Schema for `relationships.table_name_or_alias`

Optional:

- `table_alias` (String) The alias used for the logical table, cannot be used in combination with the `table_name`. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.
- `table_name` (String) The name of the logical table, cannot be used in combination with the `table_alias`. This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.



<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `create` (String)
- `delete` (String)
- `read` (String)
- `update` (String)


<a id="nestedatt--show_output"></a>
### Nested Schema for `show_output`

Read-Only:

- `comment` (String)
- `created_on` (String)
- `database_name` (String)
- `extension` (String)
- `name` (String)
- `owner` (String)
- `owner_role_type` (String)
- `schema_name` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import snowflake_semantic_view.example '"<db_name>"."<schema_name>"."<semantic_view_name>"'
```

Note: Because the external changes for `dimensions`, `facts`, `metrics`, `relationships`, and `tables` are not currently handled, then import won't populate these fields too.
