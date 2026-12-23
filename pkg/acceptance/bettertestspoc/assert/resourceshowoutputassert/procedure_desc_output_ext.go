package resourceshowoutputassert

import (
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

func (p *ProcedureDescribeOutputAssert) HasSignature(expected ...sdk.NormalizedArgument) *ProcedureDescribeOutputAssert {
	p.ValueSet("signature.#", strconv.Itoa(len(expected)))
	for i, argument := range expected {
		prefix := "signature." + strconv.Itoa(i) + "."
		p.ValueSet(prefix+"name", argument.Name)
		p.ValueSet(prefix+"type", argument.DataType.ToSql())
	}
	return p
}

func (p *ProcedureDescribeOutputAssert) HasReturns(dataType datatypes.DataType, notNull bool) *ProcedureDescribeOutputAssert {
	p.ValueSet("returns.#", "1")
	p.ValueSet("returns.0.type", dataType.ToSql())
	p.ValueSet("returns.0.not_null", strconv.FormatBool(notNull))
	return p
}

// The generated HasNoX assertions require the attribute to be absent from the state, but an unset artifact_repository is stored as an empty string,
// and an unset target_path as an empty list.

func (p *ProcedureDescribeOutputAssert) HasEmptyArtifactRepository() *ProcedureDescribeOutputAssert {
	p.ValueSet("artifact_repository", "")
	return p
}

func (p *ProcedureDescribeOutputAssert) HasEmptyTargetPath() *ProcedureDescribeOutputAssert {
	p.ValueSet("target_path.#", "0")
	return p
}
