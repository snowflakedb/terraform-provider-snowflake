package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var functionParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelFunction)

var functionPairs = g.StructPair("functionRow", "Function").
	Text("created_on").
	Text("name").
	Text("schema_name", g.WithManualConvert()).
	BoolFromText("is_builtin").
	BoolFromText("is_aggregate").
	BoolFromText("is_ansi").
	Number("min_num_arguments").
	Number("max_num_arguments").
	// TODO(SNOW-1850370): in the functions rework, remove ArgumentsRawList and make ArgumentsRaw a slice of raw argument types.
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
	OptionalText("external_access_integrations").
	BoolFromText("is_external_function").
	Text("language").
	OptionalBoolFromText("is_memoizable", g.WithRequiredInPlain()).
	OptionalBoolFromText("is_data_metric", g.WithRequiredInPlain())

var functionDetailPairs = g.StructPair("functionDetailRow", "FunctionDetail").
	Text("property").
	OptionalText("value", g.WithManualConvert())

var functionsDef = g.NewInterface(
	"Functions",
	"Function",
	g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments](),
).CreateVariantOperationsFromObject(ssotdefs.Function).AlterOperationFromObject(ssotdefs.Function).DropOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/drop-function",
	g.NewQueryStruct("DropFunction").
		Drop().
		SQL("FUNCTION").
		IfExists().
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).ShowOperationWithPairedStructs(
	"https://docs.snowflake.com/en/sql-reference/sql/show-user-functions",
	functionPairs,
	g.NewQueryStruct("ShowFunctions").
		Show().
		SQL("USER FUNCTIONS").
		OptionalLike().
		OptionalExtendedIn(),
	g.ShowByIDExtendedInFiltering,
	g.ShowByIDLikeFiltering,
).DescribeOperationWithPairedStructs(
	g.DescriptionMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/desc-function",
	functionDetailPairs,
	g.NewQueryStruct("DescribeFunction").
		Describe().
		SQL("FUNCTION").
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).WithCustomInterfaceMethod(
	"DescribeDetails",
	"DescribeDetails returns aggregated describe results for the given function.",
	[]*g.MethodParameter{g.NewMethodParameter("id", g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments]())},
	"*FunctionDetails", "error",
).ShowParameters("SchemaObjectIdentifierWithArguments").
	ShowParametersDetails(functionParameters...).
	WithEnums(ssotdefs.ReturnResultsBehavior)
