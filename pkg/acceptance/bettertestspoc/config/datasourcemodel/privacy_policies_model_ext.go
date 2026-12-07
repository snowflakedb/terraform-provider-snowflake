package datasourcemodel

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (p *PrivacyPoliciesModel) WithEmptyIn() *PrivacyPoliciesModel {
	return p.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"any": tfconfig.StringVariable(string(config.SnowflakeProviderConfigSingleAttributeWorkaround)),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithInDatabase(databaseId sdk.AccountObjectIdentifier) *PrivacyPoliciesModel {
	return p.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"database": tfconfig.StringVariable(databaseId.Name()),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithInSchema(schemaId sdk.DatabaseObjectIdentifier) *PrivacyPoliciesModel {
	return p.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"schema": tfconfig.StringVariable(schemaId.FullyQualifiedName()),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithLimit(rows int) *PrivacyPoliciesModel {
	return p.WithLimitValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"rows": tfconfig.IntegerVariable(rows),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithInAccount() *PrivacyPoliciesModel {
	return p.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"account": tfconfig.BoolVariable(true),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithRowsAndFrom(rows int, from string) *PrivacyPoliciesModel {
	return p.WithLimitValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"rows": tfconfig.IntegerVariable(rows),
			"from": tfconfig.StringVariable(from),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithInApplication(applicationId sdk.AccountObjectIdentifier) *PrivacyPoliciesModel {
	return p.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"application": tfconfig.StringVariable(applicationId.Name()),
		}),
	)
}

func (p *PrivacyPoliciesModel) WithInApplicationPackage(applicationPackageId sdk.AccountObjectIdentifier) *PrivacyPoliciesModel {
	return p.WithInValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"application_package": tfconfig.StringVariable(applicationPackageId.Name()),
		}),
	)
}
