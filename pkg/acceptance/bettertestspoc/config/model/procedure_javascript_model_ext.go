package model

import (
	"strconv"

	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

func ProcedureJavascriptBasicInline(
	resourceName string,
	id sdk.SchemaObjectIdentifierWithArguments,
	returnType datatypes.DataType,
	procedureDefinition string,
) *ProcedureJavascriptModel {
	return ProcedureJavascript(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), procedureDefinition, *sdk.NewProcedureJavascriptReturnsRequest(returnType))
}

// WithReturns writes the returns block with the result data type, and not_null when it is set.
func (p *ProcedureJavascriptModel) WithReturns(returns sdk.ProcedureJavascriptReturnsRequest) *ProcedureJavascriptModel {
	block := map[string]tfconfig.Variable{
		"result_data_type": tfconfig.StringVariable(returns.ResultDataType.ToSql()),
	}
	if returns.NotNull != nil {
		block["not_null"] = tfconfig.StringVariable(strconv.FormatBool(*returns.NotNull))
	}
	return p.WithReturnsValue(tfconfig.ListVariable(tfconfig.MapVariable(block)))
}

func (p *ProcedureJavascriptModel) WithArgument(argName string, argDataType datatypes.DataType) *ProcedureJavascriptModel {
	return p.WithArgumentsValue(
		tfconfig.ObjectVariable(
			map[string]tfconfig.Variable{
				"arg_name":      tfconfig.StringVariable(argName),
				"arg_data_type": tfconfig.StringVariable(argDataType.ToSql()),
			},
		),
	)
}
