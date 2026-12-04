---
page_title: "Trust Center Findings"
subcategory: ""
description: |-

---

# Trust Center findings

Snowflake's [Trust Center](https://docs.snowflake.com/en/user-guide/trust-center/overview) reports client applications that connect to your account with driver versions that are unsupported, nearing the end of support, or affected by known vulnerabilities (CVEs).
The provider connects to Snowflake through the [Go Snowflake driver](https://github.com/snowflakedb/gosnowflake), so an outdated provider version can show up in the Trust Center.
This guide explains how to read such a finding and what to do about it.

-> **Note** This guide is an explanation with examples, not a list of provider versions and the driver versions they use. The Trust Center is owned by Snowflake, so check the [official documentation](https://docs.snowflake.com/en/user-guide/trust-center/overview) for the up-to-date behavior.

## How to read a finding

The Trust Center has a free scanner, enabled by default, that checks the client versions used by sessions in your account (it is a part of the Security Essentials package). It runs periodically, and its findings are available in the Trust Center in Snowsight. Account administrators with verified email addresses are also notified by email.

The findings are named after the client, the client version, and the application that opened the session: `<client>-<client version>-<application>`.
The provider sets the application to `terraform-provider-snowflake` and uses the Go driver, so the findings for the provider look like this:

```text
Go-2.1.0-terraform-provider-snowflake
```

It means that a session opened by the provider used the Go driver in version `2.1.0`, and that this driver version is flagged (for example, because of a known CVE).

~> **Note** The finding names the version of the **Go driver**, not the version of the provider, and it recommends upgrading the driver. You cannot upgrade the driver directly. The driver version is fixed by the provider release you use.
Sessions opened by provider versions older than `v0.45.0` do not set the application, so they are reported as a plain `Go` client and cannot be attributed to the provider. The recommended action is the same.

## What to do

Upgrade the provider to the latest release. Every provider release contains the latest driver available at that time, and the driver upgrades and the fixes they bring are called out in the provider release notes.
Read the [migration guide](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/MIGRATION_GUIDE.md) for the versions between yours and the target one, and upgrade the versions one by one. See also the [FAQ](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/FAQ.md#how-to-migrate-from-version-x-to-y).

If you want to know the exact driver version used by a given provider release, check the `github.com/snowflakedb/gosnowflake/v2` entry in the `go.mod` file of the corresponding release tag in the [provider repository](https://github.com/snowflakedb/terraform-provider-snowflake).
Details on which client versions are supported and recommended are available in the Snowflake [client versions and support policy](https://docs.snowflake.com/en/release-notes/requirements).

## Not receiving the notifications

The emails are sent only to the verified addresses. To receive them, verify the email address in Snowsight (user menu, **Settings**, **My profile**), or configure custom recipients for the Security Essentials scanner package in the Trust Center. Keep in mind that an organization-level or account-level security contact, if configured, receives the emails instead of the account administrators.
You can always check the findings directly in the Trust Center in Snowsight, regardless of the email notifications.

## Restricting old versions with an authentication policy

Apart from upgrading, you can block logins from old Go driver versions in your account with an [authentication policy](https://docs.snowflake.com/en/user-guide/authentication-policies) that sets the minimum allowed version of the `GO_DRIVER` client type (the `CLIENT_POLICY` parameter, see the [CREATE AUTHENTICATION POLICY](https://docs.snowflake.com/en/sql-reference/sql/create-authentication-policy) documentation).
With the provider, use the [`snowflake_authentication_policy`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/authentication_policy) resource:

```terraform
resource "snowflake_authentication_policy" "minimum_go_driver_version" {
  database     = "database_name"
  schema       = "schema_name"
  name         = "minimum_go_driver_version"
  client_types = ["ALL"]

  client_policy {
    client_type     = "GO_DRIVER"
    minimum_version = "2.3.0" # example value, pick the version recommended in your Trust Center finding
  }
}
```

The policy takes effect after it is assigned to the account or to a user, for example with [`snowflake_account_authentication_policy_attachment`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/account_authentication_policy_attachment) or [`snowflake_user_authentication_policy_attachment`](https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/resources/user_authentication_policy_attachment).

Keep the following in mind:
- The restriction applies to the **Go driver version**, not to the provider version. There is no Terraform or provider client type, so a policy cannot target provider versions. It also covers every other tool in your account that uses the Go driver.
- Provider releases that use a driver older than `minimum_version` can no longer connect. Upgrade the provider first, and consider assigning the policy to a single user before applying it to the whole account, so you do not lock yourself out.
- An account can have only one authentication policy assigned, so if you already use an account-level policy, add the `client_policy` block to it instead of creating another one. Read more about removing and replacing policies in the [unassigning policies](./unassigning_policies) guide.
- As documented by Snowflake, client-based restrictions are a best-effort method, and should not be used as the sole control that establishes a security boundary.
