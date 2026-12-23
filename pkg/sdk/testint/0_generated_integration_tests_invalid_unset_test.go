package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// intTestInvalidUnsetSteps holds the requests an alter invalid unset case sends, and the assertions after each.
type intTestInvalidUnsetSteps[Create, Unset any, Assert assert.InPlaceAssertionVerifier] struct {
	Create intTestStep[Create, Assert]
	Unset  intTestStep[*Unset, Assert]
}

type intTestInvalidUnsetCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperCreator[ID, Create],
	AlterOperation intTestAlterer[ID, Set, Unset],
	Create, Set, Unset any,
	Assert assert.InPlaceAssertionVerifier,
] struct {
	intTestCaseName
	Create intTestStepHooks[ID, Create, Assert]
	Unset  intTestStepHooks[ID, *Unset, Assert]
	helper func(t *testing.T) HelperOperation
	alter  func(t *testing.T) AlterOperation
	steps  func(t *testing.T, id ID) intTestInvalidUnsetSteps[Create, Unset, Assert]
}

func newIntTestInvalidUnsetCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperCreator[ID, Create],
	AlterOperation intTestAlterer[ID, Set, Unset],
	Create, Set, Unset any,
	Assert assert.InPlaceAssertionVerifier,
](
	key intTestCaseKey[*intTestInvalidUnsetCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert]],
	helper func(t *testing.T) HelperOperation,
	alter func(t *testing.T) AlterOperation,
	steps func(t *testing.T, id ID) intTestInvalidUnsetSteps[Create, Unset, Assert],
) *intTestInvalidUnsetCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert] {
	return &intTestInvalidUnsetCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert]{
		intTestCaseName: intTestCaseName(key),
		Create:          intTestStepHooks[ID, Create, Assert]{step: "Create"},
		Unset:           intTestStepHooks[ID, *Unset, Assert]{step: "Unset"},
		helper:          helper,
		alter:           alter,
		steps:           steps,
	}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestInvalidUnsetCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert]) Run(t *testing.T) {
	id := newIntTestID[ID]()
	helper := c.helper(t)
	alter := c.alter(t)
	steps := c.steps(t, id)

	c.Create.runAndVerify(t, id, steps.Create, func(req Create) {
		helper.create(t, req)
	})

	c.Unset.runAndVerify(t, id, steps.Unset, func(req *Unset) {
		alter.unset(t, id, req)
	})
}
