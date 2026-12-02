package assert

import (
	"errors"
	"net"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

func stateWithAttributes(name string, attributes map[string]string) *terraform.State {
	return &terraform.State{
		Modules: []*terraform.ModuleState{
			{
				Path: []string{"root"},
				Resources: map[string]*terraform.ResourceState{
					name: {Primary: &terraform.InstanceState{ID: "id", Attributes: attributes}},
				},
			},
		},
	}
}

func Test_ResourceAssert_ValueSatisfies(t *testing.T) {
	const name = "data.snowflake_test.test"
	state := stateWithAttributes(name, map[string]string{
		"ranges.#":        "2",
		"ranges.0.prefix": "153.45.151.0/24",
		"empty.#":         "0",
	})

	t.Run("passes when the check passes", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.ValueSatisfies("ranges.0.prefix", func(value string) error {
			_, _, err := net.ParseCIDR(value)
			return err
		})
		require.NoError(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})

	t.Run("fails when the check fails", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.ValueSatisfies("ranges.0.prefix", func(string) error { return errors.New("not accepted") })
		err := a.ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, "ranges.0.prefix assertion [1/1]")
		require.ErrorContains(t, err, "not accepted")
	})

	t.Run("fails when the attribute is missing", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.ValueSatisfies("ranges.1.prefix", func(string) error { return nil })
		require.Error(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})
}

func Test_ResourceAssert_CollectionNotEmpty(t *testing.T) {
	const name = "data.snowflake_test.test"
	state := stateWithAttributes(name, map[string]string{
		"ranges.#": "2",
		"empty.#":  "0",
	})

	t.Run("passes for a collection with elements", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.CollectionNotEmpty("ranges")
		require.NoError(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})

	t.Run("fails for an empty collection", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.CollectionNotEmpty("empty")
		require.ErrorContains(t, a.ToTerraformTestCheckFunc(t, nil)(state), "empty.# assertion [1/1]")
	})

	t.Run("fails for a missing collection", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.CollectionNotEmpty("missing")
		require.Error(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})
}
