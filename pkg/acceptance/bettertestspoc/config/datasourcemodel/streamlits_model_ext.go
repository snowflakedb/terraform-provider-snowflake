package datasourcemodel

import (
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (s *StreamlitsModel) WithInDatabaseAndSchema(databaseName string, schemaName string) *StreamlitsModel {
	return s.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"database": tfconfig.StringVariable(databaseName),
			"schema":   tfconfig.StringVariable(schemaName),
		}),
	)
}
