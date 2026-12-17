package defs

import (
	"slices"

	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var functionParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelFunction)

var functionParameterFieldNames = collections.Map(functionParameters, g.ParameterSqlToFieldName)

var functionSecretsListWrapper = g.NewQueryStruct("SecretsList").
	List("SecretsList", "SecretReference", g.ListOptions().Required().MustParentheses()).
	WithSharedToOpts()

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
).CreateVariantOperationsFromObject(ssotdefs.Function).AlterOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/alter-function",
	g.NewQueryStruct("AlterFunction").
		Alter().
		SQL("FUNCTION").
		IfExists().
		Name().
		Identifier("RenameTo", g.KindOfTPointer[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("RENAME TO")).
		OptionalQueryStructField(
			"Set",
			g.NewQueryStruct("FunctionSet").
				OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
				ListAssignment("EXTERNAL_ACCESS_INTEGRATIONS", "AccountObjectIdentifier", g.ParameterOptions().Parentheses()).
				OptionalQueryStructField("SecretsList", functionSecretsListWrapper, g.ParameterOptions().SQL("SECRETS").Parentheses()).
				WithParameters(functionParameters...).
				WithValidation(g.ValidIdentifier, "ExternalAccessIntegrations").
				WithValidation(g.AtLeastOneValueSet, append(slices.Clone(functionParameterFieldNames), "Comment", "ExternalAccessIntegrations", "SecretsList")...),
			g.ListOptions().SQL("SET"),
		).
		OptionalQueryStructField(
			"Unset",
			g.NewQueryStruct("FunctionUnset").
				OptionalSQL("COMMENT").
				OptionalSQL("EXTERNAL_ACCESS_INTEGRATIONS").
				WithParametersUnset(functionParameters...).
				WithValidation(g.AtLeastOneValueSet, append(slices.Clone(functionParameterFieldNames), "Comment", "ExternalAccessIntegrations")...),
			g.ListOptions().SQL("UNSET"),
		).
		OptionalSQL("SET SECURE").
		OptionalSQL("UNSET SECURE").
		OptionalSetTags().
		OptionalUnsetTags().
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ValidIdentifierIfSet, "RenameTo").
		WithValidation(g.ExactlyOneValueSet, "RenameTo", "Set", "Unset", "SetSecure", "UnsetSecure", "SetTags", "UnsetTags"),
).DropOperation(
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
