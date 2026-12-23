package resourceshowoutputassert

import (
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (p *ProcedureShowOutputAssert) HasArguments(expected ...sdk.NormalizedArgument) *ProcedureShowOutputAssert {
	p.ValueSet("arguments.#", strconv.Itoa(len(expected)))
	for i, argument := range expected {
		p.ValueSet("arguments."+strconv.Itoa(i), argument.DataType.ToSql())
	}
	return p
}
