package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func WarehouseInteractiveWithId(id sdk.AccountObjectIdentifier) *WarehouseInteractiveModel {
	return WarehouseInteractiveWithDefaultMeta(id.Name())
}
