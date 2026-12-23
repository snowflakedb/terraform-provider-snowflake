package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/registration"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_registerResource(t *testing.T) {
	const name = "snowflake_registration_test_resource"
	t.Cleanup(func() { resourceRegistry.Forget(name) })

	registerResource(registration.Acceptance, name, func() *schema.Resource {
		return &schema.Resource{Description: name}
	})

	require.Equal(t, name, RegisteredAcceptanceResources()[name].Description)
	require.NotContains(t, RegisteredProductionResources(), name)
}
