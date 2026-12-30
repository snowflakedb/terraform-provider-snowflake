package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (f *FailoverGroupModel) WithObjectTypes(objectTypes []string) *FailoverGroupModel {
	return f.WithObjectTypesValue(failoverGroupStringList(objectTypes))
}

func (f *FailoverGroupModel) WithAllowedIntegrationTypes(allowedIntegrationTypes []string) *FailoverGroupModel {
	return f.WithAllowedIntegrationTypesValue(failoverGroupStringList(allowedIntegrationTypes))
}

func failoverGroupStringList(values []string) tfconfig.Variable {
	if len(values) == 0 {
		return config.EmptyListVariable()
	}
	return config.StringListVariable(values...)
}
