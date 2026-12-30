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


