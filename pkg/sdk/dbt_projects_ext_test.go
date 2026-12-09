package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	id := dbtProjectsTestIdSchemaObjectIdentifier
	from := "@db.schema.stage"
	comment := "some comment"
	integrationId1 := randomAccountObjectIdentifier()
	integrationId2 := randomAccountObjectIdentifier()
	renameTarget := randomSchemaObjectIdentifier()

	dbtProjectsTests.Create.
		withDefaultOpts(func() *CreateDbtProjectOptions {
			return &CreateDbtProjectOptions{
				name: id,
				From: from,
			}
		}).
		withExpectedSqlf(
			case_DbtProjects_sql_Create_basic,
			"CREATE DBT PROJECT %s FROM '%s'",
			id.FullyQualifiedName(), from,
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Create_all,
			func(opts *CreateDbtProjectOptions) {
				opts.IfNotExists = new(true)
				opts.DbtVersion = new("1.9.4")
				opts.DefaultTarget = new("prod")
				opts.DefaultEnvironment = new("dev")
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{integrationId1, integrationId2}
				opts.AutoCompile = new(false)
				opts.DefaultWriteback = new(true)
				opts.Comment = new(comment)
			},
			"CREATE DBT PROJECT IF NOT EXISTS %s FROM '%s' DBT_VERSION = '1.9.4' DEFAULT_TARGET = 'prod' DEFAULT_ENVIRONMENT = 'dev' EXTERNAL_ACCESS_INTEGRATIONS = (%s, %s) AUTO_COMPILE = false DEFAULT_WRITEBACK = true COMMENT = '%s'",
			id.FullyQualifiedName(), from, integrationId1.FullyQualifiedName(), integrationId2.FullyQualifiedName(), comment,
		).
		withAdditionalSqlCasef(
			"sql_Create_orReplace",
			func(opts *CreateDbtProjectOptions) { opts.OrReplace = new(true) },
			"CREATE OR REPLACE DBT PROJECT %s FROM '%s'",
			id.FullyQualifiedName(), from,
		)

	dbtProjectsTests.Drop.
		withExpectedSqlf(
			case_DbtProjects_sql_Drop_basic,
			"DROP DBT PROJECT %s",
			id.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Drop_all,
			func(opts *DropDbtProjectOptions) { opts.IfExists = new(true) },
			"DROP DBT PROJECT IF EXISTS %s",
			id.FullyQualifiedName(),
		)

	dbtProjectsTests.Alter.
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Alter_RenameTo,
			func(opts *AlterDbtProjectOptions) { opts.RenameTo = &renameTarget },
			"ALTER DBT PROJECT %s RENAME TO %s",
			id.FullyQualifiedName(), renameTarget.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Alter_Set,
			func(opts *AlterDbtProjectOptions) {
				opts.IfExists = new(true)
				opts.Set = &DbtProjectSet{
					DbtVersion:                 new("1.9.4"),
					DefaultTarget:              new("prod"),
					DefaultEnvironment:         new("dev"),
					ExternalAccessIntegrations: []AccountObjectIdentifier{integrationId1, integrationId2},
					AutoCompile:                new(false),
					DefaultWriteback:           new(true),
					Comment:                    new(comment),
				}
			},
			"ALTER DBT PROJECT IF EXISTS %s SET DBT_VERSION = '1.9.4' DEFAULT_TARGET = 'prod' DEFAULT_ENVIRONMENT = 'dev' EXTERNAL_ACCESS_INTEGRATIONS = (%s, %s) AUTO_COMPILE = false DEFAULT_WRITEBACK = true COMMENT = '%s'",
			id.FullyQualifiedName(), integrationId1.FullyQualifiedName(), integrationId2.FullyQualifiedName(), comment,
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Alter_Unset,
			func(opts *AlterDbtProjectOptions) {
				opts.IfExists = new(true)
				opts.Unset = &DbtProjectUnset{
					DbtVersion:                 new(true),
					DefaultTarget:              new(true),
					DefaultEnvironment:         new(true),
					ExternalAccessIntegrations: new(true),
					AutoCompile:                new(true),
					DefaultWriteback:           new(true),
					Comment:                    new(true),
				}
			},
			"ALTER DBT PROJECT IF EXISTS %s UNSET DBT_VERSION, DEFAULT_TARGET, DEFAULT_ENVIRONMENT, EXTERNAL_ACCESS_INTEGRATIONS, AUTO_COMPILE, DEFAULT_WRITEBACK, COMMENT",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_comment",
			func(opts *AlterDbtProjectOptions) { opts.Set = &DbtProjectSet{Comment: new(comment)} },
			"ALTER DBT PROJECT %s SET COMMENT = '%s'",
			id.FullyQualifiedName(), comment,
		).
		withAdditionalSqlCasef(
			"sql_Alter_Unset_comment",
			func(opts *AlterDbtProjectOptions) { opts.Unset = &DbtProjectUnset{Comment: new(true)} },
			"ALTER DBT PROJECT %s UNSET COMMENT",
			id.FullyQualifiedName(),
		)

	dbtProjectsTests.Describe.
		withExpectedSqlf(
			case_DbtProjects_sql_Describe_basic,
			"DESCRIBE DBT PROJECT %s",
			id.FullyQualifiedName(),
		)

	dbtProjectsTests.Execute.
		withExpectedSqlf(
			case_DbtProjects_sql_Execute_basic,
			"EXECUTE DBT PROJECT %s",
			id.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Execute_all",
			func(opts *ExecuteDbtProjectOptions) {
				opts.Args = new("run --target prod")
				opts.DbtVersion = new("1.9.4")
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{integrationId1, integrationId2}
				opts.Environment = new("dev")
				opts.EnvVars = []DbtProjectEnvVar{{Key: "DBT_KEY_1", Value: "value 1"}, {Key: "DBT_KEY_2", Value: "value 2"}}
				opts.Imports = []DbtProjectImport{{SourceLocation: from, As: new("alias")}, {SourceLocation: "@db.schema.other_stage"}}
				opts.Writeback = new(false)
			},
			"EXECUTE DBT PROJECT %s ARGS = 'run --target prod' DBT_VERSION = '1.9.4' EXTERNAL_ACCESS_INTEGRATIONS = (%s, %s) ENVIRONMENT = 'dev' ENV_VARS = ('DBT_KEY_1' = 'value 1', 'DBT_KEY_2' = 'value 2') IMPORTS = ('%s' AS 'alias', '@db.schema.other_stage') WRITEBACK = false",
			id.FullyQualifiedName(), integrationId1.FullyQualifiedName(), integrationId2.FullyQualifiedName(), from,
		).
		withAdditionalSqlCasef(
			"sql_Execute_args",
			func(opts *ExecuteDbtProjectOptions) { opts.Args = new("compile") },
			"EXECUTE DBT PROJECT %s ARGS = 'compile'",
			id.FullyQualifiedName(),
		)

	dbtProjectsTests.AlterDeploy.
		withDefaultOpts(func() *AlterDeployDbtProjectOptions {
			return &AlterDeployDbtProjectOptions{name: id, From: from}
		}).
		withExpectedSqlf(
			case_DbtProjects_sql_AlterDeploy_basic,
			"ALTER DBT PROJECT %s DEPLOY FROM '%s'",
			id.FullyQualifiedName(), from,
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_AlterDeploy_all,
			func(opts *AlterDeployDbtProjectOptions) { opts.From = "@db.schema.other_stage/path" },
			"ALTER DBT PROJECT %s DEPLOY FROM '@db.schema.other_stage/path'",
			id.FullyQualifiedName(),
		)

	dbtProjectsTests.Show.
		withExpectedSql(
			case_DbtProjects_sql_Show_basic,
			"SHOW DBT PROJECTS",
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Show_all,
			func(opts *ShowDbtProjectOptions) {
				opts.Like = &Like{Pattern: String("like-pattern")}
				opts.In = &In{Account: new(true)}
				opts.StartsWith = new("start")
				opts.Limit = &LimitFrom{Rows: Int(10), From: String("from")}
			},
			"SHOW DBT PROJECTS LIKE 'like-pattern' IN ACCOUNT STARTS WITH 'start' LIMIT 10 FROM 'from'",
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Show_Like,
			func(opts *ShowDbtProjectOptions) { opts.Like = &Like{Pattern: String("like-pattern")} },
			"SHOW DBT PROJECTS LIKE 'like-pattern'",
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Show_In,
			func(opts *ShowDbtProjectOptions) { opts.In = &In{Account: new(true)} },
			"SHOW DBT PROJECTS IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Show_StartsWith,
			func(opts *ShowDbtProjectOptions) { opts.StartsWith = new("start") },
			"SHOW DBT PROJECTS STARTS WITH 'start'",
		).
		withModifyAndExpectedSqlf(
			case_DbtProjects_sql_Show_Limit,
			func(opts *ShowDbtProjectOptions) { opts.Limit = &LimitFrom{Rows: Int(10)} },
			"SHOW DBT PROJECTS LIMIT 10",
		).
		withAdditionalSqlCasef(
			"sql_Show_Limit_From",
			func(opts *ShowDbtProjectOptions) { opts.Limit = &LimitFrom{Rows: Int(10), From: String("from")} },
			"SHOW DBT PROJECTS LIMIT 10 FROM 'from'",
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Database",
			func(opts *ShowDbtProjectOptions) { opts.In = &In{Database: id.DatabaseId()} },
			"SHOW DBT PROJECTS IN DATABASE %s",
			id.DatabaseId().FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Show_In_Schema",
			func(opts *ShowDbtProjectOptions) { opts.In = &In{Schema: id.SchemaId()} },
			"SHOW DBT PROJECTS IN SCHEMA %s",
			id.SchemaId().FullyQualifiedName(),
		)
}

