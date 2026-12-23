package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// ReturnResultsBehavior is the volatility of a function.
var ReturnResultsBehavior = ssot.NewEnum("ReturnResultsBehavior", "ReturnResultsBehaviors", "VOLATILE", "IMMUTABLE")

// functionAttrs are the clauses and columns that only functions have.
var functionAttrs = struct {
	Temporary             ssot.Attribute
	IsAggregate           ssot.Attribute
	IsMemoizable          ssot.Attribute
	ReturnResultsBehavior ssot.Attribute
	FunctionDefinition    ssot.Attribute
	IsExternalFunction    ssot.Attribute
	IsDataMetric          ssot.Attribute
	IsAiFunction          ssot.Attribute
}{
	Temporary: ssot.Attribute{Name: "temporary", Type: ssot.AttrBool, SqlOnly: true, CreateSql: ssot.BoolKeyword()},
	IsAggregate: ssot.Attribute{
		Name:          "is_aggregate",
		Type:          ssot.AttrBool,
		CreateSql:     ssot.BoolKeyword(ssot.Sql("AGGREGATE")),
		StoredAsText:  true,
		BoolTrueValue: "Y",
	},
	IsMemoizable: ssot.Attribute{
		Name:          "is_memoizable",
		Type:          ssot.AttrBool,
		CreateSql:     ssot.BoolKeyword(ssot.Sql("MEMOIZABLE")),
		StoredAsText:  true,
		BoolTrueValue: "Y",
		OptionalInDb:  true,
	},
	ReturnResultsBehavior: ssot.Attribute{
		Name:           "return_results_behavior",
		Type:           ssot.AttrEnum,
		Enum:           ReturnResultsBehavior,
		CreateSql:      ssot.EnumKeyword(),
		ShowName:       "volatility",
		OptionalInShow: true,
	},
	FunctionDefinition: ssot.Attribute{
		Name:           "function_definition",
		Type:           ssot.AttrString,
		CreateSql:      ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.DoubleDollarQuotes(), ssot.FieldName("FunctionDefinition")),
		ShowName:       "body",
		OptionalInShow: true,
	},
	IsExternalFunction: ssot.Attribute{Name: "is_external_function", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsDataMetric:       ssot.Attribute{Name: "is_data_metric", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", OptionalInDb: true, Readonly: true},
	IsAiFunction:       ssot.Attribute{Name: "is_ai_function", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", OptionalInDb: true, Readonly: true},
}

// functionReturns is RETURNS of Java, JavaScript, Python, and SQL: a type that may be NULL or NOT NULL, or a table.
func functionReturns() ssot.Attribute {
	return functionAndProcedureReturns("Function")
}

// Function is the base of the function variants, one per handler language. All of them are the same Snowflake object,
// FUNCTION, and share one SDK interface, which is built from this object.
//
// Where Snowflake differs from the documentation:
//   - CREATE FUNCTION accepts every function parameter but ignores it. Only ALTER FUNCTION SET sets them.
//   - CREATE FUNCTION accepts NULL and NOT NULL after RETURNS TABLE and ignores them.
//   - CREATE FUNCTION with a SQL body accepts IF NOT EXISTS, LANGUAGE SQL, and the null input behavior.
//   - ALTER FUNCTION unsets EXTERNAL_ACCESS_INTEGRATIONS, ENABLE_CONSOLE_OUTPUT, LOG_EVENT_LEVEL, and METRIC_LEVEL.
//   - ALTER FUNCTION UNSET SECRETS runs without an error, but it does nothing: the function keeps its secrets.
//     ALTER FUNCTION SET SECRETS = () is the only way to remove them.
//   - Removing the external access integrations does not remove the secrets, it only hides them. DESCRIBE FUNCTION
//     and GET_DDL stop showing the secrets, but SHOW USER FUNCTIONS still lists them, and DESCRIBE FUNCTION shows
//     them again once an integration is added back.
//   - SHOW USER FUNCTIONS also returns the is_ai_function column.
//   - SHOW USER FUNCTIONS returns schema_name and catalog_name in double quotes when the name needs them.
//   - DESCRIBE FUNCTION of a SQL function has no null handling and volatility properties.
var Function = ssot.Object{
	Name:        "Function",
	NamePlural:  "Functions",
	IdType:      "SchemaObjectIdentifierWithArguments",
	BaseVariant: &ssot.BaseVariant{NotResource: true},
	Generators: []ssot.GeneratorOption{
		ssot.WithShowOutputAssert(
			ssot.ShowOutputShow(ssot.ShowOutputShowSkipFields(
				&functionAndProcedureShowAttrs.Arguments,
				&functionAndProcedureShowAttrs.ArgumentsRaw,
				&functionAndProcedureShowAttrs.ReturnTypeRaw,
			)),
			ssot.ShowOutputDescribe(ssot.ShowOutputDescribeSkipFields(
				&functionAndProcedureDescribeAttrs.Signature,
				&functionAndProcedureDescribeAttrs.Returns,
			)),
		),
		ssot.WithObjectAssert(
			ssot.ObjectAssertShow(),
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
				ssot.SdkShowDoc("https://docs.snowflake.com/en/sql-reference/sql/show-user-functions"),
				ssot.SdkShowSql("USER FUNCTIONS"),
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedIn(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDExtendedIn),
				ssot.SdkShowPlainOnly(&functionAndProcedureShowAttrs.ArgumentsRaw, "[]string"),
				ssot.SdkShowPlainOnly(&functionAndProcedureShowAttrs.ReturnType, "datatypes.DataType"),
				ssot.SdkShowPlainOnly(&functionAndProcedureShowAttrs.ReturnTypeRaw, "string"),
			),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-function"),
				ssot.SdkDescribeDetails(
					ssot.SdkDescribeDetailsNestedField(&functionAndProcedureAttrs.Secrets),
					ssot.SdkDescribeDetailsMethod(),
					ssot.SdkDescribeDetailsParseIgnoreUnknown(),
					ssot.SdkDescribeDetailsParse(
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.Signature, "signature"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.Returns, "returns"),
						ssot.DescribeProperty(&functionAndProcedureDescribeAttrs.Language, "language"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.NullInputBehavior, "null handling"),
						ssot.DescribePropertyParsed(&functionAttrs.ReturnResultsBehavior, "volatility"),
						ssot.DescribePropertyParsed(&functionAttrs.FunctionDefinition, "body"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.ExternalAccessIntegrations, "external_access_integrations"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Secrets, "secrets"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Imports, "imports"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Handler, "handler"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.TargetPath, "target_path"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.RuntimeVersion, "runtime_version"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.Packages, "packages"),
						ssot.DescribePropertyParsed(&functionAndProcedureAttrs.ArtifactRepository, "artifact_repository"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.ArtifactRepositoryPackages, "artifact_repository_packages"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.InstalledPackages, "installed_packages"),
						ssot.DescribePropertyParsed(&functionAttrs.IsAggregate, "is_aggregate"),
						ssot.DescribePropertyParsed(&functionAndProcedureDescribeAttrs.ArtifactRepositoryInstalledPackages, "artifact_repository_installed_packages"),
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
			&functionAttrs.IsAggregate,
			&functionAndProcedureShowAttrs.IsAnsi,
			&functionAndProcedureShowAttrs.MinNumArguments,
			&functionAndProcedureShowAttrs.MaxNumArguments,
			&functionAndProcedureShowAttrs.Arguments,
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
			&functionAttrs.IsExternalFunction,
			&functionAndProcedureDescribeAttrs.Language,
			&functionAttrs.IsMemoizable,
			&functionAttrs.IsDataMetric,
			&functionAttrs.IsAiFunction,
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
			&functionAttrs.ReturnResultsBehavior,
			&functionAttrs.FunctionDefinition,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.Imports,
			&functionAndProcedureAttrs.Handler,
			&functionAndProcedureDescribeAttrs.TargetPath,
			&functionAndProcedureAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.Packages,
			&functionAndProcedureAttrs.ArtifactRepository,
			&functionAndProcedureDescribeAttrs.ArtifactRepositoryPackages,
			&functionAndProcedureDescribeAttrs.InstalledPackages,
			&functionAttrs.IsAggregate,
			&functionAndProcedureDescribeAttrs.ArtifactRepositoryInstalledPackages,
		},
	},
	Alter: ssot.AlterSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/alter-function",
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
			ssot.AlterKeyword("SET SECURE"),
			ssot.AlterKeyword("UNSET SECURE"),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
		},
	},
}
