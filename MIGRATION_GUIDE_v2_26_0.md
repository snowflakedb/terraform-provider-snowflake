# Migration guide: v2.25.x ➞ v2.26.0

This document describes the changes between v2.25.x and v2.26.0. For the general upgrade advice and the other versions, see the [migration guide](./MIGRATION_GUIDE.md).

## v2.25.x ➞ v2.26.0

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
