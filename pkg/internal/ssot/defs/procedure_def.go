package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var ProcedureExecuteAs = ssot.NewEnum("ExecuteAs", "ExecuteAsValues", "OWNER", "CALLER", "RESTRICTED CALLER")

var ProcedureArgumentMode = ssot.NewEnum("ProcedureArgumentMode", "ProcedureArgumentModes", "IN", "INPUT", "OUT", "OUTPUT")

// procedureAttrs are the clauses that only procedures have.
var procedureAttrs = struct {
	ExecuteAs           ssot.Attribute
	ProcedureDefinition ssot.Attribute
}{
	ExecuteAs: ssot.Attribute{
		Name:      "execute_as",
		Type:      ssot.AttrEnum,
		Enum:      ProcedureExecuteAs,
		CreateSql: ssot.EnumParameter(ssot.Sql("EXECUTE AS"), ssot.NoEquals()),
		ShowName:  "execute as",
	},
	ProcedureDefinition: ssot.Attribute{
		Name:           "procedure_definition",
		Type:           ssot.AttrString,
		CreateSql:      ssot.PlainParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.FieldName("ProcedureDefinition")),
		ShowName:       "body",
		OptionalInShow: true,
	},
}

// procedureReturns is RETURNS of Java, Python, Scala, and SQL: a type that may be NULL or NOT NULL, or a table.
func procedureReturns() ssot.Attribute {
	resultDataType := procedureResultDataType("result_data_type", ssot.ObjectParameter(ssot.KeywordShape(), ssot.StructName("ProcedureReturnsResultDataType")))
	table := returnsTable("Procedure")
	return ssot.Attribute{
		Name:        "returns",
		Type:        ssot.AttrObject,
		Required:    true,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(ssot.Sql("RETURNS"), ssot.KeywordShape(), ssot.StructName("ProcedureReturns")),
		Children:    []ssot.Attribute{resultDataType, table},
		Validations: []ssot.Validation{ssot.ExactlyOneOf(resultDataType, table)},
	}
}

// procedureResultDataType is a result type that may be NULL or NOT NULL.
func procedureResultDataType(name string, clause ssot.SqlClause) ssot.Attribute {
	null := ssot.Attribute{Name: "null", Type: ssot.AttrBool, CreateSql: ssot.BoolKeyword()}
	notNull := ssot.Attribute{Name: "not_null", Type: ssot.AttrBool, CreateSql: ssot.BoolKeyword(ssot.Sql("NOT NULL"))}
	return ssot.Attribute{
		Name:      name,
		Type:      ssot.AttrObject,
		SqlOnly:   true,
		CreateSql: clause,
		Children: []ssot.Attribute{
			{Name: "result_data_type", Type: ssot.AttrString, Required: true, CreateSql: ssot.PredefinedType("datatypes.DataType", ssot.NoQuotes(), ssot.NoEquals())},
			null,
			notNull,
		},
		Validations: []ssot.Validation{ssot.Conflicting(null, notNull)},
	}
}

func procedureLanguage(language string) ssot.Attribute {
	return ssot.Attribute{
		Name:      "language",
		SqlOnly:   true,
		CreateSql: ssot.StaticSQL("language", "LANGUAGE "+language),
	}
}

