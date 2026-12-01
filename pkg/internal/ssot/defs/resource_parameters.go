package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// ResourceParameters are the parameters of the object's catalog level that are resource attributes, in catalog order:
// the ResourceParameters subset, or the whole level when the object lists none.
func ResourceParameters(obj ssot.Object) []ssot.ParameterDef {
	return ssot.FilterResourceParameters(ParameterDefsForLevel(obj.ParameterLevel()), obj.ResourceParameters)
}
