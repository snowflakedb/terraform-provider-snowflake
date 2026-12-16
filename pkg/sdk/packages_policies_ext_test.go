package sdk

func init() {
	id := packagesPoliciesTestIdSchemaObjectIdentifier
	renameTarget := randomSchemaObjectIdentifier()
	comment := "some comment"

	packagesPoliciesTests.Create.
		withExpectedSqlf(
			case_PackagesPolicies_sql_Create_basic,
			"CREATE PACKAGES POLICY %s LANGUAGE PYTHON",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Create_all,
			func(opts *CreatePackagesPolicyOptions) {
				opts.IfNotExists = new(true)
				opts.Allowlist = []StringListItemWrapper{{Value: "numpy"}, {Value: "pandas==1.2.3"}}
				opts.Blocklist = []StringListItemWrapper{{Value: "numpy==1.2.3"}}
				opts.AdditionalCreationBlocklist = []StringListItemWrapper{{Value: "bad_package"}}
				opts.Comment = new(comment)
			},
			"CREATE PACKAGES POLICY IF NOT EXISTS %s LANGUAGE PYTHON ALLOWLIST = ('numpy', 'pandas==1.2.3') BLOCKLIST = ('numpy==1.2.3') ADDITIONAL_CREATION_BLOCKLIST = ('bad_package') COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreatePackagesPolicyOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE PACKAGES POLICY %s LANGUAGE PYTHON",
			id.FullyQualifiedName(),
		)

	packagesPoliciesTests.Alter.
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Alter_RenameTo,
			func(opts *AlterPackagesPolicyOptions) { opts.RenameTo = &renameTarget },
			"ALTER PACKAGES POLICY %s RENAME TO %s",
			id.FullyQualifiedName(), renameTarget.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Alter_Set,
			func(opts *AlterPackagesPolicyOptions) {
				opts.Set = &PackagesPolicySet{
					Allowlist:                   []StringListItemWrapper{{Value: "numpy"}},
					Blocklist:                   []StringListItemWrapper{{Value: "pandas"}, {Value: "scipy"}},
					AdditionalCreationBlocklist: []StringListItemWrapper{{Value: "bad_package"}},
					Comment:                     new(comment),
				}
			},
			"ALTER PACKAGES POLICY %s SET ALLOWLIST = ('numpy') BLOCKLIST = ('pandas', 'scipy') ADDITIONAL_CREATION_BLOCKLIST = ('bad_package') COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Alter_Unset,
			func(opts *AlterPackagesPolicyOptions) {
				opts.Unset = &PackagesPolicyUnset{
					Allowlist:                   new(true),
					Blocklist:                   new(true),
					AdditionalCreationBlocklist: new(true),
					Comment:                     new(true),
				}
			},
			"ALTER PACKAGES POLICY %s UNSET ALLOWLIST, BLOCKLIST, ADDITIONAL_CREATION_BLOCKLIST, COMMENT",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_ifExists",
			func(opts *AlterPackagesPolicyOptions) {
				opts.IfExists = new(true)
				opts.Set = &PackagesPolicySet{Comment: new(comment)}
			},
			"ALTER PACKAGES POLICY IF EXISTS %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		)

	packagesPoliciesTests.Drop.
		withExpectedSqlf(
			case_PackagesPolicies_sql_Drop_basic,
			"DROP PACKAGES POLICY %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Drop_all,
			func(opts *DropPackagesPolicyOptions) { opts.IfExists = new(true) },
			"DROP PACKAGES POLICY IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	packagesPoliciesTests.Show.
		withExpectedSql(
			case_PackagesPolicies_sql_Show_basic,
			"SHOW PACKAGES POLICIES",
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Show_all,
			func(opts *ShowPackagesPolicyOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &In{Account: new(true)}
				opts.StartsWith = String("abc")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW PACKAGES POLICIES LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'abc' LIMIT 10",
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Show_Like,
			func(opts *ShowPackagesPolicyOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW PACKAGES POLICIES LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Show_In,
			func(opts *ShowPackagesPolicyOptions) { opts.In = &In{Account: new(true)} },
			"SHOW PACKAGES POLICIES IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Show_StartsWith,
			func(opts *ShowPackagesPolicyOptions) { opts.StartsWith = String("abc") },
			"SHOW PACKAGES POLICIES STARTS WITH 'abc'",
		).
		withModifyAndExpectedSqlf(
			case_PackagesPolicies_sql_Show_Limit,
			func(opts *ShowPackagesPolicyOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW PACKAGES POLICIES LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowPackagesPolicyOptions) {
				opts.In = &In{Database: id.DatabaseId()}
			},
			"SHOW PACKAGES POLICIES IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowPackagesPolicyOptions) {
				opts.In = &In{Schema: id.SchemaId()}
			},
			"SHOW PACKAGES POLICIES IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		)

	packagesPoliciesTests.Describe.
		withExpectedSqlf(
			case_PackagesPolicies_sql_Describe_basic,
			"DESCRIBE PACKAGES POLICY %s",
			id.FullyQualifiedName(),
		)
}
