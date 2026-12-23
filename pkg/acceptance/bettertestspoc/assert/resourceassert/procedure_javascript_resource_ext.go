package resourceassert

import (
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasArguments checks the arguments blocks in order. The arguments in the tests have no default values.
func (p *ProcedureJavascriptResourceAssert) HasArguments(expected ...sdk.NormalizedArgument) *ProcedureJavascriptResourceAssert {
	p.ValueSet("arguments.#", strconv.Itoa(len(expected)))
	for i, argument := range expected {
		prefix := "arguments." + strconv.Itoa(i) + "."
		p.ValueSet(prefix+"arg_name", argument.Name)
		p.ValueSet(prefix+"arg_data_type", argument.DataType.ToSql())
		p.ValueSet(prefix+"arg_default_value", "")
	}
	return p
}

func (p *ProcedureJavascriptResourceAssert) HasReturns(resultDataType string, notNull string) *ProcedureJavascriptResourceAssert {
	p.ValueSet("returns.#", "1")
	p.ValueSet("returns.0.result_data_type", resultDataType)
	p.ValueSet("returns.0.not_null", notNull)
	return p
}
