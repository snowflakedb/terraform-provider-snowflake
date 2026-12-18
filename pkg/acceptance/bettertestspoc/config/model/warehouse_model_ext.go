package model

import (
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func BasicWarehouseModel(
	id sdk.AccountObjectIdentifier,
	comment string,
) *WarehouseModel {
	return WarehouseWithDefaultMeta(id.Name()).WithComment(comment)
}

func WarehouseSnowflakeDefaultWithoutParameters(
	id sdk.AccountObjectIdentifier,
	comment string,
) *WarehouseModel {
	return BasicWarehouseModel(id, comment).
		WithWarehouseTypeEnum(sdk.WarehouseTypeStandard).
		WithWarehouseSizeEnum(sdk.WarehouseSizeXSmall).
		WithMinClusterCount(1).
		WithMaxClusterCount(1).
		WithScalingPolicyEnum(sdk.ScalingPolicyStandard).
		WithAutoSuspend(600).
		WithAutoResume(r.BooleanTrue).
		WithInitiallySuspended(false).
		WithEnableQueryAcceleration(r.BooleanTrue).
		WithQueryAccelerationMaxScaleFactor(8)
}
