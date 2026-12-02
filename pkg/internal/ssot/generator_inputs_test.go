package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_AdaptOutputs(t *testing.T) {
	objects := []Object{{Name: "Alpha"}, {Name: "Beta"}}
	emits := func(obj Object, kind OutputKind) bool { return obj.Name == "Beta" || kind == DescribeOutput }
	got := AdaptOutputs(objects, emits, func(obj Object, kind OutputKind) string { return obj.Name + " " + string(kind) })
	require.Equal(t, []string{"Alpha describe", "Beta show", "Beta describe"}, got)
}

func Test_MergeByName(t *testing.T) {
	type entry struct{ name, from string }
	name := func(e entry) string { return e.name }

	merged := MergeByName(
		[]entry{{"Beta", "legacy"}, {"Delta", "legacy"}},
		[]entry{{"Gamma", "ssot"}, {"Alpha", "ssot"}},
		name, "widget",
	)
	require.Equal(t, []entry{{"Beta", "legacy"}, {"Delta", "legacy"}, {"Gamma", "ssot"}, {"Alpha", "ssot"}}, merged)

	require.PanicsWithValue(t, `widget object "Alpha" is defined in ssot and in the legacy definitions; remove the legacy one`, func() {
		MergeByName([]entry{{"Alpha", "legacy"}}, []entry{{"Alpha", "ssot"}}, name, "widget")
	})
	require.PanicsWithValue(t, `duplicate widget object name "Alpha"`, func() {
		MergeByName(nil, []entry{{"Alpha", "ssot"}, {"Alpha", "ssot"}}, name, "widget")
	})
	// The legacy entries may repeat a name.
	require.Equal(t, []entry{{"Beta", "legacy"}, {"Beta", "legacy"}}, MergeByName([]entry{{"Beta", "legacy"}, {"Beta", "legacy"}}, nil, name, "widget"))
}

func Test_MergeSharedByName(t *testing.T) {
	type entry struct{ name, from string }
	name := func(e entry) string { return e.name }

	merged := MergeSharedByName(
		[]entry{{"Alpha", "legacy"}, {"Beta", "legacy"}, {"Gamma", "legacy"}},
		[]entry{{"Gamma", "ssot"}, {"Alpha", "ssot"}},
		name, "widget",
	)
	require.Equal(t, []entry{{"Beta", "legacy"}, {"Gamma", "ssot"}, {"Alpha", "ssot"}}, merged)

	require.PanicsWithValue(t, `duplicate widget object name "Alpha"`, func() {
		MergeSharedByName(nil, []entry{{"Alpha", "ssot"}, {"Alpha", "ssot"}}, name, "widget")
	})
	// The legacy entries may repeat a name.
	require.Equal(t, []entry{{"Beta", "legacy"}, {"Beta", "legacy"}}, MergeSharedByName([]entry{{"Beta", "legacy"}, {"Beta", "legacy"}}, nil, name, "widget"))
	require.PanicsWithValue(t, `duplicate widget object name "Beta"`, func() {
		requireUniqueNames([]entry{{"Beta", "legacy"}, {"Beta", "ssot"}}, name, "widget")
	})
}
