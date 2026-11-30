package sdk

import "testing"

func init() {
	id := dcmProjectsTestIdSchemaObjectIdentifier
	comment := "some comment"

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
				opts.LogEventLevel = new(LogLevelInfo)
				opts.LogLevel = new(LogLevelDebug)
			},
			"CREATE DCM PROJECT IF NOT EXISTS %s COMMENT = '%s' LOG_EVENT_LEVEL = 'INFO' LOG_LEVEL = 'DEBUG'",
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
			case_DcmProjects_sql_Alter_Set,
			func(opts *AlterDcmProjectOptions) {
				opts.IfExists = new(true)
				opts.Set = &DcmProjectSet{
					Comment:       new(comment),
					LogEventLevel: new(LogLevelInfo),
					LogLevel:      new(LogLevelDebug),
				}
			},
			"ALTER DCM PROJECT IF EXISTS %s SET COMMENT = '%s' LOG_EVENT_LEVEL = 'INFO' LOG_LEVEL = 'DEBUG'",
			id.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_DcmProjects_sql_Alter_Unset,
			func(opts *AlterDcmProjectOptions) {
				opts.IfExists = new(true)
				opts.Unset = &DcmProjectUnset{
					Comment:       new(true),
					LogEventLevel: new(true),
					LogLevel:      new(true),
				}
			},
			"ALTER DCM PROJECT IF EXISTS %s UNSET COMMENT, LOG_EVENT_LEVEL, LOG_LEVEL",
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
				opts.Limit = &LimitFrom{Rows: Int(10)}
			},
			"SHOW TERSE DCM PROJECTS LIKE 'like-pattern' IN ACCOUNT LIMIT 10",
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
