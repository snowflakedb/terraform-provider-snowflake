package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_foreignKeyConstraintRequest(t *testing.T) {
	request, err := foreignKeyConstraintRequest(foreignKeyElement("fk", "REF_ID"))

	require.NoError(t, err)
	assert.Equal(t, sdk.TableOutOfLineFKRequest{
		Name: new("fk"), Columns: []sdk.Column{{Value: "REF_ID"}}, References: sdk.NewSchemaObjectIdentifier("DB", "SCH", "REF"), RefColumns: []sdk.Column{{Value: "ID"}},
	}, *request.FK)
}

func Test_foreignKeyConstraintDropRequest(t *testing.T) {
	assert.Equal(t, new("fk"), foreignKeyConstraintDropRequest(foreignKeyElement("fk", "REF_ID")).ConstraintName)

	unnamed := foreignKeyConstraintDropRequest(foreignKeyElement("", "REF_ID"))
	assert.Equal(t, new(true), unnamed.ForeignKey)
	assert.Equal(t, []sdk.Column{{Value: "REF_ID"}}, unnamed.Columns)
}

func Test_foreignKeyConstraintActions(t *testing.T) {
	fk := foreignKeyElement("fk", "REF_ID")

	t.Run("a new name is changed in place", func(t *testing.T) {
		before, after, err := foreignKeyConstraintActions([]any{fk}, []any{withField(fk, "name", "fk_new")})

		require.NoError(t, err)
		assert.Equal(t, []sdk.TableConstraintActionRequest{renameAction("fk", "fk_new")}, before)
		assert.Empty(t, after)
	})

	t.Run("another referenced table is dropped and added", func(t *testing.T) {
		otherTable := withField(fk, "table_name", "DB.SCH.OTHER")

		before, after, err := foreignKeyConstraintActions([]any{fk}, []any{otherTable})

		require.NoError(t, err)
		assert.Equal(t, []sdk.TableConstraintActionRequest{dropAction(foreignKeyConstraintDropRequest(fk))}, before)
		request, err := foreignKeyConstraintRequest(otherTable)
		assert.Equal(t, []sdk.TableConstraintActionRequest{addAction(t, request, err)}, after)
	})

	t.Run("a quoted referenced table is the same table", func(t *testing.T) {
		before, after, err := foreignKeyConstraintActions([]any{fk}, []any{withField(withField(fk, "table_name", `"DB"."SCH"."REF"`), "rely", BooleanTrue)})

		require.NoError(t, err)
		assert.Equal(t, []sdk.TableConstraintActionRequest{alterAction(sdk.NewTableConstraintAlterActionRequest().WithConstraintName("fk").WithRely(true))}, before)
		assert.Empty(t, after)
	})
}
