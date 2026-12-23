package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type intTestDropCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	DropOperation intTestCaller[ID, intTestDropCall],
	ShowOperation intTestCaller[ID, intTestShowCall],
] struct {
	intTestCaseName
	helper func(t *testing.T) HelperOperation
	drop   func(t *testing.T) DropOperation
	show   func(t *testing.T) ShowOperation
	call   intTestDropCall
}

func newIntTestDropCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	DropOperation intTestCaller[ID, intTestDropCall],
	ShowOperation intTestCaller[ID, intTestShowCall],
](
	key intTestCaseKey[*intTestDropCase[ID, HelperOperation, DropOperation, ShowOperation]],
	helper func(t *testing.T) HelperOperation,
	drop func(t *testing.T) DropOperation,
	show func(t *testing.T) ShowOperation,
	call intTestDropCall,
) *intTestDropCase[ID, HelperOperation, DropOperation, ShowOperation] {
	return &intTestDropCase[ID, HelperOperation, DropOperation, ShowOperation]{intTestCaseName: intTestCaseName(key), helper: helper, drop: drop, show: show, call: call}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestDropCase[ID, HelperOperation, DropOperation, ShowOperation]) Run(t *testing.T) {
	helper := c.helper(t)
	drop := c.drop(t)
	show := c.show(t)
	id := helper.createBasic(t, newIntTestID[ID]())

	require.NoError(t, drop.call(t, c.call, id))

	require.ErrorIs(t, show.call(t, intTestShowByID, id), sdk.ErrObjectNotFound)
}
