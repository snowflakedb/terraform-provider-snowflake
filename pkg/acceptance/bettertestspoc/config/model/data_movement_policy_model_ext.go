package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func DataMovementPolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
) *DataMovementPolicyModel {
	return DataMovementPolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name())
}
