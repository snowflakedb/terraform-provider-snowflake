package gen

import (
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ResourceAssertionModels is the assertion models of the resource schemas, with the ssot ones in place of those of the same name.
// The config model builder generator reads the same resource schemas, so an object moved to ssot here may stay in them.
func ResourceAssertionModels() []ResourceAssertionsModel {
	reflected := collections.Map(GetResourceSchemaDetails(), func(details genhelpers.ResourceSchemaDetails) ResourceAssertionsModel {
		return ModelFromResourceSchemaDetails(details, nil, nil)
	})
	ssotModels := collections.Map(defs.SelectObjects(func(g ssot.Generators) bool { return g.ResourceAssert.Enabled }, ssot.Object.IsResource), AssertionsFromSsotObject)
	return ssot.MergeSharedByName(reflected, ssotModels, func(model ResourceAssertionsModel) string { return model.Name }, "resource assertion")
}

func WithPreamble(model ResourceAssertionsModel, preamble *genhelpers.PreambleModel, _ *log.Logger) ResourceAssertionsModel {
	model.PreambleModel = preamble
	return model
}
