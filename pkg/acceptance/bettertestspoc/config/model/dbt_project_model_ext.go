package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func DbtProjectFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
	from string,
) *DbtProjectModel {
	return DbtProject(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), from)
}

func (d *DbtProjectModel) WithExternalAccessIntegrations(integrations ...sdk.AccountObjectIdentifier) *DbtProjectModel {
	return d.WithExternalAccessIntegrationsValue(
		tfconfig.SetVariable(
			collections.Map(integrations, func(integration sdk.AccountObjectIdentifier) tfconfig.Variable {
				return tfconfig.StringVariable(integration.Name())
			})...,
		),
	)
}
