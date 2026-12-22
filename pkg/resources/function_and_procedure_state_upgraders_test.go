package resources

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_functionAndProcedureShowOutputStateUpgrader(t *testing.T) {
	t.Run("removes show_output and keeps other attributes", func(t *testing.T) {
		rawState := map[string]any{
			"id":   "db|sc|name|NUMBER",
			"name": "name",
			ShowOutputAttributeName: []any{map[string]any{
				"external_access_integrations": "",
				"secrets":                      "",
			}},
		}
		result, err := functionAndProcedureShowOutputStateUpgrader(context.Background(), rawState, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"id": "db|sc|name|NUMBER", "name": "name"}, result)
	})

	t.Run("state without show_output", func(t *testing.T) {
		result, err := functionAndProcedureShowOutputStateUpgrader(context.Background(), map[string]any{"name": "name"}, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"name": "name"}, result)
	})

	t.Run("nil state", func(t *testing.T) {
		result, err := functionAndProcedureShowOutputStateUpgrader(context.Background(), nil, nil)
		require.NoError(t, err)
		assert.Nil(t, result)
	})
}
