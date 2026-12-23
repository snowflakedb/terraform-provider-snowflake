package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var ProcedureExecuteAs = ssot.NewEnum("ExecuteAs", "ExecuteAsValues", "OWNER", "CALLER", "RESTRICTED CALLER")

var ProcedureArgumentMode = ssot.NewEnum("ProcedureArgumentMode", "ProcedureArgumentModes", "IN", "OUT").
	WithAliases("IN", "INPUT").
	WithAliases("OUT", "OUTPUT")

// procedureAttrs are the attributes of every procedure language.
var procedureAttrs = struct {
	Arguments           ssot.Attribute
	IsSecure            ssot.Attribute
	NullInputBehavior   ssot.Attribute
	Comment             ssot.Attribute
	ExecuteAs           ssot.Attribute
	ProcedureDefinition ssot.Attribute
}{
	Arguments: func() ssot.Attribute {
		attr := functionAndProcedureArguments("ProcedureArgument")
		attr.Description = "List of the arguments for the procedure. Consult the [docs](https://docs.snowflake.com/en/sql-reference/sql/create-procedure#all-languages) for more details."
		return attr
	}(),
	IsSecure: func() ssot.Attribute {
		attr := describedAttr(functionAndProcedureAttrs.IsSecure, "Specifies that the procedure is secure. For more information about secure procedures, see [Protecting Sensitive Information with Secure UDFs and Stored Procedures](https://docs.snowflake.com/en/developer-guide/secure-udf-procedure).")
		// ALTER PROCEDURE cannot change it, while ALTER FUNCTION can set and unset SECURE.
		attr.ForceNew = true
		return attr
	}(),
	NullInputBehavior: describedAttr(functionAndProcedureAttrs.NullInputBehavior, "Specifies the behavior of the procedure when called with null inputs."),
	Comment:           describedAttr(functionAndProcedureAttrs.Comment, "Specifies a comment for the procedure."),
	ExecuteAs: ssot.Attribute{
		Name:                "execute_as",
		Type:                ssot.AttrEnum,
		Enum:                ProcedureExecuteAs,
		CreateSql:           ssot.EnumParameter(ssot.Sql("EXECUTE AS"), ssot.NoEquals()),
		ShowName:            "execute as",
		HasSnowflakeDefault: true,
		// ALTER PROCEDURE ... EXECUTE AS is a statement of its own, so the ext after alter hook of the resource runs it.
		SkipUpdate:  true,
		Description: "Specifies whether the stored procedure executes with the privileges of the owner (an “owner’s rights” stored procedure) or with the privileges of the caller (a “caller’s rights” stored procedure). If you execute the statement CREATE PROCEDURE … EXECUTE AS CALLER, then in the future the procedure will execute as a caller’s rights procedure. If you execute CREATE PROCEDURE … EXECUTE AS OWNER, then the procedure will execute as an owner’s rights procedure. For more information, see [Understanding caller’s rights and owner’s rights stored procedures](https://docs.snowflake.com/en/developer-guide/stored-procedure/stored-procedures-rights).",
	},
	ProcedureDefinition: ssot.Attribute{
		Name:           "procedure_definition",
		Type:           ssot.AttrString,
		CreateSql:      ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.DoubleDollarQuotes(), ssot.FieldName("ProcedureDefinition")),
		ShowName:       "body",
		OptionalInShow: true,
		ForceNew:       true,
	},
}

// procedureParametersWithoutAutoEventLogging are the resource parameters of a procedure in any language but SQL.
// Snowflake accepts AUTO_EVENT_LOGGING only for SQL procedures and rejects it for the others.
var procedureParametersWithoutAutoEventLogging = []ssot.ParameterDef{
	EnableConsoleOutput,
	LogEventLevel,
	LogLevel,
	MetricLevel,
	TraceLevel,
}

// procedureDefinitionDescription is the description of procedure_definition for a language, with the link to its documentation.
func procedureDefinitionDescription(language, linkName, linkUrl string) string {
	return "Defines the code executed by the stored procedure. The definition can consist of any valid code. Wrapping `$$` signs are added by the provider automatically; do not include them. The `procedure_definition` value must be " + language + " source code. For more information, see [" + linkName + "](" + linkUrl + ")."
}

// procedureReturnsDataType is the returns block of a procedure language whose RETURNS is a result data type only, such as JavaScript,
// with the descriptions of a procedure. The link is the documentation of the data types of the language.
func procedureReturnsDataType(structName, linkName, linkUrl string) ssot.Attribute {
	attr := returnsResultDataType(ssot.ObjectParameter(ssot.Sql("RETURNS"), ssot.KeywordShape(), ssot.StructName(structName)))
	attr.Description = "Specifies the type of the result returned by the stored procedure. For more information, see [" + linkName + "](" + linkUrl + ")."
	attr.Children[1].Description = "Specifies that the procedure must not return NULL."
	return attr
}

