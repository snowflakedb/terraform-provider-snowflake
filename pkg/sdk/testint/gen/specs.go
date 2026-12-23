package gen

import (
	"fmt"
)

// The kinds of the framework, one per case file. A kind has the type intTest<Kind>Case, the constructor
// newIntTest<Kind>Case, and, when it has steps, the steps type intTest<Kind>Steps.
const (
	KindCreate       = "Create"
	KindAlter        = "Alter"
	KindInvalidUnset = "InvalidUnset"
	KindRename       = "Rename"
	KindDrop         = "Drop"
	KindShow         = "Show"
	KindMissing      = "Missing"
	KindCustom       = "Custom"
	KindSkipped      = "Skipped"
)

// spec is what a case of one framework kind does, built by the constructor of the kind, such as dropCase.
type spec struct {
	Kind string
	// Operations are the operations the constructor of the kind takes, in order, such as Create, Drop, and Show.
	Operations []string
	// Argument is the framework value the constructor takes last, empty when it takes the method of the case.
	Argument string
	// Needs reports whether the object has the case, beyond having its operations. Nil when the operations are enough.
	Needs func(m Model, variant Variant) bool
	// Steps are the steps of the method of the case, and StepTypes the type arguments of the case after its operations,
	// and of its steps type unless StepsTypes has them. Nil for a kind without steps.
	Steps      func(m Model, variant Variant) []Step
	StepTypes  func(variant Variant) []TypeRef
	StepsTypes func(variant Variant) []TypeRef
	// Erased reports whether the type of the case has only the identifier, because the kind takes different operations
	// in different cases.
	Erased bool
}

// supported reports whether the object, or its variant, has what the case calls.
func (s spec) supported(m Model, variant Variant) bool {
	for _, operation := range s.Operations {
		if !m.Operations.Has(operation, variant) {
			return false
		}
	}
	return s.Needs == nil || s.Needs(m, variant)
}

// stepsTypes are the type arguments of the steps type of the case.
func (s spec) stepsTypes(variant Variant) []TypeRef {
	if s.StepsTypes != nil {
		return s.StepsTypes(variant)
	}
	return s.StepTypes(variant)
}

// createCase is an intTestCreateCase: SDK CREATE with the request of the recipe, then the assertions after it.
// With describe, it also asserts DESCRIBE of the object, when the object has the assertions.
func createCase(request Recipe, describe bool) spec {
	return spec{
		Kind:       KindCreate,
		Operations: []string{"Create", "Helper"},
		Steps: func(m Model, variant Variant) []Step {
			create := request.step("Create", variant)
			create.Asserted = true
			if describe && m.DescribeAssert && variant.Name == "" {
				describe := m.Describe
				describe.Step = create.Name
				create.Describe = &describe
			}
			return []Step{create}
		},
		StepTypes: func(variant Variant) []TypeRef {
			return []TypeRef{sdkPointer(variant.CreateRequest), assertPointer(variant)}
		},
	}
}

// alterCase is an intTestAlterCase: a basic object, SDK SET with the set recipe and the assertions after it, then SDK
// UNSET with the unset recipe and the assertions after it.
func alterCase(set, unset Recipe) spec {
	return spec{
		Kind:       KindAlter,
		Operations: []string{"Helper", "Alter"},
		Steps: func(_ Model, variant Variant) []Step {
			create := BasicCreate.step("Create", variant)
			create.Request = Request{Step: create.Name, Fields: create.Request.Fields}
			setStep := set.step("Set", variant)
			setStep.Asserted = true
			unsetStep := unset.step("Unset", variant)
			unsetStep.Asserted = true
			return []Step{create, setStep, unsetStep}
		},
		StepTypes: func(variant Variant) []TypeRef {
			return []TypeRef{sdkPointer(variant.CreateRequest), sdkType(variant.Alter.SetRequest), sdkType(variant.Alter.UnsetRequest), assertPointer(variant)}
		},
	}
}

