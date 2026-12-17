package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var functionParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelFunction)

var functionsDef = g.NewInterface(
	"Functions",
	"Function",
	g.KindOfT[sdkcommons.SchemaObjectIdentifierWithArguments](),
).CreateVariantOperationsFromObject(ssotdefs.Function).
	AlterOperationFromObject(ssotdefs.Function).
	DropOperationFromObject(ssotdefs.Function).
	ShowOperationFromObject(ssotdefs.Function).
	DescribeOperationFromObject(ssotdefs.Function).
	ShowParameters("SchemaObjectIdentifierWithArguments").
	ShowParametersDetails(functionParameters...).
	WithEnums(ssotdefs.ReturnResultsBehavior)
