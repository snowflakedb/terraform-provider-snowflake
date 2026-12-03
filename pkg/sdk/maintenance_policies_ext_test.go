package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	id := maintenancePoliciesTestIdSchemaObjectIdentifier
	schedule := "USING CRON 0 2 * * SAT UTC"
	comment := "some comment"

	maintenancePoliciesTests.Create.
		withDefaultOpts(func() *CreateMaintenancePolicyOptions {
			return &CreateMaintenancePolicyOptions{
				name:     id,
				Schedule: schedule,
			}
		}).
		withExpectedSqlf(
			case_MaintenancePolicies_sql_Create_basic,
			"CREATE MAINTENANCE POLICY %s SCHEDULE = '%s'",
			id.FullyQualifiedName(), schedule,
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Create_all,
			func(opts *CreateMaintenancePolicyOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new(comment)
			},
			"CREATE MAINTENANCE POLICY IF NOT EXISTS %s SCHEDULE = '%s' COMMENT = '%s'",
			id.FullyQualifiedName(), schedule, comment,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreateMaintenancePolicyOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE MAINTENANCE POLICY %s SCHEDULE = '%s'",
			id.FullyQualifiedName(), schedule,
		)

	maintenancePoliciesTests.Alter.
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Alter_Set,
			func(opts *AlterMaintenancePolicyOptions) {
				opts.Set = &MaintenancePolicySet{
					Schedule: new(schedule),
					Comment:  new(comment),
				}
			},
			"ALTER MAINTENANCE POLICY %s SET SCHEDULE = '%s' COMMENT = '%s'",
			id.FullyQualifiedName(), schedule, comment,
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Alter_Unset,
			func(opts *AlterMaintenancePolicyOptions) {
				opts.Unset = &MaintenancePolicyUnset{Comment: new(true)}
			},
			"ALTER MAINTENANCE POLICY %s UNSET COMMENT",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_ifExists",
			func(opts *AlterMaintenancePolicyOptions) {
				opts.IfExists = new(true)
				opts.Set = &MaintenancePolicySet{Schedule: new(schedule)}
			},
			"ALTER MAINTENANCE POLICY IF EXISTS %s SET SCHEDULE = '%s'",
			id.FullyQualifiedName(), schedule,
		)

	maintenancePoliciesTests.Drop.
		withExpectedSqlf(
			case_MaintenancePolicies_sql_Drop_basic,
			"DROP MAINTENANCE POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Drop_all,
			func(opts *DropMaintenancePolicyOptions) { opts.IfExists = new(true) },
			"DROP MAINTENANCE POLICY IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	maintenancePoliciesTests.Show.
		withModifyAndExpectedErr(
			case_MaintenancePolicies_validation_Show_On_ValidateValue,
			func(opts *ShowMaintenancePolicyOptions) {
				opts.On = &OnWithApplication{Account: new(true), Application: NewAccountObjectIdentifier("my_app")}
			},
			errExactlyOneOf("OnWithApplication", "Account", "Application"),
		).
		withAdditionalValidationCase(
			"validation_Show_On_ValidateValue_noneSet",
			func(opts *ShowMaintenancePolicyOptions) { opts.On = &OnWithApplication{} },
			errExactlyOneOf("OnWithApplication", "Account", "Application"),
		).
		withExpectedSql(
			case_MaintenancePolicies_sql_Show_basic,
			"SHOW MAINTENANCE POLICIES",
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Show_all,
			func(opts *ShowMaintenancePolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &ExtendedIn{In: In{Account: new(true)}}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW MAINTENANCE POLICIES LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'abc' LIMIT 10",
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Show_Like,
			func(opts *ShowMaintenancePolicyOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW MAINTENANCE POLICIES LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Show_In,
			func(opts *ShowMaintenancePolicyOptions) { opts.In = &ExtendedIn{In: In{Account: new(true)}} },
			"SHOW MAINTENANCE POLICIES IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Show_StartsWith,
			func(opts *ShowMaintenancePolicyOptions) { opts.StartsWith = String("abc") },
			"SHOW MAINTENANCE POLICIES STARTS WITH 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Show_Limit,
			func(opts *ShowMaintenancePolicyOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW MAINTENANCE POLICIES LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowMaintenancePolicyOptions) {
				opts.In = &ExtendedIn{In: In{Database: id.DatabaseId()}}
			},
			"SHOW MAINTENANCE POLICIES IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowMaintenancePolicyOptions) {
				opts.In = &ExtendedIn{In: In{Schema: id.SchemaId()}}
			},
			"SHOW MAINTENANCE POLICIES IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Application",
			func(opts *ShowMaintenancePolicyOptions) {
				opts.In = &ExtendedIn{Application: id.DatabaseId()}
			},
			"SHOW MAINTENANCE POLICIES IN APPLICATION %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_ApplicationPackage",
			func(opts *ShowMaintenancePolicyOptions) {
				opts.In = &ExtendedIn{ApplicationPackage: id.DatabaseId()}
			},
			"SHOW MAINTENANCE POLICIES IN APPLICATION PACKAGE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_MaintenancePolicies_sql_Show_On,
			func(opts *ShowMaintenancePolicyOptions) { opts.On = &OnWithApplication{Account: new(true)} },
			"SHOW MAINTENANCE POLICIES ON ACCOUNT",
		).
		withAdditionalSqlCasef(
			"sql_Show_On_Application",
			func(opts *ShowMaintenancePolicyOptions) {
				opts.On = &OnWithApplication{Application: NewAccountObjectIdentifier("my_app")}
			},
			`SHOW MAINTENANCE POLICIES ON APPLICATION "my_app"`,
		).
		withAdditionalSqlCasef(
			"sql_Show_Like_On_StartsWith_Limit",
			func(opts *ShowMaintenancePolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.On = &OnWithApplication{Account: new(true)}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW MAINTENANCE POLICIES LIKE 'like-pattern' ON ACCOUNT STARTS WITH 'abc' LIMIT 10",
		)

	maintenancePoliciesTests.Describe.
		withExpectedSqlf(
			case_MaintenancePolicies_sql_Describe_basic,
			"DESCRIBE MAINTENANCE POLICY %s",
			id.FullyQualifiedName(),
		)
}

func Test_ParseMaintenancePolicyDescribed(t *testing.T) {
	t.Run("all properties", func(t *testing.T) {
		details, err := ParseMaintenancePolicyDescribed([]MaintenancePolicyProperty{
			{Property: "created_on", Value: "2026-12-02 03:16:13.517 -0800"},
			{Property: "name", Value: "P1"},
			{Property: "owner", Value: "ACCOUNTADMIN"},
			{Property: "owner_role_type", Value: "ROLE"},
			{Property: "comment", Value: "some comment"},
			{Property: "schedule", Value: "USING CRON 0 2 * * SAT UTC"},
		})

		require.NoError(t, err)
		assert.Equal(t, MaintenancePolicyDetails{
			CreatedOn:     "2026-12-02 03:16:13.517 -0800",
			Name:          "P1",
			Owner:         "ACCOUNTADMIN",
			OwnerRoleType: "ROLE",
			Comment:       "some comment",
			Schedule:      "USING CRON 0 2 * * SAT UTC",
		}, details)
	})

	t.Run("unknown property is skipped", func(t *testing.T) {
		details, err := ParseMaintenancePolicyDescribed([]MaintenancePolicyProperty{
			{Property: "new_property", Value: "value"},
			{Property: "schedule", Value: "USING CRON 0 2 * * SAT UTC"},
		})

		require.NoError(t, err)
		assert.Equal(t, "USING CRON 0 2 * * SAT UTC", details.Schedule)
	})
}
