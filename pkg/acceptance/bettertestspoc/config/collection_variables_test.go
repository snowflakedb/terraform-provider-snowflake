package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_CollectionVariables(t *testing.T) {
	marshal := func(t *testing.T, value any) string {
		t.Helper()
		b, err := json.Marshal(value)
		require.NoError(t, err)
		return string(b)
	}
	upper := func(value string) string { return value + "!" }

	require.Equal(t, `["a","b"]`, marshal(t, StringListVariable("a", "b")))
	require.Equal(t, `["a","b"]`, marshal(t, StringSetVariable("a", "b")))
	require.Equal(t, `["a!","b!"]`, marshal(t, ListVariableOf([]string{"a", "b"}, upper)))
	require.Equal(t, `["a!"]`, marshal(t, SetVariableOf([]string{"a"}, upper)))

	t.Run("nothing is an empty collection, not null", func(t *testing.T) {
		require.Equal(t, `[]`, marshal(t, StringListVariable()))
		require.Equal(t, `[]`, marshal(t, StringSetVariable()))
		require.Equal(t, `[]`, marshal(t, ListVariableOf([]string(nil), upper)))
		require.Equal(t, `[]`, marshal(t, SetVariableOf([]string(nil), upper)))
	})
}
