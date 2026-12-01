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

func Test_ParameterAttributes(t *testing.T) {
	generated := []ssot.ResourceHookOption{ssot.WithParametersAttributesSchema(ssot.Generated())}
	require.Empty(t, ParameterAttributes(ssot.Object{Name: "Schema"}), "the parameter attributes are not generated")
	require.Len(t, ParameterAttributes(ssot.Object{Name: "Schema", ResourceHooks: generated}), len(ResourceParameters(ssot.Object{Name: "Schema"})))
	require.PanicsWithValue(t, `object "Widget": parameter attributes are generated but level "WIDGET" has no parameters`, func() {
		ParameterAttributes(ssot.Object{Name: "Widget", ResourceHooks: generated})
	})
}