// invalidUnsetCase is an intTestInvalidUnsetCase of an invalid unset: a basic object, asserted with the Default of the
// field, then SDK UNSET of the field, which ext asserts.
func invalidUnsetCase(invalid InvalidUnset) spec {
	return spec{
		Kind:       KindInvalidUnset,
		Operations: []string{"Helper", "Alter"},
		Steps: func(_ Model, variant Variant) []Step {
			create := BasicCreate.step("Create", variant)
			create.Request = invalid.Create
			create.Request.Step = create.Name
			create.Asserted = true
			unset := Step{Name: "Unset", SdkRequest: variant.Alter.UnsetRequest, Request: invalid.Unset, Asserted: true}
			unset.Request.Step = unset.Name
			unset.Request.Fields = []Field{{Name: invalid.Field, Value: Value{Literal: "true"}}}
			return []Step{create, unset}
		},
		StepTypes: func(variant Variant) []TypeRef {
			return []TypeRef{sdkPointer(variant.CreateRequest), sdkType(variant.Alter.SetRequest), sdkType(variant.Alter.UnsetRequest), assertPointer(variant)}
		},
		StepsTypes: func(variant Variant) []TypeRef {
			return []TypeRef{sdkPointer(variant.CreateRequest), sdkType(variant.Alter.UnsetRequest), assertPointer(variant)}
		},
	}
}

// renameCase is an intTestRenameCase: a basic object renamed with SDK ALTER ... RENAME TO.
func renameCase() spec {
	return spec{
		Kind:       KindRename,
		Operations: []string{"Helper", "Alter", "Show"},
		Needs:      func(m Model, _ Variant) bool { return m.Operations.Rename },
	}
}

// dropCase is an intTestDropCase: a basic object dropped with the call, such as intTestDropSafely.
func dropCase(call string) spec {
	return spec{Kind: KindDrop, Operations: []string{"Helper", "Drop", "Show"}, Argument: call}
}

// showCase is an intTestShowCase: SDK SHOW with the filter, such as intTestShowLike, compared with the identifiers of the
// objects the case creates. needs reports whether the SHOW of the SDK has the options of the filter; nil needs none.
func showCase(filter string, needs func(show Show) bool) spec {
	return spec{
		Kind:       KindShow,
		Operations: []string{"Helper", "Show"},
		Argument:   filter,
		Needs:      func(m Model, _ Variant) bool { return needs == nil || needs(*m.Operations.Show) },
	}
}

// missingCase is an intTestMissingCase: the call of the operation, such as intTestDropSafely of Drop, with the identifier
// of a missing object, which returns the error the framework knows for the call.
func missingCase(operation, call string) spec {
	return spec{Kind: KindMissing, Operations: []string{operation}, Argument: call, Erased: true}
}

// Recipe is a generated request of a variant, such as the complete CREATE.
type Recipe string

const (
	// BasicCreate sends the required fields, and CompleteCreate every field.
	BasicCreate    Recipe = "BasicCreate"
	CompleteCreate Recipe = "CompleteCreate"
	// SetAll sets, and UnsetAll unsets, every field of the main alter group.
	SetAll   Recipe = "SetAll"
	UnsetAll Recipe = "UnsetAll"
)

// step is the step of the variant that sends the request of the recipe, named after its field in the steps type.
func (r Recipe) step(name string, variant Variant) Step {
	var step Step
	switch r {
	case BasicCreate:
		step = Step{SdkRequest: variant.CreateRequest, Identifier: true, Arguments: variant.CreateArguments, Request: variant.BasicCreate}
	case CompleteCreate:
		step = Step{SdkRequest: variant.CreateRequest, Identifier: true, Arguments: variant.CreateArguments, Request: variant.CompleteCreate}
	case SetAll:
		step = Step{SdkRequest: variant.Alter.SetRequest, Request: variant.Alter.Set, Changed: variant.Alter.ChangedFields}
	case UnsetAll:
		unset := variant.Alter.AfterUnset
		unset.Fields = nil
		for _, field := range variant.Alter.UnsetFields {
			unset.Fields = append(unset.Fields, Field{Name: field, Value: Value{Literal: "true"}})
		}
		step = Step{SdkRequest: variant.Alter.UnsetRequest, Request: unset, RestoredParameters: variant.Alter.UnsetParameters}
	default:
		panic(fmt.Sprintf("integration tests have no recipe %q", r))
	}
	step.Name = name
	step.Request.Step = name
	return step
}
