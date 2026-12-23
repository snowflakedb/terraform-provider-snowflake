package provider

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMergeRegistered(t *testing.T) {
	dest := map[string]int{"snowflake_warehouse": 1}
	got := MergeRegistered(dest, map[string]int{"snowflake_quota": 2})
	require.Equal(t, map[string]int{"snowflake_warehouse": 1, "snowflake_quota": 2}, got)
	require.PanicsWithValue(t, "already registered: snowflake_warehouse", func() {
		MergeRegistered(dest, map[string]int{"snowflake_warehouse": 3})
	})
}
