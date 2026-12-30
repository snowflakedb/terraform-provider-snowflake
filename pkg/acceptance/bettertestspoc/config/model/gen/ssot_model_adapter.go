package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ModelFromSsotObject builds the model-builder input for one opted-in object.
// Field types come from the ssot attribute. Parameter fields come from the parameter catalog when the object generates them.
func ModelFromSsotObject(obj ssot.Object) ResourceConfigBuilderModel {
	g := ssot.ObjectGenerators(obj.Generators...)
	attrs := identityModelAttributes(obj)
	// A fixed attribute is computed, so the configuration cannot set it.
	settable := collections.Filter(obj.ResourceAttributes(), func(attr ssot.Attribute) bool { return !attr.IsFixed() })
	attrs = append(attrs, collections.Map(settable, func(attr ssot.Attribute) ResourceConfigBuilderAttributeModel {
		field := modelAttributeFromField(ssot.ClassifyAttribute(obj, attr), g.Model.RequestTypeOverrides[attr.Name])
		field.StringElem = field.StringElem && !g.Model.SkipStringCollectionSetters
		if modelAttributeListed(g.Model.Multiline, attr.Name) {
			if attr.Type != ssot.AttrString {
				panic("multiline model attribute must be a string")
			}
			field.useMultilineVariable()
		}
		return field
	})...)
	attrs = append(attrs, collections.Map(defs.ParameterAttributes(obj), func(parameter ssot.ParameterDef) ResourceConfigBuilderAttributeModel {
		return modelAttributeFromField(ssot.ClassifyParameter(parameter.FieldName(), parameter.Kind), "")
	})...)
	model := ResourceConfigBuilderModel{
		Name: obj.Name,
		Attributes: genhelpers.OrderByNameWithPreferredFront(attrs, func(attr ResourceConfigBuilderAttributeModel) string {
			return attr.Name
		}),
	}
	if !g.Model.SkipExclusiveArms {
		model.ExclusiveArms = exclusiveArmsFromSsotObject(obj, g.Model)
	}
	return model
}

func modelAttributeListed(listed []*ssot.Attribute, name string) bool {
	for _, attr := range listed {
		if attr != nil && attr.Name == name {
			return true
		}
	}
	return false
}

func identityModelAttributes(obj ssot.Object) []ResourceConfigBuilderAttributeModel {
	return collections.Map(ssot.IdentityFields(obj), func(field ssot.ClassifiedField) ResourceConfigBuilderAttributeModel {
		return modelAttributeFromField(field, "")
	})
}

// modelAttributeFromField builds one model attribute from a classified field. requestTypeOverride
// is the ModelRequestType value for this field's Name, or "" when none was configured; it only
// applies to a Required AttrList/AttrSet field with no Elem (a nested block with no mechanical type).
func modelAttributeFromField(field ssot.ClassifiedField, requestTypeOverride string) ResourceConfigBuilderAttributeModel {
	switch field.Storage {
	case ssot.AttrBool:
		return typedAttribute(field.Name, "bool", "BoolVariable", schema.TypeBool, field.Required, field.SdkType, field.SdkKind)
	case ssot.AttrInt:
		return typedAttribute(field.Name, "int", "IntegerVariable", schema.TypeInt, field.Required, field.SdkType, field.SdkKind)
	case ssot.AttrString:
		return typedAttribute(field.Name, "string", "StringVariable", schema.TypeString, field.Required, field.SdkType, field.SdkKind)
	case ssot.AttrList:
		return collectionAttribute(field, requestTypeOverride, schema.TypeList)
	case ssot.AttrSet:
		return collectionAttribute(field, requestTypeOverride, schema.TypeSet)
	default:
		panic(fmt.Sprintf("attribute %q has unsupported storage %q", field.Name, field.Storage))
	}
}

func collectionAttribute(field ssot.ClassifiedField, requestTypeOverride string, original schema.ValueType) ResourceConfigBuilderAttributeModel {
	attr := typedAttribute(field.Name, requestTypeOverride, "", original, field.Required, field.SdkType, field.SdkKind)
	attr.StringElem = field.Elem == ssot.AttrString && field.SdkType == ""
	if attr.StringElem && field.Required && requestTypeOverride == "" {
		attr.AttributeType = "[]string"
	}
	return attr
}

func typedAttribute(name, attributeType, variableMethod string, original schema.ValueType, required bool, sdkType, sdkKind string) ResourceConfigBuilderAttributeModel {
	return ResourceConfigBuilderAttributeModel{
		Name:           genhelpers.SanitizeAttributeName(name),
		JsonName:       name,
		AttributeType:  attributeType,
		Required:       required,
		VariableMethod: variableMethod,
		MethodImport:   "tfconfig",
		OriginalType:   original,
		SdkValueType:   genhelpers.SdkValueType{SdkType: sdkType, SdkKind: sdkKind},
	}
}
