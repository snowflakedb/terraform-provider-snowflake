package gen

import (
	"log"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ResourceAssertionModels is the assertion models of the resource schemas, with the ssot ones in place of those of the same name.
// The config model builder generator reads the same resource schemas, so an object moved to ssot here may stay in them.
func ResourceAssertionModels() []ResourceAssertionsModel {
	schemas := GetResourceSchemaDetails()
	ssotObjects := defs.SelectObjects(func(g ssot.Generators) bool { return g.ResourceAssert.Enabled }, ssot.Object.IsResource)
	legacySdkTypes.Validate(schemas, func(resource string) bool {
		return slices.ContainsFunc(ssotObjects, func(obj ssot.Object) bool { return obj.Name == resource })
	})
	reflected := collections.Map(schemas, func(details genhelpers.ResourceSchemaDetails) ResourceAssertionsModel {
		return modelFromResourceSchemaDetails(details, legacySdkTypes, nil, nil)
	})
	ssotModels := collections.Map(ssotObjects, AssertionsFromSsotObject)
	return ssot.MergeSharedByName(reflected, ssotModels, func(model ResourceAssertionsModel) string { return model.Name }, "resource assertion")
}

func WithPreamble(model ResourceAssertionsModel, preamble *genhelpers.PreambleModel, _ *log.Logger) ResourceAssertionsModel {
	model.PreambleModel = preamble
	return model
}
