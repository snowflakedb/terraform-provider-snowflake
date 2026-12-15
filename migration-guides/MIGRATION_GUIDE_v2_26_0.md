# Migration guide: v2.25.x ➞ v2.26.0

This document describes the changes between v2.25.x and v2.26.0. For the general upgrade advice and the other versions, see the [migration guide](../MIGRATION_GUIDE.md).

## v2.25.x ➞ v2.26.0

### *(new feature)* Organization listing resource

We have added a new preview resource, [`snowflake_organization_listing`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/organization_listing), for managing [organization listings](https://docs.snowflake.com/en/sql-reference/sql/create-organization-listing) ([#4805](https://github.com/snowflakedb/terraform-provider-snowflake/issues/4805)). It has the same fields as `snowflake_listing`, except `comment`, which Snowflake does not allow to be changed on an organization listing. The manifest can be given inline or from a stage, and the listing can be attached to a share or an application package.

Until now, the only way to create an organization listing was a `snowflake_execute` workaround ([#3982](https://github.com/snowflakedb/terraform-provider-snowflake/issues/3982)). The resource replaces it. There is no dedicated data source, because Snowflake has no dedicated `SHOW` command for organization listings. The `snowflake_listings` data source returns them too, and the `distribution` field of its `show_output` is `ORGANIZATION` for them.

This feature will be marked as stable in future releases. Breaking changes are expected, even without bumping the major version. To use it, add the following value to the `preview_features_enabled` field in the provider configuration:

- `snowflake_organization_listing_resource` for `snowflake_organization_listing`.

The resource supports the [import modes](../MIGRATION_GUIDE.md#new-feature-opt-in-experiment-permissive-import-mode). The manifest is not read from Snowflake on import, because `DESCRIBE LISTING` returns only the manifest YAML and the provider cannot tell whether it came from a string or from a stage. Because of that, the first plan after an import always updates the resource to set the manifest, in both modes, and changes to the manifest are not detected as drift.

No changes are required for existing configurations unless you want to adopt this preview feature with Terraform.

### *(improvement)* `VECTOR` arguments and argument names with spaces in function and procedure resources

The function resources and the procedure resources now support arguments with a [`VECTOR`](https://docs.snowflake.com/en/sql-reference/data-types-vector) type, for example `VECTOR(FLOAT, 768)`, and argument names containing spaces. Previously, the provider created such a function or procedure but failed to read its signature back from [`DESCRIBE FUNCTION`](https://docs.snowflake.com/en/sql-reference/sql/desc-function) or [`DESCRIBE PROCEDURE`](https://docs.snowflake.com/en/sql-reference/sql/desc-procedure), so the read after create, and every later refresh or import, failed with a `could not parse signature` error.

Argument names containing commas or parentheses are still not supported.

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
