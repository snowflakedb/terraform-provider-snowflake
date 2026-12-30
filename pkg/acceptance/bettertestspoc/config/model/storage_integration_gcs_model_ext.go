package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (s *StorageIntegrationGcsModel) WithStorageAllowedLocations(allowedLocations []sdk.StorageLocation) *StorageIntegrationGcsModel {
	s.WithStorageAllowedLocationsValue(config.ListVariableOf(allowedLocations, func(location sdk.StorageLocation) string { return location.Path }))
	return s
}

func (s *StorageIntegrationGcsModel) WithStorageBlockedLocations(blockedLocations []sdk.StorageLocation) *StorageIntegrationGcsModel {
	s.WithStorageBlockedLocationsValue(config.ListVariableOf(blockedLocations, func(location sdk.StorageLocation) string { return location.Path }))
	return s
}
