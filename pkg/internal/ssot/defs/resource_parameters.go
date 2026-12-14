package defs

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ResourceParameters are the parameters of the object's catalog level that are resource attributes, in catalog order:
// the ResourceParameters subset, or the whole level when the object lists none.
func ResourceParameters(obj ssot.Object) []ssot.ParameterDef {
	return ssot.FilterResourceParameters(ParameterDefsForLevel(obj.ParameterLevel()), obj.ResourceParameters)
}

// ShowParameters are the catalog parameters that SHOW PARAMETERS of the object reports: those of its level and of each
// variant, in catalog order.
func ShowParameters(obj ssot.Object, variants []ssot.Object) []ssot.ParameterDef {
	return ParameterDefsForLevels(obj.ShowParametersLevels(variants)...)
}

// DataSourceResourceParameters are the resource parameters that the data source of the object reports: those of the level of
// the object and of each of its variants, in catalog order. An object without variants has ResourceParameters.
func DataSourceResourceParameters(obj ssot.Object) []ssot.ParameterDef {
	return ssot.FilterResourceParameters(ShowParameters(obj, VariantsOf(obj)), obj.ResourceParameters)
}

// ParameterAttributes are the resource parameters that are attributes of the generated schema: ResourceParameters when the
// object generates the parameter attributes (WithParametersAttributesSchema(Generated())), and none otherwise. A
// generated schema without parameters panics.
func ParameterAttributes(obj ssot.Object) []ssot.ParameterDef {
	if !ssot.DefaultResourceExtHooks(obj.ResourceHooks...).ParametersAttributesSchema.Generate {
		return nil
	}
	parameters := ResourceParameters(obj)
	if len(parameters) == 0 {
		panic(fmt.Sprintf("object %q: parameter attributes are generated but level %q has no parameters", obj.Name, obj.ParameterLevel()))
	}
	return parameters
}
