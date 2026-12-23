package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type intTestShowCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	ShowOperation intTestLister[ID],
] struct {
	intTestCaseName
	helper func(t *testing.T) HelperOperation
	show   func(t *testing.T) ShowOperation
	run    func(t *testing.T, helper HelperOperation, show ShowOperation)
}

func newIntTestShowCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	ShowOperation intTestLister[ID],
](
	key intTestCaseKey[*intTestShowCase[ID, HelperOperation, ShowOperation]],
	helper func(t *testing.T) HelperOperation,
	show func(t *testing.T) ShowOperation,
	run func(t *testing.T, helper HelperOperation, show ShowOperation),
) *intTestShowCase[ID, HelperOperation, ShowOperation] {
	return &intTestShowCase[ID, HelperOperation, ShowOperation]{intTestCaseName: intTestCaseName(key), helper: helper, show: show, run: run}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestShowCase[ID, HelperOperation, ShowOperation]) Run(t *testing.T) {
	helper := c.helper(t)
	show := c.show(t)

	c.run(t, helper, show)
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func intTestShowAll[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	ShowOperation intTestLister[ID],
](t *testing.T, helper HelperOperation, show ShowOperation) {
	id := helper.createBasic(t, newIntTestID[ID]())

	ids := show.ids(t, intTestShowFilter{})

	require.Contains(t, ids, id)
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func intTestShowLike[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	ShowOperation intTestLister[ID],
](t *testing.T, helper HelperOperation, show ShowOperation) {
	id := helper.createBasic(t, newIntTestID[ID]())
	helper.createBasic(t, newIntTestID[ID]())

	ids := show.ids(t, intTestShowFilter{Like: any(id).(sdk.ObjectIdentifier).Name()})

	require.ElementsMatch(t, []ID{id}, ids)
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func intTestShowStartsWith[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	ShowOperation intTestLister[ID],
](t *testing.T, helper HelperOperation, show ShowOperation) {
	prefix := testClientHelper().Ids.Alpha()
	id := helper.createBasic(t, newIntTestIDWithPrefix[ID](prefix))
	helper.createBasic(t, newIntTestID[ID]())

	ids := show.ids(t, intTestShowFilter{StartsWith: prefix})

	require.ElementsMatch(t, []ID{id}, ids)
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func intTestShowLimit[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperOperation[ID],
	ShowOperation intTestLister[ID],
](t *testing.T, helper HelperOperation, show ShowOperation) {
	prefix := testClientHelper().Ids.Alpha()
	matching := make([]ID, 3)
	for i := range matching {
		matching[i] = helper.createBasic(t, newIntTestIDWithPrefix[ID](prefix))
	}

	ids := show.ids(t, intTestShowFilter{Like: prefix + "%", Limit: 2})

	require.Len(t, ids, 2)
	require.NotEqual(t, ids[0], ids[1])
	require.Subset(t, matching, ids)
}
