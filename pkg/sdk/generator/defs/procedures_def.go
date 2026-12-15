package defs

import (
	"slices"

	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var procedureParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelProcedure)

var procedureParameterFieldNames = collections.Map(procedureParameters, g.ParameterSqlToFieldName)

var procedureArgument = func() *g.QueryStruct {
	return g.NewQueryStruct("ProcedureArgument").
		Text("ArgName", g.KeywordOptions().DoubleQuotes().Required()).
		PredefinedQueryStructField("ArgDataType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required()).
		PredefinedQueryStructField("DefaultValue", "*string", g.ParameterOptions().NoEquals().SQL("DEFAULT")).
		WithValidation(g.ValidateValueSet, "ArgDataType")
}

var procedureColumn = func() *g.QueryStruct {
	return g.NewQueryStruct("ProcedureColumn").
		Text("ColumnName", g.KeywordOptions().DoubleQuotes().Required()).
		PredefinedQueryStructField("ColumnDataType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required()).
		WithValidation(g.ValidateValueSet, "ColumnDataType")
}

var procedureReturns = func() *g.QueryStruct {
	return g.NewQueryStruct("ProcedureReturns").
		OptionalQueryStructField(
			"ResultDataType",
			g.NewQueryStruct("ProcedureReturnsResultDataType").
				PredefinedQueryStructField("ResultDataType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required()).
				OptionalSQL("NULL").
				OptionalSQL("NOT NULL").
				WithValidation(g.ValidateValueSet, "ResultDataType"),
			g.KeywordOptions(),
		).
		OptionalQueryStructField(
			"Table",
			g.NewQueryStruct("ProcedureReturnsTable").
				ListQueryStructField(
					"Columns",
					procedureColumn(),
					g.ListOptions().MustParentheses(),
				),
			g.KeywordOptions().SQL("TABLE"),
		).WithValidation(g.ExactlyOneValueSet, "ResultDataType", "Table")
}

var (
	procedureImport  = g.NewQueryStruct("ProcedureImport").Text("ProcedureImport", g.KeywordOptions().SingleQuotes().Required())
	procedurePackage = g.NewQueryStruct("ProcedurePackage").Text("ProcedurePackage", g.KeywordOptions().SingleQuotes().Required())
)

// https://docs.snowflake.com/en/sql-reference/constructs/with and https://docs.snowflake.com/en/user-guide/queries-cte
var procedureWithClause = g.NewQueryStruct("ProcedureWithClause").
	SQLWithCustomFieldName("prefix", ",").
	Identifier("CteName", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
	PredefinedQueryStructField("CteColumns", "[]string", g.KeywordOptions().Parentheses()).
	PredefinedQueryStructField("Statement", "string", g.ParameterOptions().NoEquals().NoQuotes().SQL("AS").Required())

var procedurePairs = g.StructPair("procedureRow", "Procedure").
	Text("created_on").
	Text("name").
	Text("schema_name", g.WithManualConvert()).
	BoolFromText("is_builtin").
	BoolFromText("is_aggregate").
	BoolFromText("is_ansi").
	Number("min_num_arguments").
	Number("max_num_arguments").
	// TODO(SNOW-1850370): in the procedures rework, remove ArgumentsRawList and make ArgumentsRaw a slice of raw argument types.
	Text("arguments", g.WithPlainFieldName("ArgumentsRaw")).
	PlainOnlyField("Arguments", "[]datatypes.DataType").
	PlainOnlyField("ArgumentsRawList", "[]string").
	PlainOnlyField("ReturnType", "datatypes.DataType").
	PlainOnlyField("ReturnTypeRaw", "string").
	Text("description").
	Text("catalog_name", g.WithManualConvert()).
	BoolFromText("is_table_function").
	BoolFromText("valid_for_clustering").
	OptionalBoolFromText("is_secure", g.WithRequiredInPlain()).
	OptionalText("secrets").
	OptionalText("external_access_integrations")

var procedureDetailPairs = g.StructPair("procedureDetailRow", "ProcedureDetail").
	Text("property").
	OptionalText("value", g.WithManualConvert())

var proceduresDef = g.NewInterface(
	"Procedures",
	"Procedure",
	g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments](),
).CreateVariantOperationsFromObject(ssotdefs.Procedure).AlterOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/alter-procedure",
	g.NewQueryStruct("AlterProcedure").
		Alter().
		SQL("PROCEDURE").
		IfExists().
		Name().
		OptionalIdentifier("RenameTo", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("RENAME TO")).
		OptionalQueryStructField(
			"Set",
			g.NewQueryStruct("ProcedureSet").
				OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
				ListAssignment("EXTERNAL_ACCESS_INTEGRATIONS", "AccountObjectIdentifier", g.ParameterOptions().Parentheses()).
				OptionalSharedQueryStructField("SecretsList", functionSecretsListWrapper, g.ParameterOptions().SQL("SECRETS").Parentheses()).
				WithParameters(procedureParameters...).
				WithValidation(g.ValidIdentifier, "ExternalAccessIntegrations").
				WithValidation(g.AtLeastOneValueSet, append(slices.Clone(procedureParameterFieldNames), "Comment", "ExternalAccessIntegrations", "SecretsList")...),
			g.ListOptions().SQL("SET"),
		).
		OptionalQueryStructField(
			"Unset",
			g.NewQueryStruct("ProcedureUnset").
				OptionalSQL("COMMENT").
				OptionalSQL("EXTERNAL_ACCESS_INTEGRATIONS").
				WithParametersUnset(procedureParameters...).
				WithValidation(g.AtLeastOneValueSet, append(slices.Clone(procedureParameterFieldNames), "Comment", "ExternalAccessIntegrations")...),
			g.ListOptions().SQL("UNSET"),
		).
		OptionalSetTags().
		OptionalUnsetTags().
		PredefinedQueryStructField("ExecuteAs", "*ExecuteAs", g.ParameterOptions().NoQuotes().NoEquals().SQL("EXECUTE AS")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ValidIdentifierIfSet, "RenameTo").
		WithValidation(g.ExactlyOneValueSet, "RenameTo", "Set", "Unset", "SetTags", "UnsetTags", "ExecuteAs"),
).DropOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/drop-procedure",
	g.NewQueryStruct("DropProcedure").
		Drop().
		SQL("PROCEDURE").
		IfExists().
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).ShowOperationWithPairedStructs(
	"https://docs.snowflake.com/en/sql-reference/sql/show-procedures",
	procedurePairs,
	g.NewQueryStruct("ShowProcedures").
		Show().
		SQL("PROCEDURES").
		OptionalLike().
		OptionalExtendedIn(),
	g.ShowByIDExtendedInFiltering,
	g.ShowByIDLikeFiltering,
).DescribeOperationWithPairedStructs(
	g.DescriptionMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/desc-procedure",
	procedureDetailPairs,
	g.NewQueryStruct("DescribeProcedure").
		Describe().
		SQL("PROCEDURE").
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).CustomOperation(
	"Call",
	"https://docs.snowflake.com/en/sql-reference/sql/call",
	g.NewQueryStruct("Call").
		SQL("CALL").
		Identifier("name", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().Required()).
		PredefinedQueryStructField("CallArguments", "[]string", g.KeywordOptions().MustParentheses()).
		PredefinedQueryStructField("ScriptingVariable", "*string", g.ParameterOptions().NoEquals().NoQuotes().SQL("INTO")).
		WithValidation(g.ValidIdentifier, "name"),
).CustomOperation(
	"CreateAndCallForJava",
	"https://docs.snowflake.com/en/sql-reference/sql/call-with#java-and-scala",
	g.NewQueryStruct("CreateAndCallForJava").
		SQL("WITH").
		Identifier("Name", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		SQL("AS PROCEDURE").
		ListQueryStructField(
			"Arguments",
			procedureArgument(),
			g.ListOptions().MustParentheses(),
		).
		QueryStructField(
			"Returns",
			procedureReturns(),
			g.KeywordOptions().SQL("RETURNS").Required(),
		).
		SQL("LANGUAGE JAVA").
		PredefinedQueryStructField("NullInputBehavior", "*NullInputBehavior", g.KeywordOptions()).
		TextAssignment("RUNTIME_VERSION", g.ParameterOptions().SingleQuotes().Required()).
		ListQueryStructField(
			"Packages",
			procedurePackage,
			g.ParameterOptions().Parentheses().SQL("PACKAGES").Required(),
		).
		ListQueryStructField(
			"Imports",
			procedureImport,
			g.ParameterOptions().Parentheses().SQL("IMPORTS"),
		).
		TextAssignment("HANDLER", g.ParameterOptions().SingleQuotes().Required()).
		PredefinedQueryStructField("ProcedureDefinition", "*string", g.ParameterOptions().NoEquals().SingleQuotes().SQL("AS")).
		OptionalQueryStructField(
			"WithClause",
			procedureWithClause,
			g.KeywordOptions(),
		).
		SQL("CALL").
		Identifier("ProcedureName", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		PredefinedQueryStructField("CallArguments", "[]string", g.KeywordOptions().MustParentheses()).
		PredefinedQueryStructField("ScriptingVariable", "*string", g.ParameterOptions().NoEquals().NoQuotes().SQL("INTO")).
		WithValidation(g.ValidateValueSet, "RuntimeVersion").
		WithValidation(g.ValidateValueSet, "Packages").
		WithValidation(g.ValidateValueSet, "Handler").
		WithValidation(g.ValidIdentifier, "Name").
		WithValidation(g.ValidIdentifier, "ProcedureName"),
).CustomOperation(
	"CreateAndCallForScala",
	"https://docs.snowflake.com/en/sql-reference/sql/call-with#java-and-scala",
	g.NewQueryStruct("CreateAndCallForScala").
		SQL("WITH").
		Identifier("Name", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		SQL("AS PROCEDURE").
		ListQueryStructField(
			"Arguments",
			procedureArgument(),
			g.ListOptions().MustParentheses(),
		).
		QueryStructField(
			"Returns",
			procedureReturns(),
			g.KeywordOptions().SQL("RETURNS").Required(),
		).
		SQL("LANGUAGE SCALA").
		PredefinedQueryStructField("NullInputBehavior", "*NullInputBehavior", g.KeywordOptions()).
		TextAssignment("RUNTIME_VERSION", g.ParameterOptions().SingleQuotes().Required()).
		ListQueryStructField(
			"Packages",
			procedurePackage,
			g.ParameterOptions().Parentheses().SQL("PACKAGES").Required(),
		).
		ListQueryStructField(
			"Imports",
			procedureImport,
			g.ParameterOptions().Parentheses().SQL("IMPORTS"),
		).
		TextAssignment("HANDLER", g.ParameterOptions().SingleQuotes().Required()).
		PredefinedQueryStructField("ProcedureDefinition", "*string", g.ParameterOptions().NoEquals().SingleQuotes().SQL("AS")).
		ListQueryStructField(
			"WithClauses",
			procedureWithClause,
			g.KeywordOptions(),
		).
		SQL("CALL").
		Identifier("ProcedureName", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		PredefinedQueryStructField("CallArguments", "[]string", g.KeywordOptions().MustParentheses()).
		PredefinedQueryStructField("ScriptingVariable", "*string", g.ParameterOptions().NoEquals().NoQuotes().SQL("INTO")).
		WithValidation(g.ValidateValueSet, "RuntimeVersion").
		WithValidation(g.ValidateValueSet, "Packages").
		WithValidation(g.ValidateValueSet, "Handler").
		WithValidation(g.ValidIdentifier, "Name").
		WithValidation(g.ValidIdentifier, "ProcedureName"),
).CustomOperation(
	"CreateAndCallForJavaScript",
	"https://docs.snowflake.com/en/sql-reference/sql/call-with#javascript",
	g.NewQueryStruct("CreateAndCallForJavaScript").
		SQL("WITH").
		Identifier("Name", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		SQL("AS PROCEDURE").
		ListQueryStructField(
			"Arguments",
			procedureArgument(),
			g.ListOptions().MustParentheses(),
		).
		SQL("RETURNS").
		PredefinedQueryStructField("ResultDataType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required()).
		OptionalSQL("NOT NULL").
		SQL("LANGUAGE JAVASCRIPT").
		PredefinedQueryStructField("NullInputBehavior", "*NullInputBehavior", g.KeywordOptions()).
		PredefinedQueryStructField("ProcedureDefinition", "string", g.ParameterOptions().NoEquals().SingleQuotes().SQL("AS").Required()).
		ListQueryStructField(
			"WithClauses",
			procedureWithClause,
			g.KeywordOptions(),
		).
		SQL("CALL").
		Identifier("ProcedureName", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		PredefinedQueryStructField("CallArguments", "[]string", g.KeywordOptions().MustParentheses()).
		PredefinedQueryStructField("ScriptingVariable", "*string", g.ParameterOptions().NoEquals().NoQuotes().SQL("INTO")).
		WithValidation(g.ValidateValueSet, "ProcedureDefinition").
		WithValidation(g.ValidateValueSet, "ResultDataType").
		WithValidation(g.ValidIdentifier, "Name").
		WithValidation(g.ValidIdentifier, "ProcedureName"),
).CustomOperation(
	"CreateAndCallForPython",
	"https://docs.snowflake.com/en/sql-reference/sql/call-with#python",
	g.NewQueryStruct("CreateAndCallForPython").
		SQL("WITH").
		Identifier("Name", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		SQL("AS PROCEDURE").
		ListQueryStructField(
			"Arguments",
			procedureArgument(),
			g.ListOptions().MustParentheses(),
		).
		QueryStructField(
			"Returns",
			procedureReturns(),
			g.KeywordOptions().SQL("RETURNS").Required(),
		).
		SQL("LANGUAGE PYTHON").
		PredefinedQueryStructField("NullInputBehavior", "*NullInputBehavior", g.KeywordOptions()).
		TextAssignment("RUNTIME_VERSION", g.ParameterOptions().SingleQuotes().Required()).
		ListQueryStructField(
			"Packages",
			procedurePackage,
			g.ParameterOptions().Parentheses().SQL("PACKAGES").Required(),
		).
		ListQueryStructField(
			"Imports",
			procedureImport,
			g.ParameterOptions().Parentheses().SQL("IMPORTS"),
		).
		TextAssignment("HANDLER", g.ParameterOptions().SingleQuotes().Required()).
		PredefinedQueryStructField("ProcedureDefinition", "*string", g.ParameterOptions().NoEquals().SingleQuotes().SQL("AS")).
		ListQueryStructField(
			"WithClauses",
			procedureWithClause,
			g.KeywordOptions(),
		).
		SQL("CALL").
		Identifier("ProcedureName", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		PredefinedQueryStructField("CallArguments", "[]string", g.KeywordOptions().MustParentheses()).
		PredefinedQueryStructField("ScriptingVariable", "*string", g.ParameterOptions().NoEquals().NoQuotes().SQL("INTO")).
		WithValidation(g.ValidateValueSet, "RuntimeVersion").
		WithValidation(g.ValidateValueSet, "Packages").
		WithValidation(g.ValidateValueSet, "Handler").
		WithValidation(g.ValidIdentifier, "Name").
		WithValidation(g.ValidIdentifier, "ProcedureName"),
).CustomOperation(
	"CreateAndCallForSQL",
	"https://docs.snowflake.com/en/sql-reference/sql/call-with#snowflake-scripting",
	g.NewQueryStruct("CreateAndCallForSQL").
		SQL("WITH").
		Identifier("Name", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		SQL("AS PROCEDURE").
		ListQueryStructField(
			"Arguments",
			procedureArgument(),
			g.ListOptions().MustParentheses(),
		).
		QueryStructField(
			"Returns",
			procedureReturns(),
			g.KeywordOptions().SQL("RETURNS").Required(),
		).
		SQL("LANGUAGE SQL").
		PredefinedQueryStructField("NullInputBehavior", "*NullInputBehavior", g.KeywordOptions()).
		PredefinedQueryStructField("ProcedureDefinition", "string", g.ParameterOptions().NoEquals().SingleQuotes().SQL("AS").Required()).
		ListQueryStructField(
			"WithClauses",
			procedureWithClause,
			g.KeywordOptions(),
		).
		SQL("CALL").
		Identifier("ProcedureName", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().Required()).
		PredefinedQueryStructField("CallArguments", "[]string", g.KeywordOptions().MustParentheses()).
		PredefinedQueryStructField("ScriptingVariable", "*string", g.ParameterOptions().NoEquals().NoQuotes().SQL("INTO")).
		WithValidation(g.ValidateValueSet, "ProcedureDefinition").
		WithValidation(g.ValidIdentifier, "Name").
		WithValidation(g.ValidIdentifier, "ProcedureName"),
).WithCustomInterfaceMethod(
	"DescribeDetails",
	"DescribeDetails returns aggregated describe results for the given procedure.",
	[]*g.MethodParameter{g.NewMethodParameter("id", g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments]())},
	"*ProcedureDetails", "error",
).ShowParameters("SchemaObjectIdentifierWithArguments").
	ShowParametersDetails(procedureParameters...).
	WithEnums(ssotdefs.NullInputBehavior, ssotdefs.ReturnResultsBehavior, ssotdefs.ProcedureExecuteAs, ssotdefs.ProcedureArgumentMode)
