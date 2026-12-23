package registration

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestRegistry(t *testing.T) {
	const name = "snowflake_registration_test"
	registry := New("resource")
	registry.Register(Acceptance, name, func() *schema.Resource {
		return &schema.Resource{Description: name}
	})

	require.Equal(t, name, registry.Acceptance()[name].Description)
	require.NotContains(t, registry.Production(), name)
	require.PanicsWithValue(t, `resource "snowflake_registration_test" is already registered`, func() {
		registry.Register(Production, name, func() *schema.Resource { return nil })
	})
	require.PanicsWithValue(t, `resource "snowflake_registration_test" is already registered`, func() {
		registry.Register(Acceptance, name, func() *schema.Resource { return nil })
	})
	require.PanicsWithValue(t, "unknown resource registration target 3", func() {
		registry.Register(Target(3), "snowflake_other", func() *schema.Resource { return nil })
	})

	registry.Forget(name)
	require.NotContains(t, registry.Acceptance(), name)
}
