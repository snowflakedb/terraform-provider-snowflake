package resources

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/registration"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var resourceRegistry = registration.New("resource")

// registerResource is called from the init of a generated resource file.
func registerResource(target registration.Target, name string, ctor func() *schema.Resource) {
	resourceRegistry.Register(target, name, ctor)
}

// RegisteredProductionResources returns the generated resources that belong in the production provider.
func RegisteredProductionResources() map[string]*schema.Resource {
	return resourceRegistry.Production()
}

// RegisteredAcceptanceResources returns the generated resources that belong only in the acceptance provider.
func RegisteredAcceptanceResources() map[string]*schema.Resource {
	return resourceRegistry.Acceptance()
}
