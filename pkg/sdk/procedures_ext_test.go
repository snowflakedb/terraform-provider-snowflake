package sdk

func init() {
	newId := randomSchemaObjectIdentifierInSchema(proceduresTestIdSchemaObjectIdentifierWithArguments.SchemaId())
	noArgsId := randomSchemaObjectIdentifierWithArguments()
	secretId := randomSchemaObjectIdentifier()
	secretId2 := randomSchemaObjectIdentifier()
	cteId := NewAccountObjectIdentifier("album_info_1976")

	artifactRepositoryId := randomSchemaObjectIdentifier()

	proceduresTests.CreateJava.
		withDefaultOpts(func() *CreateJavaProcedureOptions {
			return &CreateJavaProcedureOptions{
				name:           proceduresTestIdSchemaObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "TestFunc.echoVarchar",
				Packages:       []StringListItemWrapper{{Value: "com.snowflake:snowpark:1.2.0"}},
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
				opts.Imports = []StringListItemWrapper{{Value: "test_jar.jar"}}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}, {VariableName: "variable2", Name: secretId2}}
				opts.TargetPath = new("@~/testfunc.jar")
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsRestrictedCaller)
				opts.ProcedureDefinition = new("return id + name;")
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("id" NUMBER(36, 2), "name" VARCHAR(100) DEFAULT 'test') RETURNS TABLE ("country_code" VARCHAR(100)) LANGUAGE JAVA RETURNS NULL ON NULL INPUT IMMUTABLE RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:1.2.0') IMPORTS = ('test_jar.jar') HANDLER = 'TestFunc.echoVarchar' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s, 'variable2' = %s) TARGET_PATH = '@~/testfunc.jar' COMMENT = 'test comment' EXECUTE AS RESTRICTED CALLER AS return id + name;`,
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
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("d" FLOAT DEFAULT 1.0) RETURNS FLOAT NOT NULL LANGUAGE JAVASCRIPT RETURNS NULL ON NULL INPUT IMMUTABLE COMMENT = 'test comment' EXECUTE AS CALLER AS return 1;`,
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
				opts.Packages = []StringListItemWrapper{{Value: "numpy"}, {Value: "pandas"}}
				opts.Imports = []StringListItemWrapper{{Value: "numpy"}, {Value: "pandas"}}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}, {VariableName: "variable2", Name: secretId2}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
				opts.ProcedureDefinition = new("import numpy as np")
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("i" NUMBER(36, 2) DEFAULT 1) RETURNS VARIANT NULL LANGUAGE PYTHON RETURNS NULL ON NULL INPUT IMMUTABLE RUNTIME_VERSION = '3.9' ARTIFACT_REPOSITORY = %s PACKAGES = ('numpy', 'pandas') IMPORTS = ('numpy', 'pandas') HANDLER = 'udf' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s, 'variable2' = %s) COMMENT = 'test comment' EXECUTE AS CALLER AS import numpy as np`,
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
				Packages:       []StringListItemWrapper{{Value: "com.snowflake:snowpark:1.2.0"}},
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
				opts.Imports = []StringListItemWrapper{{Value: "@udf_libs/echohandler.jar"}}
				opts.ExternalAccessIntegrations = []AccountObjectIdentifier{NewAccountObjectIdentifier("ext_integration")}
				opts.Secrets = []SecretReference{{VariableName: "variable1", Name: secretId}}
				opts.TargetPath = new("@~/testfunc.jar")
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
				opts.ProcedureDefinition = new("return x")
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("x" VARCHAR(100) DEFAULT 'test') RETURNS VARCHAR(100) NOT NULL LANGUAGE SCALA RETURNS NULL ON NULL INPUT IMMUTABLE RUNTIME_VERSION = '2.0' PACKAGES = ('com.snowflake:snowpark:1.2.0') IMPORTS = ('@udf_libs/echohandler.jar') HANDLER = 'Echo.echoVarchar' EXTERNAL_ACCESS_INTEGRATIONS = ("ext_integration") SECRETS = ('variable1' = %s) TARGET_PATH = '@~/testfunc.jar' COMMENT = 'test comment' EXECUTE AS CALLER AS return x`,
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
				Returns:             ProcedureSQLReturns{ResultDataType: &ProcedureSQLReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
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
				opts.Returns = ProcedureSQLReturns{
					ResultDataType: &ProcedureSQLReturnsResultDataType{ResultDataType: dataTypeVarchar_100},
					NotNull:        new(true),
				}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ReturnResultsBehavior = new(ReturnResultsBehaviorImmutable)
				opts.Comment = new("test comment")
				opts.ExecuteAs = new(ExecuteAsCaller)
			},
			`CREATE SECURE PROCEDURE IF NOT EXISTS %s ("message" IN VARCHAR(100) DEFAULT 'test', "result" OUT VARCHAR(100)) RETURNS VARCHAR(100) NOT NULL LANGUAGE SQL RETURNS NULL ON NULL INPUT IMMUTABLE COMMENT = 'test comment' EXECUTE AS CALLER AS 3.141592654::FLOAT`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateSql_returnsEmptyTable",
			func(opts *CreateSqlProcedureOptions) {
				opts.Returns = ProcedureSQLReturns{Table: &ProcedureReturnsTable{}}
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
					Secrets:                    []SecretReference{{VariableName: "abc", Name: secretId}},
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
		withModifyAndExpectedSqlf(
			case_Procedures_sql_Alter_Unset,
			func(opts *AlterProcedureOptions) {
				opts.Unset = &ProcedureUnset{
					Comment:                    new(true),
					ExternalAccessIntegrations: new(true),
					Secrets:                    new(true),
					EnableConsoleOutput:        new(true),
					LogEventLevel:              new(true),
					LogLevel:                   new(true),
					MetricLevel:                new(true),
					TraceLevel:                 new(true),
				}
			},
			`ALTER PROCEDURE IF EXISTS %s UNSET COMMENT, EXTERNAL_ACCESS_INTEGRATIONS, SECRETS, ENABLE_CONSOLE_OUTPUT, LOG_EVENT_LEVEL, LOG_LEVEL, METRIC_LEVEL, TRACE_LEVEL`,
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

	proceduresTests.Call.
		withExpectedSqlf(
			case_Procedures_sql_Call_basic,
			`CALL %s ()`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Call_allOptions_namedArgs",
			func(opts *CallProcedureOptions) {
				opts.CallArguments = []string{"province => 'Manitoba'", "amount => 127.4"}
				opts.ScriptingVariable = new(":ret")
			},
			`CALL %s (province => 'Manitoba', amount => 127.4) INTO :ret`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_Call_allOptions_positionalArgs",
			func(opts *CallProcedureOptions) {
				opts.CallArguments = []string{"'Manitoba'", "127.4"}
				opts.ScriptingVariable = new(":ret")
			},
			`CALL %s ('Manitoba', 127.4) INTO :ret`,
			proceduresTestIdSchemaObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateAndCallForJava.
		withDefaultOpts(func() *CreateAndCallForJavaProcedureOptions {
			return &CreateAndCallForJavaProcedureOptions{
				Name:           proceduresTestIdAccountObjectIdentifier,
				ProcedureName:  proceduresTestIdAccountObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "TestFunc.echoVarchar",
				Packages:       []ProcedurePackage{{ProcedurePackage: "com.snowflake:snowpark:1.2.0"}},
				RuntimeVersion: "1.8",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateAndCallForJava_basic,
			`WITH %s AS PROCEDURE () RETURNS VARCHAR(100) LANGUAGE JAVA RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'TestFunc.echoVarchar' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateAndCallForJava_all,
			func(opts *CreateAndCallForJavaProcedureOptions) {
				opts.Arguments = []ProcedureArgument{{ArgName: "id", ArgDataType: dataTypeNumber_36_2}, {ArgName: "name", ArgDataType: dataTypeVarchar_100}}
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{Columns: []ProcedureColumn{{ColumnName: "country_code", ColumnDataType: dataTypeVarchar_100}}}}
				opts.Imports = []ProcedureImport{{ProcedureImport: "test_jar.jar"}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ProcedureDefinition = new("return id + name;")
				opts.WithClause = &ProcedureWithClause{CteName: cteId, CteColumns: []string{"x", "y"}, Statement: "(select m.album_ID, m.album_name, b.band_name from music_albums)"}
				opts.ScriptingVariable = new(":ret")
				opts.CallArguments = []string{"1", "rnd"}
			},
			`WITH %s AS PROCEDURE ("id" NUMBER(36, 2), "name" VARCHAR(100)) RETURNS TABLE ("country_code" VARCHAR(100)) LANGUAGE JAVA RETURNS NULL ON NULL INPUT RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:1.2.0') IMPORTS = ('test_jar.jar') HANDLER = 'TestFunc.echoVarchar' AS 'return id + name;' , %s (x, y) AS (select m.album_ID, m.album_name, b.band_name from music_albums) CALL %s (1, rnd) INTO :ret`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), cteId.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateAndCallForJava_noArguments",
			func(opts *CreateAndCallForJavaProcedureOptions) {
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{}}
				opts.Packages = []ProcedurePackage{{ProcedurePackage: "com.snowflake:snowpark:latest"}}
			},
			`WITH %s AS PROCEDURE () RETURNS TABLE () LANGUAGE JAVA RUNTIME_VERSION = '1.8' PACKAGES = ('com.snowflake:snowpark:latest') HANDLER = 'TestFunc.echoVarchar' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateAndCallForScala.
		withDefaultOpts(func() *CreateAndCallForScalaProcedureOptions {
			return &CreateAndCallForScalaProcedureOptions{
				Name:           proceduresTestIdAccountObjectIdentifier,
				ProcedureName:  proceduresTestIdAccountObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "TestFunc.echoVarchar",
				Packages:       []ProcedurePackage{{ProcedurePackage: "com.snowflake:snowpark:1.2.0"}},
				RuntimeVersion: "2.12",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateAndCallForScala_basic,
			`WITH %s AS PROCEDURE () RETURNS VARCHAR(100) LANGUAGE SCALA RUNTIME_VERSION = '2.12' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'TestFunc.echoVarchar' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateAndCallForScala_all,
			func(opts *CreateAndCallForScalaProcedureOptions) {
				opts.Arguments = []ProcedureArgument{{ArgName: "id", ArgDataType: dataTypeNumber_36_2}, {ArgName: "name", ArgDataType: dataTypeVarchar_100}}
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{Columns: []ProcedureColumn{{ColumnName: "country_code", ColumnDataType: dataTypeVarchar_100}}}}
				opts.Imports = []ProcedureImport{{ProcedureImport: "test_jar.jar"}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ProcedureDefinition = new("return id + name;")
				opts.WithClauses = []ProcedureWithClause{{CteName: cteId, CteColumns: []string{"x", "y"}, Statement: "(select m.album_ID, m.album_name, b.band_name from music_albums)"}}
				opts.ScriptingVariable = new(":ret")
				opts.CallArguments = []string{"1", "rnd"}
			},
			`WITH %s AS PROCEDURE ("id" NUMBER(36, 2), "name" VARCHAR(100)) RETURNS TABLE ("country_code" VARCHAR(100)) LANGUAGE SCALA RETURNS NULL ON NULL INPUT RUNTIME_VERSION = '2.12' PACKAGES = ('com.snowflake:snowpark:1.2.0') IMPORTS = ('test_jar.jar') HANDLER = 'TestFunc.echoVarchar' AS 'return id + name;' , %s (x, y) AS (select m.album_ID, m.album_name, b.band_name from music_albums) CALL %s (1, rnd) INTO :ret`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), cteId.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateAndCallForScala_noArguments",
			func(opts *CreateAndCallForScalaProcedureOptions) {
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{}}
			},
			`WITH %s AS PROCEDURE () RETURNS TABLE () LANGUAGE SCALA RUNTIME_VERSION = '2.12' PACKAGES = ('com.snowflake:snowpark:1.2.0') HANDLER = 'TestFunc.echoVarchar' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateAndCallForJavaScript.
		withDefaultOpts(func() *CreateAndCallForJavaScriptProcedureOptions {
			return &CreateAndCallForJavaScriptProcedureOptions{
				Name:                proceduresTestIdAccountObjectIdentifier,
				ProcedureName:       proceduresTestIdAccountObjectIdentifier,
				ResultDataType:      dataTypeFloat,
				ProcedureDefinition: "return 1;",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateAndCallForJavaScript_basic,
			`WITH %s AS PROCEDURE () RETURNS FLOAT LANGUAGE JAVASCRIPT AS 'return 1;' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateAndCallForJavaScript_all,
			func(opts *CreateAndCallForJavaScriptProcedureOptions) {
				opts.Arguments = []ProcedureArgument{{ArgName: "d", ArgDataType: dataTypeFloat, DefaultValue: new("1.0")}}
				opts.NotNull = new(true)
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ProcedureDefinition = "return 1;"
				opts.WithClauses = []ProcedureWithClause{{CteName: cteId, CteColumns: []string{"x", "y"}, Statement: "(select m.album_ID, m.album_name, b.band_name from music_albums)"}}
				opts.ScriptingVariable = new(":ret")
				opts.CallArguments = []string{"1"}
			},
			`WITH %s AS PROCEDURE ("d" FLOAT DEFAULT 1.0) RETURNS FLOAT NOT NULL LANGUAGE JAVASCRIPT RETURNS NULL ON NULL INPUT AS 'return 1;' , %s (x, y) AS (select m.album_ID, m.album_name, b.band_name from music_albums) CALL %s (1) INTO :ret`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), cteId.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateAndCallForPython.
		withDefaultOpts(func() *CreateAndCallForPythonProcedureOptions {
			return &CreateAndCallForPythonProcedureOptions{
				Name:           proceduresTestIdAccountObjectIdentifier,
				ProcedureName:  proceduresTestIdAccountObjectIdentifier,
				Returns:        ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVarchar_100}},
				Handler:        "udf",
				Packages:       []ProcedurePackage{{ProcedurePackage: "snowflake-snowpark-python"}},
				RuntimeVersion: "3.9",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateAndCallForPython_basic,
			`WITH %s AS PROCEDURE () RETURNS VARCHAR(100) LANGUAGE PYTHON RUNTIME_VERSION = '3.9' PACKAGES = ('snowflake-snowpark-python') HANDLER = 'udf' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateAndCallForPython_all,
			func(opts *CreateAndCallForPythonProcedureOptions) {
				opts.Arguments = []ProcedureArgument{{ArgName: "i", ArgDataType: dataTypeNumber_36_2, DefaultValue: new("1")}}
				opts.Returns = ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeVariant, Null: new(true)}}
				opts.Packages = []ProcedurePackage{{ProcedurePackage: "numpy"}, {ProcedurePackage: "pandas"}}
				opts.Imports = []ProcedureImport{{ProcedureImport: "numpy"}, {ProcedureImport: "pandas"}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ProcedureDefinition = new("import numpy as np")
				opts.WithClauses = []ProcedureWithClause{{CteName: cteId, CteColumns: []string{"x", "y"}, Statement: "(select m.album_ID, m.album_name, b.band_name from music_albums)"}}
				opts.ScriptingVariable = new(":ret")
				opts.CallArguments = []string{"1"}
			},
			`WITH %s AS PROCEDURE ("i" NUMBER(36, 2) DEFAULT 1) RETURNS VARIANT NULL LANGUAGE PYTHON RETURNS NULL ON NULL INPUT RUNTIME_VERSION = '3.9' PACKAGES = ('numpy', 'pandas') IMPORTS = ('numpy', 'pandas') HANDLER = 'udf' AS 'import numpy as np' , %s (x, y) AS (select m.album_ID, m.album_name, b.band_name from music_albums) CALL %s (1) INTO :ret`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), cteId.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateAndCallForPython_noArguments",
			func(opts *CreateAndCallForPythonProcedureOptions) {
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{}}
			},
			`WITH %s AS PROCEDURE () RETURNS TABLE () LANGUAGE PYTHON RUNTIME_VERSION = '3.9' PACKAGES = ('snowflake-snowpark-python') HANDLER = 'udf' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		)

	proceduresTests.CreateAndCallForSQL.
		withDefaultOpts(func() *CreateAndCallForSQLProcedureOptions {
			return &CreateAndCallForSQLProcedureOptions{
				Name:                proceduresTestIdAccountObjectIdentifier,
				ProcedureName:       proceduresTestIdAccountObjectIdentifier,
				Returns:             ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeFloat}},
				ProcedureDefinition: "3.141592654::FLOAT",
			}
		}).
		withExpectedSqlf(
			case_Procedures_sql_CreateAndCallForSQL_basic,
			`WITH %s AS PROCEDURE () RETURNS FLOAT LANGUAGE SQL AS '3.141592654::FLOAT' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withModifyAndExpectedSqlf(
			case_Procedures_sql_CreateAndCallForSQL_all,
			func(opts *CreateAndCallForSQLProcedureOptions) {
				opts.Arguments = []ProcedureArgument{{ArgName: "message", ArgDataType: dataTypeVarchar_100, DefaultValue: new("'test'")}}
				opts.Returns = ProcedureReturns{ResultDataType: &ProcedureReturnsResultDataType{ResultDataType: dataTypeFloat}}
				opts.NullInputBehavior = new(NullInputBehaviorReturnsNullInput)
				opts.ProcedureDefinition = "3.141592654::FLOAT"
				opts.WithClauses = []ProcedureWithClause{{CteName: cteId, CteColumns: []string{"x", "y"}, Statement: "(select m.album_ID, m.album_name, b.band_name from music_albums)"}}
				opts.ScriptingVariable = new(":ret")
				opts.CallArguments = []string{"1"}
			},
			`WITH %s AS PROCEDURE ("message" VARCHAR(100) DEFAULT 'test') RETURNS FLOAT LANGUAGE SQL RETURNS NULL ON NULL INPUT AS '3.141592654::FLOAT' , %s (x, y) AS (select m.album_ID, m.album_name, b.band_name from music_albums) CALL %s (1) INTO :ret`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), cteId.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		).
		withAdditionalSqlCasef(
			"sql_CreateAndCallForSQL_noArguments",
			func(opts *CreateAndCallForSQLProcedureOptions) {
				opts.Returns = ProcedureReturns{Table: &ProcedureReturnsTable{}}
			},
			`WITH %s AS PROCEDURE () RETURNS TABLE () LANGUAGE SQL AS '3.141592654::FLOAT' CALL %s ()`,
			proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(), proceduresTestIdAccountObjectIdentifier.FullyQualifiedName(),
		)
}