// procedureShowAttrs are the SHOW columns that procedures read differently from functions.
var procedureShowAttrs = struct {
	Arguments ssot.Attribute
}{
	Arguments: ssot.Attribute{Name: "arguments", Type: ssot.AttrString, SdkString: true, Readonly: true, ManualConvert: true, PairedPlainKind: "[]ShowArgument"},
}

// procedureReturns is RETURNS of Java, Python, Scala, and SQL: a type that may be NULL or NOT NULL, or a table.
func procedureReturns() ssot.Attribute {
	return functionAndProcedureReturns("Procedure")
}

// Procedure is the base of the procedure variants, one per handler language. All of them are the same Snowflake object,
// PROCEDURE, and share one SDK interface, which is built from this object.
//
// Where Snowflake differs from the documentation:
//   - CREATE PROCEDURE accepts IF NOT EXISTS.
//   - CREATE PROCEDURE accepts the procedure parameters but ignores them. Only ALTER PROCEDURE SET sets them.
//   - ALTER PROCEDURE sets and unsets AUTO_EVENT_LOGGING, ENABLE_CONSOLE_OUTPUT, LOG_EVENT_LEVEL, and METRIC_LEVEL.
//   - ALTER PROCEDURE unsets EXTERNAL_ACCESS_INTEGRATIONS and the parameters.
//   - ALTER PROCEDURE UNSET SECRETS runs without an error, but it does nothing: the procedure keeps its secrets.
//     ALTER PROCEDURE SET SECRETS = () is the only way to remove them.
//   - Removing the external access integrations does not remove the secrets, it only hides them. DESCRIBE PROCEDURE
//     and GET_DDL stop showing the secrets, but SHOW USER PROCEDURES still lists them, and DESCRIBE PROCEDURE shows
//     them again once an integration is added back.
//   - CREATE PROCEDURE for Java, Python, and Scala rejects the null input behavior and the volatility where the page
//     lists them, after HANDLER. Snowflake accepts them right after LANGUAGE.
//   - SECURE is accepted for SQL, EXTERNAL_ACCESS_INTEGRATIONS and SECRETS for Scala, and NULL after the JavaScript and
//     the SQL result type.
//   - SHOW USER PROCEDURES returns schema_name and catalog_name in double quotes when the name needs them.
//   - DESCRIBE PROCEDURE of a SQL procedure has no null handling and volatility properties.
var Procedure = ssot.Object{
	Name:            "Procedure",
	NamePlural:      "Procedures",
	IdType:          "SchemaObjectIdentifierWithArguments",
	BaseVariant:     &ssot.BaseVariant{NotResource: true},
	AdditionalEnums: []*ssot.Enum{NullInputBehavior, ProcedureExecuteAs, ProcedureArgumentMode},
	Generators: []ssot.GeneratorOption{
		ssot.WithSchema(
			ssot.SchemaShow(ssot.SchemaShowManualFields(
				&procedureShowAttrs.Arguments,
				&functionAndProcedureShowAttrs.ReturnType,
				&functionAndProcedureAttrs.Secrets,
			), ssot.SchemaShowListFields(&functionAndProcedureAttrs.ExternalAccessIntegrations)),
			ssot.SchemaDescribe(ssot.SchemaDescribeManualFields(
				&functionAndProcedureDescribeAttrs.Signature,
				&functionAndProcedureDescribeAttrs.Returns,
				&functionAndProcedureAttrs.Secrets,
				&functionAndProcedureAttrs.Imports,
				&functionAndProcedureDescribeAttrs.TargetPath,
			), ssot.SchemaDescribeListFields(&functionAndProcedureAttrs.ExternalAccessIntegrations, &functionAndProcedureAttrs.Packages)),
		),
		ssot.WithShowOutputAssert(
			ssot.ShowOutputShow(ssot.ShowOutputShowSkipFields(
				&procedureShowAttrs.Arguments,
				&functionAndProcedureShowAttrs.ArgumentsRaw,
				&functionAndProcedureShowAttrs.ReturnTypeRaw,
			)),
			ssot.ShowOutputDescribe(ssot.ShowOutputDescribeSkipFields(
				&functionAndProcedureDescribeAttrs.Signature,
				&functionAndProcedureDescribeAttrs.Returns,
			)),
		),
		ssot.WithObjectAssert(
			ssot.ObjectAssertShow(ssot.ObjectAssertShowSkipFields(&procedureShowAttrs.Arguments)),
			ssot.ObjectAssertDescribe(
				ssot.ObjectAssertDescribeMethod("DescribeDetails"),
				ssot.ObjectAssertDescribeSkipFields(&functionAndProcedureDescribeAttrs.Signature),
			),
		),
		ssot.WithSdk(
			ssot.SdkCreateForVariants(),
			ssot.SdkAlter(ssot.SdkAlterSetList()),
			ssot.SdkDrop(),
			ssot.SdkShow(
				ssot.SdkShowDoc("https://docs.snowflake.com/en/sql-reference/sql/show-user-procedures"),
				ssot.SdkShowSql("USER PROCEDURES"),
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedIn(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDExtendedIn),
				ssot.SdkShowPlainOnly(&functionAndProcedureShowAttrs.ArgumentsRaw, "[]string"),
				ssot.SdkShowPlainOnly(&functionAndProcedureShowAttrs.ReturnType, "datatypes.DataType"),
				ssot.SdkShowPlainOnly(&functionAndProcedureShowAttrs.ReturnTypeRaw, "string"),
			),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-procedure"),
				ssot.SdkDescribeDetails(
					ssot.SdkDescribeDetailsNestedField(&functionAndProcedureAttrs.Secrets),
					ssot.SdkDescribeDetailsMethod(),
					ssot.SdkDescribeDetailsParseIgnoreUnknown(),
					ssot.SdkDescribeDetailsParse(
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.Signature, "signature"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.Returns, "returns"),
						ssot.DescribeProperty(&functionAndProcedureDescribeAttrs.Language, "language"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.NullInputBehavior, "null handling"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.Volatility, "volatility"),
						ssot.DescribePropertyParsed(&procedureAttrs.ProcedureDefinition, "body"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.ExternalAccessIntegrations, "external_access_integrations"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Secrets, "secrets"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Imports, "imports"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Handler, "handler"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.RuntimeVersion, "runtime_version"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Packages, "packages"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.TargetPath, "target_path"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.InstalledPackages, "installed_packages"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.ArtifactRepository, "artifact_repository"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.ArtifactRepositoryPackages, "artifact_repository_packages"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.ArtifactRepositoryInstalledPackages, "artifact_repository_installed_packages"),
						ssot.DescribePropertyParsed(&procedureAttrs.ExecuteAs, "execute as"),
					),
				),
			),
		),
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&functionAndProcedureShowAttrs.CreatedOn,
			&functionAndProcedureShowAttrs.Name,
			&functionAndProcedureShowAttrs.SchemaName,
			&functionAndProcedureShowAttrs.IsBuiltin,
			&functionAndProcedureShowAttrs.IsAggregate,
			&functionAndProcedureShowAttrs.IsAnsi,
			&functionAndProcedureShowAttrs.MinNumArguments,
			&functionAndProcedureShowAttrs.MaxNumArguments,
			&procedureShowAttrs.Arguments,
			&functionAndProcedureShowAttrs.ArgumentsRaw,
			&functionAndProcedureShowAttrs.ReturnType,
			&functionAndProcedureShowAttrs.ReturnTypeRaw,
			&functionAndProcedureAttrs.Comment,
			&functionAndProcedureShowAttrs.CatalogName,
			&functionAndProcedureShowAttrs.IsTableFunction,
			&functionAndProcedureShowAttrs.ValidForClustering,
			&functionAndProcedureAttrs.IsSecure,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&functionAndProcedureDescribeAttrs.Property,
			&functionAndProcedureDescribeAttrs.Value,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&functionAndProcedureDescribeAttrs.Signature,
			&functionAndProcedureDescribeAttrs.Returns,
			&functionAndProcedureDescribeAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAndProcedureDescribeAttrs.Volatility,
			&procedureAttrs.ProcedureDefinition,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.Imports,
			&functionAndProcedureAttrs.Handler,
			&functionAndProcedureAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.Packages,
			&functionAndProcedureDescribeAttrs.TargetPath,
			&functionAndProcedureDescribeAttrs.InstalledPackages,
			&functionAndProcedureAttrs.ArtifactRepository,
			&functionAndProcedureDescribeAttrs.ArtifactRepositoryPackages,
			&functionAndProcedureDescribeAttrs.ArtifactRepositoryInstalledPackages,
			&procedureAttrs.ExecuteAs,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-procedure",
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				&functionAndProcedureAttrs.Comment,
				&functionAndProcedureAttrs.ExternalAccessIntegrations,
				&functionAndProcedureAttrs.Secrets,
				ssot.Parameters,
			),
			ssot.AlterUnset(
				&functionAndProcedureAttrs.Comment,
				&functionAndProcedureAttrs.ExternalAccessIntegrations,
				ssot.Parameters,
			),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
			ssot.AlterEnum("ExecuteAs", "EXECUTE AS", ProcedureExecuteAs),
		},
	},
}
