package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

func init() {
	newId := randomSchemaObjectIdentifierInSchema(proceduresTestIdSchemaObjectIdentifierWithArguments.SchemaId())
	noArgsId := randomSchemaObjectIdentifierWithArguments()
	secretId := randomSchemaObjectIdentifier()
	secretId2 := randomSchemaObjectIdentifier()

	artifactRepositoryId := randomSchemaObjectIdentifier()

	proceduresTests.CreateJava.
		withDefaultOpts(func() *CreateJavaProcedureOptions {
			return &CreateJavaProcedureOptions{
				name:           proceduresTestIdSchemaObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "TestFunc.echoVarchar",
				Packages:       []string{"com.snowflake:snowpark:1.2.0"},
				RuntimeVersion: "1.8",
			}
		}).
		withAdditionalValidationCase(
			"validation_CreateJava_procedureDefinition",
			func(opts *CreateJavaProcedureOptions) { opts.TargetPath = new("@~/testfunc.jar") },
			NewError("TARGET_PATH must be nil when AS is nil"),
		).
		withExpectedSqlf(
			case_Procedures_sql_CreateJava_basic,
			`CREATE PROCEDURE %s () RETURNS VARCHAR(100) LANGUAGE JAVA RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'TestFunc.echoVarchar'`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateJava_all,
			func(opts *CreateJavaProcedureOptions) {
				opts.IfNotExists = new(true)
				opts.Secure = new(true)
				opts.Arguments = []ProcedureArgument{
					{ArgName: "id", ArgDataType: dataTypeNumber_36_2},
					{ArgName: "name", ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")},
				}
				opts.Returns = ProcedureReturns{
					Table: &ProcedureReturnsTable{
						Columns: []ProcedureColumn{{ColumnName: "country_code", ColumnDataType: dataTypeVarchar_100}},
					},
				}
				opts.Imports = []string{"test_jar.jar"}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}, {VariableName: "variable2", Name: secretId2}}
				opts.TargetPath = new("@~/testfunc.jar")
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsRestrictedCaller)
				opts.ProcedureDefinition = new("return id + name;")
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("id" NUMBER(36, 2), "name" VARCHAR(100) DEFAULT 'test') RETURNS TABLE ("country_code" VARCHAR(100)) LANGUAGE JAVA RETURNS NULL ON NULL INPUT RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:1.2.0') IMPORTS = ('test_jar.jar') HANDLER = 'TestFunc.echoVarchar' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s, 'variable2' = %s) TARGET_PATH = '@~/testfunc.jar' COMMENT = 'test comment' EXECUTE AS RESTRICTED CALLER AS return id + name;`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(), secretId.FullyQualifiedName(), secretId2.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateJava_orReplace",
			func(opts *CreateJavaProcedureOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE PROCEDURE %s () COPY GRANTS RETURNS VARCHAR(100) LANGUAGE JAVA RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'TestFunc.echoVarchar'`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateJavascript.
		withDefaultOpts(func() *CreateJavascriptProcedureOptions {
			return &CreateJavascriptProcedureOptions{
				name:                proceduresTestIdSchemaObjectIdentifier,
				Returns:             ProcedureJavascriptReturns{ResultDataType: dataTypeFloat},
				ProcedureDefinition: "return 1;",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateJavascript_basic,
			`CREATE PROCEDURE %s () RETURNS FLOAT LANGUAGE JAVASCRIPT AS return 1;`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateJavascript_all,
			func(opts *CreateJavascriptProcedureOptions) {
				opts.IfNotExists = new(true)
				opts.Secure = new(true)
				opts.Arguments = []ProcedureArgument{{ArgName: "d", ArgDataType: dataTypeFloat, DefaultValue: new("1.0")}}
				opts.Returns = ProcedureJavascriptReturns{ResultDataType: dataTypeFloat, NotNull: new(true)}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("d" FLOAT DEFAULT 1.0) RETURNS FLOAT NOT NULL LANGUAGE JAVASCRIPT RETURNS NULL ON NULL INPUT COMMENT = 'test comment' EXECUTE AS CALLER AS return 1;`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateJavascript_null",
			func(opts *CreateJavascriptProcedureOptions) {
				opts.Returns = ProcedureJavascriptReturns{ResultDataType: dataTypeFloat, Null: new(true)}
			},
			`CREATE PROCEDURE %s () RETURNS FLOAT NULL LANGUAGE JAVASCRIPT AS return 1;`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateJavascript_orReplace",
			func(opts *CreateJavascriptProcedureOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE PROCEDURE %s () COPY GRANTS RETURNS FLOAT LANGUAGE JAVASCRIPT AS return 1;`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreatePython.
		withDefaultOpts(func() *CreatePythonProcedureOptions {
			return &CreatePythonProcedureOptions{
				name:           proceduresTestIdSchemaObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "udf",
				RuntimeVersion: "3.9",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreatePython_basic,
			`CREATE PROCEDURE %s () RETURNS VARCHAR(100) LANGUAGE PYTHON RUNTIME_VERSION = '3.9' HANDLER = 'udf'`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreatePython_all,
			func(opts *CreatePythonProcedureOptions) {
				opts.IfNotExists = new(true)
				opts.Secure = new(true)
				opts.Arguments = []ProcedureArgument{{ArgName: "i", ArgDataType: dataTypeNumber_36_2, DefaultValue: new("1")}}
				opts.Returns = ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVariant, Null: new(true)}}
				opts.ArtifactRepository = &artifactRepositoryId
				opts.Packages = []string{"numpy", "pandas"}
				opts.Imports = []string{"numpy", "pandas"}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}, {VariableName: "variable2", Name: secretId2}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
				opts.ProcedureDefinition = new("import numpy as np")
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("i" NUMBER(36, 2) DEFAULT 1) RETURNS VARIANT NULL LANGUAGE PYTHON RETURNS NULL ON NULL INPUT RUNTIME_VERSION = '3.9' ARTIFACT_REPOSITORY = %s PACKAGES = ('numpy', 'pandas') IMPORTS = ('numpy', 'pandas') HANDLER = 'udf' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s, 'variable2' = %s) COMMENT = 'test comment' EXECUTE AS CALLER AS import numpy as np`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(), artifactRepositoryId.FullyQualifiedName(), secretId.FullyQualifiedName(), secretId2.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreatePython_orReplace",
			func(opts *CreatePythonProcedureOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE PROCEDURE %s () COPY GRANTS RETURNS VARCHAR(100) LANGUAGE PYTHON RUNTIME_VERSION = '3.9' HANDLER = 'udf'`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateScala.
		withDefaultOpts(func() *CreateScalaProcedureOptions {
			return &CreateScalaProcedureOptions{
				name:           proceduresTestIdSchemaObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "Echo.echoVarchar",
				Packages:       []string{"com.snowflake:snowpark:1.2.0"},
				RuntimeVersion: "2.0",
			}
		}).
		withAdditionalValidationCase(
			"validation_CreateScala_procedureDefinition",
			func(opts *CreateScalaProcedureOptions) { opts.TargetPath = new("@~/testfunc.jar") },
			NewError("TARGET_PATH must be nil when AS is nil"),
		).
		withExpectedSqlf(
			case_Procedures_sql_CreateScala_basic,
			`CREATE PROCEDURE %s () RETURNS VARCHAR(100) LANGUAGE SCALA RUNTIME_VERSION = '2.0' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'Echo.echoVarchar'`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateScala_all,
			func(opts *CreateScalaProcedureOptions) {
				opts.IfNotExists = new(true)
				opts.Secure = new(true)
				opts.Arguments = []ProcedureArgument{{ArgName: "x", ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")}}
				opts.Returns = ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100, NotNull: new(true)}}
				opts.Imports = []string{"@udf_libs/echohandler.jar"}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}}
				opts.TargetPath = new("@~/testfunc.jar")
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
				opts.ProcedureDefinition = new("return x")
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("x" VARCHAR(100) DEFAULT 'test') RETURNS VARCHAR(100) NOT NULL LANGUAGE SCALA RETURNS NULL ON NULL INPUT RUNTIME_VERSION = '2.0' PACKAGES = ('com.snowflake:snowpark:1.2.0') IMPORTS = ('@udf_libs/echohandler.jar') HANDLER = 'Echo.echoVarchar' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s) TARGET_PATH = '@~/testfunc.jar' COMMENT = 'test comment' EXECUTE AS CALLER AS return x`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(), secretId.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateScala_orReplace",
			func(opts *CreateScalaProcedureOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE PROCEDURE %s () COPY GRANTS RETURNS VARCHAR(100) LANGUAGE SCALA RUNTIME_VERSION = '2.0' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'Echo.echoVarchar'`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateSql.
		withDefaultOpts(func() *CreateSqlProcedureOptions {
			return &CreateSqlProcedureOptions{
				name:                proceduresTestIdSchemaObjectIdentifier,
				Returns:             ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				ProcedureDefinition: "3.141592654::FLOAT",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateSql_basic,
			`CREATE PROCEDURE %s () RETURNS VARCHAR(100) LANGUAGE SQL AS 3.141592654::FLOAT`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateSql_all,
			func(opts *CreateSqlProcedureOptions) {
				opts.IfNotExists = new(true)
				opts.Secure = new(true)
				opts.Arguments = []ProcedureSqlArgument{
					{ArgName: "message", ArgMode: new(ProcedureArgumentModeIn), ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")},
					{ArgName: "result", ArgMode: new(ProcedureArgumentModeOut), ArgDataType: dataTypeVarchar_100},
				}
				opts.Returns = ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100, NotNull: new(true)}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("message" IN VARCHAR(100) DEFAULT 'test', "result" OUT VARCHAR(100)) RETURNS VARCHAR(100) NOT NULL LANGUAGE SQL RETURNS NULL ON NULL INPUT COMMENT = 'test comment' EXECUTE AS CALLER AS 3.141592654::FLOAT`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateSql_returnsEmptyTable",
			func(opts *CreateSqlProcedureOptions) {
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{}}
			},
			`CREATE PROCEDURE %s () RETURNS TABLE () LANGUAGE SQL AS 3.141592654::FLOAT`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateSql_orReplace",
			func(opts *CreateSqlProcedureOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE PROCEDURE %s () COPY GRANTS RETURNS VARCHAR(100) LANGUAGE SQL AS 3.141592654::FLOAT`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.Alter.
		withDefaultOpts(func() *AlterProcedureOptions {
			return &AlterProcedureOptions{
				name:     proceduresTestIdSchemaObjectIdentifierWithArguments,
				IfExists: new(true),
			}
		}).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_RenameTo,
			func(opts *AlterProcedureOptions) { opts.RenameTo = &newId },
			`ALTER PROCEDURE IF EXISTS %s RENAME TO %s`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(), newId.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_ExecuteAs,
			func(opts *AlterProcedureOptions) {
				opts.ExecuteAs = new(ExecuteAsRestrictedCaller)
			},
			`ALTER PROCEDURE IF EXISTS %s EXECUTE AS RESTRICTED CALLER`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_Set,
			func(opts *AlterProcedureOptions) {
				opts.Set = &ProcedureSet{
					Comment:                    new("comment"),
					ExternalAccessIntegrations: []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")},
					Secrets:                    &SecretsList{SecretsList: []SecretReference{{VariableName: "abc", Name: secretId}}},
					EnableConsoleOutput:        new(true),
					LogEventLevel:              new(LogLevelWarn),
					LogLevel:                   new(LogLevelInfo),
					MetricLevel:                new(MetricLevelAll),
					TraceLevel:                 new(TraceLevelOff),
				}
			},
			`ALTER PROCEDURE IF EXISTS %s SET COMMENT = 'comment', EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration"), SECRETS = ('abc' = %s), ENABLE_CONSOLE_OUTPUT = true, LOG_EVENT_LEVEL = 'WARN', LOG_LEVEL = 'INFO', METRIC_LEVEL = 'ALL', TRACE_LEVEL = 'OFF'`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(), secretId.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_emptySecrets",
			func(opts *AlterProcedureOptions) {
				opts.Set = &ProcedureSet{Secrets: &SecretsList{}}
			},
			`ALTER PROCEDURE IF EXISTS %s SET SECRETS = ()`, proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_Unset,
			func(opts *AlterProcedureOptions) {
				opts.Unset = &ProcedureUnset{
					Comment:                    new(true),
					ExternalAccessIntegrations: new(true),
					EnableConsoleOutput:        new(true),
					LogEventLevel:              new(true),
					LogLevel:                   new(true),
					MetricLevel:                new(true),
					TraceLevel:                 new(true),
				}
			},
			`ALTER PROCEDURE IF EXISTS %s UNSET COMMENT, EXTERNAL_ACCESS_INTEGRATIONS, ENABLE_CONSOLE_OUTPUT, LOG_EVENT_LEVEL, LOG_LEVEL, METRIC_LEVEL, TRACE_LEVEL`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_SetTags,
			func(opts *AlterProcedureOptions) {
				opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("tag1"), Value: "value1"}}
			},
			`ALTER PROCEDURE IF EXISTS %s SET TAG "tag1" = 'value1'`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_UnsetTags,
			func(opts *AlterProcedureOptions) {
				opts.UnsetTags = []ObjectIdentifier{NewAccountObjectIdentifier("tag1"), NewAccountObjectIdentifier("tag2")}
			},
			`ALTER PROCEDURE IF EXISTS %s UNSET TAG "tag1", "tag2"`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		)

	proceduresTests.Drop.
		withExpectedSqlf(
			case_Procedures_sql_Drop_basic,
			`DROP PROCEDURE %s`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Drop_all,
			func(opts *DropProcedureOptions) { opts.IfExists = new(true) },
			`DROP PROCEDURE IF EXISTS %s`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Drop_noArguments",
			func(opts *DropProcedureOptions) { opts.name = noArgsId },
			`DROP PROCEDURE %s`,
			noArgsId.FullyQualifiedName(),
		)

	proceduresTests.Show.
		withExpectedSql(case_Procedures_sql_Show_basic, "SHOW PROCEDURES").
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Show_all,
			func(opts *ShowProcedureOptions) {
				opts.Like = &Like{Pattern: new("pattern")}
				opts.In = &ExtendedIn{Account: new(true)}
			},
			"SHOW PROCEDURES LIKE 'pattern' IN ACCOUNT",
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Show_Like,
			func(opts *ShowProcedureOptions) { opts.Like = &Like{Pattern: new("pattern")} },
			"SHOW PROCEDURES LIKE 'pattern'",
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Show_In,
			func(opts *ShowProcedureOptions) { opts.In = &ExtendedIn{Account: new(true)} },
			"SHOW PROCEDURES IN ACCOUNT",
		)

	proceduresTests.Describe.
		withExpectedSqlf(
			case_Procedures_sql_Describe_basic,
			`DESCRIBE PROCEDURE %s`,
			proceduresTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		)
}

