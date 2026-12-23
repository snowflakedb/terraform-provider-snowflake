package gen

import (
	"fmt"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ExclusiveArmAssertionModel is the assertion that one arm of an exclusive group is the chosen one: the arm holds the expected
// values, and the other arms are empty.
type ExclusiveArmAssertionModel struct {
	ssot.ExclusiveArmHelper[ExclusiveArmParamAssertionModel]
	// Checks are the values that do not depend on the expected ones: the arm is present, and the other arms are empty.
	Checks []ExclusiveArmCheckModel
}

type ExclusiveArmCheckModel struct {
	Path  string
	Value string
	// Empty accepts an absent value as well as an empty one, because a resource keeps either for an unset top-level attribute.
	Empty bool
}

type ExclusiveArmParamAssertionModel struct {
	ResourceAttributeAssertionModel
	// Path is the path of the field in the state.
	Path        string
	unsupported bool
}

func exclusiveArmsFromSsotObject(obj ssot.Object) []ExclusiveArmAssertionModel {
	param := func(arm ssot.ExclusiveArm, field ssot.ClassifiedField) ExclusiveArmParamAssertionModel {
		path := armPath(arm)
		if arm.Attribute.IsSingleBlock() {
			path += ".0." + field.Name
		}
		return ExclusiveArmParamAssertionModel{ResourceAttributeAssertionModel: armParam(obj, arm.Attribute, field), Path: path}
	}
	// A scalar attribute of the object has no strict assertion when it cannot be asserted by value, or when another arm is a number or a bool,
	// because the state of an unset one is its default and not an empty value. It keeps the assertions it has.
	standalone := ssot.StandaloneExclusiveArmHelpers(obj, func(arm ssot.ExclusiveArm, field ssot.ClassifiedField) ExclusiveArmParamAssertionModel {
		if !armParamSupported(assertionAttributeFromField(field), field) {
			return ExclusiveArmParamAssertionModel{unsupported: true}
		}
		return param(arm, field)
	})
	standalone = collections.Filter(standalone, func(helper ssot.ExclusiveArmHelper[ExclusiveArmParamAssertionModel]) bool {
		return !slices.ContainsFunc(helper.Params, func(p ExclusiveArmParamAssertionModel) bool { return p.unsupported }) &&
			!slices.ContainsFunc(helper.Arm.Others, func(other ssot.ClassifiedField) bool {
				return other.Storage == ssot.AttrInt || other.Storage == ssot.AttrBool
			})
	})
	helpers := append(ssot.ExclusiveArmHelpers(obj, param), standalone...)
	return collections.Map(helpers, func(helper ssot.ExclusiveArmHelper[ExclusiveArmParamAssertionModel]) ExclusiveArmAssertionModel {
		return ExclusiveArmAssertionModel{ExclusiveArmHelper: helper, Checks: armChecks(obj, helper.Arm)}
	})
}

// armPath is the path of the arm in the state, without the index of the block it is.
func armPath(arm ssot.ExclusiveArm) string {
	if len(arm.Parents) == 1 {
		return arm.Parents[0].Name + ".0." + arm.Attribute.Name
	}
	return arm.Attribute.Name
}

func armChecks(obj ssot.Object, arm ssot.ExclusiveArm) []ExclusiveArmCheckModel {
	var checks []ExclusiveArmCheckModel
	prefix := ""
	if len(arm.Parents) == 1 {
		prefix = arm.Parents[0].Name + ".0."
		checks = append(checks, ExclusiveArmCheckModel{Path: arm.Parents[0].Name + ".#", Value: "1"})
	}
	if arm.Attribute.IsSingleBlock() {
		checks = append(checks, ExclusiveArmCheckModel{Path: armPath(arm) + ".#", Value: "1"})
	}
	for _, other := range arm.Others {
		checks = append(checks, otherArmCheck(obj, arm.Attribute, prefix, other))
	}
	return checks
}

func armParam(obj ssot.Object, arm ssot.Attribute, field ssot.ClassifiedField) ResourceAttributeAssertionModel {
	param := assertionAttributeFromField(field)
	if !armParamSupported(param, field) {
		panic(fmt.Sprintf("object %q: exclusive arm %q field %q is not supported by the resource assertions", obj.Name, arm.Name, field.Name))
	}
	return param
}

func armParamSupported(param ResourceAttributeAssertionModel, field ssot.ClassifiedField) bool {
	return param.ShouldGenerateTypedAssertion && field.SdkKind != "bool"
}

// otherArmCheck is the empty state of an arm that is not chosen. A block or a collection has no elements. A scalar of the object is
// absent or empty, and a scalar in a block has its zero value.
func otherArmCheck(obj ssot.Object, arm ssot.Attribute, prefix string, other ssot.ClassifiedField) ExclusiveArmCheckModel {
	path := prefix + other.Name
	switch {
	case other.Storage == ssot.AttrList || other.Storage == ssot.AttrSet:
		return ExclusiveArmCheckModel{Path: path + ".#", Value: "0"}
	case prefix == "" && other.Storage == ssot.AttrString:
		return ExclusiveArmCheckModel{Path: path, Empty: true}
	case other.IntDefault || other.SdkKind == "bool":
		panic(fmt.Sprintf("object %q: exclusive arm %q has the other arm %q, whose empty state is not a zero value", obj.Name, arm.Name, other.Name))
	case other.Storage == ssot.AttrInt:
		return ExclusiveArmCheckModel{Path: path, Value: "0"}
	case other.Storage == ssot.AttrBool:
		return ExclusiveArmCheckModel{Path: path, Value: "false"}
	default:
		return ExclusiveArmCheckModel{Path: path, Value: ""}
	}
}
