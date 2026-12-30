package gen

import (
	"log"
	"slices"

	resourceassertgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ModelBuilderModels is the config model builders of the resource schemas, with the ssot ones in place of those of the
// same name. The resource assertion generator reads the same resource schemas, so an object moved to ssot here may stay
// in them.
func ModelBuilderModels() []ResourceConfigBuilderModel {
	schemas := resourceassertgen.GetResourceSchemaDetails()
	ssotObjects := defs.SelectObjects(func(g ssot.Generators) bool { return g.Model.Enabled }, ssot.Object.IsResource)
	legacySdkTypes.Validate(schemas, func(resource string) bool {
		return slices.ContainsFunc(ssotObjects, func(obj ssot.Object) bool { return obj.Name == resource })
	})
	validateStringCollectionSetters(schemas)
	reflected := collections.Map(schemas, func(details genhelpers.ResourceSchemaDetails) ResourceConfigBuilderModel {
		return withStringCollectionSetters(modelFromResourceSchemaDetails(details, legacySdkTypes, nil, log.Default()), details.Name)
	})
	ssotModels := collections.Map(ssotObjects, ModelFromSsotObject)
	return ssot.MergeSharedByName(reflected, ssotModels, func(model ResourceConfigBuilderModel) string { return model.Name }, "config model builder")
}

func WithPreamble(model ResourceConfigBuilderModel, preamble *genhelpers.PreambleModel, _ *log.Logger) ResourceConfigBuilderModel {
	model.PreambleModel = preamble
	return model
}
