package gen

import (
	"fmt"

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
}

type ExclusiveArmParamAssertionModel struct {
	ResourceAttributeAssertionModel
	// Path is the path of the field in the state.
	Path string
}

func exclusiveArmsFromSsotObject(obj ssot.Object) []ExclusiveArmAssertionModel {
	helpers := ssot.ExclusiveArmHelpers(obj, func(arm ssot.ExclusiveArm, field ssot.ClassifiedField) ExclusiveArmParamAssertionModel {
		path := armPath(arm)
		if arm.Attribute.IsSingleBlock() {
			path += ".0." + field.Name
		}
		return ExclusiveArmParamAssertionModel{ResourceAttributeAssertionModel: armParam(obj, arm.Attribute, field), Path: path}
	})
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
	if !param.ShouldGenerateTypedAssertion || field.SdkKind == "bool" {
		panic(fmt.Sprintf("object %q: exclusive arm %q field %q is not supported by the resource assertions", obj.Name, arm.Name, field.Name))
	}
	return param
}

// otherArmCheck is the empty state of an arm that is not chosen. A block or a collection has no elements, and a scalar has its zero value.
func otherArmCheck(obj ssot.Object, arm ssot.Attribute, prefix string, other ssot.ClassifiedField) ExclusiveArmCheckModel {
	path := prefix + other.Name
	switch {
	case other.Storage == ssot.AttrList || other.Storage == ssot.AttrSet:
		return ExclusiveArmCheckModel{Path: path + ".#", Value: "0"}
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
