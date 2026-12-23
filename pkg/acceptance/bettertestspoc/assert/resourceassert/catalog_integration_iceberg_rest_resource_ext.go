package resourceassert

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (c *CatalogIntegrationIcebergRestResourceAssert) HasRestConfig(restConfig *sdk.CatalogIntegrationIcebergRestRestConfigDetails) *CatalogIntegrationIcebergRestResourceAssert {
	c.ValueSet("rest_config.0.catalog_uri", restConfig.CatalogUri)
	c.ValueSet("rest_config.0.prefix", restConfig.Prefix)
	c.ValueSet("rest_config.0.catalog_name", restConfig.CatalogName)
	c.ValueSet("rest_config.0.catalog_api_type", string(restConfig.CatalogApiType))
	c.ValueSet("rest_config.0.access_delegation_mode", string(restConfig.AccessDelegationMode))
	return c
}
