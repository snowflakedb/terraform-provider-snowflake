package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	id := dataMovementPoliciesTestIdSchemaObjectIdentifier
	renameTarget := randomSchemaObjectIdentifier()
	enforceRule1 := randomSchemaObjectIdentifier()
	enforceRule2 := randomSchemaObjectIdentifier()
	alertRule := randomSchemaObjectIdentifier()
	comment := "some comment"

	dataMovementPoliciesTests.Create.
		withExpectedSqlf(
			case_DataMovementPolicies_sql_Create_basic,
			"CREATE DATA MOVEMENT POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Create_all,
			func(opts *CreateDataMovementPolicyOptions) {
				opts.IfNotExists = new(true)
				opts.EnforceRules = []SchemaObjectIdentifier{enforceRule1, enforceRule2}
				opts.AlertRules = []SchemaObjectIdentifier{alertRule}
				opts.Comment = new(comment)
			},
			"CREATE DATA MOVEMENT POLICY IF NOT EXISTS %s ENFORCE_RULES = (%s, %s) ALERT_RULES = (%s) COMMENT = '%s'",
			id.FullyQualifiedName(), enforceRule1.FullyQualifiedName(), enforceRule2.FullyQualifiedName(), alertRule.FullyQualifiedName(), comment,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreateDataMovementPolicyOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE DATA MOVEMENT POLICY %s",
			id.FullyQualifiedName(),
		)

	dataMovementPoliciesTests.Alter.
		withModify(
			case_DataMovementPolicies_validation_Alter_opts_ExactlyOneValueSet_MoreThanOneSet,
			func(opts *AlterDataMovementPolicyOptions) {
				opts.RenameTo = &renameTarget
				opts.Set = &DataMovementPolicySet{Comment: new(comment)}
			},
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Alter_RenameTo,
			func(opts *AlterDataMovementPolicyOptions) { opts.RenameTo = &renameTarget },
			"ALTER DATA MOVEMENT POLICY %s RENAME TO %s",
			id.FullyQualifiedName(), renameTarget.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Alter_Set,
			func(opts *AlterDataMovementPolicyOptions) {
				opts.Set = &DataMovementPolicySet{
					EnforceRules: []SchemaObjectIdentifier{enforceRule1, enforceRule2},
					AlertRules:   []SchemaObjectIdentifier{alertRule},
					Comment:      new(comment),
				}
			},
			"ALTER DATA MOVEMENT POLICY %s SET ENFORCE_RULES = (%s, %s) ALERT_RULES = (%s) COMMENT = '%s'",
			id.FullyQualifiedName(), enforceRule1.FullyQualifiedName(), enforceRule2.FullyQualifiedName(), alertRule.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Alter_Add,
			func(opts *AlterDataMovementPolicyOptions) {
				opts.Add = &DataMovementPolicyAdd{
					EnforceRules: []SchemaObjectIdentifier{enforceRule1, enforceRule2},
					AlertRules:   []SchemaObjectIdentifier{alertRule},
				}
			},
			"ALTER DATA MOVEMENT POLICY %s ADD ENFORCE_RULES = (%s, %s) ALERT_RULES = (%s)",
			id.FullyQualifiedName(), enforceRule1.FullyQualifiedName(), enforceRule2.FullyQualifiedName(), alertRule.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Alter_Remove,
			func(opts *AlterDataMovementPolicyOptions) {
				opts.Remove = &DataMovementPolicyRemove{
					EnforceRules: []SchemaObjectIdentifier{enforceRule1, enforceRule2},
					AlertRules:   []SchemaObjectIdentifier{alertRule},
				}
			},
			"ALTER DATA MOVEMENT POLICY %s REMOVE ENFORCE_RULES = (%s, %s) ALERT_RULES = (%s)",
			id.FullyQualifiedName(), enforceRule1.FullyQualifiedName(), enforceRule2.FullyQualifiedName(), alertRule.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Alter_Unset,
			func(opts *AlterDataMovementPolicyOptions) {
				opts.Unset = &DataMovementPolicyUnset{
					EnforceRules: new(true),
					AlertRules:   new(true),
					Comment:      new(true),
				}
			},
			"ALTER DATA MOVEMENT POLICY %s UNSET ENFORCE_RULES, ALERT_RULES, COMMENT",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_ifExists",
			func(opts *AlterDataMovementPolicyOptions) {
				opts.IfExists = new(true)
				opts.Set = &DataMovementPolicySet{Comment: new(comment)}
			},
			"ALTER DATA MOVEMENT POLICY IF EXISTS %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		)

	dataMovementPoliciesTests.Drop.
		withExpectedSqlf(
			case_DataMovementPolicies_sql_Drop_basic,
			"DROP DATA MOVEMENT POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Drop_all,
			func(opts *DropDataMovementPolicyOptions) { opts.IfExists = new(true) },
			"DROP DATA MOVEMENT POLICY IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	dataMovementPoliciesTests.Show.
		withExpectedSql(
			case_DataMovementPolicies_sql_Show_basic,
			"SHOW DATA MOVEMENT POLICIES",
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Show_all,
			func(opts *ShowDataMovementPolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &In{Account: new(true)}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10), From: String("abc")}
			},
			"SHOW DATA MOVEMENT POLICIES LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'abc' LIMIT 10 FROM 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Show_Like,
			func(opts *ShowDataMovementPolicyOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW DATA MOVEMENT POLICIES LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Show_In,
			func(opts *ShowDataMovementPolicyOptions) { opts.In = &In{Account: new(true)} },
			"SHOW DATA MOVEMENT POLICIES IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Show_StartsWith,
			func(opts *ShowDataMovementPolicyOptions) { opts.StartsWith = String("abc") },
			"SHOW DATA MOVEMENT POLICIES STARTS WITH 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_DataMovementPolicies_sql_Show_Limit,
			func(opts *ShowDataMovementPolicyOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW DATA MOVEMENT POLICIES LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowDataMovementPolicyOptions) { opts.In = &In{Database: id.DatabaseId()} },
			"SHOW DATA MOVEMENT POLICIES IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowDataMovementPolicyOptions) { opts.In = &In{Schema: id.SchemaId()} },
			"SHOW DATA MOVEMENT POLICIES IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		)

	dataMovementPoliciesTests.Describe.
		withExpectedSqlf(
			case_DataMovementPolicies_sql_Describe_basic,
			"DESCRIBE DATA MOVEMENT POLICY %s",
			id.FullyQualifiedName(),
		)
}

func Test_ParseDataMovementPolicyDescribed(t *testing.T) {
	t.Run("all properties", func(t *testing.T) {
		details, err := ParseDataMovementPolicyDescribed([]DataMovementPolicyProperty{
			{Name: "ENFORCE_RULES", Value: "R_EXT, R_AGENT"},
			{Name: "ALERT_RULES", Value: "R_FETCH"},
			{Name: "COMMENT", Value: "some comment"},
		})

		require.NoError(t, err)
		assert.Equal(t, []string{"R_EXT", "R_AGENT"}, details.EnforceRules)
		assert.Equal(t, []string{"R_FETCH"}, details.AlertRules)
		assert.Equal(t, "some comment", details.Comment)
	})

	t.Run("no rows", func(t *testing.T) {
		details, err := ParseDataMovementPolicyDescribed([]DataMovementPolicyProperty{})

		require.NoError(t, err)
		assert.Empty(t, details.EnforceRules)
		assert.Empty(t, details.AlertRules)
		assert.Empty(t, details.Comment)
	})

	t.Run("unknown property is skipped", func(t *testing.T) {
		details, err := ParseDataMovementPolicyDescribed([]DataMovementPolicyProperty{
			{Name: "NEW_PROPERTY", Value: "value"},
			{Name: "COMMENT", Value: "some comment"},
		})

		require.NoError(t, err)
		assert.Equal(t, "some comment", details.Comment)
	})
}
