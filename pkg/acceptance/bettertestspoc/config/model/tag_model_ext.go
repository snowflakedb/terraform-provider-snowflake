package model

import (
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func TagBase(resourceName string, tagId sdk.SchemaObjectIdentifier) *TagModel {
	return Tag(resourceName, tagId.DatabaseName(), tagId.SchemaName(), tagId.Name())
}

func (t *TagModel) WithOnConflictCustomValue(customValue string) *TagModel {
	t.OnConflict = tfconfig.ObjectVariable(map[string]tfconfig.Variable{
		"custom_value": tfconfig.StringVariable(customValue),
	})
	return t
}

func (t *TagModel) WithOnConflictAllowedValuesSequence() *TagModel {
	t.OnConflict = tfconfig.ObjectVariable(map[string]tfconfig.Variable{
		"allowed_values_sequence": tfconfig.BoolVariable(true),
	})
	return t
}
