package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	id := featurePoliciesTestIdSchemaObjectIdentifier
	renameTarget := randomSchemaObjectIdentifier()
	policyDefinition := "blocked_creation_rules:\n  - object_type: TABLE\n    block_when: \"$IS_TEMPORARY\""
	comment := "some comment"
	tag1 := NewAccountObjectIdentifier("tag1")
	tag2 := NewAccountObjectIdentifier("tag2")
	blockedTypes := []FeaturePolicyObjectTypeListItem{
		{Value: FeaturePolicyObjectTypeTasks},
		{Value: FeaturePolicyObjectTypeTables},
	}

	featurePoliciesTests.Create.
		withDefaultOpts(func() *CreateFeaturePolicyOptions {
			return &CreateFeaturePolicyOptions{
				name:                          id,
				BlockedObjectTypesForCreation: blockedTypes,
			}
		}).
		withExpectedSqlf(
			case_FeaturePolicies_sql_Create_basic,
			"CREATE FEATURE POLICY %s BLOCKED_OBJECT_TYPES_FOR_CREATION = ('TASKS', 'TABLES')",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Create_all,
			func(opts *CreateFeaturePolicyOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new(comment)
				opts.PolicyDefinition = &FeaturePolicyPolicyDefinition{PolicyDefinition: policyDefinition}
			},
			"CREATE FEATURE POLICY IF NOT EXISTS %s BLOCKED_OBJECT_TYPES_FOR_CREATION = ('TASKS', 'TABLES') COMMENT = '%s' AS $$ %s $$",
			id.FullyQualifiedName(), comment, policyDefinition,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreateFeaturePolicyOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE FEATURE POLICY %s BLOCKED_OBJECT_TYPES_FOR_CREATION = ('TASKS', 'TABLES')",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Create_policyDefinitionOnly",
			func(opts *CreateFeaturePolicyOptions) {
				opts.BlockedObjectTypesForCreation = nil
				opts.PolicyDefinition = &FeaturePolicyPolicyDefinition{PolicyDefinition: policyDefinition}
			},
			"CREATE FEATURE POLICY %s AS $$ %s $$",
			id.FullyQualifiedName(), policyDefinition,
		)

	featurePoliciesTests.Alter.
		withModify(
			case_FeaturePolicies_validation_Alter_opts_ExactlyOneValueSet_MoreThanOneSet,
			func(opts *AlterFeaturePolicyOptions) {
				opts.RenameTo = &renameTarget
				opts.Set = &FeaturePolicySet{Comment: new(comment)}
			},
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Alter_RenameTo,
			func(opts *AlterFeaturePolicyOptions) { opts.RenameTo = &renameTarget },
			"ALTER FEATURE POLICY %s RENAME TO %s",
			id.FullyQualifiedName(), renameTarget.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Alter_SetTags,
			func(opts *AlterFeaturePolicyOptions) {
				opts.SetTags = []TagAssociation{
					{Name: tag1, Value: "value1"},
					{Name: tag2, Value: "value2"},
				}
			},
			`ALTER FEATURE POLICY %s SET TAG "tag1" = 'value1', "tag2" = 'value2'`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Alter_UnsetTags,
			func(opts *AlterFeaturePolicyOptions) {
				opts.UnsetTags = []ObjectIdentifier{tag1, tag2}
			},
			`ALTER FEATURE POLICY %s UNSET TAG "tag1", "tag2"`,
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Alter_SetPolicyDefinition,
			func(opts *AlterFeaturePolicyOptions) {
				opts.SetPolicyDefinition = &FeaturePolicyAlterPolicyDefinition{
					PolicyDefinition: FeaturePolicyPolicyDefinition{PolicyDefinition: policyDefinition},
				}
			},
			"ALTER FEATURE POLICY %s AS $$ %s $$",
			id.FullyQualifiedName(), policyDefinition,
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Alter_Set,
			func(opts *AlterFeaturePolicyOptions) {
				opts.Set = &FeaturePolicySet{
					BlockedObjectTypesForCreation: blockedTypes,
					Comment:                       new(comment),
				}
			},
			"ALTER FEATURE POLICY %s SET BLOCKED_OBJECT_TYPES_FOR_CREATION = ('TASKS', 'TABLES') COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Alter_Unset,
			func(opts *AlterFeaturePolicyOptions) {
				opts.Unset = &FeaturePolicyUnset{
					BlockedObjectTypesForCreation: new(true),
					Comment:                       new(true),
					PolicyDefinition:              new(true),
				}
			},
			"ALTER FEATURE POLICY %s UNSET BLOCKED_OBJECT_TYPES_FOR_CREATION, COMMENT, POLICY_DEFINITION",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_ifExists",
			func(opts *AlterFeaturePolicyOptions) {
				opts.IfExists = new(true)
				opts.Set = &FeaturePolicySet{Comment: new(comment)}
			},
			"ALTER FEATURE POLICY IF EXISTS %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		)

	featurePoliciesTests.Drop.
		withExpectedSqlf(
			case_FeaturePolicies_sql_Drop_basic,
			"DROP FEATURE POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Drop_all,
			func(opts *DropFeaturePolicyOptions) { opts.IfExists = new(true) },
			"DROP FEATURE POLICY IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	featurePoliciesTests.Show.
		withExpectedSql(
			case_FeaturePolicies_sql_Show_basic,
			"SHOW FEATURE POLICIES",
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Show_all,
			func(opts *ShowFeaturePolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &ExtendedIn{In: In{Account: new(true)}}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW FEATURE POLICIES LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'abc' LIMIT 10",
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Show_Like,
			func(opts *ShowFeaturePolicyOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW FEATURE POLICIES LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Show_In,
			func(opts *ShowFeaturePolicyOptions) { opts.In = &ExtendedIn{In: In{Account: new(true)}} },
			"SHOW FEATURE POLICIES IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Show_StartsWith,
			func(opts *ShowFeaturePolicyOptions) { opts.StartsWith = String("abc") },
			"SHOW FEATURE POLICIES STARTS WITH 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_FeaturePolicies_sql_Show_Limit,
			func(opts *ShowFeaturePolicyOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW FEATURE POLICIES LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowFeaturePolicyOptions) {
				opts.In = &ExtendedIn{In: In{Database: id.DatabaseId()}}
			},
			"SHOW FEATURE POLICIES IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowFeaturePolicyOptions) {
				opts.In = &ExtendedIn{In: In{Schema: id.SchemaId()}}
			},
			"SHOW FEATURE POLICIES IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Application",
			func(opts *ShowFeaturePolicyOptions) {
				opts.In = &ExtendedIn{Application: NewAccountObjectIdentifier("app")}
			},
			`SHOW FEATURE POLICIES IN APPLICATION "app"`,
		)

	featurePoliciesTests.Describe.
		withExpectedSqlf(
			case_FeaturePolicies_sql_Describe_basic,
			"DESCRIBE FEATURE POLICY %s",
			id.FullyQualifiedName(),
		)
}

func Test_ParseFeaturePolicyDescribed(t *testing.T) {
	t.Run("all properties", func(t *testing.T) {
		details, err := ParseFeaturePolicyDescribed([]FeaturePolicyProperty{
			{Property: "created_on", Value: "2026-12-01 03:17:51.448 -0800"},
			{Property: "name", Value: "POLICY"},
			{Property: "owner", Value: "ACCOUNTADMIN"},
			{Property: "owner_role_type", Value: "ROLE"},
			{Property: "comment", Value: "comment"},
			{Property: "blocked_object_types_for_creation", Value: "AGENTS,TASKS,VIEWS"},
			{Property: "policy_definition", Value: " blocked_creation_rules: [] "},
		})

		require.NoError(t, err)
		assert.Equal(t, FeaturePolicyDetails{
			CreatedOn:     "2026-12-01 03:17:51.448 -0800",
			Name:          "POLICY",
			Owner:         "ACCOUNTADMIN",
			OwnerRoleType: "ROLE",
			Comment:       "comment",
			BlockedObjectTypesForCreation: []FeaturePolicyObjectType{
				FeaturePolicyObjectTypeAgents,
				FeaturePolicyObjectTypeTasks,
				FeaturePolicyObjectTypeViews,
			},
			PolicyDefinition: "blocked_creation_rules: []\n",
		}, details)
	})

	t.Run("invalid policy definition", func(t *testing.T) {
		_, err := ParseFeaturePolicyDescribed([]FeaturePolicyProperty{
			{Property: "policy_definition", Value: "conditions: [unclosed"},
		})

		require.ErrorContains(t, err, "parsing policy_definition")
	})

	t.Run("empty blocked object types and unknown property", func(t *testing.T) {
		details, err := ParseFeaturePolicyDescribed([]FeaturePolicyProperty{
			{Property: "blocked_object_types_for_creation", Value: ""},
			{Property: "unknown", Value: "value"},
		})

		require.NoError(t, err)
		assert.Empty(t, details.BlockedObjectTypesForCreation)
	})

	t.Run("invalid blocked object type", func(t *testing.T) {
		_, err := ParseFeaturePolicyDescribed([]FeaturePolicyProperty{
			{Property: "blocked_object_types_for_creation", Value: "TASKS,FOO"},
		})

		require.ErrorContains(t, err, "parsing blocked_object_types_for_creation")
	})
}

func Test_NormalizeFeaturePolicyDefinition(t *testing.T) {
	const definition = "conditions:\n  - name: is_temp\n    expression: \"$IS_TEMPORARY\"\nblocked_creation_rules:\n  - object_type: TASK\n    block_when_any: [is_temp]"
	want, err := NormalizeFeaturePolicyDefinition(definition)
	require.NoError(t, err)
	require.NotEmpty(t, want)

	t.Run("equivalent definitions", func(t *testing.T) {
		for name, other := range map[string]string{
			"outer whitespace":  " " + definition + "\n ",
			"indentation width": "conditions:\n    - name: is_temp\n      expression: \"$IS_TEMPORARY\"\nblocked_creation_rules:\n    - object_type: TASK\n      block_when_any: [is_temp]",
			"key order":         "blocked_creation_rules:\n  - object_type: TASK\n    block_when_any: [is_temp]\nconditions:\n  - name: is_temp\n    expression: \"$IS_TEMPORARY\"",
			"flow versus block": "conditions:\n  - name: is_temp\n    expression: \"$IS_TEMPORARY\"\nblocked_creation_rules:\n  - object_type: TASK\n    block_when_any:\n      - is_temp",
			"comments":          "# a comment\n" + definition + "\n# another comment",
			"quoting":           "conditions:\n  - name: 'is_temp'\n    expression: \"$IS_TEMPORARY\"\nblocked_creation_rules:\n  - object_type: TASK\n    block_when_any: [is_temp]",
		} {
			t.Run(name, func(t *testing.T) {
				got, err := NormalizeFeaturePolicyDefinition(other)
				require.NoError(t, err)
				require.Equal(t, want, got)
			})
		}
	})

	t.Run("different definitions", func(t *testing.T) {
		for name, other := range map[string]string{
			"different value":      "conditions:\n  - name: is_temp\n    expression: \"$IS_TEMPORARY\"\nblocked_creation_rules:\n  - object_type: TABLE\n    block_when_any: [is_temp]",
			"different case":       "conditions:\n  - name: is_temp\n    expression: \"$is_temporary\"\nblocked_creation_rules:\n  - object_type: TASK\n    block_when_any: [is_temp]",
			"different list items": "conditions:\n  - name: is_temp\n    expression: \"$IS_TEMPORARY\"\nblocked_creation_rules:\n  - object_type: TASK\n    block_when_any: [is_temp, other]",
			"missing key":          "blocked_creation_rules:\n  - object_type: TASK\n    block_when_any: [is_temp]",
		} {
			t.Run(name, func(t *testing.T) {
				got, err := NormalizeFeaturePolicyDefinition(other)
				require.NoError(t, err)
				require.NotEqual(t, want, got)
			})
		}
	})

	t.Run("empty and comment only definitions", func(t *testing.T) {
		for _, empty := range []string{"", "  \n\t ", "# only a comment"} {
			got, err := NormalizeFeaturePolicyDefinition(empty)
			require.NoError(t, err)
			require.Empty(t, got)
		}
	})

	t.Run("invalid definitions return an error", func(t *testing.T) {
		for _, invalid := range []string{"{broken", "conditions: [unclosed", "- a\n- b"} {
			_, err := NormalizeFeaturePolicyDefinition(invalid)
			require.Error(t, err, invalid)
		}
	})
}