func TestParseDbtProjectExternalAccessIntegrations(t *testing.T) {
	first := NewAccountObjectIdentifier("integration_1")
	second := NewAccountObjectIdentifier("integration 2")

	t.Run("empty values", func(t *testing.T) {
		for _, value := range []string{"", " ", "null", "[]"} {
			got, err := ParseDbtProjectExternalAccessIntegrations(value)
			require.NoError(t, err, value)
			assert.Empty(t, got, value)
		}
	})

	t.Run("one integration", func(t *testing.T) {
		got, err := ParseDbtProjectExternalAccessIntegrations(`["integration_1"]`)
		require.NoError(t, err)
		assert.Equal(t, []AccountObjectIdentifier{first}, got)
	})

	t.Run("many integrations", func(t *testing.T) {
		got, err := ParseDbtProjectExternalAccessIntegrations(`["integration_1","integration 2"]`)
		require.NoError(t, err)
		assert.Equal(t, []AccountObjectIdentifier{first, second}, got)
	})
}

func Test_DbtProjectSource(t *testing.T) {
	id := NewSchemaObjectIdentifier("db", "schema", "name")
	dotted := NewSchemaObjectIdentifier("my.db", "my/schema", "na/me")
	gitJson := new(`{"stage_url":"@db.schema.name/branches/main","git_commit":"abc","git_branch":"main","user":"U","timestamp":"2026-12-08T19:44:37.063Z"}`)

	t.Run("String and Parse are inverse for every kind", func(t *testing.T) {
		for _, tc := range []struct {
			name             string
			source           DbtProjectSource
			location         string
			lastDeployedFrom *string
		}{
			{name: "stage root", source: NewDbtProjectStageSource(id, ""), location: `@"db"."schema"."name"`},
			{name: "stage path", source: NewDbtProjectStageSource(id, "project/models"), location: `@"db"."schema"."name"/project/models`},
			{name: "stage with slashes and dots in the quoted name", source: NewDbtProjectStageSource(dotted, "a"), location: `@"my.db"."my/schema"."na/me"/a`},
			{name: "git repository branch", source: NewDbtProjectGitRepositorySource(id, "branches/main"), location: `@"db"."schema"."name"/branches/main`, lastDeployedFrom: gitJson},
			{name: "git repository branch with a path", source: NewDbtProjectGitRepositorySource(id, "branches/main/models"), location: `@"db"."schema"."name"/branches/main/models`, lastDeployedFrom: gitJson},
			{name: "git repository quoted branch with a slash", source: NewDbtProjectGitRepositorySource(id, `branches/"feat/x"/models`), location: `@"db"."schema"."name"/branches/"feat/x"/models`, lastDeployedFrom: gitJson},
			{name: "workspace head", source: NewDbtProjectWorkspaceSource(id, "head", ""), location: `snow://workspace/"db"."schema"."name"/versions/head/`},
			{name: "workspace live with a path", source: NewDbtProjectWorkspaceSource(id, "live", "inner/project"), location: `snow://workspace/"db"."schema"."name"/versions/live/inner/project`},
			{name: "workspace version", source: NewDbtProjectWorkspaceSource(id, "version$2", "inner"), location: `snow://workspace/"db"."schema"."name"/versions/version$2/inner`},
			{name: "workspace with slashes and dots in the quoted name", source: NewDbtProjectWorkspaceSource(dotted, "last", ""), location: `snow://workspace/"my.db"."my/schema"."na/me"/versions/last/`},
			{name: "dbt project live", source: NewDbtProjectDbtProjectSource(id, "live", ""), location: `snow://dbt/"db"."schema"."name"/versions/live/`},
			{name: "dbt project version with a path", source: NewDbtProjectDbtProjectSource(id, "version$1", "models"), location: `snow://dbt/"db"."schema"."name"/versions/version$1/models`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				assert.Equal(t, tc.location, tc.source.String())

				parsed, err := ParseDbtProjectSource(tc.location, tc.lastDeployedFrom)
				require.NoError(t, err)
				assert.Equal(t, tc.source, parsed)
			})
		}
	})

	t.Run("builders trim the slashes at the ends of the path", func(t *testing.T) {
		assert.Equal(t, "models", NewDbtProjectStageSource(id, "/models/").Path)
		assert.Equal(t, "branches/main", NewDbtProjectGitRepositorySource(id, "branches/main/").Path)
		assert.Equal(t, "inner", NewDbtProjectWorkspaceSource(id, "head", "inner/").Path)
		assert.Equal(t, "inner", NewDbtProjectDbtProjectSource(id, "live", "/inner").Path)
	})

	t.Run("Parse reads what Snowflake returns", func(t *testing.T) {
		for _, tc := range []struct {
			name             string
			location         string
			lastDeployedFrom *string
			expected         DbtProjectSource
		}{
			{name: "trailing slash on a stage root", location: `@"db"."schema"."name"/`, expected: NewDbtProjectStageSource(id, "")},
			{name: "trailing slash added to a path", location: `@"db"."schema"."name"/project/`, expected: NewDbtProjectStageSource(id, "project")},
			{name: "name written without quotes keeps its case", location: "@db.schema.name/project/", expected: NewDbtProjectStageSource(id, "project")},
			{name: "name written in upper case without quotes", location: "@DB.SCHEMA.NAME", expected: NewDbtProjectStageSource(NewSchemaObjectIdentifier("DB", "SCHEMA", "NAME"), "")},
			{name: "stage after a deployment from Git has no last_deployed_from", location: `@"db"."schema"."name"`, lastDeployedFrom: nil, expected: NewDbtProjectStageSource(id, "")},
			{name: "empty last_deployed_from is a stage", location: `@"db"."schema"."name"`, lastDeployedFrom: new(""), expected: NewDbtProjectStageSource(id, "")},
			{name: "null last_deployed_from is a stage", location: `@"db"."schema"."name"`, lastDeployedFrom: new("null"), expected: NewDbtProjectStageSource(id, "")},
			{name: "git branch with a trailing slash", location: `@"db"."schema"."name"/branches/main/`, lastDeployedFrom: gitJson, expected: NewDbtProjectGitRepositorySource(id, "branches/main")},
			{name: "workspace version without a trailing slash", location: `snow://workspace/"db"."schema"."name"/versions/version$3`, expected: NewDbtProjectWorkspaceSource(id, "version$3", "")},
			{name: "dbt project without quotes", location: "snow://dbt/db.schema.name/versions/live/models/", expected: NewDbtProjectDbtProjectSource(id, "live", "models")},
			{name: "last_deployed_from is not used for a workspace", location: `snow://workspace/"db"."schema"."name"/versions/live/`, lastDeployedFrom: gitJson, expected: NewDbtProjectWorkspaceSource(id, "live", "")},
		} {
			t.Run(tc.name, func(t *testing.T) {
				parsed, err := ParseDbtProjectSource(tc.location, tc.lastDeployedFrom)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, parsed)
			})
		}
	})

	t.Run("Parse rejects locations that are not a source", func(t *testing.T) {
		for _, tc := range []struct{ name, location, expected string }{
			{name: "empty", location: "", expected: "expected a location starting with"},
			{name: "no leading @", location: `"db"."schema"."name"/project`, expected: "expected a location starting with"},
			{name: "another scheme", location: `snow://other/"db"."schema"."name"/versions/live/`, expected: "expected a location starting with"},
			{name: "stage without a schema", location: `@"db"."name"`, expected: "invalid dbt project source"},
			{name: "workspace without versions", location: `snow://workspace/"db"."schema"."name"/other/live/`, expected: "expected versions/<version>"},
			{name: "workspace without a version", location: `snow://workspace/"db"."schema"."name"/versions/`, expected: "expected versions/<version>"},
			{name: "dbt project without a path", location: `snow://dbt/"db"."schema"."name"`, expected: "expected versions/<version>"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, err := ParseDbtProjectSource(tc.location, nil)
				require.ErrorContains(t, err, tc.expected)
			})
		}
	})

	t.Run("request helpers send the location as one string", func(t *testing.T) {
		name := NewSchemaObjectIdentifier("db", "schema", "project")
		source := NewDbtProjectWorkspaceSource(id, "head", "inner")

		assert.Equal(t, NewCreateDbtProjectRequest(name, source.String()), NewCreateDbtProjectRequestFromSource(name, source))
		assert.Equal(t, NewAlterDeployDbtProjectRequest(name, source.String()), NewAlterDeployDbtProjectRequestFromSource(name, source))
	})
}
