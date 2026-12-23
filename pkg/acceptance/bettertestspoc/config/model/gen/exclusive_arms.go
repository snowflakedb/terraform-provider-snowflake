package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ExclusiveArmModel is the setter that selects one arm of an exclusive group, and so leaves the other arms unset.
type ExclusiveArmModel = ssot.ExclusiveArmHelper[ResourceConfigBuilderAttributeModel]

func exclusiveArmsFromSsotObject(obj ssot.Object, model ssot.ModelGenerator) []ExclusiveArmModel {
	arms := ssot.ExclusiveArmHelpers(obj, func(arm ssot.ExclusiveArm, field ssot.ClassifiedField) ResourceConfigBuilderAttributeModel {
		param := armParam(obj, arm.Attribute, field, model)
		// The value of a scalar arm is always set.
		param.Required = param.Required || !arm.Attribute.IsSingleBlock()
		return param
	})
	for _, arm := range arms {
		// A setter writes the whole block, so the arms must be all of it.
		if arm.ParentName != "" && len(arm.Arm.Parents[0].NestedFields()) != len(arm.Arm.Others)+1 {
			panic(fmt.Sprintf("object %q: block %q has fields besides the arms of its exclusive group", obj.Name, arm.ParentName))
		}
	}
	return arms
}

// armParam is a field of an arm as the setter takes it.
func armParam(obj ssot.Object, arm ssot.Attribute, field ssot.ClassifiedField, model ssot.ModelGenerator) ResourceConfigBuilderAttributeModel {
	param := modelAttributeFromField(field, "")
	unsupported := fmt.Sprintf("object %q: exclusive arm %q field %q is not supported by the model builder", obj.Name, arm.Name, field.Name)
	switch {
	case modelAttributeListed(model.VariableReference, field.Name):
		// A secret is not written in the configuration. The setter takes the name of the variable that holds it.
		param.Name += "_variable_name"
		param.AttributeType, param.VariableMethod, param.MethodImport = "string", "VariableReference", "config"
	case modelAttributeListed(model.Multiline, field.Name) && field.Storage == ssot.AttrString:
		param.useMultilineVariable()
	case field.Storage == ssot.AttrList || field.Storage == ssot.AttrSet:
		if field.Elem != ssot.AttrString {
			panic(unsupported)
		}
		if field.SdkType == "" {
			param.AttributeType = "[]string"
		}
	case field.SdkKind == "bool", field.SdkKind == "identifier" && !field.Required:
		panic(unsupported)
	}
	return param
}
