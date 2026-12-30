package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (s *StorageIntegrationAwsModel) WithStorageAllowedLocations(allowedLocations []sdk.StorageLocation) *StorageIntegrationAwsModel {
	s.WithStorageAllowedLocationsValue(config.SetVariableOf(allowedLocations, func(location sdk.StorageLocation) string { return location.Path }))
	return s
}

func (s *StorageIntegrationAwsModel) WithStorageBlockedLocations(blockedLocations []sdk.StorageLocation) *StorageIntegrationAwsModel {
	s.WithStorageBlockedLocationsValue(config.SetVariableOf(blockedLocations, func(location sdk.StorageLocation) string { return location.Path }))
	return s
}
