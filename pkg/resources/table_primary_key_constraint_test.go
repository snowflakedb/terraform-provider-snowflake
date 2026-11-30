package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_primaryKeyConstraintRequest(t *testing.T) {
	element := withField(withField(constraintElement("pk", "ID"), "rely", BooleanTrue), "comment", "comment")

	request, err := primaryKeyConstraintRequest(element)

	require.NoError(t, err)
	assert.Equal(t, sdk.TableOutOfLineUniquePKRequest{
		PrimaryKey: new(true), Name: new("pk"), Columns: []sdk.Column{{Value: "ID"}}, Rely: new(true), Comment: new("comment"),
	}, *request.UniquePK)
}

func Test_primaryKeyConstraintDropRequest(t *testing.T) {
	assert.Equal(t, new("pk"), primaryKeyConstraintDropRequest(constraintElement("pk", "ID")).ConstraintName)
	assert.Equal(t, new(true), primaryKeyConstraintDropRequest(constraintElement("", "ID")).PrimaryKey)
}

func Test_primaryKeyConstraintActions(t *testing.T) {
	pk := constraintElement("pk", "ID")

	t.Run("a new name and rely are changed in place", func(t *testing.T) {
		before, after, err := primaryKeyConstraintActions([]any{pk}, []any{withField(withField(pk, "name", "pk_new"), "rely", BooleanTrue)})

		require.NoError(t, err)
		assert.Equal(t, []sdk.TableConstraintActionRequest{
			renameAction("pk", "pk_new"),
			alterAction(sdk.NewTableConstraintAlterActionRequest().WithConstraintName("pk_new").WithRely(true)),
		}, before)
		assert.Empty(t, after)
	})

	t.Run("other columns are dropped and added", func(t *testing.T) {
		otherColumns := withField(pk, "columns", []any{"ID", "CODE"})

		before, after, err := primaryKeyConstraintActions([]any{pk}, []any{otherColumns})

		require.NoError(t, err)
		assert.Equal(t, []sdk.TableConstraintActionRequest{dropAction(primaryKeyConstraintDropRequest(pk))}, before)
		request, err := primaryKeyConstraintRequest(otherColumns)
		assert.Equal(t, []sdk.TableConstraintActionRequest{addAction(t, request, err)}, after)
	})
}

func Test_primaryKeyConstraintStateElements(t *testing.T) {
	reported := []sdk.TableConstraint{{Name: "pk", Kind: sdk.ColumnConstraintTypePrimaryKey, Columns: []string{"ID"}, Rely: true}}

	elements := primaryKeyConstraintStateElements([]any{constraintElement("pk", "ID")}, reported)

	assert.Equal(t, []any{withField(constraintElement("pk", "ID"), "rely", BooleanTrue)}, elements)
}
