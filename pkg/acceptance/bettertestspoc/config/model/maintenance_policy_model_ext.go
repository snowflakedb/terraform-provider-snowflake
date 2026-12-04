package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func MaintenancePolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
	schedule string,
) *MaintenancePolicyModel {
	return MaintenancePolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), schedule)
}
