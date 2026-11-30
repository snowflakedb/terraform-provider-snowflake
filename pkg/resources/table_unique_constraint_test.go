package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_uniqueConstraintRequest(t *testing.T) {
	t.Run("without a name, with rely false", func(t *testing.T) {
		request, err := uniqueConstraintRequest(withField(constraintElement("", "CODE"), "rely", BooleanFalse))

		require.NoError(t, err)
		assert.Equal(t, sdk.TableOutOfLineUniquePKRequest{Unique: new(true), Columns: []sdk.Column{{Value: "CODE"}}, Norely: new(true)}, *request.UniquePK)
	})

	t.Run("invalid rely", func(t *testing.T) {
		_, err := uniqueConstraintRequest(withField(constraintElement("", "CODE"), "rely", "invalid"))

		require.Error(t, err)
	})
}

func Test_uniqueConstraintDropRequest(t *testing.T) {
	assert.Equal(t, new("uq"), uniqueConstraintDropRequest(constraintElement("uq", "CODE")).ConstraintName)

	unnamed := uniqueConstraintDropRequest(constraintElement("", "CODE"))
	assert.Equal(t, new(true), unnamed.Unique)
	assert.Equal(t, []sdk.Column{{Value: "CODE"}}, unnamed.Columns)
}

func Test_uniqueConstraintActions(t *testing.T) {
	uq := constraintElement("uq", "CODE")
	renamed := withField(uq, "name", "uq_new")
	relied := withField(uq, "rely", BooleanTrue)
	commented := withField(uq, "comment", "comment")
	renamedAndRelied := withField(renamed, "rely", BooleanTrue)
	otherColumns := withField(uq, "columns", []any{"CODE", "EXTRA"})
	unnamed := withField(uq, "name", "")
	unnamedRelied := withField(unnamed, "rely", BooleanTrue)
	add := func(element map[string]any) sdk.TableConstraintActionRequest {
		request, err := uniqueConstraintRequest(element)
		return addAction(t, request, err)
	}
	drop := func(element map[string]any) sdk.TableConstraintActionRequest {
		return dropAction(uniqueConstraintDropRequest(element))
	}

	testCases := []struct {
		name        string
		oldElements []any
		newElements []any
		before      []sdk.TableConstraintActionRequest
		after       []sdk.TableConstraintActionRequest
	}{
		{name: "unchanged", oldElements: []any{uq}, newElements: []any{uq}},
		{name: "added", newElements: []any{uq}, after: []sdk.TableConstraintActionRequest{add(uq)}},
		{name: "removed", oldElements: []any{uq}, before: []sdk.TableConstraintActionRequest{drop(uq)}},
		{name: "new name", oldElements: []any{uq}, newElements: []any{renamed}, before: []sdk.TableConstraintActionRequest{renameAction("uq", "uq_new")}},
		{
			name: "new rely", oldElements: []any{uq}, newElements: []any{relied},
			before: []sdk.TableConstraintActionRequest{alterAction(sdk.NewTableConstraintAlterActionRequest().WithConstraintName("uq").WithRely(true))},
		},
		{
			// ALTER CONSTRAINT resets what it does not set, so NORELY is sent with the comment.
			name: "new comment", oldElements: []any{uq}, newElements: []any{commented},
			before: []sdk.TableConstraintActionRequest{alterAction(sdk.NewTableConstraintAlterActionRequest().WithConstraintName("uq").WithNorely(true).WithComment("comment"))},
		},
		{
			name: "new name and rely", oldElements: []any{uq}, newElements: []any{renamedAndRelied},
			before: []sdk.TableConstraintActionRequest{
				renameAction("uq", "uq_new"),
				alterAction(sdk.NewTableConstraintAlterActionRequest().WithConstraintName("uq_new").WithRely(true)),
			},
		},
		{
			name: "removed comment", oldElements: []any{commented}, newElements: []any{uq},
			before: []sdk.TableConstraintActionRequest{drop(commented)}, after: []sdk.TableConstraintActionRequest{add(uq)},
		},
		{
			name: "other columns", oldElements: []any{uq}, newElements: []any{otherColumns},
			before: []sdk.TableConstraintActionRequest{drop(uq)}, after: []sdk.TableConstraintActionRequest{add(otherColumns)},
		},
		{
			name: "unnamed with a new rely", oldElements: []any{unnamed}, newElements: []any{unnamedRelied},
			before: []sdk.TableConstraintActionRequest{drop(unnamed)}, after: []sdk.TableConstraintActionRequest{add(unnamedRelied)},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			before, after, err := uniqueConstraintActions(tc.oldElements, tc.newElements)

			require.NoError(t, err)
			assert.Equal(t, tc.before, before)
			assert.ElementsMatch(t, tc.after, after)
		})
	}
}
