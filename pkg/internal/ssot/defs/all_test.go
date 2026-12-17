package defs

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func TestAllValidates(t *testing.T) {
	All()
}

func TestSelectObjects(t *testing.T) {
	enabled := func(g ssot.Generators) bool { return g.ObjectParametersAssert.Enabled }
	t.Run("flag and filter", func(t *testing.T) {
		got := SelectObjects(enabled, func(obj ssot.Object) bool { return obj.Name != "Schema" })
		for _, obj := range got {
			require.NotEqual(t, "Schema", obj.Name)
			require.True(t, ssot.ObjectGenerators(obj.Generators...).ObjectParametersAssert.Enabled)
		}
		require.Contains(t, objectNames(got), "Warehouse")
	})
	t.Run("filter rejects all", func(t *testing.T) {
		require.Empty(t, SelectObjects(enabled, func(ssot.Object) bool { return false }))
	})
}

func objectNames(objs []ssot.Object) []string {
	names := make([]string, 0, len(objs))
	for _, obj := range objs {
		names = append(names, obj.Name)
	}
	return names
}

// Every resource object generates its constructor, except the ones listed here. Their ext file still defines
// the constructor values, because it has a custom read, importer, or delete.
func Test_All_objectsWithoutGeneratedConstructor(t *testing.T) {
	var names []string
	for _, obj := range All() {
		if !ssot.ObjectGenerators(obj.Generators...).Resource.Enabled || (obj.BaseVariant != nil && obj.BaseVariant.NotResource) {
			continue
		}
		if !ssot.DefaultResourceExtHooks(obj.ResourceHooks...).Constructor.Generate {
			names = append(names, obj.Name)
		}
	}
	require.ElementsMatch(t, []string{"BackupSet", "DatabaseRole", "OrganizationListing", "PostgresMirror", "Table"}, names)
}
