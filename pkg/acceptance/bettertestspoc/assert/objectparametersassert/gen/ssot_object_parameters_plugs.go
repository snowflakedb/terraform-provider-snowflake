package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// SnowflakeObjectParametersForAssertions returns the hand-written definitions merged with objects
// opted in through WithObjectParametersAssert. An object asserts every parameter of its catalog level.
func SnowflakeObjectParametersForAssertions() []SnowflakeObjectParameters {
	return parametersForAssertions(func(g ssot.Generators) bool { return g.ObjectParametersAssert.Enabled }, catalogParameters)
}

// SnowflakeResourceParametersForAssertions returns the hand-written definitions merged with objects
// opted in through WithResourceParametersAssert. A resource asserts its resource parameters only. The base of variants
// asserts those of all its variants too, because its data source reports them.
func SnowflakeResourceParametersForAssertions() []SnowflakeObjectParameters {
	return parametersForAssertions(func(g ssot.Generators) bool { return g.ResourceParametersAssert.Enabled }, defs.DataSourceResourceParameters)
}

// parametersForAssertions adapts the enabled objects that have parameters, and merges them with the hand-written
// definitions. An enabled object without parameters is skipped, so the generators can be enabled for every object.
// The object and the resource parameters assertions read the same hand-written definitions, so an object moved to ssot
// for one of them may stay in them for the other.
func parametersForAssertions(enabled func(ssot.Generators) bool, parameters func(ssot.Object) []ssot.ParameterDef) []SnowflakeObjectParameters {
	objects := defs.SelectObjects(enabled, func(obj ssot.Object) bool { return len(parameters(obj)) > 0 })
	adapted := collections.Map(objects, func(obj ssot.Object) SnowflakeObjectParameters { return objectParametersFromSsot(obj, parameters(obj)) })
	return ssot.MergeSharedByName(GetAllSnowflakeObjectParameters(), adapted, SnowflakeObjectParameters.ObjectName, "snowflake object parameters assertion")
}

// catalogParameters are the parameters of the object's catalog level.
func catalogParameters(obj ssot.Object) []ssot.ParameterDef {
	return defs.ParameterDefsForLevel(obj.ParameterLevel())
}
