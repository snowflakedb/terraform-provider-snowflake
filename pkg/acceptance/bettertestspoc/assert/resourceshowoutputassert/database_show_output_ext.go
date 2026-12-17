package resourceshowoutputassert

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"

func (d *DatabaseShowOutputAssert) HasOriginEmpty() *DatabaseShowOutputAssert {
	d.ValueSet("origin", "")
	return d
}

func (d *DatabaseShowOutputAssert) HasOrigin(expected sdk.ObjectIdentifier) *DatabaseShowOutputAssert {
	d.StringValueSet("origin", expected.FullyQualifiedName())
	return d
}
