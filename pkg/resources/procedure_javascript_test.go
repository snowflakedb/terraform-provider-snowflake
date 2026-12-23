package resources

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ProcedureJavascript_stateUpgrader(t *testing.T) {
	r := ProcedureJavascript()
	require.Equal(t, 1, r.SchemaVersion)
	require.Len(t, r.StateUpgraders, 1)
	require.Equal(t, 0, r.StateUpgraders[0].Version)
	upgrade := r.StateUpgraders[0].Upgrade

	t.Run("upgrades a state of the handwritten resource", func(t *testing.T) {
		upgraded, err := upgrade(t.Context(), map[string]any{
			"id":                   "db|sc|name|VARCHAR",
			"name":                 "name",
			"return_type":          "VARCHAR(100)",
			"procedure_language":   "JAVASCRIPT",
			"is_secure":            "true",
			"comment":              "test comment",
			"procedure_definition": "return 1;",
			ShowOutputAttributeName: []any{map[string]any{
				"external_access_integrations": "",
			}},
		}, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{
			"id":   "db|sc|name|VARCHAR",
			"name": "name",
			"returns": []any{map[string]any{
				"result_data_type": "VARCHAR(100)",
				"not_null":         BooleanDefault,
			}},
			"language":             "JAVASCRIPT",
			"secure":               "true",
			"comment":              "test comment",
			"procedure_definition": "return 1;",
		}, upgraded)
	})

	t.Run("drops the comment that Snowflake sets by default", func(t *testing.T) {
		upgraded, err := upgrade(t.Context(), map[string]any{"comment": procedureJavascriptDefaultComment}, nil)
		require.NoError(t, err)
		assert.Empty(t, upgraded)
	})

	t.Run("state without the old attributes", func(t *testing.T) {
		upgraded, err := upgrade(t.Context(), map[string]any{"name": "name"}, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"name": "name"}, upgraded)
	})

	t.Run("an empty return type is not moved", func(t *testing.T) {
		upgraded, err := upgrade(t.Context(), map[string]any{"return_type": ""}, nil)
		require.NoError(t, err)
		assert.Empty(t, upgraded)
	})

	t.Run("nil state", func(t *testing.T) {
		upgraded, err := upgrade(t.Context(), nil, nil)
		require.NoError(t, err)
		assert.Nil(t, upgraded)
	})
}
