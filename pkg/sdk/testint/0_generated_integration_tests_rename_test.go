package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type intTestRenameCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	AlterOperation intTestRenamer[ID],
	ShowOperation intTestCaller[ID, intTestShowCall],
] struct {
	intTestCaseName
	helper func(t *testing.T) HelperOperation
	alter  func(t *testing.T) AlterOperation
	show   func(t *testing.T) ShowOperation
}

func newIntTestRenameCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	AlterOperation intTestRenamer[ID],
	ShowOperation intTestCaller[ID, intTestShowCall],
](
	key intTestCaseKey[*intTestRenameCase[ID, HelperOperation, AlterOperation, ShowOperation]],
	helper func(t *testing.T) HelperOperation,
	alter func(t *testing.T) AlterOperation,
	show func(t *testing.T) ShowOperation,
) *intTestRenameCase[ID, HelperOperation, AlterOperation, ShowOperation] {
	return &intTestRenameCase[ID, HelperOperation, AlterOperation, ShowOperation]{intTestCaseName: intTestCaseName(key), helper: helper, alter: alter, show: show}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestRenameCase[ID, HelperOperation, AlterOperation, ShowOperation]) Run(t *testing.T) {
	helper := c.helper(t)
	alter := c.alter(t)
	show := c.show(t)
	id := helper.createBasic(t, newIntTestID[ID]())
	newID := newIntTestID[ID]()
	helper.dropSafelyOnCleanup(t, newID)

	alter.rename(t, id, newID)

	require.ErrorIs(t, show.call(t, intTestShowByID, id), sdk.ErrObjectNotFound)
	require.NoError(t, show.call(t, intTestShowByID, newID))
}
