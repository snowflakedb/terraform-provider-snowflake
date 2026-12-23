package gen

import (
	"slices"
)

// newTypeBlocks are the empty alias blocks of the object, one per variant, in the order of the variants.
func newTypeBlocks(m Model) []TypeBlock {
	blocks := make([]TypeBlock, len(m.Variants))
	for i, variant := range m.Variants {
		blocks[i] = TypeBlock{Prefix: m.Prefix, Variant: variant.Name}
	}
	return blocks
}

// withAlias adds the alias to the block of the variant, once.
func withAlias(blocks []TypeBlock, variant string, alias TypeAlias) []TypeBlock {
	i := slices.IndexFunc(blocks, func(b TypeBlock) bool { return b.Variant == variant })
	if !slices.ContainsFunc(blocks[i].Aliases, func(a TypeAlias) bool { return a.Name == alias.Name }) {
		blocks[i].Aliases = append(blocks[i].Aliases, alias)
	}
	return blocks
}

// nonEmpty drops the blocks without aliases.
func nonEmpty(blocks []TypeBlock) []TypeBlock {
	return slices.DeleteFunc(blocks, func(b TypeBlock) bool { return len(b.Aliases) == 0 })
}

// caseTypes adds the aliases of the case, its steps type, and each step, in the order the case uses them. The type
// arguments of a case are the identifier, its operations, and the types of its steps.
func caseTypes(m Model, c Case, s spec, variant Variant, cases, steps []TypeBlock) ([]TypeBlock, []TypeBlock) {
	var args []TypeRef
	if c.Kind == s.Kind {
		args = append(args, sdkType(m.IdType))
		if !s.Erased {
			for _, operation := range s.Operations {
				args = append(args, TypeRef{Prefix: m.Prefix, Variant: c.Variant, Name: operation + "Operation"})
			}
		}
		if s.StepTypes != nil {
			args = append(args, s.StepTypes(variant)...)
		}
	}
	cases = withAlias(cases, c.Variant, TypeAlias{Name: c.Kind + "Case", Framework: "intTest" + c.Kind + "Case", Args: args})
	if len(c.Steps) == 0 {
		return cases, steps
	}
	steps = withAlias(steps, c.Variant, TypeAlias{Name: c.Kind + "Steps", Framework: "intTest" + c.Kind + "Steps", Args: s.stepsTypes(variant)})
	for _, step := range c.Steps {
		steps = withAlias(steps, c.Variant, TypeAlias{Name: step.Name + "Step", Framework: "intTestStep", Args: []TypeRef{sdkPointer(step.SdkRequest), assertPointer(variant)}})
	}
	return cases, steps
}

// operationTypes are the aliases of the operations: CREATE, the helper, and ALTER of each variant, then the other operations
// of the object.
func operationTypes(m Model) []TypeBlock {
	blocks := newTypeBlocks(m)
	id := sdkType(m.IdType)
	for _, variant := range m.Variants {
		blocks = withAlias(blocks, variant.Name, TypeAlias{Name: "CreateOperation", Framework: "intTestCreate", Args: []TypeRef{sdkPointer(variant.CreateRequest)}})
		blocks = withAlias(blocks, variant.Name, TypeAlias{Name: "HelperOperation", Framework: "intTestHelper", Args: []TypeRef{id, sdkPointer(variant.CreateRequest), sdkPointer(m.Name)}})
		if variant.Alter != nil {
			blocks = withAlias(blocks, variant.Name, TypeAlias{Name: "AlterOperation", Framework: "intTestAlter", Args: []TypeRef{id, sdkPointer(variant.AlterRequest), sdkType(variant.Alter.SetRequest), sdkType(variant.Alter.UnsetRequest)}})
		}
	}
	o := m.Operations
	if o.DropRequest != "" {
		blocks = withAlias(blocks, "", TypeAlias{Name: "DropOperation", Framework: "intTestDrop", Args: []TypeRef{id, sdkPointer(o.DropRequest)}})
	}
	if o.Show != nil {
		blocks = withAlias(blocks, "", TypeAlias{Name: "ShowOperation", Framework: "intTestShow", Args: []TypeRef{id, sdkPointer(o.Show.Request), sdkType(m.Name), sdkPointer(m.Name)}})
	}
	if o.Describe != nil {
		blocks = withAlias(blocks, "", TypeAlias{Name: "DescribeOperation", Framework: "intTestDescribe", Args: []TypeRef{id, *o.Describe}})
	}
	return nonEmpty(blocks)
}

// sdkType is a type of the sdk package, and sdkPointer a pointer to it.
func sdkType(name string) TypeRef {
	return TypeRef{Package: "sdk", Name: name}
}

func sdkPointer(name string) TypeRef {
	return TypeRef{Package: "sdk", Name: name, Pointer: true}
}

// assertPointer is the SHOW assertion of the variant, such as *objectassert.WarehouseAdaptiveAssert.
func assertPointer(variant Variant) TypeRef {
	return TypeRef{Package: "objectassert", Name: variant.ShowAssert + "Assert", Pointer: true}
}
