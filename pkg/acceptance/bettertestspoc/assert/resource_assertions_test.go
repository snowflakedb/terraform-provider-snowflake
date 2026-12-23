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

func Test_DatasourceAssertWithCount(t *testing.T) {
	const name = "data.snowflake_widgets.test"
	state := stateWithAttributes(name, map[string]string{
		"widgets.#":                    "2",
		"widgets.0.show_output.#":      "1",
		"widgets.0.show_output.0.name": "a",
		"widgets.1.show_output.#":      "1",
		"widgets.1.show_output.0.name": "b",
		"gadgets.#":                    "0",
	})

	t.Run("asserts the count and the item", func(t *testing.T) {
		a := NewDatasourceShowOutputAssertWithCount(name, "widgets", 1, 2)
		a.StringValueSet("name", "b")
		require.NoError(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})

	t.Run("fails when the count differs", func(t *testing.T) {
		err := NewDatasourceShowOutputAssertWithCount(name, "widgets", 0, 3).ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, "widgets.#")
		require.ErrorContains(t, err, `expected "3", got "2"`)
	})

	t.Run("a count of zero asserts only the count", func(t *testing.T) {
		require.NoError(t, NewDatasourceShowOutputAssertWithCount(name, "gadgets", 0, 0).ToTerraformTestCheckFunc(t, nil)(state))
		err := NewDatasourceShowOutputAssertWithCount(name, "widgets", 0, 0).ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, `expected "0", got "2"`)
	})

	t.Run("an item assertion on an empty result is reported", func(t *testing.T) {
		a := NewDatasourceShowOutputAssertWithCount(name, "gadgets", 0, 0)
		a.StringValueSet("name", "a")
		err := a.ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, "no results")
		require.ErrorContains(t, err, `"name"`)
	})

	t.Run("an item beyond the count is reported", func(t *testing.T) {
		err := NewDatasourceShowOutputAssertWithCount(name, "widgets", 2, 2).ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, "item 2 cannot be asserted when 2 widgets are expected")
	})

	t.Run("works for describe output and parameters", func(t *testing.T) {
		describeState := stateWithAttributes(name, map[string]string{"widgets.#": "1", "widgets.0.describe_output.#": "1", "widgets.0.parameters.#": "1"})
		require.NoError(t, NewDatasourceDescribeOutputAssertWithCount(name, "widgets", 0, 1).ToTerraformTestCheckFunc(t, nil)(describeState))
		require.NoError(t, NewDatasourceParametersAssertWithCount(name, "widgets", 0, 1).ToTerraformTestCheckFunc(t, nil)(describeState))
	})
}

func Test_ResourceAssert_IsAbsent(t *testing.T) {
	const name = "data.snowflake_widgets.test"
	state := stateWithAttributes(name, map[string]string{
		"widgets.#":                    "2",
		"widgets.0.show_output.#":      "1",
		"widgets.0.show_output.0.name": "a",
		"widgets.0.describe_output.#":  "0",
		"widgets.1.parameters.#":       "0",
	})

	t.Run("passes when the block is absent", func(t *testing.T) {
		require.NoError(t, NewDatasourceDescribeOutputAssert(name, "widgets", 0).IsAbsent().ToTerraformTestCheckFunc(t, nil)(state))
		require.NoError(t, NewDatasourceParametersAssert(name, "widgets", 1).IsAbsent().ToTerraformTestCheckFunc(t, nil)(state))
	})

	t.Run("fails when the block is present", func(t *testing.T) {
		err := NewDatasourceShowOutputAssert(name, "widgets", 0).IsAbsent().ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, "widgets.0.show_output.#")
		require.ErrorContains(t, err, `expected "0", got "1"`)
	})

	t.Run("drops the assertions on the block and keeps the count", func(t *testing.T) {
		a := NewDatasourceShowOutputAssertWithCount(name, "widgets", 0, 2)
		a.StringValueSet("name", "other")
		require.NoError(t, a.IsAbsent().ToTerraformTestCheckFunc(t, nil)(stateWithAttributes(name, map[string]string{"widgets.#": "2", "widgets.0.show_output.#": "0"})))
		err := a.ToTerraformTestCheckFunc(t, nil)(stateWithAttributes(name, map[string]string{"widgets.#": "3", "widgets.0.show_output.#": "0"}))
		require.ErrorContains(t, err, "widgets.#")
	})

	t.Run("works for a resource block", func(t *testing.T) {
		resourceState := stateWithAttributes("snowflake_widget.test", map[string]string{"describe_output.#": "0"})
		require.NoError(t, NewResourceDescribeOutputAssert("snowflake_widget.test").IsAbsent().ToTerraformTestCheckFunc(t, nil)(resourceState))
	})

	t.Run("is not for an assertion without a block", func(t *testing.T) {
		err := NewResourceAssert(name).IsAbsent().ToTerraformTestCheckFunc(t, nil)(state)
		require.ErrorContains(t, err, "IsAbsent is only for the show output, describe output and parameters assertions")
	})
}

func Test_ResourceAssert_ValueNotSetOrEmpty(t *testing.T) {
	const name = "snowflake_test.test"
	state := stateWithAttributes(name, map[string]string{
		"empty": "",
		"set":   "value",
	})

	t.Run("passes for an absent attribute", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.ValueNotSetOrEmpty("absent")
		require.NoError(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})

	t.Run("passes for an empty attribute", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.ValueNotSetOrEmpty("empty")
		require.NoError(t, a.ToTerraformTestCheckFunc(t, nil)(state))
	})

	t.Run("fails for an attribute with a value", func(t *testing.T) {
		a := NewResourceAssert(name)
		a.ValueNotSetOrEmpty("set")
		require.ErrorContains(t, a.ToTerraformTestCheckFunc(t, nil)(state), "set assertion [1/1]: expected the value to be absent or empty")
	})
}
