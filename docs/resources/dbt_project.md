---
page_title: "snowflake_dbt_project Resource - terraform-provider-snowflake"
subcategory: "Preview"
description: |-
  Resource used to manage dbt projects. For more information, check dbt project documentation https://docs.snowflake.com/en/sql-reference/sql/create-dbt-project. The from block names the source of the project: an internal named stage, a branch of a Git repository, a workspace, or an existing dbt project. A change of from deploys the project from the new source with ALTER DBT PROJECT ... DEPLOY FROM, also when the kind of the source changes, and a deployment made outside Terraform is a change of from. Snowflake returns the identifiers in from as they were written, with the same case and quotes, so after an import write them the same way in the configuration. Snowflake compiles the project on create unless auto_compile is false, and the create fails when the compile fails.
---

!> **Caution: Preview Feature** This feature is considered a preview feature in the provider, regardless of the state of the resource in Snowflake. We do not guarantee its stability. It will be reworked and marked as a stable feature in future releases. Breaking changes are expected, even without bumping the major version. To use this feature, add the relevant feature name to `preview_features_enabled` field in the [provider configuration](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs#schema). Please always refer to the [Getting Help](https://github.com/snowflakedb/terraform-provider-snowflake?tab=readme-ov-file#getting-help) section in our Github repo to best determine how to get help for your questions.

~> **Required warehouse** Creating a dbt project requires a warehouse in the connection. Please, make sure you have either set a `DEFAULT_WAREHOUSE` for the user, or specified a warehouse in the provider configuration.

# snowflake_dbt_project (Resource)

Resource used to manage dbt projects. For more information, check [dbt project documentation](https://docs.snowflake.com/en/sql-reference/sql/create-dbt-project). The `from` block names the source of the project: an internal named stage, a branch of a Git repository, a workspace, or an existing dbt project. A change of `from` deploys the project from the new source with `ALTER DBT PROJECT ... DEPLOY FROM`, also when the kind of the source changes, and a deployment made outside Terraform is a change of `from`. Snowflake returns the identifiers in `from` as they were written, with the same case and quotes, so after an import write them the same way in the configuration. Snowflake compiles the project on create unless `auto_compile` is `false`, and the create fails when the compile fails.

## Example Usage

-> **Note** Instead of using fully_qualified_name, you can reference objects managed outside Terraform by constructing a correct ID, consult [identifiers guide](../guides/identifiers_rework_design_decisions#new-computed-fully-qualified-name-field-in-resources).
<!-- TODO(SNOW-1634854): include an example showing both methods-->

```terraform
## Minimal (internal named stage)
resource "snowflake_dbt_project" "basic" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  # The source of the dbt project files. Set exactly one of stage, git_repository, workspace, or dbt_project.
  from {
    stage {
      id = "\"database_name\".\"schema_name\".\"stage_name\""
    }
  }
}

## Internal named stage with a path to the project
resource "snowflake_dbt_project" "stage_with_path" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    stage {
      id = "\"database_name\".\"schema_name\".\"stage_name\""
      # Without a slash at the beginning or at the end.
      path = "project"
    }
  }
}

## Git repository
resource "snowflake_dbt_project" "git_repository" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    git_repository {
      id = "\"database_name\".\"schema_name\".\"git_repository_name\""
      # Snowflake accepts only a branch. A branch name with a slash has to be quoted, for example `branches/\"feat/my-branch\"/project`.
      path = "branches/main/project"
    }
  }
}

## Workspace
resource "snowflake_dbt_project" "workspace" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    workspace {
      id = "\"database_name\".\"schema_name\".\"workspace_name\""
      # head, last, live, or a committed version like version$2. The project keeps the version it was deployed from.
      # A version that is committed later does not change the plan. To deploy it, set its number, or change head to last or the other way.
      version = "version$2"
      path    = "project"
    }
  }
}