func Test_ParseProcedureDescribed(t *testing.T) {
	varchar, err := datatypes.ParseDataType("VARCHAR")
	require.NoError(t, err)
	number, err := datatypes.ParseDataType("NUMBER")
	require.NoError(t, err)

	t.Run("python with every property", func(t *testing.T) {
		details, err := ParseProcedureDescribed([]ProcedureProperty{
			{Property: "signature", Value: "(A VARCHAR, B NUMBER)"},
			{Property: "returns", Value: "VARCHAR NOT NULL"},
			{Property: "language", Value: "PYTHON"},
			{Property: "null handling", Value: "RETURNS NULL ON NULL INPUT"},
			{Property: "volatility", Value: "VOLATILE"},
			{Property: "execute as", Value: "RESTRICTED CALLER"},
			{Property: "body", Value: "def run(session): return 'x'"},
			{Property: "external_access_integrations", Value: `["EAI"]`},
			{Property: "secrets", Value: `{"b":"\"DB\".\"S\".SEC_B","a":"DB.S.SEC_A"}`},
			{Property: "imports", Value: `[@~/a.py,@"DB"."S"."ST"/b.py]`},
			{Property: "handler", Value: "run"},
			{Property: "runtime_version", Value: "3.11"},
			{Property: "packages", Value: `['snowflake-snowpark-python==1.14.0','absl-py==0.12.0']`},
			{Property: "artifact_repository", Value: `"SNOWFLAKE"."SNOWPARK"."PYPI_SHARED_REPOSITORY"`},
			{Property: "artifact_repository_packages", Value: `['snowflake-snowpark-python']`},
			{Property: "installed_packages", Value: `['python==3.11.18','pip==26.2.2']`},
			{Property: "artifact_repository_installed_packages", Value: `['boto3==1.44.23']`},
			{Property: "unknown", Value: "value"},
		})

		require.NoError(t, err)
		assert.Equal(t, ProcedureDetails{
			Signature:                  []NormalizedArgument{{Name: "A", DataType: varchar}, {Name: "B", DataType: number}},
			Returns:                    NormalizedReturns{DataType: varchar, NotNull: true},
			Language:                   "PYTHON",
			NullHandling:               new(NullInputBehaviorReturnsNullInput),
			Volatility:                 new(ReturnResultsBehaviorVolatile),
			Body:                       new("def run(session): return 'x'"),
			ExternalAccessIntegrations: []AccountObjectIdentifier{NewAccountObjectIdentifier("EAI")},
			Secrets: []ProcedureSecretDetails{
				{VariableName: "a", Name: NewSchemaObjectIdentifier("DB", "S", "SEC_A")},
				{VariableName: "b", Name: NewSchemaObjectIdentifier("DB", "S", "SEC_B")},
			},
			Imports: []NormalizedPath{
				{StageLocation: "~", PathOnStage: "a.py"},
				{StageLocation: `"DB"."S"."ST"`, PathOnStage: "b.py"},
			},
			Handler:                             new("run"),
			RuntimeVersion:                      new("3.11"),
			Packages:                            []string{"snowflake-snowpark-python==1.14.0", "absl-py==0.12.0"},
			InstalledPackages:                   []string{"python==3.11.18", "pip==26.2.2"},
			ArtifactRepository:                  new(NewSchemaObjectIdentifier("SNOWFLAKE", "SNOWPARK", "PYPI_SHARED_REPOSITORY")),
			ArtifactRepositoryPackages:          []string{"snowflake-snowpark-python"},
			ArtifactRepositoryInstalledPackages: []string{"boto3==1.44.23"},
			ExecuteAs:                           ExecuteAsRestrictedCaller,
		}, details)
		assert.Equal(t, "1.14.0", details.SnowparkVersion())
		assert.Equal(t, []string{"absl-py==0.12.0"}, details.PackagesWithoutSnowpark())
	})

	t.Run("java with target path and null values", func(t *testing.T) {
		details, err := ParseProcedureDescribed([]ProcedureProperty{
			{Property: "signature", Value: "()"},
			{Property: "returns", Value: "VARCHAR"},
			{Property: "language", Value: "JAVA"},
			{Property: "execute as", Value: "OWNER"},
			{Property: "secrets", Value: ""},
			{Property: "body", Value: ""},
			{Property: "target_path", Value: "@~/a.jar"},
			{Property: "packages", Value: "[com.snowflake:snowpark:1.16.2,com.snowflake:telemetry:0.1.0]"},
			{Property: "installed_packages", Value: ""},
		})

		require.NoError(t, err)
		assert.Empty(t, details.Signature)
		assert.Equal(t, NormalizedReturns{DataType: varchar}, details.Returns)
		assert.Nil(t, details.Secrets)
		assert.Nil(t, details.Body)
		assert.Empty(t, details.InstalledPackages)
		assert.Equal(t, &ProcedureTargetPathDetails{StageLocation: "~", PathOnStage: "a.jar"}, details.TargetPath)
		assert.Equal(t, "1.16.2", details.SnowparkVersion())
		assert.Equal(t, []string{"com.snowflake:telemetry:0.1.0"}, details.PackagesWithoutSnowpark())
	})

	t.Run("sql has no snowpark package", func(t *testing.T) {
		details, err := ParseProcedureDescribed([]ProcedureProperty{
			{Property: "signature", Value: "()"},
			{Property: "returns", Value: "VARCHAR"},
			{Property: "language", Value: "SQL"},
			{Property: "execute as", Value: "OWNER"},
		})

		require.NoError(t, err)
		assert.Empty(t, details.SnowparkVersion())
		assert.Empty(t, details.PackagesWithoutSnowpark())
	})

	t.Run("java without snowpark package", func(t *testing.T) {
		_, err := ParseProcedureDescribed([]ProcedureProperty{
			{Property: "returns", Value: "VARCHAR"},
			{Property: "language", Value: "JAVA"},
			{Property: "execute as", Value: "OWNER"},
			{Property: "packages", Value: "[com.snowflake:telemetry:0.1.0]"},
		})

		require.ErrorContains(t, err, "expected at least snowpark package")
	})

	t.Run("invalid execute as", func(t *testing.T) {
		_, err := ParseProcedureDescribed([]ProcedureProperty{{Property: "execute as", Value: "NOBODY"}})

		require.Error(t, err)
	})
}
