package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var procedureParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelProcedure)

var proceduresDef = g.NewInterface(
	"Procedures",
	"Procedure",
	g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments](),
).CreateVariantOperationsFromObject(ssotdefs.Procedure).
	AlterOperationFromObject(ssotdefs.Procedure).
	DropOperationFromObject(ssotdefs.Procedure).
	ShowOperationFromObject(ssotdefs.Procedure).
	DescribeOperationFromObject(ssotdefs.Procedure).
	ShowParameters("SchemaObjectIdentifierWithArguments").
	ShowParametersDetails(procedureParameters...).
	WithEnums(ssotdefs.NullInputBehavior, ssotdefs.ProcedureExecuteAs, ssotdefs.ProcedureArgumentMode)
