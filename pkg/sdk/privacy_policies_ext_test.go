package sdk

func init() {
	id := privacyPoliciesTestIdSchemaObjectIdentifier
	renameTarget := randomSchemaObjectIdentifier()
	body := "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"
	comment := "some comment"

	privacyPoliciesTests.Create.
		withDefaultOpts(func() *CreatePrivacyPolicyOptions {
			return &CreatePrivacyPolicyOptions{
				name: id,
				Body: body,
			}
		}).
		withExpectedSqlf(
			case_PrivacyPolicies_sql_Create_basic,
			"CREATE PRIVACY POLICY %s AS () RETURNS PRIVACY_BUDGET -> %s",
			id.FullyQualifiedName(), body,
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Create_all,
			func(opts *CreatePrivacyPolicyOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new(comment)
			},
			"CREATE PRIVACY POLICY IF NOT EXISTS %s AS () RETURNS PRIVACY_BUDGET -> %s COMMENT = '%s'",
			id.FullyQualifiedName(), body, comment,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreatePrivacyPolicyOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE PRIVACY POLICY %s AS () RETURNS PRIVACY_BUDGET -> %s",
			id.FullyQualifiedName(), body,
		)

	privacyPoliciesTests.Alter.
		withModify(
			case_PrivacyPolicies_validation_Alter_opts_ExactlyOneValueSet_MoreThanOneSet,
			func(opts *AlterPrivacyPolicyOptions) {
				opts.RenameTo = &renameTarget
				opts.Set = &PrivacyPolicySet{SetBody: new(body)}
			},
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Alter_RenameTo,
			func(opts *AlterPrivacyPolicyOptions) { opts.RenameTo = &renameTarget },
			"ALTER PRIVACY POLICY %s RENAME TO %s",
			id.FullyQualifiedName(), renameTarget.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Alter_Set,
			func(opts *AlterPrivacyPolicyOptions) {
				opts.Set = &PrivacyPolicySet{Comment: new(comment)}
			},
			"ALTER PRIVACY POLICY %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Alter_Unset,
			func(opts *AlterPrivacyPolicyOptions) {
				opts.Unset = &PrivacyPolicyUnset{Comment: new(true)}
			},
			"ALTER PRIVACY POLICY %s UNSET COMMENT",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_setBody",
			func(opts *AlterPrivacyPolicyOptions) {
				opts.Set = &PrivacyPolicySet{SetBody: new(body)}
			},
			"ALTER PRIVACY POLICY %s SET BODY -> %s",
			id.FullyQualifiedName(), body,
		).
		withAdditionalSqlCasef(
			"sql_Alter_ifExists",
			func(opts *AlterPrivacyPolicyOptions) {
				opts.IfExists = new(true)
				opts.Set = &PrivacyPolicySet{SetBody: new(body)}
			},
			"ALTER PRIVACY POLICY IF EXISTS %s SET BODY -> %s",
			id.FullyQualifiedName(), body,
		)

	privacyPoliciesTests.Drop.
		withExpectedSqlf(
			case_PrivacyPolicies_sql_Drop_basic,
			"DROP PRIVACY POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Drop_all,
			func(opts *DropPrivacyPolicyOptions) { opts.IfExists = new(true) },
			"DROP PRIVACY POLICY IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	privacyPoliciesTests.Show.
		withExpectedSql(
			case_PrivacyPolicies_sql_Show_basic,
			"SHOW PRIVACY POLICIES",
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Show_all,
			func(opts *ShowPrivacyPolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &ExtendedIn{In: In{Account: new(true)}}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW PRIVACY POLICIES LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'abc' LIMIT 10",
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Show_Like,
			func(opts *ShowPrivacyPolicyOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW PRIVACY POLICIES LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Show_In,
			func(opts *ShowPrivacyPolicyOptions) { opts.In = &ExtendedIn{In: In{Account: new(true)}} },
			"SHOW PRIVACY POLICIES IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Show_StartsWith,
			func(opts *ShowPrivacyPolicyOptions) { opts.StartsWith = String("abc") },
			"SHOW PRIVACY POLICIES STARTS WITH 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_PrivacyPolicies_sql_Show_Limit,
			func(opts *ShowPrivacyPolicyOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW PRIVACY POLICIES LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowPrivacyPolicyOptions) {
				opts.In = &ExtendedIn{In: In{Database: id.DatabaseId()}}
			},
			"SHOW PRIVACY POLICIES IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowPrivacyPolicyOptions) {
				opts.In = &ExtendedIn{In: In{Schema: id.SchemaId()}}
			},
			"SHOW PRIVACY POLICIES IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Application",
			func(opts *ShowPrivacyPolicyOptions) {
				opts.In = &ExtendedIn{Application: id.DatabaseId()}
			},
			"SHOW PRIVACY POLICIES IN APPLICATION %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_ApplicationPackage",
			func(opts *ShowPrivacyPolicyOptions) {
				opts.In = &ExtendedIn{ApplicationPackage: id.DatabaseId()}
			},
			"SHOW PRIVACY POLICIES IN APPLICATION PACKAGE %s",
			id.DatabaseId().FullyQualifiedName(),
		)

	privacyPoliciesTests.Describe.
		withExpectedSqlf(
			case_PrivacyPolicies_sql_Describe_basic,
			"DESCRIBE PRIVACY POLICY %s",
			id.FullyQualifiedName(),
		)
}
