---
page_title: "Provider: Snowflake"
description: Manage SnowflakeDB with Terraform.
---

## Support

For official support and urgent, production-impacting issues, please [contact Snowflake Support](https://community.snowflake.com/s/article/How-To-Submit-a-Support-Case-in-Snowflake-Lodge).
This support channel is limited to issues directly related to the provider. For third-party solutions using this provider, please reach out to the associated third-party support team.

~> **Keep in mind** that the official support starts with the [v2.0.0](https://registry.terraform.io/providers/snowflakedb/snowflake/2.0.0) version for stable resources only. All previous versions and preview resources are not officially supported. Also, consult [supported architectures](#supported-architectures).

Please follow [creating issues guidelines](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/CREATING_ISSUES.md), [FAQ](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/FAQ.md), and [known issues](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/KNOWN_ISSUES.md) before submitting an issue on GitHub or directly to Snowflake Support.

# Snowflake Provider

~> **Disclaimer** The project is in GA version, but some features are in preview. Such resources and data sources are considered preview features in the provider, regardless of their state in Snowflake. We do not guarantee their stability. They will be reworked and marked as a stable feature in future releases. Breaking changes in these features are expected, even without bumping the major version. They are disabled by default. To use them, add the relevant feature name to `preview_features_enabled` field in the [provider configuration](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs#schema). The list of preview features is available below. Please always refer to the [Getting Help](https://github.com/snowflakedb/terraform-provider-snowflake?tab=readme-ov-file#getting-help) section in our Github repo to best determine how to get help for your questions. You can also use [`experimental_features_enabled`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs#experimental_features_enabled-1) to opt into experiments that alter the provider's behavior; those opt-in experiments are still considered preview, even when applied to stable resources. Experiments that are enabled by default are no longer preview: they are the provider's current default behavior, with an opt-out via [`experimental_features_disabled`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs#experimental_features_disabled-1).

~> **Note** Please check the [migration guide](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/MIGRATION_GUIDE.md) when changing the version of the provider.

-> **Note** If Snowflake Trust Center reports a finding for the provider (for example, `Go-<driver version>-terraform-provider-snowflake`), check the [Trust Center findings guide](./guides/trust_center) to learn how to read and act on it.

!> **Sensitive values** Important: Do not include credentials, personal identifiers, or other regulated or sensitive information (e.g., GDPR, HIPAA, PCI-DSS data) in non-sensitive fields. Snowflake marks specific fields as sensitive—such as passwords, private keys, and tokens, meaning these fields will not appear in logs. Each sensitive field is properly marked in the documentation. All other fields are treated as non-sensitive by default. Some of them, like [task's](./resources/task) configuration, may contain sensitive information but are not marked as sensitive - you are responsible for safeguarding these fields according to your organization's security standards and regulatory requirements. Snowflake will not be liable for any exposure of data placed in non-sensitive fields. Read more in the [Sensitive values limitations](#sensitive-values-limitations) section.

-> **Note** The current roadmap is available in our GitHub repository: [ROADMAP.md](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/ROADMAP.md).

This is a terraform provider plugin for managing [Snowflake](https://www.snowflake.com/) accounts.
Coverage is focused on part of Snowflake related to access control.

## Supported architectures

We have compiled a list to clarify which binaries are officially supported and which are provided additionally but not officially supported.
The lists are based on what the underlying [gosnowflake driver](https://github.com/snowflakedb/gosnowflake) supports and what [HashiCorp recommends for Terraform providers](https://developer.hashicorp.com/terraform/registry/providers/os-arch).

The provider officially supports the binaries built for the following OSes and architectures:
- Windows: amd64
- Linux: amd64 and arm64
- Darwin: amd64 and arm64

Currently, we also provide the binaries for the following OSes and architectures, but they are not officially supported, and we do not prioritize fixes for them:
- Windows: arm64 and 386
- Linux: 386
- Darwin: 386
- Freebsd: any architecture

## Example Provider Configuration

This is an example configuration of the provider in `main.tf` in a configuration directory. More examples are provided [below](#order-precedence).

```terraform
terraform {
  required_providers {
    snowflake = {
      source = "snowflakedb/snowflake"
    }
  }
}

# A simple configuration of the provider with a default authentication.
# A default value for `authenticator` is `snowflake`, enabling authentication with `user` and `password`.
provider "snowflake" {
  organization_name = "..." # required if not using profile. Can also be set via SNOWFLAKE_ORGANIZATION_NAME env var
  account_name      = "..." # required if not using profile. Can also be set via SNOWFLAKE_ACCOUNT_NAME env var
  user              = "..." # required if not using profile or token. Can also be set via SNOWFLAKE_USER env var
  password          = "..."

  // optional
  role      = "..."
  host      = "..."
  warehouse = "..."
  params = {
    query_tag = "..."
  }
}

# A simple configuration of the provider with private key authentication.
provider "snowflake" {
  organization_name      = "..." # required if not using profile. Can also be set via SNOWFLAKE_ORGANIZATION_NAME env var
  account_name           = "..." # required if not using profile. Can also be set via SNOWFLAKE_ACCOUNT_NAME env var
  user                   = "..." # required if not using profile or token. Can also be set via SNOWFLAKE_USER env var
  authenticator          = "SNOWFLAKE_JWT"
  private_key            = file("~/.ssh/snowflake_key.p8")
  private_key_passphrase = var.private_key_passphrase
}

# Remember to provide the passphrase securely.
variable "private_key_passphrase" {
  type      = string
  sensitive = true
}

# By using the `profile` field, missing fields will be populated from ~/.snowflake/config TOML file
provider "snowflake" {
  profile = "securityadmin"
}
```

## Configuration Schema

**Warning: these values are passed directly to the gosnowflake library, which may not work exactly the way you expect. See the [gosnowflake docs](https://godoc.org/github.com/snowflakedb/gosnowflake#hdr-Connection_Parameters) for more.**

-> **Note**: In Go Snowflake driver 1.12.1 ([release notes](https://docs.snowflake.com/en/release-notes/clients-drivers/golang-2024#version-1-12-1-december-05-2024)), configuration field `InsecureMode` has been deprecated in favor of `DisableOCSPChecks`. This field is not available in the provider yet. Please use `InsecureMode` instead, which has the same behavior. We are planning to support this new field and deprecate the old one.

-> **Note** If a field has a default value, it is shown next to the type in the schema. Most of the values in provider schema can be sourced from environment value (check field descriptions), but If a specified environment variable is not found, then the driver's default value is used instead.

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `account` (String) Specifies the Snowflake account identifier. Can be provided in the `org-name` format (e.g. `"myorg-myaccount"`) or as an account locator (e.g. `"xy12345"`). Use as a fallback when `account_name` and `organization_name` are not set. If both `account_name` and `organization_name` are set, they take precedence. Requires the [`PROVIDER_CONFIGURATION_ACCOUNT_FALLBACK`](../#provider_configuration_account_fallback) experiment to be enabled. Can also be sourced from the `SNOWFLAKE_ACCOUNT` environment variable; without the experiment, the variable's value is ignored with a warning instead of resulting in an error.
- `account_name` (String) Specifies your Snowflake account name assigned by Snowflake. For information about account identifiers, see the [Snowflake documentation](https://docs.snowflake.com/en/user-guide/admin-account-identifier#account-name). Required unless using `profile`. Can also be sourced from the `SNOWFLAKE_ACCOUNT_NAME` environment variable.
- `authenticator` (String) Specifies the [authentication type](https://pkg.go.dev/github.com/snowflakedb/gosnowflake#AuthType) to use when connecting to Snowflake. Valid options are: `SNOWFLAKE` | `OAUTH` | `EXTERNALBROWSER` | `OKTA` | `SNOWFLAKE_JWT` | `TOKENACCESSOR` | `USERNAMEPASSWORDMFA` | `PROGRAMMATIC_ACCESS_TOKEN` | `OAUTH_CLIENT_CREDENTIALS` | `OAUTH_AUTHORIZATION_CODE` | `WORKLOAD_IDENTITY`. Can also be sourced from the `SNOWFLAKE_AUTHENTICATOR` environment variable.
- `cert_revocation_check_mode` (String) Specifies the certificate revocation check mode. Valid options are: `DISABLED` | `ADVISORY` | `ENABLED`. The value is case-insensitive. Can also be sourced from the `SNOWFLAKE_CERT_REVOCATION_CHECK_MODE` environment variable.
- `client_ip` (String, Deprecated) This field is deprecated. It will be removed in the next major release. The driver was accepting this value in the previous versions but it had no impact. Setting this field causes no action on the provider side. Can also be sourced from the `SNOWFLAKE_CLIENT_IP` environment variable.
- `client_request_mfa_token` (String) When true the MFA token is cached in the credential manager. True by default in Windows/OSX. False for Linux. Can also be sourced from the `SNOWFLAKE_CLIENT_REQUEST_MFA_TOKEN` environment variable.
- `client_store_temporary_credential` (String) When true the ID token is cached in the credential manager. True by default in Windows/OSX. False for Linux. Can also be sourced from the `SNOWFLAKE_CLIENT_STORE_TEMPORARY_CREDENTIAL` environment variable.
- `client_timeout` (Number) The timeout in seconds for the client to complete the authentication. Can also be sourced from the `SNOWFLAKE_CLIENT_TIMEOUT` environment variable.
- `crl_allow_certificates_without_crl_url` (String) Allow certificates (not short-lived) without CRL DP included to be treated as correct ones. Can also be sourced from the `SNOWFLAKE_CRL_ALLOW_CERTIFICATES_WITHOUT_CRL_URL` environment variable.
- `crl_http_client_timeout` (Number) Timeout in seconds for HTTP client used to download CRL. Can also be sourced from the `SNOWFLAKE_CRL_HTTP_CLIENT_TIMEOUT` environment variable.
- `crl_in_memory_cache_disabled` (Boolean) False by default. When set to true, the CRL in-memory cache is disabled. Can also be sourced from the `SNOWFLAKE_CRL_IN_MEMORY_CACHE_DISABLED` environment variable.
- `crl_on_disk_cache_disabled` (Boolean) False by default. When set to true, the CRL on-disk cache is disabled. Can also be sourced from the `SNOWFLAKE_CRL_ON_DISK_CACHE_DISABLED` environment variable.
- `disable_console_login` (String) Indicates whether console login should be disabled in the driver. Can also be sourced from the `SNOWFLAKE_DISABLE_CONSOLE_LOGIN` environment variable.
- `disable_ocsp_checks` (Boolean) False by default. When set to true, the driver doesn't check certificate revocation status. Can also be sourced from the `SNOWFLAKE_DISABLE_OCSP_CHECKS` environment variable.
- `disable_query_context_cache` (Boolean) Disables HTAP query context cache in the driver. Can also be sourced from the `SNOWFLAKE_DISABLE_QUERY_CONTEXT_CACHE` environment variable.
- `disable_saml_url_check` (String) Indicates whether the SAML URL check should be disabled. Can also be sourced from the `SNOWFLAKE_DISABLE_SAML_URL_CHECK` environment variable.
- `disable_telemetry` (Boolean, Deprecated) This field is deprecated. It will be removed in the next major release. Use `params` to set `CLIENT_TELEMETRY_ENABLED` session parameter instead. Setting this field adds `CLIENT_TELEMETRY_ENABLED` with value `false` to `params`. Disables telemetry in the driver. Can also be sourced from the `DISABLE_TELEMETRY` environment variable.
- `driver_tracing` (String) Specifies the logging level to be used by the driver. Valid options are (case-insensitive): `TRACE` | `DEBUG` | `INFO` | `WARN` | `ERROR` | `FATAL` | `OFF`. The following values are deprecated and will be removed in v3: `WARNING` (uses `WARN` instead), `PRINT` (uses `INFO` instead), `PANIC` (uses `FATAL` instead). Can also be sourced from the `SNOWFLAKE_DRIVER_TRACING` environment variable.
- `enable_single_use_refresh_tokens` (Boolean) Enables single use refresh tokens for Snowflake IdP. Can also be sourced from the `SNOWFLAKE_ENABLE_SINGLE_USE_REFRESH_TOKENS` environment variable.
- `experimental_features_disabled` (Set of String) A list of experimental features to disable. Use this to opt out of experiments that are enabled by default (current default behavior, not preview features). This field can not be set with environmental variables. Check more details in the [experimental features section](#experimental-features). Experiments you can disable are: `OBJECT_PARAMETER_PARSE_ON_SET` | `ACCOUNT_PARAMETER_CATALOG_WRITE_PATH`. Promoted and discontinued experiment names are still accepted as no-ops. Opt-in experiment names are accepted with a warning: opt-in experiments are disabled unless listed in `experimental_features_enabled`, so they don't need to be listed here.
- `experimental_features_enabled` (Set of String) A list of opt-in experimental features to enable. Opt-in experiments are not yet stable; enabling one is still considered a preview feature, even when applied to a stable resource. Experiments that are already enabled by default are not preview — listing them here is redundant. These switches offer experiments altering the provider behavior. This field can not be set with environmental variables. Check more details in the [experimental features section](#experimental-features). Opt-in experiments you can enable are: `PARAMETERS_REDUCED_OUTPUT` | `TAGS_ALLOW_EMPTY_ALLOWED_VALUES` | `IMPORT_BOOLEAN_DEFAULT` | `IMPORT_PERMISSIVE_MODE` | `GRANT_ACCOUNT_ROLE_SHOW_CACHING` | `ACCOUNT_ROLE_SHOW_CACHING` | `GRANTS_SHOW_CACHING` | `HIERARCHY_RENAMES` | `OBJECT_PARAMETER_UNSET_ON_DELETE` | `AUTHENTICATOR_EXPLICIT_ONLY` | `PROVIDER_CONFIGURATION_ACCOUNT_FALLBACK` | `WRITE_ONLY_ATTRIBUTES` | `FAILOVER_GROUP_READ_ONLY_AUTO_SWITCH` | `VIEW_CREATE_OR_ALTER`. Names of experiments that are enabled by default, promoted, or discontinued are still accepted (listing them is redundant or a no-op; see the experimental features section).
- `external_browser_timeout` (Number) The timeout in seconds for the external browser to complete the authentication. Can also be sourced from the `SNOWFLAKE_EXTERNAL_BROWSER_TIMEOUT` environment variable.
- `host` (String) Specifies a custom host value used by the driver for privatelink connections. Can also be sourced from the `SNOWFLAKE_HOST` environment variable.
- `include_retry_reason` (String) Should retried request contain retry reason. Can also be sourced from the `SNOWFLAKE_INCLUDE_RETRY_REASON` environment variable.
- `insecure_mode` (Boolean, Deprecated) This field is deprecated. It will be removed in the next major release. Use `disable_ocsp_checks` instead. Setting this field sets `disable_ocsp_checks` in the underlying driver. If true, bypass the Online Certificate Status Protocol (OCSP) certificate revocation check. IMPORTANT: Change the default value for testing or emergency situations only. Can also be sourced from the `SNOWFLAKE_INSECURE_MODE` environment variable.
- `jwt_client_timeout` (Number) The timeout in seconds for the JWT client to complete the authentication. Can also be sourced from the `SNOWFLAKE_JWT_CLIENT_TIMEOUT` environment variable.
- `jwt_expire_timeout` (Number) JWT expire after timeout in seconds. Can also be sourced from the `SNOWFLAKE_JWT_EXPIRE_TIMEOUT` environment variable.
- `keep_session_alive` (Boolean) Enables the session to persist even after the connection is closed. Can also be sourced from the `SNOWFLAKE_KEEP_SESSION_ALIVE` environment variable.
- `log_query_parameters` (Boolean) When set to true, the parameters will be logged. Requires logQueryText to be enabled first. Be aware that it may include sensitive information. Default value is false. Can also be sourced from the `SNOWFLAKE_LOG_QUERY_PARAMETERS` environment variable.
- `log_query_text` (Boolean) When set to true, the full query text will be logged. Be aware that it may include sensitive information. Default value is false. Can also be sourced from the `SNOWFLAKE_LOG_QUERY_TEXT` environment variable.
- `login_timeout` (Number) Login retry timeout in seconds EXCLUDING network roundtrip and read out http response. Can also be sourced from the `SNOWFLAKE_LOGIN_TIMEOUT` environment variable.
- `max_retry_count` (Number) Specifies how many times non-periodic HTTP request can be retried by the driver. Can also be sourced from the `SNOWFLAKE_MAX_RETRY_COUNT` environment variable.
- `no_proxy` (String) A comma-separated list of hostnames, domains, and IP addresses to exclude from proxying. See more in [the proxy section below](#proxy). Can also be sourced from the `SNOWFLAKE_NO_PROXY` environment variable.
- `oauth_authorization_url` (String, Sensitive) Authorization URL of OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth). Can also be sourced from the `SNOWFLAKE_OAUTH_AUTHORIZATION_URL` environment variable.
- `oauth_client_id` (String, Sensitive) Client id for OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth). Can also be sourced from the `SNOWFLAKE_OAUTH_CLIENT_ID` environment variable.
- `oauth_client_secret` (String, Sensitive) Client secret for OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth). Can also be sourced from the `SNOWFLAKE_OAUTH_CLIENT_SECRET` environment variable.
- `oauth_redirect_uri` (String, Sensitive) Redirect URI registered in IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth). Can also be sourced from the `SNOWFLAKE_OAUTH_REDIRECT_URI` environment variable.
- `oauth_scope` (String) Comma separated list of scopes. If empty it is derived from role. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth). Can also be sourced from the `SNOWFLAKE_OAUTH_SCOPE` environment variable.
- `oauth_token_request_url` (String, Sensitive) Token request URL of OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth). Can also be sourced from the `SNOWFLAKE_OAUTH_TOKEN_REQUEST_URL` environment variable.
- `ocsp_fail_open` (String) True represents OCSP fail open mode. False represents OCSP fail closed mode. Fail open true by default. Can also be sourced from the `SNOWFLAKE_OCSP_FAIL_OPEN` environment variable.
- `okta_url` (String) The URL of the Okta server. e.g. https://example.okta.com. Okta URL host needs to to have a suffix `okta.com`. Read more in Snowflake [docs](https://docs.snowflake.com/en/user-guide/oauth-okta). Can also be sourced from the `SNOWFLAKE_OKTA_URL` environment variable.
- `organization_name` (String) Specifies your Snowflake organization name assigned by Snowflake. For information about account identifiers, see the [Snowflake documentation](https://docs.snowflake.com/en/user-guide/admin-account-identifier#organization-name). Required unless using `profile`. Can also be sourced from the `SNOWFLAKE_ORGANIZATION_NAME` environment variable.
- `params` (Map of String) Sets other connection (i.e. session) parameters. [Parameters](https://docs.snowflake.com/en/sql-reference/parameters). This field can not be set with environmental variables.
- `passcode` (String, Sensitive) Specifies the passcode provided by Duo when using multi-factor authentication (MFA) for login. Can also be sourced from the `SNOWFLAKE_PASSCODE` environment variable.
- `passcode_in_password` (Boolean) False by default. Set to true if the MFA passcode is embedded to the configured password. Can also be sourced from the `SNOWFLAKE_PASSCODE_IN_PASSWORD` environment variable.
- `password` (String, Sensitive) Password for user + password or [token](https://docs.snowflake.com/en/user-guide/programmatic-access-tokens#generating-a-programmatic-access-token) for [PAT auth](https://docs.snowflake.com/en/user-guide/programmatic-access-tokens). Cannot be used with `private_key` and `private_key_passphrase`. Can also be sourced from the `SNOWFLAKE_PASSWORD` environment variable.
- `port` (Number) Specifies a custom port value used by the driver for privatelink connections. Can also be sourced from the `SNOWFLAKE_PORT` environment variable.
- `preview_features_enabled` (Set of String) A list of preview features that are handled by the provider. See [preview features list](https://github.com/Snowflake-Labs/terraform-provider-snowflake/blob/main/v1-preparations/LIST_OF_PREVIEW_FEATURES_FOR_V1.md). Preview features may have breaking changes in future releases, even without raising the major version. This field can not be set with environmental variables. Preview features that can be enabled are: `snowflake_account_password_policy_attachment_resource` | `snowflake_aggregation_policies_datasource` | `snowflake_aggregation_policy_resource` | `snowflake_alert_resource` | `snowflake_alerts_datasource` | `snowflake_api_integration_resource` | `snowflake_backup_policies_datasource` | `snowflake_backup_policy_resource` | `snowflake_backup_set_resource` | `snowflake_backup_sets_datasource` | `snowflake_code_bundle_resource` | `snowflake_code_bundles_datasource` | `snowflake_cortex_search_service_resource` | `snowflake_cortex_search_services_datasource` | `snowflake_current_account_datasource` | `snowflake_data_movement_policies_datasource` | `snowflake_data_movement_policy_resource` | `snowflake_data_movement_rule_resource` | `snowflake_data_movement_rules_datasource` | `snowflake_database_datasource` | `snowflake_database_role_datasource` | `snowflake_dbt_project_resource` | `snowflake_dbt_projects_datasource` | `snowflake_dcm_project_resource` | `snowflake_dcm_projects_datasource` | `snowflake_dynamic_table_resource` | `snowflake_dynamic_tables_datasource` | `snowflake_external_access_integration_resource` | `snowflake_external_access_integrations_datasource` | `snowflake_external_function_resource` | `snowflake_external_functions_datasource` | `snowflake_external_table_resource` | `snowflake_external_tables_datasource` | `snowflake_failover_group_resource` | `snowflake_failover_group_secondary_resource` | `snowflake_failover_groups_datasource` | `snowflake_feature_policies_datasource` | `snowflake_feature_policy_resource` | `snowflake_file_format_resource` | `snowflake_function_java_resource` | `snowflake_function_javascript_resource` | `snowflake_function_python_resource` | `snowflake_function_scala_resource` | `snowflake_function_sql_resource` | `snowflake_functions_datasource` | `snowflake_hybrid_table_resource` | `snowflake_hybrid_tables_datasource` | `snowflake_iceberg_table_resource` | `snowflake_iceberg_table_from_aws_glue_resource` | `snowflake_iceberg_table_from_delta_files_resource` | `snowflake_iceberg_table_from_files_resource` | `snowflake_iceberg_table_from_rest_resource` | `snowflake_iceberg_tables_datasource` | `snowflake_ingress_policies_datasource` | `snowflake_ingress_policy_resource` | `snowflake_intelligence_cortex_agent_attachment_resource` | `snowflake_job_service_resource` | `snowflake_join_policies_datasource` | `snowflake_join_policy_resource` | `snowflake_maintenance_policies_datasource` | `snowflake_maintenance_policy_resource` | `snowflake_managed_account_resource` | `snowflake_materialized_view_resource` | `snowflake_materialized_views_datasource` | `snowflake_network_policy_attachment_resource` | `snowflake_notebook_resource` | `snowflake_notebooks_datasource` | `snowflake_email_notification_integration_resource` | `snowflake_notification_integration_resource` | `snowflake_notification_integration_email_resource` | `snowflake_notification_integration_inbound_azure_storage_queue_resource` | `snowflake_notification_integration_inbound_gcp_pubsub_resource` | `snowflake_notification_integration_inbound_multi_queue_resource` | `snowflake_notification_integration_outbound_aws_sns_resource` | `snowflake_notification_integration_outbound_azure_event_grid_resource` | `snowflake_notification_integration_outbound_gcp_pubsub_resource` | `snowflake_notification_integration_webhook_resource` | `snowflake_notification_integrations_datasource` | `snowflake_object_parameter_resource` | `snowflake_packages_policies_datasource` | `snowflake_packages_policy_resource` | `snowflake_organization_listing_resource` | `snowflake_pipe_resource` | `snowflake_pipes_datasource` | `snowflake_postgres_instance_resource` | `snowflake_postgres_mirror_resource` | `snowflake_postgres_mirrors_datasource` | `snowflake_current_role_datasource` | `snowflake_semantic_view_resource` | `snowflake_semantic_views_datasource` | `snowflake_sequence_resource` | `snowflake_sequences_datasource` | `snowflake_share_resource` | `snowflake_shares_datasource` | `snowflake_parameters_datasource` | `snowflake_privacy_policies_datasource` | `snowflake_privacy_policy_resource` | `snowflake_procedure_java_resource` | `snowflake_procedure_javascript_resource` | `snowflake_procedure_python_resource` | `snowflake_procedure_scala_resource` | `snowflake_procedure_sql_resource` | `snowflake_procedures_datasource` | `snowflake_projection_policies_datasource` | `snowflake_projection_policy_resource` | `snowflake_replication_group_resource` | `snowflake_replication_group_secondary_resource` | `snowflake_replication_groups_datasource` | `snowflake_stage_resource` | `snowflake_stages_datasource` | `snowflake_storage_integration_resource` | `snowflake_system_generate_scim_access_token_datasource` | `snowflake_system_get_aws_sns_iam_policy_datasource` | `snowflake_system_get_privatelink_config_datasource` | `snowflake_system_get_snowflake_egress_ip_ranges_datasource` | `snowflake_system_get_snowflake_platform_info_datasource` | `snowflake_table_column_masking_policy_application_resource` | `snowflake_table_constraint_resource` | `snowflake_table_resource` | `snowflake_tables_datasource` | `snowflake_user_password_policy_attachment_resource` | `snowflake_user_public_keys_resource`. Promoted features that are stable and are enabled by default are: `snowflake_account_authentication_policy_attachment_resource` | `snowflake_account_session_policy_attachment_resource` | `snowflake_api_integration_amazon_api_gateway_resource` | `snowflake_api_integration_azure_api_management_resource` | `snowflake_api_integration_external_mcp_dynamic_client_resource` | `snowflake_api_integration_external_mcp_oauth2_resource` | `snowflake_api_integration_git_repository_github_app_resource` | `snowflake_api_integration_git_repository_oauth2_resource` | `snowflake_api_integration_git_repository_private_link_resource` | `snowflake_api_integration_git_repository_token_resource` | `snowflake_api_integration_google_cloud_api_gateway_resource` | `snowflake_api_integrations_datasource` | `snowflake_authentication_policies_datasource` | `snowflake_authentication_policy_resource` | `snowflake_catalog_integration_aws_glue_resource` | `snowflake_catalog_integration_iceberg_rest_resource` | `snowflake_catalog_integration_object_storage_resource` | `snowflake_catalog_integration_open_catalog_resource` | `snowflake_catalog_integrations_datasource` | `snowflake_compute_pool_resource` | `snowflake_compute_pools_datasource` | `snowflake_cortex_agent_resource` | `snowflake_cortex_agents_datasource` | `snowflake_current_account_resource` | `snowflake_current_organization_account_resource` | `snowflake_stage_external_azure_resource` | `snowflake_stage_external_gcs_resource` | `snowflake_stage_external_s3_compatible_resource` | `snowflake_stage_external_s3_resource` | `snowflake_external_volume_resource` | `snowflake_external_volumes_datasource` | `snowflake_file_format_avro_resource` | `snowflake_file_format_csv_resource` | `snowflake_file_format_json_resource` | `snowflake_file_format_orc_resource` | `snowflake_file_format_parquet_resource` | `snowflake_file_format_xml_resource` | `snowflake_file_formats_datasource` | `snowflake_git_repositories_datasource` | `snowflake_git_repository_resource` | `snowflake_image_repositories_datasource` | `snowflake_image_repository_resource` | `snowflake_stage_internal_resource` | `snowflake_listing_resource` | `snowflake_listings_datasource` | `snowflake_mcp_server_resource` | `snowflake_mcp_servers_datasource` | `snowflake_network_rule_resource` | `snowflake_network_rules_datasource` | `snowflake_openflow_connector_definitions_datasource` | `snowflake_openflow_connector_resource` | `snowflake_openflow_connectors_datasource` | `snowflake_openflow_deployment_byoc_resource` | `snowflake_openflow_deployment_snowflake_managed_resource` | `snowflake_openflow_deployments_datasource` | `snowflake_openflow_runtime_resource` | `snowflake_openflow_runtimes_datasource` | `snowflake_password_policies_datasource` | `snowflake_password_policy_resource` | `snowflake_service_resource` | `snowflake_services_datasource` | `snowflake_session_policies_datasource` | `snowflake_session_policy_resource` | `snowflake_storage_integration_aws_resource` | `snowflake_storage_integration_azure_resource` | `snowflake_storage_integration_gcs_resource` | `snowflake_storage_integrations_datasource` | `snowflake_storage_lifecycle_policies_datasource` | `snowflake_storage_lifecycle_policy_resource` | `snowflake_table_storage_lifecycle_policy_attachment_resource` | `snowflake_user_authentication_policy_attachment_resource` | `snowflake_user_programmatic_access_token_resource` | `snowflake_user_programmatic_access_tokens_datasource` | `snowflake_user_session_policy_attachment_resource` | `snowflake_warehouse_adaptive_resource` | `snowflake_warehouse_interactive_resource`. Promoted features can be safely removed from this field. They will be removed in the next major version.
- `private_key` (String, Sensitive) Private Key for username+private-key auth. Must be PEM-encoded with literal newlines (escaped `\n` sequences are not supported). See the [authentication methods guide](./guides/authentication_methods#jwt-authenticator-flow). Cannot be used with `password`. Can also be sourced from the `SNOWFLAKE_PRIVATE_KEY` environment variable.
- `private_key_passphrase` (String, Sensitive) Supports the encryption ciphers aes-128-cbc, aes-128-gcm, aes-192-cbc, aes-192-gcm, aes-256-cbc, aes-256-gcm, and des-ede3-cbc. Can also be sourced from the `SNOWFLAKE_PRIVATE_KEY_PASSPHRASE` environment variable.
- `profile` (String) Sets the profile to read from ~/.snowflake/config file. Can also be sourced from the `SNOWFLAKE_PROFILE` environment variable.
- `protocol` (String) A protocol used in the connection. Valid options are: `http` | `https`. Can also be sourced from the `SNOWFLAKE_PROTOCOL` environment variable.
- `proxy_host` (String) The host of the proxy to use for the connection. See more in [the proxy section below](#proxy). Can also be sourced from the `SNOWFLAKE_PROXY_HOST` environment variable.
- `proxy_password` (String, Sensitive) The password of the proxy to use for the connection. See more in [the proxy section below](#proxy). Can also be sourced from the `SNOWFLAKE_PROXY_PASSWORD` environment variable.
- `proxy_port` (Number) The port of the proxy to use for the connection. See more in [the proxy section below](#proxy). Can also be sourced from the `SNOWFLAKE_PROXY_PORT` environment variable.
- `proxy_protocol` (String) The protocol of the proxy to use for the connection. Valid options are: `http` | `https`. The value is case-insensitive. See more in [the proxy section below](#proxy). Can also be sourced from the `SNOWFLAKE_PROXY_PROTOCOL` environment variable.
- `proxy_user` (String) The user of the proxy to use for the connection. See more in [the proxy section below](#proxy). Can also be sourced from the `SNOWFLAKE_PROXY_USER` environment variable.
- `request_timeout` (Number) request retry timeout in seconds EXCLUDING network roundtrip and read out http response. Can also be sourced from the `SNOWFLAKE_REQUEST_TIMEOUT` environment variable.
- `role` (String) Specifies the role to use by default for accessing Snowflake objects in the client session. Can also be sourced from the `SNOWFLAKE_ROLE` environment variable.
- `skip_toml_file_permission_verification` (Boolean, Deprecated) This field is deprecated. It will be removed in the next major release. False by default. Skips TOML configuration file permission verification. This flag has no effect on Windows systems, as the permissions are not checked on this platform. Instead of skipping the permissions verification, we recommend setting the proper privileges - see [the section below](#toml-file-limitations). Can also be sourced from the `SNOWFLAKE_SKIP_TOML_FILE_PERMISSION_VERIFICATION` environment variable.
- `tfc_workload_identity_token_tag` (String) Tag suffix used to read the Terraform Cloud/Enterprise workload identity token from the `TFC_WORKLOAD_IDENTITY_TOKEN_<TAG>` environment variable (the tag is upper-cased). Requires `authenticator` to be `WORKLOAD_IDENTITY` and `workload_identity_provider` to be `OIDC`. Takes precedence over `token` and every other token source. Can also be sourced from the `SNOWFLAKE_TFC_WORKLOAD_IDENTITY_TOKEN_TAG` environment variable.
- `tmp_directory_path` (String) Sets temporary directory used by the driver for operations like encrypting, compressing etc. Can also be sourced from the `SNOWFLAKE_TMP_DIRECTORY_PATH` environment variable.
- `token` (String, Sensitive) Token to use for OAuth and other forms of token based auth. When this field is set here, or in the TOML file, the provider sets the `authenticator` to `OAUTH`. Optionally, set the `authenticator` field to the authenticator you want to use. Can also be sourced from the `SNOWFLAKE_TOKEN` environment variable.
- `token_accessor` (Block List, Max: 1) If you are using the OAuth authentication flows, use the dedicated `authenticator` and `oauth...` fields instead. See our [authentication methods guide](./guides/authentication_methods) for more information. (see [below for nested schema](#nestedblock--token_accessor))
- `token_file_path` (String) Path to a file containing the token for OAuth, programmatic access token, and OIDC workload identity authentication. The driver re-reads this file on every new connection. Cannot be set together with `token`, including when `token` comes from a TOML profile. AWS, GCP, and Azure workload identity do not read this file. Can also be sourced from the `SNOWFLAKE_TOKEN_FILE_PATH` environment variable.
- `use_legacy_toml_file` (Boolean) False by default. When this is set to true, the provider expects the legacy TOML format. Otherwise, it expects the new format. See more in [the section below](#examples) Can also be sourced from the `SNOWFLAKE_USE_LEGACY_TOML_FILE` environment variable.
- `user` (String) Username. Required unless using `profile`. Can also be sourced from the `SNOWFLAKE_USER` environment variable.
- `validate_default_parameters` (String) True by default. If false, disables the validation checks for Database, Schema, Warehouse and Role at the time a connection is established. Can also be sourced from the `SNOWFLAKE_VALIDATE_DEFAULT_PARAMETERS` environment variable.
- `warehouse` (String) Specifies the virtual warehouse to use by default for queries, loading, etc. in the client session. Can also be sourced from the `SNOWFLAKE_WAREHOUSE` environment variable.
- `workload_identity_entra_resource` (String) The resource to use for WIF authentication on Azure environment. Can also be sourced from the `SNOWFLAKE_WORKLOAD_IDENTITY_ENTRA_RESOURCE` environment variable.
- `workload_identity_provider` (String) The workload identity provider to use for WIF authentication. Can also be sourced from the `SNOWFLAKE_WORKLOAD_IDENTITY_PROVIDER` environment variable.

<a id="nestedblock--token_accessor"></a>
### Nested Schema for `token_accessor`

Required:

- `client_id` (String, Sensitive) The client ID for the OAuth provider when using a refresh token to renew access token. Can also be sourced from the `SNOWFLAKE_TOKEN_ACCESSOR_CLIENT_ID` environment variable.
- `client_secret` (String, Sensitive) The client secret for the OAuth provider when using a refresh token to renew access token. Can also be sourced from the `SNOWFLAKE_TOKEN_ACCESSOR_CLIENT_SECRET` environment variable.
- `redirect_uri` (String, Sensitive) The redirect URI for the OAuth provider when using a refresh token to renew access token. Can also be sourced from the `SNOWFLAKE_TOKEN_ACCESSOR_REDIRECT_URI` environment variable.
- `refresh_token` (String, Sensitive) The refresh token for the OAuth provider when using a refresh token to renew access token. Can also be sourced from the `SNOWFLAKE_TOKEN_ACCESSOR_REFRESH_TOKEN` environment variable.
- `token_endpoint` (String, Sensitive) The token endpoint for the OAuth provider e.g. https://{yourDomain}/oauth/token when using a refresh token to renew access token. Can also be sourced from the `SNOWFLAKE_TOKEN_ACCESSOR_TOKEN_ENDPOINT` environment variable.

Optional:

- `min_tls_version` (String) Specifies the minimum TLS version for the HTTP client this block uses to exchange a refresh token. The Snowflake driver connection uses `SNOWFLAKE_MIN_TLS_VERSION`, which the driver reads itself. Valid options are: `1.2` | `1.3`. The value is case-insensitive. This does not handle driver connections. If you want to set a minimum TLS version for the Snowflake driver connection, read the [driver documentation](https://pkg.go.dev/github.com/snowflakedb/gosnowflake/v2). Can also be sourced from the `SNOWFLAKE_TOKEN_ACCESSOR_MIN_TLS_VERSION` environment variable.

## Authentication

The Snowflake provider supports multiple ways to authenticate:

* Password
* PAT (Personal Access Token)
* OAuth Access Token
* OAuth Refresh Token
* Browser Auth
* Private Key
* Config File
* Oauth with Client Credentials
* Oauth with Authorization Code
* Workload Identity Federation (WIF)

In all cases `organization_name`, and `account_name` are required. In all cases except for Oauth with Client Credentials, `user` is required.

-> **Note** Storing the credentials and other secret values safely is on the users' side. Read more in [Authentication Methods guide](./guides/authentication_methods).

### Keypair Authentication Environment Variables

You should generate the public and private keys and set up environment variables.

```shell

cd ~/.ssh
openssl genrsa -out snowflake_key 4096
openssl rsa -in snowflake_key -pubout -out snowflake_key.pub
```

To export the variables into your provider:

```shell
export SNOWFLAKE_USER="..."
export SNOWFLAKE_PRIVATE_KEY=$(cat ~/.ssh/snowflake_key.p8)
```

-> **Note** See the [authentication methods guide](./guides/authentication_methods#private-key-format) for more details about the private key format.

### Keypair Authentication Passphrase

If your private key requires a passphrase, then this can be supplied via the
environment variable `SNOWFLAKE_PRIVATE_KEY_PASSPHRASE`.

Only the ciphers aes-128-cbc, aes-128-gcm, aes-192-cbc, aes-192-gcm,
aes-256-cbc, aes-256-gcm, and des-ede3-cbc are supported on the private key

```shell
cd ~/.ssh
openssl genrsa -out snowflake_key 4096
openssl rsa -in snowflake_key -pubout -out snowflake_key.pub
openssl pkcs8 -topk8 -inform pem -in snowflake_key -outform PEM -v2 aes-256-cbc -out snowflake_key.p8
```

To export the variables into your provider:

```shell
export SNOWFLAKE_USER="..."
export SNOWFLAKE_PRIVATE_KEY=$(cat ~/.ssh/snowflake_key.p8)
export SNOWFLAKE_PRIVATE_KEY_PASSPHRASE="..."
```

### OAuth Access Token

If you have an OAuth access token, export these credentials as environment variables:

```shell
export SNOWFLAKE_USER='...'
export SNOWFLAKE_TOKEN='...'
```

Note that once this access token expires, you'll need to request a new one through an external application.

### OAuth Refresh Token

If you have an OAuth Refresh token, export these credentials as environment variables:

```shell
export SNOWFLAKE_TOKEN_ACCESSOR_REFRESH_TOKEN='...'
export SNOWFLAKE_TOKEN_ACCESSOR_CLIENT_ID='...'
export SNOWFLAKE_TOKEN_ACCESSOR_CLIENT_SECRET='...'
export SNOWFLAKE_TOKEN_ACCESSOR_TOKEN_ENDPOINT='...'
export SNOWFLAKE_TOKEN_ACCESSOR_REDIRECT_URI='https://localhost.com'
export SNOWFLAKE_TOKEN_ACCESSOR_MIN_TLS_VERSION='1.3' # Optional
```

Note because access token have a short life; typically 10 minutes, by passing refresh token new access token will be generated.

### Username and Password Environment Variables

If you choose to use Username and Password Authentication, export these credentials:

```shell
export SNOWFLAKE_USER='...'
export SNOWFLAKE_PASSWORD='...'
```

### Oauth with Client Credentials Environment Variables

If you choose to use Oauth with Client Credentials Authentication, export these credentials:

```shell
export SNOWFLAKE_OAUTH_CLIENT_ID='...'
export SNOWFLAKE_OAUTH_CLIENT_SECRET='...'
export SNOWFLAKE_OAUTH_TOKEN_REQUEST_URL='...'
```

### Oauth with Authorization Code Environment Variables

If you choose to use Oauth with Authorization Code Authentication, export these credentials:

```shell
export SNOWFLAKE_OAUTH_CLIENT_ID='...'
export SNOWFLAKE_OAUTH_CLIENT_SECRET='...'
export SNOWFLAKE_OAUTH_AUTHORIZATION_URL='...'
export SNOWFLAKE_OAUTH_TOKEN_REQUEST_URL='...'
export SNOWFLAKE_OAUTH_REDIRECT_URI='...'
export SNOWFLAKE_OAUTH_SCOPE='...'
```

### Workload Identity Federation (WIF) Authentication

If you choose to use Workload Identity Federation (WIF) Authentication, export these credentials:

```shell
export SNOWFLAKE_WORKLOAD_IDENTITY_PROVIDER='...'
export SNOWFLAKE_WORKLOAD_IDENTITY_ENTRA_RESOURCE='...'
```

## Order Precedence

Currently, the provider can be configured in three ways:
1. In a Terraform file located in the Terraform module with other resources.
2. In environmental variables (envs). This is mainly used to provide sensitive values.
3. In a TOML file (default in `~/.snowflake/config`).

### Terraform file located in the Terraform module with other resources
One of the methods of configuring the provider is in the Terraform module. Read more in the [Terraform docs](https://developer.hashicorp.com/terraform/language/providers/configuration).

Example content of the Terraform file configuration:

```terraform
provider "snowflake" {
    organization_name = "..."
    account_name = "..."
    username = "..."
    password = "..."
}
```

### Environmental variables
The second method is to use environmental variables. This is mainly used to provide sensitive values.

```bash
export SNOWFLAKE_USER="..."
export SNOWFLAKE_PRIVATE_KEY=$(cat ~/.ssh/snowflake_key.p8)
```

### TOML file
The third method is to use a TOML configuration file (default location in ~/.snowflake/config). Notice the use of different profiles. The profile name needs to be specified in the Terraform configuration file in `profile` field. When this is not specified, `default` profile is loaded.
When a `default` profile is not present in the TOML file, it is treated as "empty", without failing.

Read [TOML](https://toml.io/en/) specification for more details on the syntax.

-> **Note** This configuration file is distinct from the ones used to configure [Snowflake CLI](https://docs.snowflake.com/en/developer-guide/snowflake-cli/connecting/configure-cli) or [SnowSQL](https://docs.snowflake.com/en/user-guide/snowsql-config).

Example content of the Terraform file configuration:

```terraform
provider "snowflake" {
    profile = "default"
}
```

Example content of the TOML file configuration is listed below. Note that this example follows a new TOML format, for the legacy format see [examples](#examples) section.

```toml
[default]
organization_name='organization_name'
account_name='account_name'
user='user'
password='password'
role='ACCOUNTADMIN'

[secondary_test_account]
organization_name='organization_name'
account_name='account2_name'
user='user'
password='password'
role='ACCOUNTADMIN'
```

#### TOML file limitations
To ensure a better security of the provider, the following limitations are introduced:

-> **Note** TOML file size is limited to 10MB.

-> **Note** Only TOML file with restricted privileges can be read. Any privileges for group or others cannot be set (the maximum valid privilege is `700`). You can set the expected privileges like `chmod 0600 ~/.snowflake/config`. This is checked only on non-Windows platforms. If you are using the provider on Windows, please make sure that your configuration file has not too permissive privileges.

### Source Hierarchy
Not all fields must be configured in one source; users can choose which fields are configured in which source.
Provider uses an established hierarchy of sources. The current behavior is that for each field:
1. Check if it is present in the provider configuration. If yes, use this value. If not, go to step 2.
1. Check if it is present in the environment variables. If yes, use this value. If not, go to step 3.
1. Check if it is present in the TOML config file (specifically, use the profile name configured in one of the steps above). If yes, use this value. If not, the value is considered empty.

-> **Note** Currently `private_key` and `private_key_passphrase` are coupled and must be set in one source (both on Terraform side or both in TOML config, see https://github.com/snowflakedb/terraform-provider-snowflake/issues/3332). This will be fixed in the future.

-> **Note** Currently both legacy and new formats are supported. The new format can be enabled with setting `use_legacy_toml_file = false` in the provider configuration. We encourage using the new format for now, as it will be a default one in v2 version of the provider. The differences between these formats are:
- The keys in the provider contain an underscore (`_`) as a separator, but the TOML schema has fields without any separator.
- The field `driver_tracing` in the provider is related to `tracing` in the TOML schema.

### Examples

An example new TOML file contents:

```toml
[example]
account_name = 'account_name'
organization_name = 'organization_name'
user = 'user'
password = 'password'
warehouse = 'SNOWFLAKE'
role = 'ACCOUNTADMIN'
client_ip = '1.2.3.4'
protocol = 'https'
port = 443
okta_url = 'https://example.com'
client_timeout = 10
jwt_client_timeout = 20
login_timeout = 30
request_timeout = 40
jwt_expire_timeout = 50
external_browser_timeout = 60
max_retry_count = 1
authenticator = 'snowflake'
insecure_mode = true
ocsp_fail_open = true
keep_session_alive = true
disable_telemetry = true
validate_default_parameters = true
client_request_mfa_token = true
client_store_temporary_credential = true
driver_tracing = 'info'
tmp_dir_path = '/tmp/terraform-provider/'
disable_query_context_cache = true
include_retry_reason = true
disable_console_login = true
oauth_client_id = 'oauth_client_id'
oauth_client_secret = 'oauth_client_secret'
oauth_token_request_url = 'oauth_token_request_url'
oauth_authorization_url = 'oauth_authorization_url'
oauth_redirect_uri = 'oauth_redirect_uri'
oauth_scope = 'oauth_scope'
workload_identity_provider = 'azure'
workload_identity_entra_resource = 'workload_identity_entra_resource'
enable_single_use_refresh_tokens = true
log_query_text = false
log_query_parameters = false
proxy_host = 'proxy.example.com'
proxy_port = 443
proxy_user = 'username'
proxy_password = 'proxy_password'
proxy_protocol = 'https'
no_proxy = 'localhost,snowflake.computing.com'
disable_ocsp_checks = true
cert_revocation_check_mode = 'ADVISORY'
crl_allow_certificates_without_crl_url = true
crl_in_memory_cache_disabled = false
crl_on_disk_cache_disabled = true
crl_http_client_timeout = 30
disable_saml_url_check = true

[example.params]
param_key = 'param_value'
```

An example legacy TOML file contents:

```toml
[example]
accountname = 'account_name'
organizationname = 'organization_name'
user = 'user'
password = 'password'
warehouse = 'SNOWFLAKE'
role = 'ACCOUNTADMIN'
clientip = '1.2.3.4'
protocol = 'https'
port = 443
oktaurl = 'https://example.com'
clienttimeout = 10
jwtclienttimeout = 20
logintimeout = 30
requesttimeout = 40
jwtexpiretimeout = 50
externalbrowsertimeout = 60
maxretrycount = 1
authenticator = 'snowflake'
insecuremode = true
ocspfailopen = true
keepsessionalive = true
disabletelemetry = true
validatedefaultparameters = true
clientrequestmfatoken = true
clientstoretemporarycredential = true
tracing = 'info'
tmpdirpath = '/tmp/terraform-provider/'
disablequerycontextcache = true
includeretryreason = true
disableconsolelogin = true
oauthclientid = 'oauth_client_id'
oauthclientsecret = 'oauth_client_secret'
oauthtokenrequesturl = 'oauth_token_request_url'
oauthauthorizationurl = 'oauth_authorization_url'
oauthredirecturi = 'oauth_redirect_uri'
oauthscope = 'oauth_scope'
workloadidentityprovider = 'azure'
workloadidentityentraresource = 'workload_identity_entra_resource'
enablesingleuserefreshtokens = true
logquerytext = false
logqueryparameters = false
proxyhost = 'proxy.example.com'
proxyport = 443
proxyuser = 'username'
proxypassword = '****'
proxyprotocol = 'https'
noproxy = 'localhost,snowflake.computing.com'
disableocspchecks = true
certrevocationcheckmode = 'ADVISORY'
crlallowcertificateswithoutcrlurl = true
crlinmemorycachedisabled = false
crlondiskcachedisabled = true
crlhttpclienttimeout = 30
disablesamlurlcheck = true

[example.params]
param_key = 'param_value'
```

An example terraform configuration file equivalent:

```terraform
provider "snowflake" {
	organization_name = "organization_name"
	account_name = "account_name"
	user = "user"
	password = "password"
	warehouse = "SNOWFLAKE"
	protocol = "https"
	port = "443"
	role = "ACCOUNTADMIN"
	validate_default_parameters = true
	client_ip = "1.2.3.4"
	authenticator = "snowflake"
	okta_url = "https://example.com"
	login_timeout = 10
	request_timeout = 20
	jwt_expire_timeout = 30
	client_timeout = 40
	jwt_client_timeout = 50
	external_browser_timeout = 60
	insecure_mode = true
	ocsp_fail_open = true
	keep_session_alive = true
	disable_telemetry = true
	client_request_mfa_token = true
	client_store_temporary_credential = true
	disable_query_context_cache = true
	include_retry_reason = true
	max_retry_count = 3
	driver_tracing = "info"
	tmp_directory_path = "/tmp/terraform-provider/"
	disable_console_login = true
	oauth_client_id         = var.oauth_client_id
	oauth_client_secret     = var.oauth_client_secret
	oauth_token_request_url = var.oauth_token_request_url
	oauth_authorization_url = var.oauth_authorization_url
	oauth_redirect_uri = var.oauth_redirect_uri
	oauth_scope = "session:role:PUBLIC"
	workload_identity_provider = "azure"
	workload_identity_entra_resource = "workload_identity_entra_resource"
	enable_single_use_refresh_tokens = true
	log_query_text = false
	log_query_parameters = false
	proxy_host = "proxy.example.com"
	proxy_port = 443
	proxy_user = "username"
	proxy_password = var.proxy_password
	proxy_protocol = "https"
	no_proxy = "localhost,snowflake.computing.com"
	disable_ocsp_checks = true
	cert_revocation_check_mode = "ADVISORY"
	crl_allow_certificates_without_crl_url = true
	crl_in_memory_cache_disabled = false
	crl_on_disk_cache_disabled = true
	crl_http_client_timeout = 30
	disable_saml_url_check = true

	params = {
		param_key = "param_value"
	}
}

# Password for the proxy.
variable "proxy_password" {
  type      = string
  sensitive = true
}

# Client ID from the Okta application.
variable "oauth_client_id" {
  type      = string
  sensitive = true
}

# Client Secret from the Okta application.
variable "oauth_client_secret" {
  type      = string
  sensitive = true
}

# Client Token Request URL from the Okta API Authorization Server.
variable "oauth_token_request_url" {
  type      = string
  sensitive = true
}

# Authorization URL for the Oauth flow.
variable "oauth_authorization_url" {
  type      = string
  sensitive = true
}

# Redirect URI for the Oauth flow.
variable "oauth_redirect_uri" {
  type      = string
  sensitive = true
}
```

## Proxy

Terraform is plugin-based. It means that every plugin (provider) is responsible for making its own network requests.
Not all providers follow the same standardized ways, so familiarize yourself with proxy setting for each of the providers used within your module.

A few important pointers for setting the proxy connection:
- As far as we are aware, there are no official Terraform docs regarding proxy, but there are some discussions on the official HashiCorp discussion forum (e.g. [this one](https://discuss.hashicorp.com/t/use-terraform-in-an-internal-network/59464)).
- Terraform relies on Go default proxy setting (so it supports `HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY`).
- The official Go driver for Snowflake, which is used in this provider, also supports the default Go environment variables (`HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY`). Documented [here](https://pkg.go.dev/github.com/snowflakedb/gosnowflake#hdr-Proxy).
- The provider offers a separate config (through the provider block, dedicated environment variables, and the TOML file).
- The order of precedence is as follows:
  1. Provider configuration (following its own [precedence](#order-precedence)).
  2. Standard environment variables (`HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY`).

References:
- [Hashicorp discussion group example](https://discuss.hashicorp.com/t/use-terraform-in-an-internal-network/59464)
- [Go driver documentation](https://pkg.go.dev/github.com/snowflakedb/gosnowflake#hdr-Proxy)
- [Go documentation](https://go.dev/src/vendor/golang.org/x/net/http/httpproxy/proxy.go)

## Sensitive values limitations

The provider marks fields containing access credentials and other such information as sensitive. This means that the values of these fields will not be logged.

There are some limitations to this mechanism:
- Sensitive values are stored as plaintext in the state file. This is a limitation of Terraform itself ([reference](https://developer.hashicorp.com/terraform/tutorials/configuration-language/sensitive-variables#sensitive-values-in-state)). You should take care to secure access to the state file.
- In [Plugin SDK](https://developer.hashicorp.com/terraform/plugin/sdkv2) there is no possibility to mark sensitive values conditionally ([reference](https://github.com/hashicorp/terraform-plugin-sdk/issues/736)). This means it is not possible to mark sensitive values based on other fields, like marking `body` based on the value of `secure` field in views, functions, and procedures. As a result, this field is not marked as sensitive. For such cases, we add disclaimers in the resource documentation.
- In Plugin SDK, there is no possibility to mark sensitive values in nested fields ([reference](https://github.com/hashicorp/terraform-plugin-sdk/issues/201)). This means the nested fields, like these in `show_output` and `describe_output` cannot be sensitive.
As a result, such nested fields are not marked as sensitive. For such cases, we add disclaimers in the resource documentation. Additionally, some fields are missing from `show_output` and `describe_output`. However, these fields are present in the resource's root, so they can still be referenced.
The alternative solution we considered was setting the whole `show_output` and `describe_output` as sensitive. However, this solution could reduce the provider functionality and would require changes in user's configurations.
- Sensitive values cannot be used as `for_each` keys ([reference](https://github.com/snowflakedb/terraform-provider-snowflake/issues/2668#issuecomment-2071025202)). This means that if a resource attribute is marked as sensitive (e.g. `name` in `snowflake_user`), it cannot be used directly in a `for_each` expression. For example, iterating over a set of user names to create role grants will fail with `Sensitive values, or values derived from sensitive values, cannot be used as for_each arguments`. The workaround is to wrap the sensitive value with the [`nonsensitive`](https://developer.hashicorp.com/terraform/language/functions/nonsensitive) function when you are certain the value is not actually sensitive in your context (e.g. a username that is not a secret):
  ```terraform
  resource "snowflake_user" "example" {
    name = "my_user"
  }

  resource "snowflake_role" "example" {
    name = "my_role"
  }

  resource "snowflake_grant_account_role" "example" {
    for_each  = toset([for u in [snowflake_user.example.name] : nonsensitive(u)])
    role_name = snowflake_role.example.name
    user_name = each.value
  }
  ```
  Note: use `nonsensitive` only when you are confident the value does not need to be protected. Misuse can inadvertently expose secrets in logs or plan output.

As a general rule, please ensure that no personal data, sensitive data, export-controlled data, or other regulated data is entered as metadata when using the provider. If you use one of these fields, they may be present in logs, so ensure that the provider logs are properly restricted. For more information, see [Sensitive values limitations](../#sensitive-values-limitations) and [Metadata fields in Snowflake](https://docs.snowflake.com/en/sql-reference/metadata).

Read more about sensitive values in the [Terraform documentation](https://developer.hashicorp.com/terraform/tutorials/configuration-language/sensitive-variables).

We are planning to research migration to Plugin Framework and we will investigate if the limitations coming from Plugin SDK can be addressed.

## Features

### Operation Timeouts
By default, Terraform sets resource operation timeouts to 20 minutes ([reference](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/retries-and-customizable-timeouts#default-timeouts-and-deadline-exceeded-errors)). Now, the provider enables configuration of these values by users in `timeouts` block in each resource.
The default timeouts are in general aligned with the Terraform defaults. If a resource has different timeouts, it is specified in the resource documentation.

Data sources will be supported in the future.
Read more in following [official documentation](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts)).

You can specify the timeouts like the following:
```terraform

resource "snowflake_execute" "test" {
  execute = "CREATE DATABASE ABC"
  revert  = "DROP DATABASE ABC"
  query   = "SHOW DATABASES LIKE '%ABC%'"

  timeouts {
    create = "10m"
    read   = "10m"
    update = "10m"
    delete = "10m"
  }
}
```

-> Note: Timeouts can be also set at driver's level (see [driver documentation](https://pkg.go.dev/github.com/snowflakedb/gosnowflake)). These timeouts are independent. We recommend tweaking the timeouts on Terraform level first.

## General provider rules

> Note: This section is in a `work in progress` state and will be updated over time.

In this section, we describe general rules that apply to multiple resources and data sources in the provider.
This may help you understand the provider behavior when you are getting started with it.

However, getting familiar with existing guides (`Guides` section on the left),
resource-specific documentation, and Snowflake-specific documentation for a given object is still recommended.

Here's a list of general rules:
- All fields representing object identifiers (e.g., [allowed_network_rule_list](./resources/network_policy#allowed_network_rule_list-1) in `snowflake_network_policy`) or parts of them (e.g., `database`, `schema`, and `name` in the [snowflake_network_rule](./resources/network_rule#required) resource) are case-sensitive. This is true for all stable resources (there may be some exceptions in the preview ones; especially older ones). However, you can make all identifiers case-insensitive by enabling [QUOTED_IDENTIFIERS_IGNORE_CASE](https://docs.snowflake.com/en/sql-reference/parameters#quoted-identifiers-ignore-case), but be aware with the [issues you may have when using it](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/KNOWN_ISSUES.md#using-quoted_identifiers_ignore_case-with-the-provider).

## A list of preview and stable resources and data sources

The provider supports a number of Snowflake features. Within the provider, some features are stable, while others are in preview
(stability of the feature in the provider is not connected to the stability of the feature in Snowflake).

Preview features are **experimental** and may introduce **breaking changes**, even between non-major versions of the provider.
Eventually, every preview resource will be promoted to stable, but the timeline for each feature is not defined (you can find more details on the current/future plans in [our roadmap](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/ROADMAP.md)).
New resources will be introduced as preview ones and promoted over time to stable as we gain more confidence in their stability.

Preview features are disabled by default and should be used with caution.
To use them, add the relevant feature name to the `preview_features_enabled` field in the [provider configuration](#preview_features_enabled-1).

<!-- Section of stable resources -->
### Currently stable resources 

- [snowflake_account](./docs/resources/account)
- [snowflake_account_authentication_policy_attachment](./docs/resources/account_authentication_policy_attachment)
- [snowflake_account_parameter](./docs/resources/account_parameter)
- [snowflake_account_role](./docs/resources/account_role)
- [snowflake_account_session_policy_attachment](./docs/resources/account_session_policy_attachment)
- [snowflake_api_authentication_integration_with_authorization_code_grant](./docs/resources/api_authentication_integration_with_authorization_code_grant)
- [snowflake_api_authentication_integration_with_client_credentials](./docs/resources/api_authentication_integration_with_client_credentials)
- [snowflake_api_authentication_integration_with_jwt_bearer](./docs/resources/api_authentication_integration_with_jwt_bearer)
- [snowflake_api_integration_amazon_api_gateway](./docs/resources/api_integration_amazon_api_gateway)
- [snowflake_api_integration_azure_api_management](./docs/resources/api_integration_azure_api_management)
- [snowflake_api_integration_external_mcp_dynamic_client](./docs/resources/api_integration_external_mcp_dynamic_client)
- [snowflake_api_integration_external_mcp_oauth2](./docs/resources/api_integration_external_mcp_oauth2)
- [snowflake_api_integration_git_repository_github_app](./docs/resources/api_integration_git_repository_github_app)
- [snowflake_api_integration_git_repository_oauth2](./docs/resources/api_integration_git_repository_oauth2)
- [snowflake_api_integration_git_repository_private_link](./docs/resources/api_integration_git_repository_private_link)
- [snowflake_api_integration_git_repository_token](./docs/resources/api_integration_git_repository_token)
- [snowflake_api_integration_google_cloud_api_gateway](./docs/resources/api_integration_google_cloud_api_gateway)
- [snowflake_authentication_policy](./docs/resources/authentication_policy)
- [snowflake_catalog_integration_aws_glue](./docs/resources/catalog_integration_aws_glue)
- [snowflake_catalog_integration_iceberg_rest](./docs/resources/catalog_integration_iceberg_rest)
- [snowflake_catalog_integration_object_storage](./docs/resources/catalog_integration_object_storage)
- [snowflake_catalog_integration_open_catalog](./docs/resources/catalog_integration_open_catalog)
- [snowflake_compute_pool](./docs/resources/compute_pool)
- [snowflake_cortex_agent](./docs/resources/cortex_agent)
- [snowflake_current_account](./docs/resources/current_account)
- [snowflake_current_organization_account](./docs/resources/current_organization_account)
- [snowflake_database](./docs/resources/database)
- [snowflake_database_role](./docs/resources/database_role)
- [snowflake_execute](./docs/resources/execute)
- [snowflake_external_oauth_integration](./docs/resources/external_oauth_integration)
- [snowflake_external_volume](./docs/resources/external_volume)
- [snowflake_file_format_avro](./docs/resources/file_format_avro)
- [snowflake_file_format_csv](./docs/resources/file_format_csv)
- [snowflake_file_format_json](./docs/resources/file_format_json)
- [snowflake_file_format_orc](./docs/resources/file_format_orc)
- [snowflake_file_format_parquet](./docs/resources/file_format_parquet)
- [snowflake_file_format_xml](./docs/resources/file_format_xml)
- [snowflake_git_repository](./docs/resources/git_repository)
- [snowflake_grant_account_role](./docs/resources/grant_account_role)
- [snowflake_grant_application_role](./docs/resources/grant_application_role)
- [snowflake_grant_database_role](./docs/resources/grant_database_role)
- [snowflake_grant_ownership](./docs/resources/grant_ownership)
- [snowflake_grant_privileges_to_account_role](./docs/resources/grant_privileges_to_account_role)
- [snowflake_grant_privileges_to_database_role](./docs/resources/grant_privileges_to_database_role)
- [snowflake_grant_privileges_to_share](./docs/resources/grant_privileges_to_share)
- [snowflake_image_repository](./docs/resources/image_repository)
- [snowflake_legacy_service_user](./docs/resources/legacy_service_user)
- [snowflake_listing](./docs/resources/listing)
- [snowflake_masking_policy](./docs/resources/masking_policy)
- [snowflake_mcp_server](./docs/resources/mcp_server)
- [snowflake_network_policy](./docs/resources/network_policy)
- [snowflake_network_rule](./docs/resources/network_rule)
- [snowflake_oauth_integration_for_custom_clients](./docs/resources/oauth_integration_for_custom_clients)
- [snowflake_oauth_integration_for_partner_applications](./docs/resources/oauth_integration_for_partner_applications)
- [snowflake_openflow_connector](./docs/resources/openflow_connector)
- [snowflake_openflow_deployment_byoc](./docs/resources/openflow_deployment_byoc)
- [snowflake_openflow_deployment_snowflake_managed](./docs/resources/openflow_deployment_snowflake_managed)
- [snowflake_openflow_runtime](./docs/resources/openflow_runtime)
- [snowflake_password_policy](./docs/resources/password_policy)
- [snowflake_primary_connection](./docs/resources/primary_connection)
- [snowflake_resource_monitor](./docs/resources/resource_monitor)
- [snowflake_row_access_policy](./docs/resources/row_access_policy)
- [snowflake_saml2_integration](./docs/resources/saml2_integration)
- [snowflake_schema](./docs/resources/schema)
- [snowflake_scim_integration](./docs/resources/scim_integration)
- [snowflake_secondary_connection](./docs/resources/secondary_connection)
- [snowflake_secondary_database](./docs/resources/secondary_database)
- [snowflake_secret_with_authorization_code_grant](./docs/resources/secret_with_authorization_code_grant)
- [snowflake_secret_with_basic_authentication](./docs/resources/secret_with_basic_authentication)
- [snowflake_secret_with_client_credentials](./docs/resources/secret_with_client_credentials)
- [snowflake_secret_with_generic_string](./docs/resources/secret_with_generic_string)
- [snowflake_service](./docs/resources/service)
- [snowflake_service_user](./docs/resources/service_user)
- [snowflake_session_policy](./docs/resources/session_policy)
- [snowflake_shared_database](./docs/resources/shared_database)
- [snowflake_stage_external_azure](./docs/resources/stage_external_azure)
- [snowflake_stage_external_gcs](./docs/resources/stage_external_gcs)
- [snowflake_stage_external_s3](./docs/resources/stage_external_s3)
- [snowflake_stage_external_s3_compatible](./docs/resources/stage_external_s3_compatible)
- [snowflake_stage_internal](./docs/resources/stage_internal)
- [snowflake_storage_integration_aws](./docs/resources/storage_integration_aws)
- [snowflake_storage_integration_azure](./docs/resources/storage_integration_azure)
- [snowflake_storage_integration_gcs](./docs/resources/storage_integration_gcs)
- [snowflake_storage_lifecycle_policy](./docs/resources/storage_lifecycle_policy)
- [snowflake_stream_on_directory_table](./docs/resources/stream_on_directory_table)
- [snowflake_stream_on_external_table](./docs/resources/stream_on_external_table)
- [snowflake_stream_on_table](./docs/resources/stream_on_table)
- [snowflake_stream_on_view](./docs/resources/stream_on_view)
- [snowflake_streamlit](./docs/resources/streamlit)
- [snowflake_table_storage_lifecycle_policy_attachment](./docs/resources/table_storage_lifecycle_policy_attachment)
- [snowflake_tag](./docs/resources/tag)
- [snowflake_tag_association](./docs/resources/tag_association)
- [snowflake_task](./docs/resources/task)
- [snowflake_user](./docs/resources/user)
- [snowflake_user_authentication_policy_attachment](./docs/resources/user_authentication_policy_attachment)
- [snowflake_user_programmatic_access_token](./docs/resources/user_programmatic_access_token)
- [snowflake_user_session_policy_attachment](./docs/resources/user_session_policy_attachment)
- [snowflake_view](./docs/resources/view)
- [snowflake_warehouse](./docs/resources/warehouse)
- [snowflake_warehouse_adaptive](./docs/resources/warehouse_adaptive)
- [snowflake_warehouse_interactive](./docs/resources/warehouse_interactive)

<!-- Section of stable data sources -->
### Currently stable data sources 

- [snowflake_account_roles](./docs/data-sources/account_roles)
- [snowflake_accounts](./docs/data-sources/accounts)
- [snowflake_api_integrations](./docs/data-sources/api_integrations)
- [snowflake_authentication_policies](./docs/data-sources/authentication_policies)
- [snowflake_catalog_integrations](./docs/data-sources/catalog_integrations)
- [snowflake_compute_pools](./docs/data-sources/compute_pools)
- [snowflake_connections](./docs/data-sources/connections)
- [snowflake_cortex_agents](./docs/data-sources/cortex_agents)
- [snowflake_database_roles](./docs/data-sources/database_roles)
- [snowflake_databases](./docs/data-sources/databases)
- [snowflake_external_volumes](./docs/data-sources/external_volumes)
- [snowflake_file_formats](./docs/data-sources/file_formats)
- [snowflake_git_repositories](./docs/data-sources/git_repositories)
- [snowflake_grants](./docs/data-sources/grants)
- [snowflake_image_repositories](./docs/data-sources/image_repositories)
- [snowflake_listings](./docs/data-sources/listings)
- [snowflake_masking_policies](./docs/data-sources/masking_policies)
- [snowflake_mcp_servers](./docs/data-sources/mcp_servers)
- [snowflake_network_policies](./docs/data-sources/network_policies)
- [snowflake_network_rules](./docs/data-sources/network_rules)
- [snowflake_openflow_connector_definitions](./docs/data-sources/openflow_connector_definitions)
- [snowflake_openflow_connectors](./docs/data-sources/openflow_connectors)
- [snowflake_openflow_deployments](./docs/data-sources/openflow_deployments)
- [snowflake_openflow_runtimes](./docs/data-sources/openflow_runtimes)
- [snowflake_password_policies](./docs/data-sources/password_policies)
- [snowflake_resource_monitors](./docs/data-sources/resource_monitors)
- [snowflake_row_access_policies](./docs/data-sources/row_access_policies)
- [snowflake_schemas](./docs/data-sources/schemas)
- [snowflake_secrets](./docs/data-sources/secrets)
- [snowflake_security_integrations](./docs/data-sources/security_integrations)
- [snowflake_services](./docs/data-sources/services)
- [snowflake_session_policies](./docs/data-sources/session_policies)
- [snowflake_storage_integrations](./docs/data-sources/storage_integrations)
- [snowflake_storage_lifecycle_policies](./docs/data-sources/storage_lifecycle_policies)
- [snowflake_streamlits](./docs/data-sources/streamlits)
- [snowflake_streams](./docs/data-sources/streams)
- [snowflake_tags](./docs/data-sources/tags)
- [snowflake_tasks](./docs/data-sources/tasks)
- [snowflake_user_programmatic_access_tokens](./docs/data-sources/user_programmatic_access_tokens)
- [snowflake_users](./docs/data-sources/users)
- [snowflake_views](./docs/data-sources/views)
- [snowflake_warehouses](./docs/data-sources/warehouses)

<!-- Section of preview resources -->
### Currently preview resources 

- [snowflake_account_password_policy_attachment](./docs/resources/account_password_policy_attachment)
- [snowflake_aggregation_policy](./docs/resources/aggregation_policy)
- [snowflake_alert](./docs/resources/alert)
- [snowflake_api_integration](./docs/resources/api_integration)
- [snowflake_backup_policy](./docs/resources/backup_policy)
- [snowflake_backup_set](./docs/resources/backup_set)
- [snowflake_code_bundle](./docs/resources/code_bundle)
- [snowflake_cortex_search_service](./docs/resources/cortex_search_service)
- [snowflake_data_movement_policy](./docs/resources/data_movement_policy)
- [snowflake_data_movement_rule](./docs/resources/data_movement_rule)
- [snowflake_dbt_project](./docs/resources/dbt_project)
- [snowflake_dcm_project](./docs/resources/dcm_project)
- [snowflake_dynamic_table](./docs/resources/dynamic_table)
- [snowflake_email_notification_integration](./docs/resources/email_notification_integration)
- [snowflake_external_access_integration](./docs/resources/external_access_integration)
- [snowflake_external_function](./docs/resources/external_function)
- [snowflake_external_table](./docs/resources/external_table)
- [snowflake_failover_group](./docs/resources/failover_group)
- [snowflake_failover_group_secondary](./docs/resources/failover_group_secondary)
- [snowflake_feature_policy](./docs/resources/feature_policy)
- [snowflake_file_format](./docs/resources/file_format)
- [snowflake_function_java](./docs/resources/function_java)
- [snowflake_function_javascript](./docs/resources/function_javascript)
- [snowflake_function_python](./docs/resources/function_python)
- [snowflake_function_scala](./docs/resources/function_scala)
- [snowflake_function_sql](./docs/resources/function_sql)
- [snowflake_hybrid_table](./docs/resources/hybrid_table)
- [snowflake_iceberg_table](./docs/resources/iceberg_table)
- [snowflake_iceberg_table_from_aws_glue](./docs/resources/iceberg_table_from_aws_glue)
- [snowflake_iceberg_table_from_delta_files](./docs/resources/iceberg_table_from_delta_files)
- [snowflake_iceberg_table_from_files](./docs/resources/iceberg_table_from_files)
- [snowflake_iceberg_table_from_rest](./docs/resources/iceberg_table_from_rest)
- [snowflake_ingress_policy](./docs/resources/ingress_policy)
- [snowflake_intelligence_cortex_agent_attachment](./docs/resources/intelligence_cortex_agent_attachment)
- [snowflake_job_service](./docs/resources/job_service)
- [snowflake_join_policy](./docs/resources/join_policy)
- [snowflake_maintenance_policy](./docs/resources/maintenance_policy)
- [snowflake_managed_account](./docs/resources/managed_account)
- [snowflake_materialized_view](./docs/resources/materialized_view)
- [snowflake_network_policy_attachment](./docs/resources/network_policy_attachment)
- [snowflake_notebook](./docs/resources/notebook)
- [snowflake_notification_integration](./docs/resources/notification_integration)
- [snowflake_notification_integration_email](./docs/resources/notification_integration_email)
- [snowflake_notification_integration_inbound_azure_storage_queue](./docs/resources/notification_integration_inbound_azure_storage_queue)
- [snowflake_notification_integration_inbound_gcp_pubsub](./docs/resources/notification_integration_inbound_gcp_pubsub)
- [snowflake_notification_integration_inbound_multi_queue](./docs/resources/notification_integration_inbound_multi_queue)
- [snowflake_notification_integration_outbound_aws_sns](./docs/resources/notification_integration_outbound_aws_sns)
- [snowflake_notification_integration_outbound_azure_event_grid](./docs/resources/notification_integration_outbound_azure_event_grid)
- [snowflake_notification_integration_outbound_gcp_pubsub](./docs/resources/notification_integration_outbound_gcp_pubsub)
- [snowflake_notification_integration_webhook](./docs/resources/notification_integration_webhook)
- [snowflake_object_parameter](./docs/resources/object_parameter)
- [snowflake_organization_listing](./docs/resources/organization_listing)
- [snowflake_packages_policy](./docs/resources/packages_policy)
- [snowflake_pipe](./docs/resources/pipe)
- [snowflake_postgres_instance](./docs/resources/postgres_instance)
- [snowflake_postgres_mirror](./docs/resources/postgres_mirror)
- [snowflake_privacy_policy](./docs/resources/privacy_policy)
- [snowflake_procedure_java](./docs/resources/procedure_java)
- [snowflake_procedure_javascript](./docs/resources/procedure_javascript)
- [snowflake_procedure_python](./docs/resources/procedure_python)
- [snowflake_procedure_scala](./docs/resources/procedure_scala)
- [snowflake_procedure_sql](./docs/resources/procedure_sql)
- [snowflake_projection_policy](./docs/resources/projection_policy)
- [snowflake_replication_group](./docs/resources/replication_group)
- [snowflake_replication_group_secondary](./docs/resources/replication_group_secondary)
- [snowflake_semantic_view](./docs/resources/semantic_view)
- [snowflake_sequence](./docs/resources/sequence)
- [snowflake_share](./docs/resources/share)
- [snowflake_stage](./docs/resources/stage)
- [snowflake_storage_integration](./docs/resources/storage_integration)
- [snowflake_table](./docs/resources/table)
- [snowflake_table_column_masking_policy_application](./docs/resources/table_column_masking_policy_application)
- [snowflake_table_constraint](./docs/resources/table_constraint)
- [snowflake_user_password_policy_attachment](./docs/resources/user_password_policy_attachment)
- [snowflake_user_public_keys](./docs/resources/user_public_keys)

<!-- Section of preview data sources -->
### Currently preview data sources 

- [snowflake_aggregation_policies](./docs/data-sources/aggregation_policies)
- [snowflake_alerts](./docs/data-sources/alerts)
- [snowflake_backup_policies](./docs/data-sources/backup_policies)
- [snowflake_backup_sets](./docs/data-sources/backup_sets)
- [snowflake_code_bundles](./docs/data-sources/code_bundles)
- [snowflake_cortex_search_services](./docs/data-sources/cortex_search_services)
- [snowflake_current_account](./docs/data-sources/current_account)
- [snowflake_current_role](./docs/data-sources/current_role)
- [snowflake_data_movement_policies](./docs/data-sources/data_movement_policies)
- [snowflake_data_movement_rules](./docs/data-sources/data_movement_rules)
- [snowflake_database](./docs/data-sources/database)
- [snowflake_database_role](./docs/data-sources/database_role)
- [snowflake_dbt_projects](./docs/data-sources/dbt_projects)
- [snowflake_dcm_projects](./docs/data-sources/dcm_projects)
- [snowflake_dynamic_tables](./docs/data-sources/dynamic_tables)
- [snowflake_external_access_integrations](./docs/data-sources/external_access_integrations)
- [snowflake_external_functions](./docs/data-sources/external_functions)
- [snowflake_external_tables](./docs/data-sources/external_tables)
- [snowflake_failover_groups](./docs/data-sources/failover_groups)
- [snowflake_feature_policies](./docs/data-sources/feature_policies)
- [snowflake_functions](./docs/data-sources/functions)
- [snowflake_hybrid_tables](./docs/data-sources/hybrid_tables)
- [snowflake_iceberg_tables](./docs/data-sources/iceberg_tables)
- [snowflake_ingress_policies](./docs/data-sources/ingress_policies)
- [snowflake_join_policies](./docs/data-sources/join_policies)
- [snowflake_maintenance_policies](./docs/data-sources/maintenance_policies)
- [snowflake_materialized_views](./docs/data-sources/materialized_views)
- [snowflake_notebooks](./docs/data-sources/notebooks)
- [snowflake_notification_integrations](./docs/data-sources/notification_integrations)
- [snowflake_packages_policies](./docs/data-sources/packages_policies)
- [snowflake_parameters](./docs/data-sources/parameters)
- [snowflake_pipes](./docs/data-sources/pipes)
- [snowflake_postgres_mirrors](./docs/data-sources/postgres_mirrors)
- [snowflake_privacy_policies](./docs/data-sources/privacy_policies)
- [snowflake_procedures](./docs/data-sources/procedures)
- [snowflake_projection_policies](./docs/data-sources/projection_policies)
- [snowflake_replication_groups](./docs/data-sources/replication_groups)
- [snowflake_semantic_views](./docs/data-sources/semantic_views)
- [snowflake_sequences](./docs/data-sources/sequences)
- [snowflake_shares](./docs/data-sources/shares)
- [snowflake_stages](./docs/data-sources/stages)
- [snowflake_system_generate_scim_access_token](./docs/data-sources/system_generate_scim_access_token)
- [snowflake_system_get_aws_sns_iam_policy](./docs/data-sources/system_get_aws_sns_iam_policy)
- [snowflake_system_get_privatelink_config](./docs/data-sources/system_get_privatelink_config)
- [snowflake_system_get_snowflake_egress_ip_ranges](./docs/data-sources/system_get_snowflake_egress_ip_ranges)
- [snowflake_system_get_snowflake_platform_info](./docs/data-sources/system_get_snowflake_platform_info)
- [snowflake_tables](./docs/data-sources/tables)

<!-- Section of deprecated resources -->
### Currently deprecated resources

- [snowflake_api_integration](./docs/resources/api_integration) - use [snowflake_api_integration_amazon_api_gateway](./docs/resources/api_integration_amazon_api_gateway), [snowflake_api_integration_azure_api_management](./docs/resources/api_integration_azure_api_management), [snowflake_api_integration_google_cloud_api_gateway](./docs/resources/api_integration_google_cloud_api_gateway), [snowflake_api_integration_git_repository_github_app](./docs/resources/api_integration_git_repository_github_app), [snowflake_api_integration_git_repository_oauth2](./docs/resources/api_integration_git_repository_oauth2), [snowflake_api_integration_git_repository_token](./docs/resources/api_integration_git_repository_token), [snowflake_api_integration_git_repository_private_link](./docs/resources/api_integration_git_repository_private_link), [snowflake_api_integration_external_mcp_oauth2](./docs/resources/api_integration_external_mcp_oauth2), [snowflake_api_integration_external_mcp_dynamic_client](./docs/resources/api_integration_external_mcp_dynamic_client) instead
- [snowflake_api_integration_git_repository_private_link](./docs/resources/api_integration_git_repository_private_link) - use [snowflake_api_integration_git_repository_token](./docs/resources/api_integration_git_repository_token), [snowflake_api_integration_git_repository_oauth2](./docs/resources/api_integration_git_repository_oauth2) instead
- [snowflake_email_notification_integration](./docs/resources/email_notification_integration) - use [snowflake_notification_integration_email](./docs/resources/notification_integration_email) instead
- [snowflake_file_format](./docs/resources/file_format) - use [snowflake_file_format_csv](./docs/resources/file_format_csv), [snowflake_file_format_json](./docs/resources/file_format_json), [snowflake_file_format_avro](./docs/resources/file_format_avro), [snowflake_file_format_orc](./docs/resources/file_format_orc), [snowflake_file_format_parquet](./docs/resources/file_format_parquet), [snowflake_file_format_xml](./docs/resources/file_format_xml) instead
- [snowflake_notification_integration](./docs/resources/notification_integration) - use [snowflake_notification_integration_outbound_aws_sns](./docs/resources/notification_integration_outbound_aws_sns), [snowflake_notification_integration_outbound_gcp_pubsub](./docs/resources/notification_integration_outbound_gcp_pubsub), [snowflake_notification_integration_inbound_gcp_pubsub](./docs/resources/notification_integration_inbound_gcp_pubsub), [snowflake_notification_integration_inbound_azure_storage_queue](./docs/resources/notification_integration_inbound_azure_storage_queue) instead
- [snowflake_stage](./docs/resources/stage) - use [snowflake_stage_internal](./docs/resources/stage_internal), [snowflake_stage_external_s3](./docs/resources/stage_external_s3), [snowflake_stage_external_s3_compatible](./docs/resources/stage_external_s3_compatible), [snowflake_stage_external_gcs](./docs/resources/stage_external_gcs), [snowflake_stage_external_azure](./docs/resources/stage_external_azure) instead
- [snowflake_storage_integration](./docs/resources/storage_integration) - use [snowflake_storage_integration_aws](./docs/resources/storage_integration_aws), [snowflake_storage_integration_azure](./docs/resources/storage_integration_azure), [snowflake_storage_integration_gcs](./docs/resources/storage_integration_gcs) instead

<!-- Section of deprecated data sources -->

## Experimental features

Experiments alter the provider behavior.

**Opt-in** experiments (`experimental_features_enabled`) are not yet stable; enabling one is still considered a preview feature, even when applied to a stable resource.

**Enabled by default** experiments are the provider's current default behavior. They are no longer preview features. You can opt out for two minor versions via `experimental_features_disabled`, after which they are promoted (or discontinued). Promoted and discontinued names remain accepted no-ops until the next major version.

Opt-in experiments are not yet stable; enabling one is still considered a preview feature, even when applied to a stable resource. Experiments that are enabled by default are the provider's current default behavior (opt out via `experimental_features_disabled`) and are no longer preview.

Experiments follow a short lifecycle so successful changes can become default provider behavior in a minor release:

1. **Opt-in** — opt-in via `experimental_features_enabled`.
2. **Enabled by default** — on unless listed in `experimental_features_disabled`. The opt-out is available for two minor versions.
3. **Promoted** — now default provider behavior. Listing the name in either list is a no-op. The name is dropped in the next major version.
4. **Discontinued** — the experiment was abandoned and the old behavior stays. Listing the name in either list is a no-op. The name is dropped in the next major version.

If the same name is listed in both `experimental_features_enabled` and `experimental_features_disabled`, the disabled list wins.

### Opt-in experiments

The following experiments can be currently enabled. Depending on the feedback, we may decide to include them as default behavior/stable feature of the provider in the future.

To share feedback please reach out to us through your Snowflake account manager.

#### PARAMETERS_REDUCED_OUTPUT
Currently, the `parameters` field in various resources contains a verbatim output for the `SHOW PARAMETERS IN <object>` command. One of the fields contained in the output is the `description`. It does not change and is repeated for all objects containing the given parameter. It leads to an excessive output (check e.g., [#3118](https://github.com/snowflakedb/terraform-provider-snowflake/issues/3118)).

To mitigate the problem, we are adding this option to reduce the output to only `value` and `level` fields, which should significantly reduce the state size. **Note**: it's also affecting the `parameters` output for data sources.

We considered the option to remove the `parameters` output completely, however, we plan to change the external change logic detection to use it (to make it consistent with other attributes using `show_output` and because we won't be able to implement the current logic when switching to the Terraform Plugin Framework) and it still allows referencing the parameter value/level from other parts of the configuration.

#### TAGS_ALLOW_EMPTY_ALLOWED_VALUES
Enables behavior changes for the `allowed_values` field in the `snowflake_tag` resource.

When enabled, the three possible states in Snowflake for allowed values will be supported: `nil` (any value is allowed; whenever `allowed_values` are empty), `empty` (no value is allowed; handled by the `no_allowed_values` field), and `set` (all values defined in `allowed_values` are allowed).

Otherwise, the `no_allowed_values` field will be ignored (explicit changes will cause updates, but without any effect) and the `allowed_values` field will follow the old behavior: `nil` (any value is allowed; only available whenever tag resource is created without `allowed_values`), `empty` (no value is allowed; always set when updating from filled `allowed_values` set to empty one or completely removed from config), `set` (all values defined in `allowed_values` are allowed).

#### IMPORT_BOOLEAN_DEFAULT
This experiment is deprecated in favor of `IMPORT_PERMISSIVE_MODE`. Resources are migrated to `IMPORT_PERMISSIVE_MODE` gradually; when all of them are migrated, this experiment will be discontinued.

Changes import behavior for boolean fields using the special `"default"` value.

When enabled, boolean fields using the special `"default"` value are set to `"default"` during import instead of the actual Snowflake value (e.g., `"false"`). This prevents unavoidable diffs on every plan after import.

Note: this is supported on stream resources (`snowflake_stream_on_table` and `snowflake_stream_on_view`), and storage integration resources (`snowflake_storage_integration_aws` and `snowflake_storage_integration_azure`).

#### IMPORT_PERMISSIVE_MODE
Switches imports to the permissive mode.

By default, imports use the enforcing mode: the plan after import shows a change for every attribute that the configuration omits but that has a value in Snowflake. Applying that plan resets these attributes to their Snowflake defaults.

When enabled, the provider accepts the values the object already has for the attributes that the configuration omits, so the plan after import shows no change for them. This applies only to the import itself: external changes made after the import are detected as usual.

Note: this is currently supported on the `snowflake_api_integration_git_repository_oauth2`, `snowflake_api_integration_git_repository_token`, `snowflake_authentication_policy`, `snowflake_backup_policy`, `snowflake_backup_set`, `snowflake_catalog_integration_aws_glue`, `snowflake_catalog_integration_iceberg_rest`, `snowflake_catalog_integration_object_storage`, `snowflake_catalog_integration_open_catalog`, `snowflake_compute_pool`, `snowflake_dbt_project`, `snowflake_external_volume`, `snowflake_notification_integration_email`, `snowflake_notification_integration_inbound_azure_storage_queue`, `snowflake_openflow_deployment_snowflake_managed`, `snowflake_organization_listing`, `snowflake_packages_policy`, `snowflake_postgres_mirror`, `snowflake_procedure_javascript`, `snowflake_quota`, `snowflake_schema`, `snowflake_share`, `snowflake_stage_external_azure`, `snowflake_stage_external_gcs`, `snowflake_stage_external_s3`, `snowflake_stage_external_s3_compatible`, `snowflake_stage_internal`, `snowflake_table`, `snowflake_warehouse`, `snowflake_warehouse_adaptive`, and `snowflake_warehouse_interactive` resources.

#### GRANT_ACCOUNT_ROLE_SHOW_CACHING
Enables per-plan in-memory caching of `SHOW GRANTS OF ROLE` results for the `snowflake_grant_account_role` resource.

Without caching, every resource instance issues an independent `SHOW GRANTS OF ROLE <name>` call during Read. In configurations with many grants sharing the same role, this results in N identical round-trips returning the same full result set — only 1 is needed.

When enabled, the first Read for a given role fetches and caches the result; subsequent Reads in the same plan reuse it. The cache is invalidated on Create and Delete so mutations within a single apply remain visible to subsequent Reads.

Additionally, the trailing Read at the end of Create is skipped (this resource has no computed or server-default fields to populate), removing a redundant `SHOW GRANTS OF ROLE` call per grant during apply.

Intended for large configurations (thousands of `snowflake_grant_account_role` resources) where plan and apply time is dominated by redundant `SHOW GRANTS OF ROLE` calls.

#### ACCOUNT_ROLE_SHOW_CACHING
When enabled, the result of looking up an account role by identifier (`SHOW ROLES LIKE '<name>'`, via the underlying `ShowByID`/`ShowByIDSafely` calls) is cached in memory for the duration of a single plan or apply cycle.

Currently supported by: `snowflake_account_role`, `snowflake_grant_application_role`, `snowflake_grant_privileges_to_account_role`.

Without caching, every lookup of a given role — whether it's the role's own `snowflake_account_role` Read, or an existence check performed by a grant resource before granting to/from it — issues an independent round trip, even when many resource instances reference the same role. When enabled, the first lookup for a given role fetches and caches the result; subsequent lookups in the same plan reuse it. The cache is invalidated on `snowflake_account_role` Update (rename or comment change) and Delete, since only that resource can change what a cached lookup would return.

This is a separate flag from `GRANT_ACCOUNT_ROLE_SHOW_CACHING`: enabling this does not enable caching for `snowflake_grant_account_role`'s `SHOW GRANTS OF ROLE` calls, and vice versa. Both can be enabled together.

Intended for large configurations (thousands of role or grant resources) where plan and apply time is dominated by redundant role lookups.

#### GRANTS_SHOW_CACHING
When enabled, `SHOW GRANTS` results are cached in memory for the duration of a single plan or apply cycle, so multiple resource instances resolving to the same underlying SHOW statement share one round-trip instead of each issuing their own.

Currently supported by: `snowflake_grant_privileges_to_account_role`, `snowflake_grant_ownership`.

Without caching, every resource instance issues an independent `SHOW GRANTS ON <object>` / `SHOW FUTURE GRANTS IN <container>` call during Read. In configurations with many grants resolving to the same underlying SHOW statement (e.g. many privilege grants on the same schema, or many future-grant roles on the same database), this results in N identical round-trips returning the same full result set — only 1 is needed.

The first Read for a given SHOW statement fetches and caches the result; subsequent Reads in the same plan reuse it. The cache is invalidated on Create, Update, and Delete of the resources listed above so mutations within a single apply remain visible to subsequent Reads.

This is a separate flag from `GRANT_ACCOUNT_ROLE_SHOW_CACHING`: enabling this does not enable caching for `snowflake_grant_account_role`, and vice versa. Both can be enabled together.

Intended for large configurations (thousands of grant resources) where plan and apply time is dominated by redundant `SHOW GRANTS` calls.

#### HIERARCHY_RENAMES
When enabled, allows in-place handling of hierarchy renames and moves for supported resources.

Currently supported by: `snowflake_authentication_policy`, `snowflake_backup_policy`, `snowflake_backup_set`, `snowflake_file_format_avro`, `snowflake_file_format_csv`, `snowflake_file_format_json`, `snowflake_file_format_orc`, `snowflake_file_format_parquet`, `snowflake_file_format_xml`, `snowflake_hybrid_table`, `snowflake_openflow_runtime`, `snowflake_password_policy`, `snowflake_procedure_javascript`, `snowflake_projection_policy`, `snowflake_row_access_policy`, `snowflake_schema`, `snowflake_semantic_view`, `snowflake_session_policy`, `snowflake_stage_external_azure`, `snowflake_stage_external_gcs`, `snowflake_stage_external_s3`, `snowflake_stage_external_s3_compatible`, `snowflake_stage_internal`, `snowflake_storage_lifecycle_policy`, `snowflake_streamlit`, `snowflake_table`, `snowflake_tag`, `snowflake_view`.

Without this experiment, changing the `database` field on `snowflake_schema` or the `database`/`schema` fields on the other supported resources may force resource recreation. With this experiment, the provider detects whether the parent was renamed or the object should be moved, and handles it without recreation.

For more information, see the [object renaming guide](./guides/object_renaming_guide).

#### OBJECT_PARAMETER_UNSET_ON_DELETE
Changes the delete behavior of the `snowflake_object_parameter` resource to use `ALTER <OBJECT_TYPE> <identifier> UNSET <PARAMETER>` instead of resetting the parameter to its default value.

Without this experiment, deleting the resource fetches the parameter's default value and explicitly sets it back, which is fragile and doesn't truly remove the object-level override.

When enabled, the parameter is properly unset, allowing the inherited value from the higher hierarchy level to take effect.

#### AUTHENTICATOR_EXPLICIT_ONLY
Removes implicit authenticator derivation from other provider configuration fields.

Without this experiment, the provider automatically sets the authenticator to `OAUTH` when the `token` or `token_accessor` field is configured, even if `authenticator` is not explicitly set. This implicit behavior can be confusing and will be removed in v3.

When enabled, the `authenticator` field must be set explicitly in the provider configuration or TOML profile. The `SNOWFLAKE` default (when no authenticator is configured anywhere) is preserved.

#### PROVIDER_CONFIGURATION_ACCOUNT_FALLBACK
Re-introduces the `account` field as a fallback for `organization_name` and `account_name` in both the provider configuration and TOML profiles.

When enabled, you can set `account` instead of setting `organization_name` and `account_name` separately. The field accepts both the `org-name` format (e.g. `"myorg-myaccount"`) and an account locator (e.g. `"xy12345"`). If both `organization_name` and `account_name` are set, they take precedence over `account`. The `SNOWFLAKE_ACCOUNT` environment variable is used as the `account` value only when this experiment is enabled.

Without this experiment, setting the `account` field in the provider configuration or in a TOML profile results in an error directing you to enable this experiment. A value coming from the `SNOWFLAKE_ACCOUNT` environment variable is ignored with a warning instead, because this experiment will be enabled by default in v3 and the variable will be taken into account from that version on.

#### WRITE_ONLY_ATTRIBUTES
Enables write-only attributes. Their values are never saved in the Terraform plan or state, so they can be set from an ephemeral resource. They require Terraform 1.11 or later.

Currently supported by: `rsa_public_key_wo` and `rsa_public_key_2_wo`, with their `rsa_public_key_wo_version` and `rsa_public_key_2_wo_version` version counters, on `snowflake_user`, `snowflake_service_user`, and `snowflake_legacy_service_user`.

Without this experiment, using a write-only attribute that is behind it results in an error.

#### FAILOVER_GROUP_READ_ONLY_AUTO_SWITCH
Lets the `snowflake_failover_group` resource change the membership of a failover group that stays in the read-only mode.

Snowflake rejects changes to `object_types`, `allowed_databases`, `allowed_external_volumes`, `allowed_shares` and `allowed_integration_types` while a failover group is read-only. Without this experiment, the plan fails when `read_only` stays `true` and one of these attributes changes.

When enabled, the plan passes. The provider leaves the read-only mode before the change and enters it again afterwards, in the same apply.

#### VIEW_CREATE_OR_ALTER
Changes how `snowflake_view` applies changes to `statement` and `column`. With this experiment, the provider alters the existing view with `CREATE OR ALTER VIEW` instead of recreating it with `CREATE OR REPLACE VIEW`.

The provider still uses `CREATE OR REPLACE VIEW` when `is_temporary` or `is_recursive` changes, when a column has a masking or projection policy, or when `data_metric_schedule` or `data_metric_function` is set. Reordering columns fails with this experiment, because `CREATE OR ALTER VIEW` does not support it.

Without this experiment, these changes recreate the view with `CREATE OR REPLACE VIEW`.


### Experiments enabled by default

The following experiments are enabled by default. They are the provider's current default behavior and are no longer preview features. You can opt out by listing them in `experimental_features_disabled`. They will be promoted (and the opt-out removed) in the listed versions.

To share feedback please reach out to us through your Snowflake account manager.

#### OBJECT_PARAMETER_PARSE_ON_SET
Changes how `snowflake_object_parameter` handles the `value` field for covered parameters.

With this experiment, covered parameters are parsed with the same rules as the typed SDK fields. A value that does not match the parameter fails in the provider. String values are quoted by the provider, so a configuration such as `DEFAULT_DDL_COLLATION = "en-ci-upper"` is stored as written. Identifier parameters stay a bare name in configuration. Numeric and boolean values need no quoting either way.

Covered today: account-level (`on_account = true`) parameters and Database, Schema, Warehouse, User, Task, Service, Hybrid Table, and Iceberg Table. A parameter or object type that is not covered yet keeps the previous behavior, including Function and Procedure, because this resource does not capture argument types. An enum value the catalog does not recognize is logged and also keeps the previous behavior. This experiment also decides if `snowflake_object_parameter` is forward-compatible: with the experiment enabled, the `value_type` field sends a parameter or an object type that is not covered yet, rendering `value` by that type. It is behind this experiment, because the rules for the value (the provider quotes it by the parameter type) follow the behavior of this experiment. Without the experiment, `value_type` is not used.

Without this experiment, `value` is sent as a raw SQL token for parameters set on objects, and account-level parameters use the v2.22.x legacy write path. You supply any quoting, and a value that does not match the parameter is not checked by the provider.

See the migration guide for a detailed view: https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/MIGRATION_GUIDE.md#new-feature-account_parameter_catalog_write_path-and-object_parameter_parse_on_set-enabled-by-default.

This experiment is enabled by default. Opt out by listing it in `experimental_features_disabled`.

It will be promoted in v2.25.0 or v2.26.0.

#### ACCOUNT_PARAMETER_CATALOG_WRITE_PATH
Changes how `snowflake_account_parameter` builds the SQL it sends for the `value` field of string-typed and identifier-typed parameters.

With this experiment, string-typed parameter values must not be manually wrapped in single quotes within `value`, because quoting is handled by the provider. Identifier-typed parameters (e.g. referencing a network policy by name) are sent as a quoted identifier, so `value` must match the name stored in Snowflake.

Without this experiment, the v2.22.x legacy write path is used: some string-typed values must be wrapped in single quotes manually, identifier-typed values are sent as a single-quoted string literal or as written, and the parameters that the legacy write path does not support (e.g. the parameters added in v2.22.0, like `DISABLE_UI_DOWNLOAD_BUTTON`) fail with an error.

This experiment also decides if `snowflake_account_parameter` is forward-compatible (new Snowflake parameters usable without a provider upgrade). With the experiment enabled, the `value_type` field sends a parameter that the provider does not support yet, rendering `value` by that type. It is behind this experiment, because the rules for the value (the provider quotes it by the parameter type) follow the behavior of this experiment. Without the experiment, `value_type` is not used. See the migration guide for a detailed, before/after view of the configuration changes: https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/MIGRATION_GUIDE.md#new-feature-account_parameter_catalog_write_path-and-object_parameter_parse_on_set-enabled-by-default.

This experiment is enabled by default. Opt out by listing it in `experimental_features_disabled`.

It will be promoted in v2.25.0 or v2.26.0.


### Promoted experiments

The following experiments are now default provider behavior.
Setting them in `experimental_features_enabled` or `experimental_features_disabled` will have no effect on the provider's behavior.
They will be removed from the allowed-value lists in the next major release of the provider.

- `WAREHOUSE_SHOW_IMPROVED_PERFORMANCE`
- `GRANTS_STRICT_PRIVILEGE_MANAGEMENT`
- `PARAMETERS_IGNORE_VALUE_CHANGES_IF_NOT_ON_OBJECT_LEVEL`
- `USER_ENABLE_DEFAULT_WORKLOAD_IDENTITY`
- `GRANTS_IMPORT_VALIDATION`
- `GRANTS_SAFE_DESTROY`
- `TAG_ASSOCIATION_SAFE_DESTROY`
- `GRANT_ACCOUNT_ROLE_SAFE_PUBLIC_ROLE`
- `INHERITED_GRANTS`
