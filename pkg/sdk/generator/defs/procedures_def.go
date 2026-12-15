package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var procedureParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelProcedure)

var procedureDetailPairs = g.StructPair("procedureDetailRow", "ProcedureDetail").
	Text("property").
	OptionalText("value", g.WithManualConvert())

var proceduresDef = g.NewInterface(
	"Procedures",
	"Procedure",
	g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments](),
).CreateVariantOperationsFromObject(ssotdefs.Procedure).AlterOperationFromObject(ssotdefs.Procedure).DropOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/drop-procedure",
	g.NewQueryStruct("DropProcedure").
		Drop().
		SQL("PROCEDURE").
		IfExists().
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).ShowOperationFromObject(ssotdefs.Procedure).DescribeOperationWithPairedStructs(
	g.DescriptionMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/desc-procedure",
	procedureDetailPairs,
	g.NewQueryStruct("DescribeProcedure").
		Describe().
		SQL("PROCEDURE").
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).WithCustomInterfaceMethod(
	"DescribeDetails",
	"DescribeDetails returns aggregated describe results for the given procedure.",
	[]*g.MethodParameter{g.NewMethodParameter("id", g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments]())},
	"*ProcedureDetails", "error",
).ShowParameters("SchemaObjectIdentifierWithArguments").
	ShowParametersDetails(procedureParameters...).
	WithEnums(ssotdefs.NullInputBehavior, ssotdefs.ProcedureExecuteAs, ssotdefs.ProcedureArgumentMode)
