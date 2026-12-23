package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// intTestCreateSteps is the request a create case sends, and the assertions after it.
type intTestCreateSteps[Request any, Assert assert.InPlaceAssertionVerifier] struct {
	Create intTestStep[Request, Assert]
}

type intTestCreateCase[
	ID sdk.ObjectIdentifierConstraint,
	CreateOperation intTestCreator[Request],
	HelperOperation intTestHelperOperation[ID],
	Request any,
	Assert assert.InPlaceAssertionVerifier,
] struct {
	intTestCaseName
	Create intTestStepHooks[ID, Request, Assert]
	create func(t *testing.T) CreateOperation
	helper func(t *testing.T) HelperOperation
	steps  func(t *testing.T, id ID) intTestCreateSteps[Request, Assert]
}

func newIntTestCreateCase[
	ID sdk.ObjectIdentifierConstraint,
	CreateOperation intTestCreator[Request],
	HelperOperation intTestHelperOperation[ID],
	Request any,
	Assert assert.InPlaceAssertionVerifier,
](
	key intTestCaseKey[*intTestCreateCase[ID, CreateOperation, HelperOperation, Request, Assert]],
	create func(t *testing.T) CreateOperation,
	helper func(t *testing.T) HelperOperation,
	steps func(t *testing.T, id ID) intTestCreateSteps[Request, Assert],
) *intTestCreateCase[ID, CreateOperation, HelperOperation, Request, Assert] {
	return &intTestCreateCase[ID, CreateOperation, HelperOperation, Request, Assert]{
		intTestCaseName: intTestCaseName(key),
		Create:          intTestStepHooks[ID, Request, Assert]{step: "Create"},
		create:          create,
		helper:          helper,
		steps:           steps,
	}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestCreateCase[ID, CreateOperation, HelperOperation, Request, Assert]) Run(t *testing.T) {
	id := newIntTestID[ID]()
	create := c.create(t)
	helper := c.helper(t)
	steps := c.steps(t, id)

	c.Create.runAndVerify(t, id, steps.Create, func(req Request) {
		create.withSDK(t, req)
		helper.dropSafelyOnCleanup(t, id)
	})
}
