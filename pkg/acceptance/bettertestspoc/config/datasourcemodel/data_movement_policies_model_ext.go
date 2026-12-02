package datasourcemodel

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (d *DataMovementPoliciesModel) WithEmptyIn() *DataMovementPoliciesModel {
	return d.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"any": tfconfig.StringVariable(string(config.SnowflakeProviderConfigSingleAttributeWorkaround)),
		}),
	)
}

func (d *DataMovementPoliciesModel) WithInDatabase(databaseId sdk.AccountObjectIdentifier) *DataMovementPoliciesModel {
	return d.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"database": tfconfig.StringVariable(databaseId.Name()),
		}),
	)
}

func (d *DataMovementPoliciesModel) WithInSchema(schemaId sdk.DatabaseObjectIdentifier) *DataMovementPoliciesModel {
	return d.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"schema": tfconfig.StringVariable(schemaId.FullyQualifiedName()),
		}),
	)
}

func (d *DataMovementPoliciesModel) WithInAccount() *DataMovementPoliciesModel {
	return d.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"account": tfconfig.BoolVariable(true),
		}),
	)
}

func (d *DataMovementPoliciesModel) WithLimit(rows int) *DataMovementPoliciesModel {
	return d.WithLimitValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"rows": tfconfig.IntegerVariable(rows),
		}),
	)
}

func (d *DataMovementPoliciesModel) WithRowsAndFrom(rows int, from string) *DataMovementPoliciesModel {
	return d.WithLimitValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"rows": tfconfig.IntegerVariable(rows),
			"from": tfconfig.StringVariable(from),
		}),
	)
}
