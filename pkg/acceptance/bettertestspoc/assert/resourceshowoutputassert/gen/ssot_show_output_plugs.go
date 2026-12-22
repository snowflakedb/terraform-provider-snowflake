package gen

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ShowOutputAssertionDetails is the reflected show output assertions, with the ssot ones in place of those of the same
// name. The reflected list repeats some sdk types that are not opted in, and those repeats stay. It is the object
// assertion generator's list, so an object moved to ssot here may stay in it.
func ShowOutputAssertionDetails() []SdkObjectShowOutputDetails {
	ssotDetails := ssot.AdaptOutputs(defs.All(), emitsShowOutputAssert, showOutputDetailsFromSsot)
	legacy := withLegacySdkTypes(GetFilteredSdkObjectDetails(), legacyOutputSdkTypes, func(name string) bool {
		return slices.ContainsFunc(ssotDetails, func(d SdkObjectShowOutputDetails) bool { return d.Name == name })
	})
	return ssot.MergeSharedByName(legacy, ssotDetails, SdkObjectShowOutputDetails.ObjectName, "show output assertion")
}

// emitsShowOutputAssert is the switch and the filter of the show output assertion generator for one output: the option is
// on and the object has columns in that output.
func emitsShowOutputAssert(obj ssot.Object, kind ssot.OutputKind) bool {
	g := ssot.ObjectGenerators(obj.Generators...).ShowOutputAssert
	if kind == ssot.DescribeOutput {
		return g.Describe && obj.HasDescribeOutput()
	}
	return g.Show && obj.HasShowOutput()
}
