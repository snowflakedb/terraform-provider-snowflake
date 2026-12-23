package ssot

import (
	"fmt"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
)

// ExclusiveArm is a field that is an arm of one or more exclusive groups, classified the way a test generator reads it.
type ExclusiveArm struct {
	// Parents are the blocks that enclose the arm, outermost first. They are empty for an attribute of the object.
	Parents   []Attribute
	Attribute Attribute
	Field     ClassifiedField
	// Others are the other arms of the groups the arm is in.
	Others []ClassifiedField
}

// ExclusiveArms are the arms of ExclusiveGroups. An arm in more than one group is one arm, and its Others are the arms of all of them.
func (obj Object) ExclusiveArms() []ExclusiveArm {
	var arms []ExclusiveArm
	for _, group := range obj.ExclusiveGroups() {
		for _, attr := range group.Arms {
			others := collections.Map(
				collections.Filter(group.Arms, func(other Attribute) bool { return other.Name != attr.Name }),
				func(other Attribute) ClassifiedField { return ClassifyAttribute(obj, other) },
			)
			i := slices.IndexFunc(arms, func(known ExclusiveArm) bool {
				return known.Attribute.Name == attr.Name && sameParents(known.Parents, group.Parents)
			})
			if i < 0 {
				arms = append(arms, ExclusiveArm{Parents: group.Parents, Attribute: attr, Field: ClassifyAttribute(obj, attr), Others: others})
				continue
			}
			for _, other := range others {
				if !slices.ContainsFunc(arms[i].Others, func(known ClassifiedField) bool { return known.Name == other.Name }) {
					arms[i].Others = append(arms[i].Others, other)
				}
			}
		}
	}
	return arms
}

func sameParents(a, b []Attribute) bool {
	return slices.EqualFunc(a, b, func(x, y Attribute) bool { return x.Name == y.Name })
}

// Fields are the fields that choose the arm: the fields of a block, required ones first, or else the arm itself.
func (a ExclusiveArm) Fields() []ClassifiedField {
	if !a.Attribute.IsSingleBlock() {
		return []ClassifiedField{a.Field}
	}
	return slices.Concat(
		collections.Filter(a.Field.Children, func(field ClassifiedField) bool { return field.Required }),
		collections.Filter(a.Field.Children, func(field ClassifiedField) bool { return !field.Required }),
	)
}

// ExclusiveArmHelper is the helper that a test generator emits for an arm, such as a setter or an assertion. P is the
// generator's model of a field of the arm, and the generator adds around it what is its own.
type ExclusiveArmHelper[P any] struct {
	Arm ExclusiveArm
	// Name is the name of the arm.
	Name string
	// ParentName is the block that holds the arm. It is empty for an arm that is an attribute of the object.
	ParentName string
	// Block is an arm that is a block of its own, and Params are its fields. Otherwise the only param is the value of the arm.
	Block  bool
	Params []P
}

// Target is the attribute of the object that holds the arm.
func (h ExclusiveArmHelper[P]) Target() string {
	if h.ParentName != "" {
		return h.ParentName
	}
	return h.Name
}

// Standalone is an arm that is a scalar attribute of the object, which has its own setter and assertion already.
func (h ExclusiveArmHelper[P]) Standalone() bool {
	return h.ParentName == "" && !h.Block
}

// ExclusiveArmHelpers are the helpers of the arms that are in a block or are a block of their own. A group nested deeper than one
// block is not supported.
func ExclusiveArmHelpers[P any](obj Object, param func(arm ExclusiveArm, field ClassifiedField) P) []ExclusiveArmHelper[P] {
	return exclusiveArmHelpers(obj, false, param)
}

// StandaloneExclusiveArmHelpers are the helpers of the arms that are scalar attributes of the object, which only a generator that
// asserts the other arms of the group needs.
func StandaloneExclusiveArmHelpers[P any](obj Object, param func(arm ExclusiveArm, field ClassifiedField) P) []ExclusiveArmHelper[P] {
	return exclusiveArmHelpers(obj, true, param)
}

func exclusiveArmHelpers[P any](obj Object, standalone bool, param func(arm ExclusiveArm, field ClassifiedField) P) []ExclusiveArmHelper[P] {
	var helpers []ExclusiveArmHelper[P]
	for _, arm := range obj.ExclusiveArms() {
		if len(arm.Parents) > 1 {
			panic(fmt.Sprintf("object %q: exclusive group in block %q is nested deeper than one block", obj.Name, arm.Parents[1].Name))
		}
		helper := ExclusiveArmHelper[P]{Arm: arm, Name: arm.Attribute.Name, Block: arm.Attribute.IsSingleBlock()}
		if len(arm.Parents) == 1 {
			helper.ParentName = arm.Parents[0].Name
		}
		if helper.Standalone() != standalone {
			continue
		}
		helper.Params = collections.Map(arm.Fields(), func(field ClassifiedField) P { return param(arm, field) })
		helpers = append(helpers, helper)
	}
	return helpers
}
