package datasources

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/registration"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var dataSourceRegistry = registration.New("datasource")

// registerDataSource is called from the init of a generated data source file.
func registerDataSource(target registration.Target, name string, ctor func() *schema.Resource) {
	dataSourceRegistry.Register(target, name, ctor)
}

// RegisteredProductionDataSources returns the generated data sources that belong in the production provider.
func RegisteredProductionDataSources() map[string]*schema.Resource {
	return dataSourceRegistry.Production()
}

// RegisteredAcceptanceDataSources returns the generated data sources that belong only in the acceptance provider.
func RegisteredAcceptanceDataSources() map[string]*schema.Resource {
	return dataSourceRegistry.Acceptance()
}
