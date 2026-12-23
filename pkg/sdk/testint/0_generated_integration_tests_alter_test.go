package testint

import (
	"reflect"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// intTestAlterSteps holds the requests an alter case sends, and the assertions after SET and UNSET.
type intTestAlterSteps[Create, Set, Unset any, Assert assert.InPlaceAssertionVerifier] struct {
	Create intTestStep[Create, Assert]
	Set    intTestStep[*Set, Assert]
	Unset  intTestStep[*Unset, Assert]
}

type intTestAlterCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperCreator[ID, Create],
	AlterOperation intTestAlterer[ID, Set, Unset],
	Create, Set, Unset any,
	Assert assert.InPlaceAssertionVerifier,
] struct {
	intTestCaseName
	Create intTestStepHooks[ID, Create, Assert]
	Set    intTestStepHooks[ID, *Set, Assert]
	Unset  intTestStepHooks[ID, *Unset, Assert]
	helper func(t *testing.T) HelperOperation
	alter  func(t *testing.T) AlterOperation
	steps  func(t *testing.T, id ID) intTestAlterSteps[Create, Set, Unset, Assert]
}

func newIntTestAlterCase[
	ID sdk.ObjectIdentifierConstraint,
	HelperOperation intTestHelperCreator[ID, Create],
	AlterOperation intTestAlterer[ID, Set, Unset],
	Create, Set, Unset any,
	Assert assert.InPlaceAssertionVerifier,
](
	key intTestCaseKey[*intTestAlterCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert]],
	helper func(t *testing.T) HelperOperation,
	alter func(t *testing.T) AlterOperation,
	steps func(t *testing.T, id ID) intTestAlterSteps[Create, Set, Unset, Assert],
) *intTestAlterCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert] {
	return &intTestAlterCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert]{
		intTestCaseName: intTestCaseName(key),
		Create:          intTestStepHooks[ID, Create, Assert]{step: "Create"},
		Set:             intTestStepHooks[ID, *Set, Assert]{step: "Set"},
		Unset:           intTestStepHooks[ID, *Unset, Assert]{step: "Unset"},
		helper:          helper,
		alter:           alter,
		steps:           steps,
	}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestAlterCase[ID, HelperOperation, AlterOperation, Create, Set, Unset, Assert]) Run(t *testing.T) {
	id := newIntTestID[ID]()
	helper := c.helper(t)
	alter := c.alter(t)
	// The fixtures of SET are created with the steps, before the object, so the object is dropped first.
	steps := c.steps(t, id)

	var createdParameters []*sdk.Parameter
	c.Create.run(t, steps.Create, func(req Create) {
		helper.create(t, req)
		createdParameters = alter.showParameters(t, id, steps.Unset.RestoredParameters)
	})

	c.Set.runAndVerify(t, id, steps.Set, func(req *Set) {
		requireChangedFields(t, steps.Create.Request, req, steps.Set.Changed)
		alter.set(t, id, req)
	})

	c.Unset.runAndVerify(t, id, steps.Unset, func(req *Unset) {
		alter.unset(t, id, req)
		alter.requireParametersRestored(t, id, steps.Unset.RestoredParameters, createdParameters)
	})
}

func requireChangedFields(t *testing.T, created any, set any, fields []string) {
	t.Helper()

	for _, field := range fields {
		createdField := reflect.Indirect(reflect.ValueOf(created)).FieldByName(field)
		setField := reflect.Indirect(reflect.ValueOf(set)).FieldByName(field)
		if !createdField.IsValid() || !setField.IsValid() {
			t.Fatalf("the generator names %s as a field of %T and %T, which they do not have", field, created, set)
		}
		createdValue, setValue := reflect.Indirect(createdField), reflect.Indirect(setField)
		if createdValue.IsValid() && setValue.IsValid() && createdValue.Equal(setValue) {
			t.Fatalf("SET sends %s = %v, the value the object was created with, so the assertion after SET would pass without SET; create the object with another value", field, setValue)
		}
	}
}

func parameterNames[Name ~string](names ...Name) []string {
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = string(name)
	}
	return out
}
