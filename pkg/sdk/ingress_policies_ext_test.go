package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	id := ingressPoliciesTestIdSchemaObjectIdentifier
	policyDefinition := `conditions:
  - name: from_corp
    expression: $CLIENT_IP IN ('203.0.113.0/24')
actions:
  - type: allow request
    when_any:
      - name: from_corp`
	comment := "some comment"

	ingressPoliciesTests.Create.
		withDefaultOpts(func() *CreateIngressPolicyOptions {
			return &CreateIngressPolicyOptions{
				name:             id,
				PolicyDefinition: policyDefinition,
			}
		}).
		withExpectedSqlf(
			case_IngressPolicies_sql_Create_basic,
			"CREATE INGRESS POLICY %s AS $$%s$$",
			id.FullyQualifiedName(), policyDefinition,
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Create_all,
			func(opts *CreateIngressPolicyOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new(comment)
			},
			"CREATE INGRESS POLICY IF NOT EXISTS %s COMMENT = '%s' AS $$%s$$",
			id.FullyQualifiedName(), comment, policyDefinition,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreateIngressPolicyOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE INGRESS POLICY %s AS $$%s$$",
			id.FullyQualifiedName(), policyDefinition,
		)

	ingressPoliciesTests.Alter.
		withModify(
			case_IngressPolicies_validation_Alter_opts_ExactlyOneValueSet_MoreThanOneSet,
			func(opts *AlterIngressPolicyOptions) {
				opts.Set = &IngressPolicySet{Comment: new(comment)}
				opts.Unset = &IngressPolicyUnset{Comment: new(true)}
			},
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Alter_SetPolicyDefinition,
			func(opts *AlterIngressPolicyOptions) {
				opts.SetPolicyDefinition = &IngressPolicyAlterPolicyDefinition{
					PolicyDefinition: policyDefinition,
				}
			},
			"ALTER INGRESS POLICY %s AS $$%s$$",
			id.FullyQualifiedName(), policyDefinition,
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Alter_Set,
			func(opts *AlterIngressPolicyOptions) {
				opts.Set = &IngressPolicySet{Comment: new(comment)}
			},
			"ALTER INGRESS POLICY %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Alter_Unset,
			func(opts *AlterIngressPolicyOptions) {
				opts.Unset = &IngressPolicyUnset{Comment: new(true)}
			},
			"ALTER INGRESS POLICY %s UNSET COMMENT",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_ifExists",
			func(opts *AlterIngressPolicyOptions) {
				opts.IfExists = new(true)
				opts.Set = &IngressPolicySet{Comment: new(comment)}
			},
			"ALTER INGRESS POLICY IF EXISTS %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		)

	ingressPoliciesTests.Drop.
		withExpectedSqlf(
			case_IngressPolicies_sql_Drop_basic,
			"DROP INGRESS POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Drop_all,
			func(opts *DropIngressPolicyOptions) { opts.IfExists = new(true) },
			"DROP INGRESS POLICY IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	ingressPoliciesTests.Show.
		withExpectedSql(
			case_IngressPolicies_sql_Show_basic,
			"SHOW INGRESS POLICIES",
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Show_all,
			func(opts *ShowIngressPolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &In{Account: new(true)}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW INGRESS POLICIES LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'abc' LIMIT 10",
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Show_Like,
			func(opts *ShowIngressPolicyOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW INGRESS POLICIES LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Show_In,
			func(opts *ShowIngressPolicyOptions) { opts.In = &In{Account: new(true)} },
			"SHOW INGRESS POLICIES IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Show_StartsWith,
			func(opts *ShowIngressPolicyOptions) { opts.StartsWith = String("abc") },
			"SHOW INGRESS POLICIES STARTS WITH 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_IngressPolicies_sql_Show_Limit,
			func(opts *ShowIngressPolicyOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW INGRESS POLICIES LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowIngressPolicyOptions) { opts.In = &In{Database: id.DatabaseId()} },
			"SHOW INGRESS POLICIES IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowIngressPolicyOptions) { opts.In = &In{Schema: id.SchemaId()} },
			"SHOW INGRESS POLICIES IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		)

	ingressPoliciesTests.Describe.
		withExpectedSqlf(
			case_IngressPolicies_sql_Describe_basic,
			"DESCRIBE INGRESS POLICY %s",
			id.FullyQualifiedName(),
		)
}

func Test_ParseIngressPolicyDescribed(t *testing.T) {
	t.Run("all properties", func(t *testing.T) {
		details, err := ParseIngressPolicyDescribed([]IngressPolicyProperty{
			{Property: "NAME", Value: "POLICY"},
			{Property: "OWNER", Value: "ACCOUNTADMIN"},
			{Property: "COMMENT", Value: "comment"},
			{Property: "POLICY_DEFINITION", Value: " \nactions:\n  - type: allow request\n " + "\n"},
		})

		require.NoError(t, err)
		assert.Equal(t, IngressPolicyDetails{
			Name:    "POLICY",
			Owner:   "ACCOUNTADMIN",
			Comment: "comment",
			PolicyDefinition: `actions:
- type: allow request
`,
		}, details)
	})

	t.Run("unset comment and unknown property", func(t *testing.T) {
		details, err := ParseIngressPolicyDescribed([]IngressPolicyProperty{
			{Property: "COMMENT", Value: ""},
			{Property: "UNKNOWN", Value: "value"},
		})

		require.NoError(t, err)
		assert.Empty(t, details.Comment)
	})

	t.Run("invalid policy definition", func(t *testing.T) {
		_, err := ParseIngressPolicyDescribed([]IngressPolicyProperty{
			{Property: "POLICY_DEFINITION", Value: "conditions: [unclosed"},
		})

		require.ErrorContains(t, err, "parsing policy_definition")
	})
}
