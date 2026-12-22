package sdk

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

func wrapFunctionDefinition(def string) string {
	return fmt.Sprintf(`$$%s$$`, def)
}

func init() {
	newId := randomSchemaObjectIdentifier()
	secretId := randomSchemaObjectIdentifier()
	secretId2 := randomSchemaObjectIdentifier()
	artifactRepositoryId := randomSchemaObjectIdentifier()

	functionsTests.CreateJava.
		withDefaultOpts(func() *CreateJavaFunctionOptions {
			return &CreateJavaFunctionOptions{
				name:    functionsTestIdSchemaObjectIdentifier,
				Returns: FunctionReturns{ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler: "TestFunc.echoVarchar",
				// additionalValidations() requires Imports to be set when FunctionDefinition is nil.
				Imports: []string{"@~/my_lib.jar"},
			}
		}).
		withAdditionalValidationCase(
			"validation_CreateJava_targetPath",
			func(opts *CreateJavaFunctionOptions) {
				opts.TargetPath = new("@~/testfunc.jar")
			},
			NewError("TARGET_PATH must be nil when AS is nil"),
		).
		withAdditionalValidationCase(
			"validation_CreateJava_imports",
			func(opts *CreateJavaFunctionOptions) {
				opts.Imports = nil
			},
			NewError("IMPORTS must not be empty when AS is nil"),
		).
		withExpectedSqlf(
			case_Functions_sql_CreateJava_basic,
			`CREATE FUNCTION %s () RETURNS VARCHAR(100) LANGUAGE JAVA IMPORTS = ('@~/my_lib.jar') HANDLER = 'TestFunc.echoVarchar'`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_CreateJava_all,
			func(opts *CreateJavaFunctionOptions) {
				opts.IfNotExists = new(true)
				opts.Temporary = new(true)
				opts.Secure = new(true)
				opts.Arguments = []FunctionArgument{{ArgName: "id", ArgDataType: dataTypeNumber_36_2}, {ArgName: "name", ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")}}
				opts.Returns = FunctionReturns{Table: &FunctionReturnsTable{Columns: []FunctionColumn{{ColumnName: "country_code", ColumnDataType: dataTypeVarchar_100}, {ColumnName: "country_name", ColumnDataType: dataTypeVarchar_100}}}}
				opts.NullInputBehavior = new(NullInputBehaviorCalledOnNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.RuntimeVersion = new("2.0")
				opts.Comment = new("comment")
				opts.Imports = []string{"@~/my_decrement_udf_package_dir/my_decrement_udf_jar.jar"}
				opts.Packages = []string{"com.snowflake:snowpark:1.2.0"}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}, {VariableName: "variable2", Name: secretId2}}
				opts.TargetPath = new("@~/testfunc.jar")
				opts.FunctionDefinition = new(wrapFunctionDefinition("return id + name;"))
			},
			`CREATE TEMPORARY SECURE FUNCTION IF NOT EXISTS %s ("id" NUMBER(36, 2), "name" VARCHAR(100) DEFAULT 'test') RETURNS TABLE ("country_code" VARCHAR(100), "country_name" VARCHAR(100)) LANGUAGE JAVA CALLED ON NULL INPUT IMMUTABLE RUNTIME_VERSION = '2.0' COMMENT = 'comment' IMPORTS = ('@~/my_decrement_udf_package_dir/my_decrement_udf_jar.jar') PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'TestFunc.echoVarchar' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s, 'variable2' = %s) TARGET_PATH = '@~/testfunc.jar' AS $$return id + name;$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(), secretId.FullyQualifiedName(), secretId2.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateJava_orReplace",
			func(opts *CreateJavaFunctionOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE FUNCTION %s () COPY GRANTS RETURNS VARCHAR(100) LANGUAGE JAVA IMPORTS = ('@~/my_lib.jar') HANDLER = 'TestFunc.echoVarchar'`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	functionsTests.CreateJavascript.
		withDefaultOpts(func() *CreateJavascriptFunctionOptions {
			return &CreateJavascriptFunctionOptions{
				name: functionsTestIdSchemaObjectIdentifier,
				Returns: FunctionReturns{
					ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeFloat},
				},
				FunctionDefinition: wrapFunctionDefinition("return 1;"),
			}
		}).
		withExpectedSqlf(
			case_Functions_sql_CreateJavascript_basic,
			`CREATE FUNCTION %s () RETURNS FLOAT LANGUAGE JAVASCRIPT AS $$return 1;$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_CreateJavascript_all,
			func(opts *CreateJavascriptFunctionOptions) {
				opts.IfNotExists = new(true)
				opts.Temporary = new(true)
				opts.Secure = new(true)
				opts.Arguments = []FunctionArgument{{ArgName: "d", ArgDataType: dataTypeFloat, DefaultValue: new("1.0")}}
				opts.Returns = FunctionReturns{ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeFloat, NotNull: new(true)}}
				opts.NullInputBehavior = new(NullInputBehaviorCalledOnNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("comment")
			},
			`CREATE TEMPORARY SECURE FUNCTION IF NOT EXISTS %s ("d" FLOAT DEFAULT 1.0) RETURNS FLOAT NOT NULL LANGUAGE JAVASCRIPT CALLED ON NULL INPUT IMMUTABLE COMMENT = 'comment' AS $$return 1;$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateJavascript_orReplace",
			func(opts *CreateJavascriptFunctionOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE FUNCTION %s () COPY GRANTS RETURNS FLOAT LANGUAGE JAVASCRIPT AS $$return 1;$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	functionsTests.CreatePython.
		withDefaultOpts(func() *CreatePythonFunctionOptions {
			return &CreatePythonFunctionOptions{
				name:           functionsTestIdSchemaObjectIdentifier,
				Returns:        FunctionReturns{ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeVariant}},
				RuntimeVersion: "3.9",
				Handler:        "udf",
				// additionalValidations() requires Imports to be set when FunctionDefinition is nil.
				Imports: []string{"numpy"},
			}
		}).
		withAdditionalValidationCase(
			"validation_CreatePython_functionDefinition",
			func(opts *CreatePythonFunctionOptions) {
				opts.Packages = []string{"numpy"}
				opts.Imports = nil // clear default imports so additionalValidations error fires
			},
			NewError("IMPORTS must not be empty when AS is nil"),
		).
		withExpectedSqlf(
			case_Functions_sql_CreatePython_basic,
			`CREATE FUNCTION %s () RETURNS VARIANT LANGUAGE PYTHON RUNTIME_VERSION = '3.9' IMPORTS = ('numpy') HANDLER = 'udf'`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_CreatePython_all,
			func(opts *CreatePythonFunctionOptions) {
				opts.IfNotExists = new(true)
				opts.Temporary = new(true)
				opts.Secure = new(true)
				opts.Arguments = []FunctionArgument{{ArgName: "i", ArgDataType: dataTypeNumber_36_2, DefaultValue: new("1")}}
				opts.Returns = FunctionReturns{ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeVariant, NotNull: new(true)}}
				opts.NullInputBehavior = new(NullInputBehaviorCalledOnNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("comment")
				opts.Imports = []string{"numpy", "pandas"}
				opts.Packages = []string{"numpy", "pandas"}
				opts.ArtifactRepository = &artifactRepositoryId
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}, {VariableName: "variable2", Name: secretId2}}
				opts.FunctionDefinition = new(wrapFunctionDefinition("import numpy as np"))
			},
			`CREATE TEMPORARY SECURE FUNCTION IF NOT EXISTS %s ("i" NUMBER(36, 2) DEFAULT 1) RETURNS VARIANT NOT NULL LANGUAGE PYTHON CALLED ON NULL INPUT IMMUTABLE RUNTIME_VERSION = '3.9' COMMENT = 'comment' IMPORTS = ('numpy', 'pandas') PACKAGES = ('numpy', 'pandas') ARTIFACT_REPOSITORY = %s HANDLER = 'udf' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s, 'variable2' = %s) AS $$import numpy as np$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(), artifactRepositoryId.FullyQualifiedName(), secretId.FullyQualifiedName(), secretId2.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreatePython_orReplace",
			func(opts *CreatePythonFunctionOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE FUNCTION %s () COPY GRANTS RETURNS VARIANT LANGUAGE PYTHON RUNTIME_VERSION = '3.9' IMPORTS = ('numpy') HANDLER = 'udf'`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	functionsTests.CreateScala.
		withDefaultOpts(func() *CreateScalaFunctionOptions {
			return &CreateScalaFunctionOptions{
				name:    functionsTestIdSchemaObjectIdentifier,
				Returns: FunctionScalaReturns{ResultDataType: dataTypeVarchar_100},
				Handler: "Echo.echoVarchar",
				// additionalValidations() requires Imports to be set when FunctionDefinition is nil.
				Imports: []string{"@udf_libs/echohandler.jar"},
			}
		}).
		withAdditionalValidationCase(
			"validation_CreateScala_targetPath",
			func(opts *CreateScalaFunctionOptions) {
				opts.TargetPath = new("@~/testfunc.jar")
			},
			NewError("TARGET_PATH must be nil when AS is nil"),
		).
		withAdditionalValidationCase(
			"validation_CreateScala_imports",
			func(opts *CreateScalaFunctionOptions) {
				opts.Imports = nil
				// TargetPath is nil — only IMPORTS error fires
			},
			NewError("IMPORTS must not be empty when AS is nil"),
		).
		withExpectedSqlf(
			case_Functions_sql_CreateScala_basic,
			`CREATE FUNCTION %s () RETURNS VARCHAR(100) LANGUAGE SCALA RUNTIME_VERSION = '' IMPORTS = ('@udf_libs/echohandler.jar') HANDLER = 'Echo.echoVarchar'`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_CreateScala_all,
			func(opts *CreateScalaFunctionOptions) {
				opts.IfNotExists = new(true)
				opts.Temporary = new(true)
				opts.Secure = new(true)
				opts.Arguments = []FunctionArgument{{ArgName: "x", ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")}}
				opts.Returns = FunctionScalaReturns{ResultDataType: dataTypeVarchar_100, NotNull: new(true)}
				opts.NullInputBehavior = new(NullInputBehaviorCalledOnNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.RuntimeVersion = "2.0"
				opts.Comment = new("comment")
				opts.Imports = []string{"@udf_libs/echohandler.jar"}
				opts.FunctionDefinition = new(wrapFunctionDefinition("return x"))
			},
			`CREATE TEMPORARY SECURE FUNCTION IF NOT EXISTS %s ("x" VARCHAR(100) DEFAULT 'test') RETURNS VARCHAR(100) NOT NULL LANGUAGE SCALA CALLED ON NULL INPUT IMMUTABLE RUNTIME_VERSION = '2.0' COMMENT = 'comment' IMPORTS = ('@udf_libs/echohandler.jar') HANDLER = 'Echo.echoVarchar' AS $$return x$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateScala_orReplace",
			func(opts *CreateScalaFunctionOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE FUNCTION %s () COPY GRANTS RETURNS VARCHAR(100) LANGUAGE SCALA RUNTIME_VERSION = '' IMPORTS = ('@udf_libs/echohandler.jar') HANDLER = 'Echo.echoVarchar'`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	functionsTests.CreateSql.
		withDefaultOpts(func() *CreateSqlFunctionOptions {
			return &CreateSqlFunctionOptions{
				name:               functionsTestIdSchemaObjectIdentifier,
				Returns:            FunctionReturns{ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeFloat}},
				FunctionDefinition: wrapFunctionDefinition("3.141592654::FLOAT"),
			}
		}).
		withExpectedSqlf(
			case_Functions_sql_CreateSql_basic,
			`CREATE FUNCTION %s () RETURNS FLOAT AS $$3.141592654::FLOAT$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_CreateSql_all,
			func(opts *CreateSqlFunctionOptions) {
				opts.IfNotExists = new(true)
				opts.Temporary = new(true)
				opts.Secure = new(true)
				opts.Arguments = []FunctionArgument{{ArgName: "message", ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")}}
				opts.Returns = FunctionReturns{ResultDataType: &FunctionReturnsResultDataType{ResultDataType: dataTypeFloat, NotNull: new(true)}}
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Memoizable = new(true)
				opts.Comment = new("comment")
			},
			`CREATE TEMPORARY SECURE FUNCTION IF NOT EXISTS %s ("message" VARCHAR(100) DEFAULT 'test') RETURNS FLOAT NOT NULL IMMUTABLE MEMOIZABLE COMMENT = 'comment' AS $$3.141592654::FLOAT$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateSql_orReplace",
			func(opts *CreateSqlFunctionOptions) {
				opts.OrReplace = new(true)
				opts.CopyGrants = new(true)
			},
			`CREATE OR REPLACE FUNCTION %s () COPY GRANTS RETURNS FLOAT AS $$3.141592654::FLOAT$$`,
			functionsTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	functionsTests.Alter.
		withDefaultOpts(func() *AlterFunctionOptions {
			return &AlterFunctionOptions{name: functionsTestIdSchemaObjectIdentifierWithArguments, IfExists: new(true)}
		}).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_RenameTo,
			func(opts *AlterFunctionOptions) { opts.RenameTo = &newId },
			`ALTER FUNCTION IF EXISTS %s RENAME TO %s`,
			functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(), newId.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_Set,
			func(opts *AlterFunctionOptions) {
				opts.Set = &FunctionSet{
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
			`ALTER FUNCTION IF EXISTS %s SET COMMENT = 'comment', EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration"), SECRETS = ('abc' = %s), ENABLE_CONSOLE_OUTPUT = true, LOG_EVENT_LEVEL = 'WARN', LOG_LEVEL = 'INFO', METRIC_LEVEL = 'ALL', TRACE_LEVEL = 'OFF'`,
			functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(), secretId.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Alter_Set_emptySecrets",
			func(opts *AlterFunctionOptions) {
				opts.Set = &FunctionSet{Secrets: &SecretsList{}}
			},
			`ALTER FUNCTION IF EXISTS %s SET SECRETS = ()`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_Unset,
			func(opts *AlterFunctionOptions) {
				opts.Unset = &FunctionUnset{
					Comment:                    new(true),
					ExternalAccessIntegrations: new(true),
					EnableConsoleOutput:        new(true),
					LogEventLevel:              new(true),
					LogLevel:                   new(true),
					MetricLevel:                new(true),
					TraceLevel:                 new(true),
				}
			},
			`ALTER FUNCTION IF EXISTS %s UNSET COMMENT, EXTERNAL_ACCESS_INTEGRATIONS, ENABLE_CONSOLE_OUTPUT, LOG_EVENT_LEVEL, LOG_LEVEL, METRIC_LEVEL, TRACE_LEVEL`,
			functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_SetSecure,
			func(opts *AlterFunctionOptions) { opts.SetSecure = new(true) },
			`ALTER FUNCTION IF EXISTS %s SET SECURE`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_UnsetSecure,
			func(opts *AlterFunctionOptions) { opts.UnsetSecure = new(true) },
			`ALTER FUNCTION IF EXISTS %s UNSET SECURE`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_SetTags,
			func(opts *AlterFunctionOptions) {
				opts.SetTags = []TagAssociation{{Name: NewAccountObjectIdentifier("tag1"), Value: "value1"}}
			},
			`ALTER FUNCTION IF EXISTS %s SET TAG "tag1" = 'value1'`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Alter_UnsetTags,
			func(opts *AlterFunctionOptions) {
				opts.UnsetTags = []ObjectIdentifier{NewAccountObjectIdentifier("tag1"), NewAccountObjectIdentifier("tag2")}
			},
			`ALTER FUNCTION IF EXISTS %s UNSET TAG "tag1", "tag2"`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		)

	functionsTests.Drop.
		withExpectedSqlf(case_Functions_sql_Drop_basic,
			`DROP FUNCTION %s`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName()).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Drop_all,
			func(opts *DropFunctionOptions) { opts.IfExists = new(true) },
			`DROP FUNCTION IF EXISTS %s`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName(),
		)

	functionsTests.Show.
		withExpectedSql(case_Functions_sql_Show_basic, `SHOW USER FUNCTIONS`).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Show_all,
			func(opts *ShowFunctionOptions) {
				opts.Like = &Like{Pattern: new("pattern")}
				opts.In = &ExtendedIn{Account: new(true)}
			},
			`SHOW USER FUNCTIONS LIKE 'pattern' IN ACCOUNT`,
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Show_Like,
			func(opts *ShowFunctionOptions) { opts.Like = &Like{Pattern: new("pattern")} },
			`SHOW USER FUNCTIONS LIKE 'pattern'`,
		).
		withModifyAndExpectedSqlf(
			case_Functions_sql_Show_In,
			func(opts *ShowFunctionOptions) { opts.In = &ExtendedIn{Account: new(true)} },
			`SHOW USER FUNCTIONS IN ACCOUNT`,
		)

	functionsTests.Describe.
		withDefaultOpts(func() *DescribeFunctionOptions {
			return &DescribeFunctionOptions{name: functionsTestIdSchemaObjectIdentifierWithArguments}
		}).
		withExpectedSqlf(case_Functions_sql_Describe_basic,
			`DESCRIBE FUNCTION %s`, functionsTestIdSchemaObjectIdentifierWithArguments.FullyQualifiedName())
}

// TODO [SNOW-1850370]: test parsing single
func Test_parseFunctionOrProcedureImports(t *testing.T) {
	inputs := []struct {
		rawInput string
		expected []NormalizedPath
	}{
		{"", []NormalizedPath{}},
		{`[]`, []NormalizedPath{}},
		{`[@~/abc]`, []NormalizedPath{{"~", "abc"}}},
		{`[@~/abc/def]`, []NormalizedPath{{"~", "abc/def"}}},
		{`[@"db"."sc"."st"/abc/def]`, []NormalizedPath{{`"db"."sc"."st"`, "abc/def"}}},
		{`[@db.sc.st/abc/def]`, []NormalizedPath{{`"db"."sc"."st"`, "abc/def"}}},
		{`[db.sc.st/abc/def]`, []NormalizedPath{{`"db"."sc"."st"`, "abc/def"}}},
		{`[@"db"."sc".st/abc/def]`, []NormalizedPath{{`"db"."sc"."st"`, "abc/def"}}},
		{`[@"db"."sc".st/abc/def, db."sc".st/abc]`, []NormalizedPath{{`"db"."sc"."st"`, "abc/def"}, {`"db"."sc"."st"`, "abc"}}},
	}

	badInputs := []struct {
		rawInput          string
		expectedErrorPart string
	}{
		{"[", "wrapping brackets not found"},
		{"]", "wrapping brackets not found"},
		{`[@~/]`, "contains empty path"},
		{`[@~]`, "cannot be split into stage and path"},
		{`[@"db"."sc"/abc]`, "contains incorrect stage location"},
		{`[@"db"/abc]`, "contains incorrect stage location"},
		{`[@"db"."sc"."st"."smth"/abc]`, "contains incorrect stage location"},
		{`[@"db/a"."sc"."st"/abc]`, "contains incorrect stage location"},
		{`[@"db"."sc"."st"/abc], @"db"."sc"/abc]`, "contains incorrect stage location"},
	}

	for _, tc := range inputs {
		t.Run(fmt.Sprintf("Snowflake raw imports: %s", tc.rawInput), func(t *testing.T) {
			results, err := parseFunctionOrProcedureImports(&tc.rawInput)
			require.NoError(t, err)
			require.Equal(t, tc.expected, results)
		})
	}

	for _, tc := range badInputs {
		t.Run(fmt.Sprintf("incorrect Snowflake input: %s, expecting error with: %s", tc.rawInput, tc.expectedErrorPart), func(t *testing.T) {
			_, err := parseFunctionOrProcedureImports(&tc.rawInput)
			require.Error(t, err)
			require.ErrorContains(t, err, "could not parse imports from Snowflake")
			require.ErrorContains(t, err, tc.expectedErrorPart)
		})
	}

	t.Run("Snowflake raw imports nil", func(t *testing.T) {
		results, err := parseFunctionOrProcedureImports(nil)
		require.NoError(t, err)
		require.Equal(t, []NormalizedPath{}, results)
	})
}

func Test_parseFunctionOrProcedureReturns(t *testing.T) {
	inputs := []struct {
		rawInput              string
		expectedRawDataType   string
		expectedReturnNotNull bool
	}{
		{"CHAR", "CHAR(1)", false},
		{"CHAR(1)", "CHAR(1)", false},
		{"NUMBER(30, 2)", "NUMBER(30, 2)", false},
		{"NUMBER(30,2)", "NUMBER(30, 2)", false},
		{"NUMBER(30,2) NOT NULL", "NUMBER(30, 2)", true},
		{"CHAR NOT NULL", "CHAR(1)", true},
		{"  CHAR   NOT NULL  ", "CHAR(1)", true},
		{"OBJECT", "OBJECT", false},
		{"OBJECT NOT NULL", "OBJECT", true},
	}

	badInputs := []struct {
		rawInput          string
		expectedErrorPart string
	}{
		{"", "invalid data type"},
		{"NOT NULL", "invalid data type"},
		{"CHA NOT NULL", "invalid data type"},
		{"CHA NOT NULLS", "invalid data type"},
	}

	for _, tc := range inputs {
		t.Run(fmt.Sprintf("return data type raw: %s", tc.rawInput), func(t *testing.T) {
			dt, returnNotNull, err := parseFunctionOrProcedureReturns(tc.rawInput)
			require.NoError(t, err)
			require.Equal(t, tc.expectedRawDataType, dt.ToSql())
			require.Equal(t, tc.expectedReturnNotNull, returnNotNull)
		})
	}

	for _, tc := range badInputs {
		t.Run(fmt.Sprintf("incorrect return data type raw: %s, expecting error with: %s", tc.rawInput, tc.expectedErrorPart), func(t *testing.T) {
			_, _, err := parseFunctionOrProcedureReturns(tc.rawInput)
			require.Error(t, err)
			require.ErrorContains(t, err, tc.expectedErrorPart)
		})
	}
}

func Test_ParseFunctionDescribed(t *testing.T) {
	varchar, err := datatypes.ParseDataType("VARCHAR")
	require.NoError(t, err)

	t.Run("python with every property", func(t *testing.T) {
		details, err := ParseFunctionDescribed([]FunctionProperty{
			{Property: "signature", Value: "(x VARCHAR)"},
			{Property: "returns", Value: "VARCHAR NOT NULL"},
			{Property: "language", Value: "PYTHON"},
			{Property: "null handling", Value: "RETURNS NULL ON NULL INPUT"},
			{Property: "volatility", Value: "IMMUTABLE"},
			{Property: "body", Value: "def echo(x): return x"},
			{Property: "external_access_integrations", Value: `["EAI"]`},
			{Property: "secrets", Value: `{"b":"DB.S.SEC_B","a":"DB.S.SEC_A"}`},
			{Property: "imports", Value: `[@~/a.py]`},
			{Property: "handler", Value: "echo"},
			{Property: "runtime_version", Value: "3.11"},
			{Property: "packages", Value: `['snowflake-snowpark-python']`},
			{Property: "artifact_repository", Value: `"SNOWFLAKE"."SNOWPARK"."PYPI_SHARED_REPOSITORY"`},
			{Property: "artifact_repository_packages", Value: `['snowflake-snowpark-python']`},
			{Property: "installed_packages", Value: `['python==3.11.18']`},
			{Property: "is_aggregate", Value: "true"},
			{Property: "artifact_repository_installed_packages", Value: `['boto3==1.44.23']`},
			{Property: "unknown", Value: "value"},
		})

		require.NoError(t, err)
		assert.Equal(t, FunctionDetails{
			Signature:                  []NormalizedArgument{{Name: "x", DataType: varchar}},
			Returns:                    NormalizedReturns{DataType: varchar, NotNull: true},
			Language:                   "PYTHON",
			NullHandling:               new(NullInputBehaviorReturnsNullInput),
			Volatility:                 new(ReturnResultsBehaviorImmutable),
			Body:                       new("def echo(x): return x"),
			ExternalAccessIntegrations: []AccountObjectIdentifier{NewAccountObjectIdentifier("EAI")},
			Secrets: []FunctionSecretDetails{
				{VariableName: "a", Name: NewSchemaObjectIdentifier("DB", "S", "SEC_A")},
				{VariableName: "b", Name: NewSchemaObjectIdentifier("DB", "S", "SEC_B")},
			},
			Imports:                             []NormalizedPath{{StageLocation: "~", PathOnStage: "a.py"}},
			Handler:                             new("echo"),
			RuntimeVersion:                      new("3.11"),
			Packages:                            []string{"snowflake-snowpark-python"},
			ArtifactRepository:                  new(NewSchemaObjectIdentifier("SNOWFLAKE", "SNOWPARK", "PYPI_SHARED_REPOSITORY")),
			ArtifactRepositoryPackages:          []string{"snowflake-snowpark-python"},
			InstalledPackages:                   []string{"python==3.11.18"},
			IsAggregate:                         true,
			ArtifactRepositoryInstalledPackages: []string{"boto3==1.44.23"},
		}, details)
	})

	t.Run("staged java with null values", func(t *testing.T) {
		details, err := ParseFunctionDescribed([]FunctionProperty{
			{Property: "signature", Value: "()"},
			{Property: "returns", Value: "VARCHAR"},
			{Property: "language", Value: "JAVA"},
			{Property: "imports", Value: "[@~/a.jar]"},
			{Property: "handler", Value: "TestFunc.echo"},
			{Property: "target_path", Value: ""},
			{Property: "runtime_version", Value: ""},
			{Property: "packages", Value: "[]"},
		})

		require.NoError(t, err)
		assert.Empty(t, details.Signature)
		assert.Equal(t, NormalizedReturns{DataType: varchar, NotNull: false}, details.Returns)
		assert.Nil(t, details.TargetPath)
		assert.Nil(t, details.RuntimeVersion)
		assert.Nil(t, details.Body)
		assert.Nil(t, details.Secrets)
		assert.Empty(t, details.Packages)
		assert.False(t, details.IsAggregate)
	})

	t.Run("target path", func(t *testing.T) {
		details, err := ParseFunctionDescribed([]FunctionProperty{{Property: "target_path", Value: "@~/a.jar"}})

		require.NoError(t, err)
		assert.Equal(t, &FunctionTargetPathDetails{StageLocation: "~", PathOnStage: "a.jar"}, details.TargetPath)
	})

	t.Run("invalid volatility", func(t *testing.T) {
		_, err := ParseFunctionDescribed([]FunctionProperty{{Property: "volatility", Value: "SOMETIMES"}})

		require.Error(t, err)
	})
}
