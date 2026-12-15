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
	},
	ProcedureDefinition: ssot.Attribute{
		Name:      "procedure_definition",
		Type:      ssot.AttrString,
		CreateSql: ssot.PlainParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.FieldName("ProcedureDefinition")),
	},
}

// procedureAlterAttrs are the fields of the shared ALTER that differ from the CREATE clause of the variants.
var procedureAlterAttrs = struct {
	Secrets ssot.Attribute
}{
	Secrets: ssot.Attribute{
		Name:   "secrets",
		Type:   ssot.AttrSet,
		Elem:   functionAndProcedureAttrs.Secrets.Elem,
		SetSql: ssot.PredefinedType("[]SecretReference", ssot.Sql("SECRETS"), ssot.Parentheses()),
	},
}

// procedureReturns is RETURNS of Java, Python, and Scala: a type that may be NULL or NOT NULL, or a table.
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
	CreatedOn                  ssot.Attribute
	Name                       ssot.Attribute
	SchemaName                 ssot.Attribute
	IsBuiltin                  ssot.Attribute
	IsAggregate                ssot.Attribute
	IsAnsi                     ssot.Attribute
	MinNumArguments            ssot.Attribute
	MaxNumArguments            ssot.Attribute
	Arguments                  ssot.Attribute
	Description                ssot.Attribute
	CatalogName                ssot.Attribute
	IsTableFunction            ssot.Attribute
	ValidForClustering         ssot.Attribute
	IsSecure                   ssot.Attribute
	Secrets                    ssot.Attribute
	ExternalAccessIntegrations ssot.Attribute
}{
	CreatedOn:                  ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:                       ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	SchemaName:                 ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	IsBuiltin:                  ssot.Attribute{Name: "is_builtin", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsAggregate:                ssot.Attribute{Name: "is_aggregate", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsAnsi:                     ssot.Attribute{Name: "is_ansi", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	MinNumArguments:            ssot.Attribute{Name: "min_num_arguments", Type: ssot.AttrInt, Readonly: true},
	MaxNumArguments:            ssot.Attribute{Name: "max_num_arguments", Type: ssot.AttrInt, Readonly: true},
	Arguments:                  ssot.Attribute{Name: "arguments", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	Description:                ssot.Attribute{Name: "description", Type: ssot.AttrString, Readonly: true},
	CatalogName:                ssot.Attribute{Name: "catalog_name", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	IsTableFunction:            ssot.Attribute{Name: "is_table_function", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	ValidForClustering:         ssot.Attribute{Name: "valid_for_clustering", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsSecure:                   ssot.Attribute{Name: "is_secure", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true, OptionalInDb: true},
	Secrets:                    ssot.Attribute{Name: "secrets", Type: ssot.AttrString, Readonly: true, OptionalInDb: true},
	ExternalAccessIntegrations: ssot.Attribute{Name: "external_access_integrations", Type: ssot.AttrString, Readonly: true, OptionalInDb: true},
}

// procedureDescribeAttrs are the properties of DESCRIBE PROCEDURE: the union of the properties of the languages.
var procedureDescribeAttrs = struct {
	Signature                           ssot.Attribute
	Returns                             ssot.Attribute
	Language                            ssot.Attribute
	NullHandling                        ssot.Attribute
	Volatility                          ssot.Attribute
	Body                                ssot.Attribute
	ExternalAccessIntegrations          ssot.Attribute
	Secrets                             ssot.Attribute
	Imports                             ssot.Attribute
	Handler                             ssot.Attribute
	RuntimeVersion                      ssot.Attribute
	Packages                            ssot.Attribute
	TargetPath                          ssot.Attribute
	InstalledPackages                   ssot.Attribute
	ArtifactRepository                  ssot.Attribute
	ArtifactRepositoryPackages          ssot.Attribute
	ArtifactRepositoryInstalledPackages ssot.Attribute
	ExecuteAs                           ssot.Attribute
}{
	Signature:                           ssot.Attribute{Name: "signature", Type: ssot.AttrString, Readonly: true},
	Returns:                             ssot.Attribute{Name: "returns", Type: ssot.AttrString, Readonly: true},
	Language:                            ssot.Attribute{Name: "language", Type: ssot.AttrString, Readonly: true},
	NullHandling:                        ssot.Attribute{Name: "null_handling", ShowName: "null handling", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	Volatility:                          ssot.Attribute{Name: "volatility", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	Body:                                ssot.Attribute{Name: "body", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	ExternalAccessIntegrations:          ssot.Attribute{Name: "external_access_integrations", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	Secrets:                             ssot.Attribute{Name: "secrets", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	Imports:                             ssot.Attribute{Name: "imports", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	Handler:                             ssot.Attribute{Name: "handler", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	RuntimeVersion:                      ssot.Attribute{Name: "runtime_version", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	Packages:                            ssot.Attribute{Name: "packages", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	TargetPath:                          ssot.Attribute{Name: "target_path", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	InstalledPackages:                   ssot.Attribute{Name: "installed_packages", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	ArtifactRepository:                  ssot.Attribute{Name: "artifact_repository", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	ArtifactRepositoryPackages:          ssot.Attribute{Name: "artifact_repository_packages", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	ArtifactRepositoryInstalledPackages: ssot.Attribute{Name: "artifact_repository_installed_packages", Type: ssot.AttrString, Readonly: true, OptionalInShow: true},
	ExecuteAs:                           ssot.Attribute{Name: "execute_as", ShowName: "execute as", Type: ssot.AttrString, Readonly: true},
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
//   - SECURE is accepted for SQL, EXTERNAL_ACCESS_INTEGRATIONS and SECRETS for Scala, and NULL after the JavaScript
//     result type.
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
	AdditionalEnums: []*ssot.Enum{NullInputBehavior, ReturnResultsBehavior, ProcedureExecuteAs, ProcedureArgumentMode},
	Generators: []ssot.GeneratorOption{
		ssot.WithSdk(ssot.SdkCreateForVariants(), ssot.SdkAlter(ssot.SdkAlterSetList())),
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
			&procedureShowAttrs.Description,
			&procedureShowAttrs.CatalogName,
			&procedureShowAttrs.IsTableFunction,
			&procedureShowAttrs.ValidForClustering,
			&procedureShowAttrs.IsSecure,
			&procedureShowAttrs.Secrets,
			&procedureShowAttrs.ExternalAccessIntegrations,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&procedureDescribeAttrs.Signature,
			&procedureDescribeAttrs.Returns,
			&procedureDescribeAttrs.Language,
			&procedureDescribeAttrs.NullHandling,
			&procedureDescribeAttrs.Volatility,
			&procedureDescribeAttrs.Body,
			&procedureDescribeAttrs.ExternalAccessIntegrations,
			&procedureDescribeAttrs.Secrets,
			&procedureDescribeAttrs.Imports,
			&procedureDescribeAttrs.Handler,
			&procedureDescribeAttrs.RuntimeVersion,
			&procedureDescribeAttrs.Packages,
			&procedureDescribeAttrs.TargetPath,
			&procedureDescribeAttrs.InstalledPackages,
			&procedureDescribeAttrs.ArtifactRepository,
			&procedureDescribeAttrs.ArtifactRepositoryPackages,
			&procedureDescribeAttrs.ArtifactRepositoryInstalledPackages,
			&procedureDescribeAttrs.ExecuteAs,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-procedure",
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				&functionAndProcedureAttrs.Comment,
				&functionAndProcedureAttrs.ExternalAccessIntegrations,
				&procedureAlterAttrs.Secrets,
				ssot.Parameters,
			),
			ssot.AlterUnset(
				&functionAndProcedureAttrs.Comment,
				&functionAndProcedureAttrs.ExternalAccessIntegrations,
				&procedureAlterAttrs.Secrets,
				ssot.Parameters,
			),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
			ssot.AlterEnum("ExecuteAs", "EXECUTE AS", ProcedureExecuteAs),
		},
	},
}
