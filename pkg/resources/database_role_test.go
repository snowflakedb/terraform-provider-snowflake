package resources

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatabaseRole_StateUpgraderV0(t *testing.T) {
	r := DatabaseRole()
	require.Equal(t, 1, r.SchemaVersion)
	require.Len(t, r.StateUpgraders, 1)
	require.Equal(t, 0, r.StateUpgraders[0].Version)

	upgraded, err := r.StateUpgraders[0].Upgrade(t.Context(), map[string]any{
		"id": "MY_DB|MY_ROLE",
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, `"MY_DB"."MY_ROLE"`, upgraded["id"])
}