## Existing dbt project
resource "snowflake_dbt_project" "dbt_project" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    dbt_project {
      id      = "\"database_name\".\"schema_name\".\"other_dbt_project_name\""
      version = "live"
    }
  }
}

## Complete
resource "snowflake_dbt_project" "complete" {
  database = "database_name"
  schema   = "schema_name"
  name     = "dbt_project_name"
  from {
    stage {
      id   = "\"database_name\".\"schema_name\".\"stage_name\""
      path = "project"
    }
  }
  dbt_version                  = "1.10.15"
  default_target               = "prod"
  default_environment          = "dev"
  external_access_integrations = ["external_access_integration_name"]
  # Snowflake compiles the project on create, and the create fails when the compile fails. Turn it off to skip the compile.
  auto_compile      = false
  default_writeback = false
  comment           = "My dbt project"
}
```

-> **Note** If a field has a default value, it is shown next to the type in the schema.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `database` (String) The database in which to create the dbt project. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.
- `from` (Block List, Min: 1, Max: 1) Specifies the source location of the dbt project. Exactly one of the sub-fields has to be set. A change deploys the project from the new location with ALTER DBT PROJECT ... DEPLOY FROM. (see [below for nested schema](#nestedblock--from))
- `name` (String) Specifies the identifier for the dbt project; must be unique for the schema in which the dbt project is created. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.
- `schema` (String) The schema in which to create the dbt project. Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: `|`, `.`, `"`.

### Optional

- `auto_compile` (String) (Default: fallback to Snowflake default - uses special value that cannot be set in the configuration manually (`default`)) Specifies whether Snowflake compiles the dbt project after deployment. Available options are: "true" or "false". When the value is not set in the configuration the provider will put "default" there which means to use the Snowflake default for this value.
- `comment` (String) Specifies a comment for the dbt project.
- `dbt_version` (String) Specifies the dbt version of the dbt project object. When it is not set, Snowflake uses the DEFAULT_DBT_VERSION account parameter.
- `default_environment` (String) Specifies the default environment from the `env.yml` file of the dbt project.
- `default_target` (String) Specifies the default target (profile) used for compilation and execution, such as `prod` or `dev`.
- `default_writeback` (String) (Default: fallback to Snowflake default - uses special value that cannot be set in the configuration manually (`default`)) Specifies whether executions write the generated target and log files back to the live version by default. Available options are: "true" or "false". When the value is not set in the configuration the provider will put "default" there which means to use the Snowflake default for this value.
- `external_access_integrations` (Set of String) Specifies the external access integrations the dbt project is allowed to use to pull remote dependencies from the dbt package hub or GitHub.
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))

### Read-Only

