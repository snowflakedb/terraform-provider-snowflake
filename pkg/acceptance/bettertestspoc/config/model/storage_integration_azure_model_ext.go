package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (s *StorageIntegrationAzureModel) WithStorageAllowedLocations(allowedLocations []sdk.StorageLocation) *StorageIntegrationAzureModel {
	s.WithStorageAllowedLocationsValue(config.ListVariableOf(allowedLocations, func(location sdk.StorageLocation) string { return location.Path }))
	return s
}

func (s *StorageIntegrationAzureModel) WithStorageBlockedLocations(blockedLocations []sdk.StorageLocation) *StorageIntegrationAzureModel {
	s.WithStorageBlockedLocationsValue(config.ListVariableOf(blockedLocations, func(location sdk.StorageLocation) string { return location.Path }))
	return s
}
