package resources

import (
	"maps"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_virtualColumnExpressionsEqual(t *testing.T) {
	testCases := []struct {
		a, b     string
		expected bool
	}{
		{a: "ID * 2", b: "id*2", expected: true},
		{a: "ID + 1", b: `( "ID"  +   1 )`, expected: true},
		{a: "ID * 2", b: "((id * 2))", expected: true},
		{a: "(A) + (B)", b: "A + B", expected: false},
		{a: "ID * 2", b: "ID * 3", expected: false},
		{a: "", b: "", expected: true},
		{a: "", b: "ID", expected: false},
	}
	for _, tc := range testCases {
		t.Run(tc.a+" vs "+tc.b, func(t *testing.T) {
			assert.Equal(t, tc.expected, virtualColumnExpressionsEqual(tc.a, tc.b))
		})
	}
}

func Test_withRecreatedVirtualColumns(t *testing.T) {
	old := columns{{name: "ID"}, {name: "V", as: "ID * 2"}, {name: "W", as: "ID * 4"}}
	new := columns{{name: "ID"}, {name: "V", as: "id*3"}, {name: "W", as: "id * 4", comment: "changed"}}
	removed, added, changed := old.diffs(new)

	removed, added, changed = withRecreatedVirtualColumns(old, new, removed, added, changed)

	assert.Equal(t, columns{{name: "V", as: "ID * 2"}}, removed)
	assert.Equal(t, columns{{name: "V", as: "id*3"}}, added)
	for _, c := range changed {
		assert.NotEqual(t, "V", c.newColumn.name)
	}
	assert.True(t, slices.ContainsFunc(changed, func(c changedColumn) bool { return c.newColumn.name == "W" && c.changedComment }))
}

func Test_splitRemovedColumns(t *testing.T) {
	t.Run("renaming the only column drops it after the new one is added", func(t *testing.T) {
		old := columns{{name: "x", dataType: "VARIANT"}}
		new := columns{{name: "X", dataType: "VARIANT"}}
		removed, added, _ := old.diffs(new)

		dropBefore, dropAfter := splitRemovedColumns(removed, added)

		assert.Empty(t, dropBefore)
		assert.Equal(t, columns{{name: "x", dataType: "VARIANT"}}, dropAfter)
	})

	t.Run("recreated virtual column is dropped before it is added again", func(t *testing.T) {
		old := columns{{name: "ID"}, {name: "V", as: "ID * 2"}, {name: "OLD"}}
		new := columns{{name: "ID"}, {name: "V", as: "id*3"}, {name: "NEW"}}
		removed, added, changed := old.diffs(new)
		removed, added, _ = withRecreatedVirtualColumns(old, new, removed, added, changed)

		dropBefore, dropAfter := splitRemovedColumns(removed, added)

		assert.Equal(t, columns{{name: "V", as: "ID * 2"}}, dropBefore)
		assert.Equal(t, columns{{name: "OLD"}}, dropAfter)
	})
}

func Test_toColumnConfig_virtualColumn(t *testing.T) {
	got := toColumnConfig([]sdk.TableColumnDetails{
		{Name: "ID", Kind: sdk.TableColumnKindColumn, TypeRaw: "NUMBER(38,0)", Null: true},
		{Name: "V", Kind: sdk.TableColumnKindVirtual, TypeRaw: "NUMBER(38,0)", Null: true, Expression: sdk.String("ID * 2")},
		{Name: "OTHER", Kind: "SOMETHING_ELSE", TypeRaw: "NUMBER(38,0)"},
	})

	require.Len(t, got, 2)
	assert.NotContains(t, got[0].(map[string]any), "as")
	assert.Equal(t, "ID * 2", got[1].(map[string]any)["as"])
	assert.NotContains(t, got[1].(map[string]any), "default")
}

// constraintElement is a block element as the schema returns it.
func constraintElement(name string, columns ...string) map[string]any {
	element := map[string]any{"name": name, "columns": []any{}, "rely": BooleanDefault, "comment": ""}
	for _, column := range columns {
		element["columns"] = append(element["columns"].([]any), column)
	}
	return element
}

func foreignKeyElement(name string, columns ...string) map[string]any {
	element := constraintElement(name, columns...)
	element["table_name"] = "DB.SCH.REF"
	element["ref_columns"] = []any{"ID"}
	return element
}

func withField(element map[string]any, key string, value any) map[string]any {
	copied := maps.Clone(element)
	copied[key] = value
	return copied
}

func addAction(t *testing.T, request sdk.TableOutOfLineConstraintRequest, err error) sdk.TableConstraintActionRequest {
	t.Helper()
	require.NoError(t, err)
	return *sdk.NewTableConstraintActionRequest().WithAdd(request)
}

func dropAction(drop sdk.TableConstraintDropActionRequest) sdk.TableConstraintActionRequest {
	return *sdk.NewTableConstraintActionRequest().WithDrop(drop)
}

func renameAction(oldName, newName string) sdk.TableConstraintActionRequest {
	return *sdk.NewTableConstraintActionRequest().WithRename(*sdk.NewTableConstraintRenameActionRequest(oldName, newName))
}

func alterAction(alter *sdk.TableConstraintAlterActionRequest) sdk.TableConstraintActionRequest {
	return *sdk.NewTableConstraintActionRequest().WithAlter(*alter)
}
