package gen

import (
	"log"
	"strings"

	objectparametersassertgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

type ResourceParametersAssertionsModel struct {
	Name                  string
	DataSourceName        string
	Parameters            []ResourceParameterAssertionModel
	ParameterConstantName string

	*genhelpers.PreambleModel
}

type ResourceParameterAssertionModel struct {
	Name             string
	Type             string
	AssertionCreator string
	Mapper           string
}

var dataSourceParametersMapping = map[string]string{
	"Account":            "Accounts",
	"Database":           "Databases",
	"HybridTable":        "HybridTables",
	"IcebergTable":       "IcebergTables",
	"OpenflowDeployment": "OpenflowDeployments",
	"Task":               "Tasks",
	"User":               "Users",
}

func ModelFromSnowflakeObjectParameters(snowflakeObjectParameters objectparametersassertgen.SnowflakeObjectParameters, preamble *genhelpers.PreambleModel, _ *log.Logger) ResourceParametersAssertionsModel {
	parameters := make([]ResourceParameterAssertionModel, len(snowflakeObjectParameters.Parameters))
	for idx, p := range snowflakeObjectParameters.Parameters {
		// TODO [SNOW-1501905]: get a runtime name for the assertion creator
		var assertionCreator string
		var mapper string
		switch {
		case p.ParameterType == "bool":
			assertionCreator = "ParameterBoolValueSet"
		case p.ParameterType == "int":
			assertionCreator = "ParameterIntValueSet"
		case p.ParameterType == "string":
			assertionCreator = "ParameterValueSet"
		case strings.HasPrefix(p.ParameterType, "sdk."):
			assertionCreator = "ParameterValueSet"
			mapper = "string"
		default:
			assertionCreator = "ParameterValueSet"
		}

		parameters[idx] = ResourceParameterAssertionModel{
			Name:             p.ParameterName,
			Type:             p.ParameterType,
			AssertionCreator: assertionCreator,
			Mapper:           mapper,
		}
	}

	name := snowflakeObjectParameters.ObjectName()
	dataSourceName := snowflakeObjectParameters.DataSourceName
	if dataSourceName == "" {
		dataSourceName = dataSourceParametersMapping[name]
	}

	parameterConstantName := name
	if snowflakeObjectParameters.ParameterConstantPrefix != "" {
		parameterConstantName = snowflakeObjectParameters.ParameterConstantPrefix
	}

	return ResourceParametersAssertionsModel{
		Name:                  name,
		DataSourceName:        dataSourceName,
		Parameters:            parameters,
		ParameterConstantName: parameterConstantName,
		PreambleModel:         preamble,
	}
}
