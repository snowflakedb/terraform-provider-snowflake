package sdk

import "testing"

func init() {
	id := dcmProjectsTestIdSchemaObjectIdentifier
	comment := "some comment"
	renameTarget := randomSchemaObjectIdentifier()

	dcmProjectsTests.Create.
		withExpectedSqlf(
			case_DcmProjects_sql_Create_basic,
			"CREATE DCM PROJECT %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Create_all,
			func(opts *CreateDcmProjectOptions) {
				opts.IfNotExists = new(true)
				opts.Comment = new(comment)
				opts.LogLevel = new(LogLevelDebug)
			},
			"CREATE DCM PROJECT IF NOT EXISTS %s COMMENT = '%s' LOG_LEVEL = 'DEBUG'",
			id.FullyQualifiedName(), comment,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreateDcmProjectOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE DCM PROJECT %s",
			id.FullyQualifiedName(),
		)

	dcmProjectsTests.Alter.
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Alter_RenameTo,
			func(opts *AlterDcmProjectOptions) { opts.RenameTo = &renameTarget },
			"ALTER DCM PROJECT %s RENAME TO %s",
			id.FullyQualifiedName(), renameTarget.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Alter_Set,
			func(opts *AlterDcmProjectOptions) {
				opts.IfExists = new(true)
				opts.Set = &DcmProjectSet{
					Comment:  new(comment),
					LogLevel: new(LogLevelDebug),
				}
			},
			"ALTER DCM PROJECT IF EXISTS %s SET COMMENT = '%s' LOG_LEVEL = 'DEBUG'",
			id.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Alter_Unset,
			func(opts *AlterDcmProjectOptions) {
				opts.IfExists = new(true)
				opts.Unset = &DcmProjectUnset{
					Comment:  new(true),
					LogLevel: new(true),
				}
			},
			"ALTER DCM PROJECT IF EXISTS %s UNSET COMMENT, LOG_LEVEL",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_logLevel",
			func(opts *AlterDcmProjectOptions) { opts.Set = &DcmProjectSet{LogLevel: new(LogLevelTrace)} },
			"ALTER DCM PROJECT %s SET LOG_LEVEL = 'TRACE'",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_Unset_logLevel",
			func(opts *AlterDcmProjectOptions) { opts.Unset = &DcmProjectUnset{LogLevel: new(true)} },
			"ALTER DCM PROJECT %s UNSET LOG_LEVEL",
			id.FullyQualifiedName(),
		)

	dcmProjectsTests.Drop.
		withExpectedSqlf(
			case_DcmProjects_sql_Drop_basic,
			"DROP DCM PROJECT %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Drop_all,
			func(opts *DropDcmProjectOptions) { opts.IfExists = new(true) },
			"DROP DCM PROJECT IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	dcmProjectsTests.Describe.
		withExpectedSqlf(
			case_DcmProjects_sql_Describe_basic,
			"DESCRIBE DCM PROJECT %s",
			id.FullyQualifiedName(),
		)

	from := "@db.sch.stg/project"
	configuration := NewAccountObjectIdentifier("DEV")
	alias := "my update"

	dcmProjectsTests.ExecutePlan.
		withDefaultOpts(func() *ExecutePlanDcmProjectOptions {
			return &ExecutePlanDcmProjectOptions{name: id, From: from}
		}).
		withExpectedSqlf(
			case_DcmProjects_sql_ExecutePlan_basic,
			"EXECUTE DCM PROJECT %s PLAN FROM '%s'",
			id.FullyQualifiedName(), from,
		).
		withAdditionalSqlCasef(
			"sql_ExecutePlan_all",
			func(opts *ExecutePlanDcmProjectOptions) { opts.Configuration = &configuration },
			`EXECUTE DCM PROJECT %s PLAN USING CONFIGURATION "DEV" FROM '%s'`,
			id.FullyQualifiedName(), from,
		)

	dcmProjectsTests.ExecuteDeploy.
		withDefaultOpts(func() *ExecuteDeployDcmProjectOptions {
			return &ExecuteDeployDcmProjectOptions{name: id, From: from}
		}).
		withExpectedSqlf(
			case_DcmProjects_sql_ExecuteDeploy_basic,
			"EXECUTE DCM PROJECT %s DEPLOY FROM '%s'",
			id.FullyQualifiedName(), from,
		).
		withAdditionalSqlCasef(
			"sql_ExecuteDeploy_all",
			func(opts *ExecuteDeployDcmProjectOptions) {
				opts.Alias = &alias
				opts.Configuration = &configuration
			},
			`EXECUTE DCM PROJECT %s DEPLOY AS "my update" USING CONFIGURATION "DEV" FROM '%s'`,
			id.FullyQualifiedName(), from,
		)

	dcmProjectsTests.ExecutePurge.
		withExpectedSqlf(
			case_DcmProjects_sql_ExecutePurge_basic,
			"EXECUTE DCM PROJECT %s PURGE",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_ExecutePurge_all",
			func(opts *ExecutePurgeDcmProjectOptions) { opts.Alias = &alias },
			`EXECUTE DCM PROJECT %s PURGE AS "my update"`,
			id.FullyQualifiedName(),
		)

	dcmProjectsTests.Show.
		withExpectedSql(
			case_DcmProjects_sql_Show_basic,
			"SHOW DCM PROJECTS",
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Show_all,
			func(opts *ShowDcmProjectOptions) {
				opts.Terse = new(true)
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &In{Account: new(true)}
				opts.StartsWith = new("start")
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW TERSE DCM PROJECTS LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'start' LIMIT 10",
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Show_Like,
			func(opts *ShowDcmProjectOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW DCM PROJECTS LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Show_In,
			func(opts *ShowDcmProjectOptions) { opts.In = &In{Account: new(true)} },
			"SHOW DCM PROJECTS IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Show_StartsWith,
			func(opts *ShowDcmProjectOptions) { opts.StartsWith = new("start") },
			"SHOW DCM PROJECTS STARTS WITH 'start'",
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Show_Limit,
			func(opts *ShowDcmProjectOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW DCM PROJECTS LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_Terse",
			func(opts *ShowDcmProjectOptions) { opts.Terse = new(true) },
			"SHOW TERSE DCM PROJECTS",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowDcmProjectOptions) { opts.In = &In{Database: id.DatabaseId()} },
			"SHOW DCM PROJECTS IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowDcmProjectOptions) { opts.In = &In{Schema: id.SchemaId()} },
			"SHOW DCM PROJECTS IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		)
}

func TestDcmProjects_ShowParameters(t *testing.T) {
	assertOptsValidAndSqlEqualsf(t, dcmProjectShowParametersOptions(dcmProjectsTestIdSchemaObjectIdentifier), "SHOW PARAMETERS IN DCM PROJECT %s", dcmProjectsTestIdSchemaObjectIdentifier.FullyQualifiedName())
}
