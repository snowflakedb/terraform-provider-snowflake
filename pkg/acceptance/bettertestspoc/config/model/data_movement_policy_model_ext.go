package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func DataMovementPolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
) *DataMovementPolicyModel {
	return DataMovementPolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name())
}

func (d *DataMovementPolicyModel) WithEnforceRules(rules ...sdk.SchemaObjectIdentifier) *DataMovementPolicyModel {
	return d.WithEnforceRulesValue(dataMovementPolicyRulesVariable(rules))
}

func (d *DataMovementPolicyModel) WithAlertRules(rules ...sdk.SchemaObjectIdentifier) *DataMovementPolicyModel {
	return d.WithAlertRulesValue(dataMovementPolicyRulesVariable(rules))
}

func dataMovementPolicyRulesVariable(rules []sdk.SchemaObjectIdentifier) tfconfig.Variable {
	return tfconfig.SetVariable(
		collections.Map(rules, func(rule sdk.SchemaObjectIdentifier) tfconfig.Variable {
			return tfconfig.StringVariable(rule.FullyQualifiedName())
		})...,
	)
}