- `describe_output` (List of Object) Holds the output of `DESCRIBE DBT PROJECT` for the given dbt project. (see [below for nested schema](#nestedatt--describe_output))
- `fully_qualified_name` (String) Fully qualified name of the resource. For more information, see [object name resolution](https://docs.snowflake.com/en/sql-reference/name-resolution).
- `id` (String) The ID of this resource.
- `show_output` (List of Object) Holds the output of `SHOW DBT PROJECTS` for the given dbt project. (see [below for nested schema](#nestedatt--show_output))

<a id="nestedblock--from"></a>
### Nested Schema for `from`

Optional:

- `dbt_project` (Block List, Max: 1) Specifies an existing dbt project. (conflicts with `stage`, `git_repository`, and `workspace`) (see [below for nested schema](#nestedblock--from--dbt_project))
- `git_repository` (Block List, Max: 1) Specifies a Git repository. (conflicts with `stage`, `workspace`, and `dbt_project`) (see [below for nested schema](#nestedblock--from--git_repository))
- `stage` (Block List, Max: 1) Specifies an internal named stage. (conflicts with `git_repository`, `workspace`, and `dbt_project`) (see [below for nested schema](#nestedblock--from--stage))
- `workspace` (Block List, Max: 1) Specifies a workspace. (conflicts with `stage`, `git_repository`, and `dbt_project`) (see [below for nested schema](#nestedblock--from--workspace))

<a id="nestedblock--from--dbt_project"></a>
### Nested Schema for `from.dbt_project`

Required:

- `id` (String) Identifier of the dbt project.
- `version` (String) Specifies the version of the dbt project: `live`, `last`, `head`, or a committed version like `version$1`. Snowflake replaces `head` with `live` and `last` with the last version at the time of the deployment, and the project does not follow later versions, so the plan stays empty until the configuration changes. To deploy a newer version, set its number, or change `head` to `last` or the other way.

Optional:

- `path` (String) Specifies the path to the dbt project in the version, without a slash at the beginning or at the end. When it is not set, the project is at the root.


<a id="nestedblock--from--git_repository"></a>
### Nested Schema for `from.git_repository`

Required:

- `id` (String) Identifier of the Git repository.
- `path` (String) Specifies the branch and the path to the dbt project in the repository, without a slash at the beginning or at the end, for example `branches/main/dbt`. Snowflake accepts only a branch. A branch name with a slash has to be quoted: `branches/"feat/x"`.


<a id="nestedblock--from--stage"></a>
### Nested Schema for `from.stage`

Required:

- `id` (String) Identifier of the stage.

Optional:

- `path` (String) Specifies the path to the dbt project in the stage, without a slash at the beginning or at the end. When it is not set, the project is at the root of the stage.


<a id="nestedblock--from--workspace"></a>
### Nested Schema for `from.workspace`

Required:

- `id` (String) Identifier of the workspace.
- `version` (String) Specifies the version of the workspace: `head`, `last`, `live`, or a committed version like `version$2`. `head` is the live version when the workspace has one, and the last committed version otherwise. `last` is the last committed version. Snowflake deploys the project from the version that `head` or `last` resolves to at that moment, and the project does not follow later commits, so the plan stays empty until the configuration changes. To deploy a newer version, set its number, or change `head` to `last` or the other way. `live` is the version that is being edited, and it has no number: the project keeps the location `live` after the live version is committed or aborted, so it does not show whether the project matches the live version now.

Optional:

- `path` (String) Specifies the path to the dbt project in the workspace, without a slash at the beginning or at the end. When it is not set, the project is at the root of the workspace.



<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `create` (String)
- `delete` (String)
- `read` (String)
- `update` (String)


<a id="nestedatt--describe_output"></a>
### Nested Schema for `describe_output`

Read-Only:

- `auto_compile` (Boolean)
- `comment` (String)
- `dbt_snowflake_version` (String)
- `dbt_version` (String)
- `default_environment` (String)
- `default_target` (String)
- `default_version` (String)
- `default_version_alias` (String)
- `default_version_location_uri` (String)
- `default_version_name` (String)
- `default_version_source_location_uri` (String)
- `default_writeback` (Boolean)
- `external_access_integrations` (Set of String)
- `last_deployed_from` (String)
- `name` (String)
- `owner` (String)


<a id="nestedatt--show_output"></a>
### Nested Schema for `show_output`

Read-Only:

- `auto_compile` (Boolean)
- `comment` (String)
- `created_on` (String)
- `database_name` (String)
- `dbt_snowflake_version` (String)
- `dbt_version` (String)
- `default_environment` (String)
- `default_target` (String)
- `default_version` (String)
- `default_version_alias` (String)
- `default_version_location_uri` (String)
- `default_version_name` (String)
- `default_version_source_location_uri` (String)
- `default_writeback` (Boolean)
- `external_access_integrations` (Set of String)
- `last_deployed_from` (String)
- `name` (String)
- `owner` (String)
- `schema_name` (String)
- `updated_on` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import snowflake_dbt_project.example '"<database_name>"."<schema_name>"."<dbt_project_name>"'
```
