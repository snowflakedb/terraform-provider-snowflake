package defs

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func Test_ResourceParameters(t *testing.T) {
	names := func(parameters []ssot.ParameterDef) []string {
		return collections.Map(parameters, func(p ssot.ParameterDef) string { return p.SqlName })
	}
	level := ParameterDefsForLevel(ssot.ParameterLevelSchema)
	require.NotEmpty(t, level)
	require.Equal(t, names(level), names(ResourceParameters(ssot.Object{Name: "Schema"})), "no subset is the whole level")

	subset := ResourceParameters(ssot.Object{Name: "Schema", ResourceParameters: []ssot.ParameterDef{level[1], level[0]}})
	require.Equal(t, names(level[:2]), names(subset), "a subset keeps the catalog order")
	require.Empty(t, ResourceParameters(ssot.Object{Name: "Widget"}), "a level without parameters")
}
