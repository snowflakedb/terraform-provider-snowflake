package testint

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

type intTestStep[Request any, Assert assert.InPlaceAssertionVerifier] struct {
	Request            Request
	Assert             Assert
	RequireExt         bool
	Parameters         assert.InPlaceAssertionVerifier
	Describe           assert.InPlaceAssertionVerifier
	Changed            []string
	RestoredParameters []string
}

type intTestStepHooks[ID sdk.ObjectIdentifierConstraint, Request any, Assert assert.InPlaceAssertionVerifier] struct {
	step     string
	request  []func(t *testing.T, req Request)
	added    []func(a Assert, req Request)
	replaced func(t *testing.T, id ID, req Request) Assert
	reason   string
}

func (h *intTestStepHooks[ID, Request, Assert]) modifyRequest(change func(t *testing.T, req Request)) *intTestStepHooks[ID, Request, Assert] {
	h.request = append(h.request, change)
	return h
}

func (h *intTestStepHooks[ID, Request, Assert]) modifyAssertions(assert func(a Assert, req Request)) *intTestStepHooks[ID, Request, Assert] {
	h.added = append(h.added, assert)
	return h
}

func (h *intTestStepHooks[ID, Request, Assert]) replaceAssertions(reason string, assert func(t *testing.T, id ID, req Request) Assert) *intTestStepHooks[ID, Request, Assert] {
	if reason == "" {
		panic("replacing the generated assertions needs a reason, such as the issue of the generator bug")
	}
	if h.replaced != nil {
		panic(fmt.Sprintf("the generated assertions are already replaced: %s", h.reason))
	}
	h.replaced = assert
	h.reason = reason
	return h
}

func (h *intTestStepHooks[ID, Request, Assert]) run(t *testing.T, step intTestStep[Request, Assert], statement func(req Request)) {
	t.Helper()

	for _, modify := range h.request {
		modify(t, step.Request)
	}
	statement(step.Request)
}

func (h *intTestStepHooks[ID, Request, Assert]) runAndVerify(t *testing.T, id ID, step intTestStep[Request, Assert], statement func(req Request)) {
	t.Helper()

	h.run(t, step, statement)
	h.verify(t, id, step)
}

func (h *intTestStepHooks[ID, Request, Assert]) verify(t *testing.T, id ID, step intTestStep[Request, Assert]) {
	t.Helper()

	if step.RequireExt && len(h.added) == 0 && h.replaced == nil {
		t.Fatalf("ext has to assert %s of %s: the generator has nothing to assert in it.\nAdd to init() of the ext file:\n\n\t<prefix>IntTests.Suite.Get(<case key>).%s.modifyAssertions(func(a %T, req %T) {\n\t\ta.Has...\n\t})\n", h.step, t.Name(), h.step, *new(Assert), *new(Request))
	}
	object := step.Assert
	if h.replaced != nil {
		t.Logf("the generated assertions are replaced in ext: %s", h.reason)
		object = h.replaced(t, id, step.Request)
	}
	for _, assert := range h.added {
		assert(object, step.Request)
	}
	assertThatObject(t, object)
	if step.Parameters != nil {
		assertThatObject(t, step.Parameters)
	}
	if step.Describe != nil {
		assertThatObject(t, step.Describe)
	}
}
