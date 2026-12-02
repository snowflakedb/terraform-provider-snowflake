package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// SnowflakeObjectAssertionDetails is the reflected object assertions, with the ssot ones in place of those of the same name.
// The show output assertion generator reads the same reflected list, so an object moved to ssot here may stay in it.
func SnowflakeObjectAssertionDetails() []genhelpers.SdkObjectDetails {
	ssotDetails := ssot.AdaptOutputs(defs.All(), emitsObjectAssert, objectAssertionDetailsFromSsot)
	return ssot.MergeSharedByName(GetSdkObjectDetails(), ssotDetails, genhelpers.SdkObjectDetails.ObjectName, "snowflake object assertion")
}

// emitsObjectAssert is the switch and the filter of the object assertion generator for one output. SHOW needs SHOW output
// columns and is left out when the object reuses the SHOW object assertion of its base (ObjectAssertShowRowFromBase).
// DESCRIBE needs DESCRIBE output columns.
func emitsObjectAssert(obj ssot.Object, kind ssot.OutputKind) bool {
	g := ssot.ObjectGenerators(obj.Generators...).ObjectAssert
	if kind == ssot.DescribeOutput {
		return g.Describe && obj.HasDescribeOutput()
	}
	return g.Show && obj.HasShowOutput() && !obj.ReusesBaseObjectAssertShow()
}
