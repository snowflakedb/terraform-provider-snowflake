package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// objectParametersFromSsot builds the parameter assertion input for one object from its parameters.
// Constants are sdk.<Name>Parameter.
func objectParametersFromSsot(obj ssot.Object, parameters []ssot.ParameterDef) SnowflakeObjectParameters {
	names := obj.ParameterAssertionNames()
	return SnowflakeObjectParameters{
		Name:                    obj.Name,
		IdType:                  "sdk." + obj.IdType,
		ParameterConstantPrefix: names.ConstantPrefix,
		ObjectTypeName:          names.ObjectTypeName,
		DataSourceName:          obj.DataSourceAssertName(),
		Parameters:              snowflakeParameters(parameters),
	}
}