// procedureShowAttrs are the SHOW PROCEDURES columns.
var procedureShowAttrs = struct {
	CreatedOn          ssot.Attribute
	Name               ssot.Attribute
	SchemaName         ssot.Attribute
	IsBuiltin          ssot.Attribute
	IsAggregate        ssot.Attribute
	IsAnsi             ssot.Attribute
	MinNumArguments    ssot.Attribute
	MaxNumArguments    ssot.Attribute
	Arguments          ssot.Attribute
	ArgumentsRaw       ssot.Attribute
	ReturnType         ssot.Attribute
	ReturnTypeRaw      ssot.Attribute
	CatalogName        ssot.Attribute
	IsTableFunction    ssot.Attribute
	ValidForClustering ssot.Attribute
}{
	CreatedOn:          ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:               ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	SchemaName:         ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	IsBuiltin:          ssot.Attribute{Name: "is_builtin", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsAggregate:        ssot.Attribute{Name: "is_aggregate", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsAnsi:             ssot.Attribute{Name: "is_ansi", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	MinNumArguments:    ssot.Attribute{Name: "min_num_arguments", Type: ssot.AttrInt, Readonly: true},
	MaxNumArguments:    ssot.Attribute{Name: "max_num_arguments", Type: ssot.AttrInt, Readonly: true},
	Arguments:          ssot.Attribute{Name: "arguments", Type: ssot.AttrString, Readonly: true, ManualConvert: true, PairedPlainKind: "[]datatypes.DataType"},
	ArgumentsRaw:       ssot.Attribute{Name: "arguments_raw", Type: ssot.AttrString, Readonly: true},
	ReturnType:         ssot.Attribute{Name: "return_type", Type: ssot.AttrString, Readonly: true},
	ReturnTypeRaw:      ssot.Attribute{Name: "return_type_raw", Type: ssot.AttrString, Readonly: true},
	CatalogName:        ssot.Attribute{Name: "catalog_name", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	IsTableFunction:    ssot.Attribute{Name: "is_table_function", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	ValidForClustering: ssot.Attribute{Name: "valid_for_clustering", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
}

// procedureDescribeAttrs are the DESCRIBE PROCEDURE rows and the properties that no resource attribute sets.
var procedureDescribeAttrs = struct {
	Property                            ssot.Attribute
	Value                               ssot.Attribute
	Signature                           ssot.Attribute
	Returns                             ssot.Attribute
	Language                            ssot.Attribute
	Volatility                          ssot.Attribute
	TargetPath                          ssot.Attribute
	InstalledPackages                   ssot.Attribute
	ArtifactRepositoryPackages          ssot.Attribute
	ArtifactRepositoryInstalledPackages ssot.Attribute
}{
	Property:   ssot.Attribute{Name: "property", Type: ssot.AttrString, Readonly: true},
	Value:      ssot.Attribute{Name: "value", Type: ssot.AttrString, Readonly: true, OptionalInDb: true},
	Signature:  ssot.Attribute{Name: "signature", Type: ssot.AttrString, Readonly: true, PairedPlainKind: "[]NormalizedArgument"},
	Returns:    ssot.Attribute{Name: "returns", Type: ssot.AttrString, Readonly: true, PairedPlainKind: "NormalizedReturns"},
	Language:   ssot.Attribute{Name: "language", Type: ssot.AttrString, Readonly: true},
	Volatility: ssot.Attribute{Name: "volatility", Type: ssot.AttrEnum, Enum: ReturnResultsBehavior, Readonly: true, OptionalInShow: true},
	// TargetPath is the stage and the path of functionAndProcedureAttrs.TargetPath, which CREATE sends as one string.
	TargetPath: ssot.Attribute{
		Name:           "target_path",
		Type:           ssot.AttrObject,
		Readonly:       true,
		OptionalInShow: true,
		Children: []ssot.Attribute{
			{Name: "stage_location", Type: ssot.AttrString},
			{Name: "path_on_stage", Type: ssot.AttrString},
		},
	},
	InstalledPackages:                   procedureDescribePackageList("installed_packages"),
	ArtifactRepositoryPackages:          procedureDescribePackageList("artifact_repository_packages"),
	ArtifactRepositoryInstalledPackages: procedureDescribePackageList("artifact_repository_installed_packages"),
}

func procedureDescribePackageList(name string) ssot.Attribute {
	return ssot.Attribute{Name: name, Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}, Readonly: true}
}

// Procedure is the base of the procedure variants, one per handler language. All of them are the same Snowflake object,
// PROCEDURE, and share one SDK interface, which is built from this object.
//
// Where Snowflake differs from the documentation:
//   - CREATE PROCEDURE accepts IF NOT EXISTS.
//   - CREATE PROCEDURE accepts the procedure parameters but ignores them. Only ALTER PROCEDURE SET sets them.
//   - ALTER PROCEDURE sets and unsets AUTO_EVENT_LOGGING, ENABLE_CONSOLE_OUTPUT, LOG_EVENT_LEVEL, and METRIC_LEVEL.
//   - ALTER PROCEDURE unsets EXTERNAL_ACCESS_INTEGRATIONS, SECRETS, and the parameters.
//   - CREATE PROCEDURE for Java, Python, and Scala rejects the null input behavior and the volatility where the page
//     lists them, after HANDLER. Snowflake accepts them right after LANGUAGE.
//   - SECURE is accepted for SQL, EXTERNAL_ACCESS_INTEGRATIONS and SECRETS for Scala, and NULL after the JavaScript and
//     the SQL result type.
//   - SHOW PROCEDURES also returns the secrets and external_access_integrations columns: empty for a procedure that
//     cannot have them, otherwise a JSON object and a JSON array.
//   - SHOW PROCEDURES returns schema_name and catalog_name in double quotes when the name needs them.
//   - SHOW PROCEDURES lists an OUT argument with its mode in arguments, such as P(OUT VARCHAR).
//   - DESCRIBE PROCEDURE of a SQL procedure has no null handling and volatility properties.
var Procedure = ssot.Object{
	Name:            "Procedure",
	NamePlural:      "Procedures",
	IdType:          "SchemaObjectIdentifierWithArguments",
	BaseVariant:     &ssot.BaseVariant{NotResource: true},
	AdditionalEnums: []*ssot.Enum{NullInputBehavior, ProcedureExecuteAs, ProcedureArgumentMode},
	Generators: []ssot.GeneratorOption{
		ssot.WithSdk(
			ssot.SdkCreateForVariants(),
			ssot.SdkAlter(ssot.SdkAlterSetList()),
			ssot.SdkDrop(),
			ssot.SdkShow(
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedIn(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDExtendedIn),
				ssot.SdkShowPlainOnly(&procedureShowAttrs.ArgumentsRaw, "[]string"),
				ssot.SdkShowPlainOnly(&procedureShowAttrs.ReturnType, "datatypes.DataType"),
				ssot.SdkShowPlainOnly(&procedureShowAttrs.ReturnTypeRaw, "string"),
			),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-procedure"),
				ssot.SdkDescribeDetails(
					ssot.SdkDescribeDetailsNestedField(&functionAndProcedureAttrs.Imports, &functionAndProcedureAttrs.Secrets),
					ssot.SdkDescribeDetailsMethod(),
					ssot.SdkDescribeDetailsParseIgnoreUnknown(),
					ssot.SdkDescribeDetailsParse(
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.Signature, "signature"),
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.Returns, "returns"),
						ssot.DescribeProperty(&procedureDescribeAttrs.Language, "language"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.NullInputBehavior, "null handling"),
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.Volatility, "volatility"),
						ssot.DescribePropertyParsed(&procedureAttrs.ProcedureDefinition, "body"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.ExternalAccessIntegrations, "external_access_integrations"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Secrets, "secrets"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Imports, "imports"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Handler, "handler"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.RuntimeVersion, "runtime_version"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Packages, "packages"),
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.TargetPath, "target_path"),
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.InstalledPackages, "installed_packages"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.ArtifactRepository, "artifact_repository"),
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.ArtifactRepositoryPackages, "artifact_repository_packages"),
						ssot.DescribePropertyParsed(&procedureDescribeAttrs.ArtifactRepositoryInstalledPackages, "artifact_repository_installed_packages"),
						ssot.DescribePropertyParsed(&procedureAttrs.ExecuteAs, "execute as"),
					),
				),
			),
		),
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&procedureShowAttrs.CreatedOn,
			&procedureShowAttrs.Name,
			&procedureShowAttrs.SchemaName,
			&procedureShowAttrs.IsBuiltin,
			&procedureShowAttrs.IsAggregate,
			&procedureShowAttrs.IsAnsi,
			&procedureShowAttrs.MinNumArguments,
			&procedureShowAttrs.MaxNumArguments,
			&procedureShowAttrs.Arguments,
			&procedureShowAttrs.ArgumentsRaw,
			&procedureShowAttrs.ReturnType,
			&procedureShowAttrs.ReturnTypeRaw,
			&functionAndProcedureAttrs.Comment,
			&procedureShowAttrs.CatalogName,
			&procedureShowAttrs.IsTableFunction,
			&procedureShowAttrs.ValidForClustering,
			&functionAndProcedureAttrs.IsSecure,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&procedureDescribeAttrs.Property,
			&procedureDescribeAttrs.Value,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&procedureDescribeAttrs.Signature,
			&procedureDescribeAttrs.Returns,
			&procedureDescribeAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&procedureDescribeAttrs.Volatility,
			&procedureAttrs.ProcedureDefinition,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.Imports,
			&functionAndProcedureAttrs.Handler,
			&functionAndProcedureAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.Packages,
			&procedureDescribeAttrs.TargetPath,
			&procedureDescribeAttrs.InstalledPackages,
			&functionAndProcedureAttrs.ArtifactRepository,
			&procedureDescribeAttrs.ArtifactRepositoryPackages,
			&procedureDescribeAttrs.ArtifactRepositoryInstalledPackages,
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
				&functionAndProcedureAttrs.Secrets,
				ssot.Parameters,
			),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
			ssot.AlterEnum("ExecuteAs", "EXECUTE AS", ProcedureExecuteAs),
		},
	},
}
