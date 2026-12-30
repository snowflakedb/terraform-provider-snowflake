# Migration guide: v2.25.x ➞ v2.26.0

This document describes the changes between v2.25.x and v2.26.0. For the general upgrade advice and the other versions, see the [migration guide](../MIGRATION_GUIDE.md).

## v2.25.x ➞ v2.26.0

### *(breaking change)* Function and procedure resources refresh

We are refreshing the function and procedure resources one by one. The refreshed resources are listed below. The other ones keep their current behavior until they are refreshed.

#### [`snowflake_procedure_javascript`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/procedure_javascript)

Things to know:
- `return_type` is replaced with the `returns` block. `result_data_type` is the data type, and the optional `not_null` sets `RETURNS ... NOT NULL`.
- `procedure_language` is renamed to `language`.
- `is_secure` is renamed to `secure`. Changing it recreates the procedure, because [`ALTER PROCEDURE`](https://docs.snowflake.com/en/sql-reference/sql/alter-procedure) cannot change it. Previously, the change was accepted but never applied.
- `comment` no longer defaults to `user-defined procedure`. When it is not set, the comment that Snowflake reports does not cause a diff.
- `describe_output` holds the output of `DESCRIBE PROCEDURE`.
- External changes to `secure`, `null_input_behavior`, and `execute_as` are detected. Previously, the provider did not read them.
- With the [`HIERARCHY_RENAMES` experiment](../MIGRATION_GUIDE.md#new-feature-a-new-experiment-for-handling-renames-in-object-hierarchy), changing `database` or `schema` moves the procedure instead of recreating it.
- Importing a procedure written in another language fails. Import supports the [`IMPORT_PERMISSIVE_MODE` experiment](../MIGRATION_GUIDE.md#new-feature-opt-in-experiment-permissive-import-mode).

Before:

```terraform
resource "snowflake_procedure_javascript" "example" {
  # ...
  return_type = "VARCHAR(100)"
  is_secure   = "true"
}
```

After:

```terraform
resource "snowflake_procedure_javascript" "example" {
  # ...
  returns {
    result_data_type = "VARCHAR(100)"
  }
  secure = "true"
}
```

The state is upgraded automatically: `return_type`, `procedure_language`, and `is_secure` are moved to the new fields, and a `comment` equal to `user-defined procedure` is removed. Update your configuration as above before running `terraform plan`, otherwise it fails on the removed fields.

#### All function and procedure resources

- `show_output` has typed values: lists and objects instead of strings, for example `secrets` is a list of objects, and `arguments_raw` is replaced with `arguments`. If you reference these fields, update the references. The state is upgraded automatically, and the next refresh reads `show_output` again.
- The procedure resources accept `RESTRICTED CALLER` in `execute_as`.
- The `parameters` output of the procedure resources has the [`AUTO_EVENT_LOGGING`](https://docs.snowflake.com/en/sql-reference/parameters#label-auto-event-logging) parameter. Snowflake accepts it only for SQL procedures.

### *(breaking change)* `snowflake_pipe` `error_integration` is treated as an identifier

Previously, [`snowflake_pipe`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/pipe) sent `error_integration` to Snowflake as it was written, without quotes, so Snowflake turned the name into upper case. Every other identifier in the provider is quoted and case-sensitive. The provider now handles `error_integration` the same way, so the value has to match the name of the [notification integration](https://docs.snowflake.com/en/sql-reference/sql/create-notification-integration) exactly. A name in double quotes is still the same name, and the quoting difference in the configuration is ignored. This resource is still in preview.

Before:

```terraform
resource "snowflake_pipe" "example" {
  # ...
  error_integration = "my_integration" # matched the integration MY_INTEGRATION
}
```

After:

```terraform
resource "snowflake_pipe" "example" {
  # ...
  error_integration = "MY_INTEGRATION"
}
```

State is upgraded automatically. The next refresh reads the name that Snowflake reports. If your configuration still uses another case, the next plan shows a change to that name, and applying it fails because Snowflake finds no integration with that name. Change the value to the exact name of the integration.

### *(new feature)* snowflake_saml2_integration: new `metadata_url` field

We have added the optional `metadata_url` field to the [`snowflake_saml2_integration`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/saml2_integration) resource. It maps to [`METADATA_URL`](https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-saml2) on a SAML2 security integration. Snowflake uses the URL to retrieve IdP configuration, including certificates. This parameter is supported only for Okta and Microsoft Entra ID.

`metadata_url` is mutually exclusive with the manual IdP fields `saml2_issuer`, `saml2_sso_url`, `saml2_provider`, and `saml2_x509_cert`. When `DESCRIBE INTEGRATION` returns a non-empty `METADATA_URL`, the provider stores it in `metadata_url` and leaves the four manual IdP fields empty. For integrations whose `METADATA_URL` is missing or empty, the provider instead stores those four fields from `DESCRIBE INTEGRATION`.

Switching between `metadata_url` and the manual IdP fields recreates the resource. `ALTER ... REFRESH METADATA_URL` is not supported yet.

```terraform
resource "snowflake_saml2_integration" "saml_integration_metadata_url" {
  name         = "saml_integration_metadata_url"
  enabled      = true
  metadata_url = "https://login.microsoftonline.com/00000000-1111-2222-3333-444444444444/federationmetadata/2007-06/federationmetadata.xml"
}
```

### *(new feature)* Permissive import mode rolled out to more resources

The [`IMPORT_PERMISSIVE_MODE` opt-in experiment](../MIGRATION_GUIDE.md#new-feature-opt-in-experiment-permissive-import-mode) now supports more resources, including the Git repository OAuth 2.0 and token API integration resources. The linked entry explains the enforcing and permissive import modes and how to enable the experiment. The [experimental features section of the v2.26.0 documentation](https://registry.terraform.io/providers/snowflakedb/snowflake/2.26.0/docs#experimental-features) lists all the supported resources.

Without the experiment, the behavior of these resources does not change. No configuration changes are required unless you want to enable the experiment.

### *(new feature)* Hierarchy renames rolled out to more resources

The [`HIERARCHY_RENAMES` opt-in experiment](../MIGRATION_GUIDE.md#new-feature-a-new-experiment-for-handling-renames-in-object-hierarchy) now supports more resources, including [`snowflake_procedure_javascript`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/procedure_javascript). With the experiment enabled, changing `database` or `schema` on a supported resource no longer recreates the object. The linked entry describes every case the provider handles and how to enable the experiment. The [experimental features section of the v2.26.0 documentation](https://registry.terraform.io/providers/snowflakedb/snowflake/2.26.0/docs#experimental-features) lists all the supported resources.

Without the experiment, the behavior of these resources does not change. No configuration changes are required unless you want to enable the experiment.

### *(new feature)* New `default_metadata_write_format` parameter on databases and schemas

We have added the optional `default_metadata_write_format` field (`SNOWFLAKE` or `ICEBERG`) for the [`DEFAULT_METADATA_WRITE_FORMAT`](https://docs.snowflake.com/en/sql-reference/parameters#default-metadata-write-format) parameter, which sets the default metadata write format for tables. It is available on [`snowflake_database`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/database), [`snowflake_shared_database`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/shared_database), and [`snowflake_schema`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/schema). The `parameters` output of these resources and of the [`snowflake_databases`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/databases) and [`snowflake_schemas`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/schemas) data sources reports it. [`snowflake_account_parameter`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/account_parameter) and [`snowflake_object_parameter`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/object_parameter) support it too.

If you set this parameter with [`snowflake_object_parameter`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/object_parameter) or [`snowflake_execute`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/execute) today, move it to the new field on the same object, to avoid two resources managing it.

### *(new feature)* snowflake_account: new `contract_number` field

We have added the optional `contract_number` field (type `int`) to the [`snowflake_account`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/account) resource. It maps the account to one of the contracts of your organization. The number is also available as `contract_number` in the `show_output` of the resource and of the [`snowflake_accounts`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/accounts) data source (as returned by [`SHOW ACCOUNTS`](https://docs.snowflake.com/en/sql-reference/sql/show-accounts); it is empty when Snowflake does not return it for your account).

#### Deprecation of `consumption_billing_entity`

The `consumption_billing_entity` field has been deprecated in favor of `contract_number` and will be removed in the next major release.

The two fields are mutually exclusive — setting both at the same time will result in a validation error.

**Before (using the deprecated field):**

```hcl
resource "snowflake_account" "example" {
  name                       = "MY_ACCOUNT"
  admin_name                 = "admin"
  admin_rsa_public_key       = "<public_key>"
  email                      = "admin@example.com"
  edition                    = "ENTERPRISE"
  grace_period_in_days       = 3
  consumption_billing_entity = "MY_BILLING_ENTITY"
}
```

**After (using the new field):**

```hcl
resource "snowflake_account" "example" {
  name                 = "MY_ACCOUNT"
  admin_name           = "admin"
  admin_rsa_public_key = "<public_key>"
  email                = "admin@example.com"
  edition              = "ENTERPRISE"
  grace_period_in_days = 3
  contract_number      = 12345
}
```

Note: To see your organization's contracts, execute: `show organization contracts` SQL command with GLOBALORGADMIN or ORGADMIN role.

### *(new feature)* Packages policy resource and data source

We have added a preview resource for managing [packages policies](https://docs.snowflake.com/en/developer-guide/udf/python/packages-policy) and a preview data source for listing them.

To use these features, add the corresponding value to `preview_features_enabled` in the provider configuration.

- `snowflake_packages_policy_resource` for [`snowflake_packages_policy`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/packages_policy).
- `snowflake_packages_policies_datasource` for [`snowflake_packages_policies`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/packages_policies).

The resource supports the [import modes](../MIGRATION_GUIDE.md#new-feature-opt-in-experiment-permissive-import-mode). In the enforcing mode, an import writes the allowlist that Snowflake reports, including the default `*`. In the permissive mode, an allowlist that is not set stays empty, so the plan after an import shows no change for it. The blocklists are always read from Snowflake.

### *(new feature)* Organization listing resource

We have added a new preview resource, [`snowflake_organization_listing`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/organization_listing), for managing [organization listings](https://docs.snowflake.com/en/sql-reference/sql/create-organization-listing) ([#4805](https://github.com/snowflakedb/terraform-provider-snowflake/issues/4805)). It has the same fields as `snowflake_listing`, except `comment`, which Snowflake does not allow to be changed on an organization listing. The manifest can be given inline or from a stage, and the listing can be attached to a share or an application package.

Until now, the only way to create an organization listing was a `snowflake_execute` workaround ([#3982](https://github.com/snowflakedb/terraform-provider-snowflake/issues/3982)). The resource replaces it. There is no dedicated data source, because Snowflake has no dedicated `SHOW` command for organization listings. The `snowflake_listings` data source returns them too, and the `distribution` field of its `show_output` is `ORGANIZATION` for them.

This feature will be marked as stable in future releases. Breaking changes are expected, even without bumping the major version. To use it, add the following value to the `preview_features_enabled` field in the provider configuration:

- `snowflake_organization_listing_resource` for `snowflake_organization_listing`.

The resource supports the [import modes](../MIGRATION_GUIDE.md#new-feature-opt-in-experiment-permissive-import-mode). The manifest is not read from Snowflake on import, because `DESCRIBE LISTING` returns only the manifest YAML and the provider cannot tell whether it came from a string or from a stage. Because of that, the first plan after an import always updates the resource to set the manifest, in both modes, and changes to the manifest are not detected as drift.

No changes are required for existing configurations unless you want to adopt this preview feature with Terraform.

### *(new feature)* Feature policy resource and data source

We have added a preview resource for managing [feature policies](https://docs.snowflake.com/en/sql-reference/sql/create-feature-policy) and a preview data source for listing them.

To use these features, add the corresponding value to `preview_features_enabled` in the provider configuration.

- `snowflake_feature_policy_resource` for [`snowflake_feature_policy`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/feature_policy).
- `snowflake_feature_policies_datasource` for [`snowflake_feature_policies`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/feature_policies).

### *(new feature)* `OIDC` value in `snowflake_authentication_policy` `authentication_methods`

The `authentication_methods` field of [`snowflake_authentication_policy`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/authentication_policy) now accepts `OIDC`, as in Snowflake's [`CREATE AUTHENTICATION POLICY`](https://docs.snowflake.com/en/sql-reference/sql/create-authentication-policy). Previously, the provider rejected the value at plan time.

No configuration changes are required.

Reference: [#5417](https://github.com/snowflakedb/terraform-provider-snowflake/issues/5417).

### *(new feature)* `UUID` data type support

We have added support for the [`UUID`](https://docs.snowflake.com/en/sql-reference/data-types-uuid) data type. You can now use it as a column type in [`snowflake_table`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/table), also nested in structured types such as `ARRAY(UUID)`, `OBJECT(a UUID)`, and `MAP(VARCHAR, UUID)`. Previously, the provider rejected it before the plan was built with `invalid data type: UUID`.

No configuration changes are required.

Reference: [#5415](https://github.com/snowflakedb/terraform-provider-snowflake/issues/5415).
### *(new feature)* Ingress policy resource and data source

We have added a preview resource for managing [ingress policies](https://docs.snowflake.com/en/sql-reference/sql/create-ingress-policy) and a preview data source for listing them.

To use these features, add the corresponding value to `preview_features_enabled` in the provider configuration.

- `snowflake_ingress_policy_resource` for [`snowflake_ingress_policy`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/ingress_policy).
- `snowflake_ingress_policies_datasource` for [`snowflake_ingress_policies`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/ingress_policies).

The `policy_definition` is the YAML body of the policy, handled the same way as in `snowflake_feature_policy`. Snowflake does not support renaming an ingress policy, so changing `name`, `database`, or `schema` recreates it.

### *(new feature)* snowflake_system_get_privatelink_config: new `streaming_rowset_privatelink_url` attribute

The [`snowflake_system_get_privatelink_config`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/system_get_privatelink_config) data source now exposes the `streaming_rowset_privatelink_url` attribute, returned by `SYSTEM$GET_PRIVATELINK_CONFIG()` as `streaming-rowset-privatelink-url` ([#5412](https://github.com/snowflakedb/terraform-provider-snowflake/issues/5412)). It is the URL used by [Snowpipe Streaming over private connectivity](https://docs.snowflake.com/en/user-guide/snowpipe-streaming/snowpipe-streaming-network-connectivity). It contains a deployment identifier that cannot be derived from the other attributes.

No changes are required for existing configurations.

### *(new feature)* `use_privatelink_endpoint` and `tls_trusted_certificates` on the Git repository OAuth 2.0 and token API integration resources

We added optional [`use_privatelink_endpoint`](https://docs.snowflake.com/en/sql-reference/sql/create-api-integration) and `tls_trusted_certificates` fields to the stable [`snowflake_api_integration_git_repository_oauth2`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/api_integration_git_repository_oauth2) and [`snowflake_api_integration_git_repository_token`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/api_integration_git_repository_token) resources. `snowflake_api_integration_git_repository_github_app` does not have them, because Snowflake does not support Private Link for GitHub App authentication.

For Git over Private Link, use `snowflake_api_integration_git_repository_oauth2` for OAuth 2.0 and `snowflake_api_integration_git_repository_token` for a personal access token. `snowflake_api_integration_git_repository_private_link` cannot set OAuth fields.

`use_privatelink_endpoint` accepts `true` or `false`. You can write them as booleans (`true`, `false`) instead of strings (`"true"`, `"false"`), because Terraform converts them. When the field is not set, the provider stores the special value `default` in the state, which means Snowflake uses its own default and the provider does not send the parameter. You cannot set `default` explicitly in the configuration.

### *(improvement)* `snowflake_replication_group` keeps an unset `allowed_integration_types` null

Previously, [`snowflake_replication_group`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/replication_group) stored an empty list in the state for `allowed_integration_types` after create or import, when the attribute was omitted and the group has no integration types. The provider now keeps it null, the same way it does for `backup_instance_families` in `snowflake_compute_pool`. A change of the integration types made outside Terraform is still detected.

Replication groups that are already in your state keep the value they have until they are recreated or imported again. The plan does not change. Only a configuration that uses the value of `snowflake_replication_group.<name>.allowed_integration_types` as a list, such as `length(...)` or `for_each`, needs to handle null for a group that is created or imported with this version. This resource is still in preview and will be reworked in the future.

No configuration changes are required unless your configuration uses the attribute value as described above.

### *(improvement)* `snowflake_service` and `snowflake_job_service` store `external_access_integrations` as unquoted names

[`snowflake_service`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/service) and [`snowflake_job_service`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/job_service) now store each integration of `external_access_integrations` in the state as the unquoted name, for example `MY_INTEGRATION`, like the function, procedure, and `snowflake_openflow_runtime` resources. Previously, they stored the quoted name, `"MY_INTEGRATION"`.

The configuration does not change: the quoted and the unquoted form are still the same integration, so the first plan after upgrading has no changes. The new value shows up in the state after the next refresh, and in an imported service. If you pass `external_access_integrations` of these resources to an output, a local value, or another resource, it no longer contains the quotes.

No configuration changes are required. Only an expression that compares or parses the value of `external_access_integrations` read from the state needs an update.

### *(improvement)* `snowflake_share` stores `accounts` fully qualified

[`snowflake_share`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/share) now stores each account of `accounts` in the state as `"ORGANIZATION_NAME"."ACCOUNT_NAME"`, like [`snowflake_failover_group`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/failover_group) and [`snowflake_replication_group`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/replication_group) already do for `allowed_accounts`. Previously, it stored `ORGANIZATION_NAME.ACCOUNT_NAME`. This resource is still in preview and will be reworked in the future.

The configuration does not change: `ORGANIZATION_NAME.ACCOUNT_NAME`, the quoted form, and a value that differs only in case are still the same account, so the first plan after upgrading has no changes. The new value shows up in the state after the next refresh, and in an imported share. If you pass `snowflake_share.<name>.accounts` to an output, a local value, or another resource, it now contains the quotes.

No configuration changes are required. Only an expression that compares or parses the value of `accounts` read from the state needs an update.

### *(improvement)* Import rejects an integration of another type with a uniform error

Both resources support the [import modes](../MIGRATION_GUIDE.md#new-feature-opt-in-experiment-permissive-import-mode). In the enforcing mode, an import writes the `use_privatelink_endpoint` value that Snowflake reports, so the plan after an import shows a change for it when the configuration omits it. In the permissive mode, an omitted `use_privatelink_endpoint` stays `default`, so the plan after an import shows no change for it.

The existing `describe_output` blocks show as changed in the next plan after upgrading. No configuration changes are required unless you want to set these fields.

### *(deprecation)* `snowflake_api_integration_git_repository_private_link` is deprecated

The [`snowflake_api_integration_git_repository_private_link`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/api_integration_git_repository_private_link) resource is deprecated and will be removed in a future major version. It supported only personal access token authentication, and the [`snowflake_api_integration_git_repository_token`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/api_integration_git_repository_token) and [`snowflake_api_integration_git_repository_oauth2`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/api_integration_git_repository_oauth2) resources now have the `use_privatelink_endpoint` and `tls_trusted_certificates` fields. Use `snowflake_api_integration_git_repository_token` for personal access token authentication and `snowflake_api_integration_git_repository_oauth2` for OAuth 2.0.

To migrate, replace the resource type, convert `use_privatelink_endpoint` from a boolean to a string, and keep the other fields as they are.

Before:

```terraform
resource "snowflake_api_integration_git_repository_private_link" "example" {
  name                               = "my_git_integration"
  use_privatelink_endpoint           = true
  tls_trusted_certificates           = ["my_db.my_schema.my_cert_secret"]
  all_allowed_authentication_secrets = true
  api_allowed_prefixes               = ["https://github.example.internal/my-org/"]
  enabled                            = true
}
```

After:

```terraform
resource "snowflake_api_integration_git_repository_token" "example" {
  name                               = "my_git_integration"
  use_privatelink_endpoint           = "true"
  tls_trusted_certificates           = ["my_db.my_schema.my_cert_secret"]
  all_allowed_authentication_secrets = true
  api_allowed_prefixes               = ["https://github.example.internal/my-org/"]
  enabled                            = true
}
```

The two resources are different resource types, so the state is not moved automatically. Remove the old resource from the state without destroying the integration, and import the existing integration into the new resource:

```shell
terraform state rm snowflake_api_integration_git_repository_private_link.example
terraform import snowflake_api_integration_git_repository_token.example '"my_git_integration"'
```

The import writes the `use_privatelink_endpoint` and `tls_trusted_certificates` values that Snowflake reports, so the configuration above matches them. The import writes the `use_privatelink_endpoint` and `tls_trusted_certificates` values that Snowflake reports, so the configuration above matches them. The next plan can show an update for `all_allowed_authentication_secrets`, `no_allowed_authentication_secrets`, or `allowed_authentication_secrets`, because the import does not read them. Applying it sets the same values that Snowflake already has. If you keep the old resource, it continues to work, and Terraform shows a deprecation warning.

### *(improvement)* Import rejects an integration or a warehouse of another type with a uniform error

Importing an integration of another type into a catalog or notification integration resource, a warehouse of another type into `snowflake_warehouse_interactive`, or a share provided by another account into `snowflake_share`, fails, as it did before. The check is now generated from the type that the resource always creates, so the error names the checked attribute and has the same form for these resources: `invalid <attribute>, expected <value>, got <value>`. This applies to:

- [`snowflake_catalog_integration_aws_glue`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/catalog_integration_aws_glue), [`snowflake_catalog_integration_object_storage`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/catalog_integration_object_storage), [`snowflake_catalog_integration_iceberg_rest`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/catalog_integration_iceberg_rest) and [`snowflake_catalog_integration_open_catalog`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/catalog_integration_open_catalog): `invalid catalog_source, expected GLUE, got OBJECT_STORE` (it was `invalid catalog source type, expected GLUE, got OBJECT_STORE`);
- [`snowflake_notification_integration_email`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/notification_integration_email), [`snowflake_notification_integration_webhook`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/notification_integration_webhook) and [`snowflake_notification_integration_inbound_multi_queue`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/notification_integration_inbound_multi_queue): `invalid type, expected EMAIL, got QUEUE - AWS_SNS` (it was `invalid notification integration type, expected EMAIL, got QUEUE - AWS_SNS`);
- the queue notification integrations (Azure storage queue, GCP Pub/Sub inbound and outbound, AWS SNS, Azure Event Grid): `invalid direction, expected OUTBOUND, got INBOUND` or `invalid notification_provider, expected GCP_PUBSUB, got AWS_SNS`;
- [`snowflake_warehouse_interactive`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/warehouse_interactive): `invalid warehouse_type, expected INTERACTIVE, got STANDARD` (it was `warehouse X is not an interactive warehouse; use snowflake_warehouse or snowflake_warehouse_adaptive instead`);
- [`snowflake_share`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/share): `invalid kind, expected OUTBOUND, got INBOUND` (it was `invalid share kind, expected OUTBOUND, got INBOUND: only a share created in this account can be imported`).

`snowflake_notification_integration_inbound_multi_queue` also has a new computed `type` field with the value `MULTI_QUEUE`, set from the integration on every read. It is not configurable and does not change the plan.

`snowflake_share` also has a new computed `kind` field with the value `OUTBOUND`, set from the share on every read. It is not configurable. A share that is replaced outside Terraform by a share provided by another account is now recreated on the next apply. This resource is still in preview and will be reworked in the future.

No configuration changes are required. Only a script that matches the old error text needs an update.

### *(improvement)* Optional attributes that Snowflake does not default are read from Snowflake

Previously, the provider copied the configured value of some optional attributes back into the state and compared it with the `show_output`, even when Snowflake reports no value for them when they are omitted. The provider now reads these attributes from Snowflake on every refresh, so the state always shows the current value. This applies to:

- `integration` and `error_integration` in [`snowflake_pipe`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/pipe);
- `default_target` and `default_environment` in [`snowflake_dbt_project`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/dbt_project);
- `expire_after_days` in [`snowflake_backup_policy`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/backup_policy);
- `for_application` in [`snowflake_compute_pool`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/compute_pool).

What you may notice after upgrading:

- A change of `expire_after_days` made outside Terraform is now detected in the plan. Previously, the provider did not detect it.
- An omitted string attribute is stored as an empty string in the state, the same way `comment` is. An omitted `expire_after_days` stays unset.
- `for_application` is stored as the unquoted name, for example `MY_APP` instead of `"MY_APP"`. The quoting difference in the configuration is still ignored.
- With the opt-in `IMPORT_PERMISSIVE_MODE` experiment, the import now writes the Snowflake value of these attributes, as it does without the experiment. If your configuration omits an attribute that the imported object has set, the first plan shows a change. For `integration` and `for_application` the change replaces the object, so add the value to your configuration before applying.

No configuration changes are required unless you import objects with these attributes set under `IMPORT_PERMISSIVE_MODE`.

### *(improvement)* Parameter names and object types are validated in `snowflake_object_parameter` and `snowflake_account_parameter`

[`snowflake_object_parameter`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/object_parameter) accepts any `object_type`, including the types that the provider does not know yet, and both resources accept any parameter name when `value_type` is set. Previously, the provider sent the `object_type` and the parameter name (`key`) to Snowflake without checking them. They are now validated before any SQL is sent: an `object_type` may contain only letters, spaces, dots, and underscores, and a `key` may contain only letters, digits, and underscores, and cannot start with a digit. Anything else, for example a value with `;` or `--`, fails at the plan time. The same checks apply to the resource identifiers read during import.

`value` is not affected. Every real Snowflake object type and parameter name matches these rules, so no new object type or parameter needs a provider change to be used.

No configuration changes are required.

### *(improvement)* `VECTOR` arguments and argument names with spaces in function and procedure resources

The function resources and the procedure resources now support arguments with a [`VECTOR`](https://docs.snowflake.com/en/sql-reference/data-types-vector) type, for example `VECTOR(FLOAT, 768)`, and argument names containing spaces. Previously, the provider created such a function or procedure but failed to read its signature back from [`DESCRIBE FUNCTION`](https://docs.snowflake.com/en/sql-reference/sql/desc-function) or [`DESCRIBE PROCEDURE`](https://docs.snowflake.com/en/sql-reference/sql/desc-procedure), so the read after create, and every later refresh or import, failed with a `could not parse signature` error.

Argument names containing commas or parentheses are still not supported.

No configuration changes are required.

### *(bug fix)* `snowflake_warehouse` treats an empty generation as gen1

Standard [warehouses](https://docs.snowflake.com/en/sql-reference/sql/create-warehouse) created before hardware generations were introduced report an empty `generation` in `SHOW WAREHOUSES`. They run on gen1 hardware, and Snowflake is replacing the empty value with `1`. Previously, after Snowflake made this change in your account, [`snowflake_warehouse`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/warehouse) read the new value as a change made outside Terraform. If `generation` was not in your configuration, the next plan proposed `UNSET GENERATION`.

The provider now treats an empty generation and `1` as the same value, so this change is not reported as a change made outside Terraform. Changes between `1` and `2` are still detected.

No configuration changes are required.

### *(bug fix)* `snowflake_grant_privileges_to_account_role` can be destroyed after its privileges are revoked outside Terraform

Previously, when the privileges managed by [`snowflake_grant_privileges_to_account_role`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/grant_privileges_to_account_role) were revoked outside Terraform, the next refresh kept the resource in state with `privileges = []`. Destroying the resource then failed before any SQL was sent to Snowflake:

```text
Error: An error occurred when revoking privileges from account role
...
exactly one of revokePrivilegesFromAccountRoleOptions.Privileges fields [AllPrivileges GlobalPrivileges AccountObjectPrivileges SchemaPrivileges SchemaObjectPrivileges] must be set
```

The provider now builds the `REVOKE` from the privileges in the resource identifier, which are the privileges from your configuration, together with the privileges in the state. The destroy succeeds and removes the resource from the state.

No configuration changes are required.

### *(bug fix)* Azure notification integration resources no longer hide a missing `azure_tenant_id`

Previously, [`snowflake_notification_integration_inbound_azure_storage_queue`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/notification_integration_inbound_azure_storage_queue) and [`snowflake_notification_integration_outbound_azure_event_grid`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/notification_integration_outbound_azure_event_grid) did not plan an update of `azure_tenant_id` when the provider could not read the tenant from the integration. The provider now plans it, and the next apply sets the tenant once.

No configuration changes are required.

### *(bug fix)* Iceberg tables with unavailable partition specs no longer fail reads

Previously, a single Iceberg table whose partition specs Snowflake could not build made every read that lists or shows it fail with `failed to unmarshal PartitionSpecs: invalid character 'E' looking for beginning of value`. This happens for unmanaged tables (for example catalog-linked Glue or REST tables) whose non-identity partition field (`DAY`, `MONTH`, ...) is named like a table column. For such a table, `SHOW ICEBERG TABLES` returns the placeholder `Error fetching partition specs for this table` as `partition_specs` and `-1` as `current_partition_spec_id`, while the table itself stays readable. One such table failed the whole [`snowflake_iceberg_tables`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/data-sources/iceberg_tables) data source for its schema (even with `with_describe = false` and `with_parameters = false`), and the create, import, read and update of [`snowflake_iceberg_table_from_aws_glue`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/iceberg_table_from_aws_glue), [`snowflake_iceberg_table_from_rest`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/iceberg_table_from_rest), [`snowflake_iceberg_table_from_files`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/iceberg_table_from_files) and [`snowflake_iceberg_table_from_delta_files`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/iceberg_table_from_delta_files) for that table.

The provider now accepts such a row. The partition specs are left empty, the unparsed value is logged at the debug level, and the other tables and attributes are read as usual. In the `snowflake_iceberg_tables` data source, the affected table has an empty `show_output.partition_specs` and `show_output.current_partition_spec_id = -1`, so it can be told apart from a table without partitioning (`current_partition_spec_id` of `0` and a spec with no fields).

For [`snowflake_iceberg_table`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/iceberg_table), the read leaves `partition_by` in the state unchanged in that case, because it cannot be read and changing it would plan a replacement of the table.

No configuration changes are required. The Snowflake-side cause (the partition field name that clashes with a column) is not changed by the provider. Partition specs of such a table stay unavailable until its metadata in the external catalog is fixed.
