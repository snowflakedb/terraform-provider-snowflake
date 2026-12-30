package gen

import (
	"log"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ResourceConfigBuilderModel struct {
	Name       string
	Attributes []ResourceConfigBuilderAttributeModel
	// ExclusiveArms are the setters of the arms of the exclusive groups of an ssot object.
	ExclusiveArms []ExclusiveArmModel

	*genhelpers.PreambleModel
}

type ResourceConfigBuilderAttributeModel struct {
	Name           string
	JsonName       string
	AttributeType  string
	Required       bool
	VariableMethod string
	MethodImport   string
	OriginalType   schema.ValueType
	// StringElem is a list or set of plain strings, which gets a variadic setter.
	StringElem bool
	genhelpers.SdkValueType
}

// ParamName is the name of the argument that sets the attribute in a generated method.
func (a ResourceConfigBuilderAttributeModel) ParamName() string {
	return genhelpers.FirstLetterLowercase(genhelpers.SnakeCaseToCamel(a.Name))
}

// IsList reports a list attribute. Its SdkType is the type of one element.
func (a ResourceConfigBuilderAttributeModel) IsList() bool { return a.OriginalType == schema.TypeList }

// IsSet reports a set attribute. Its SdkType is the type of one element.
func (a ResourceConfigBuilderAttributeModel) IsSet() bool { return a.OriginalType == schema.TypeSet }

// TypedConstructorArg reports a required attribute whose constructor argument takes the SDK type: an enum, or a list or set of identifiers.
// A scalar identifier stays a string, because the identity fields already cover the identifiers of the object itself.
func (a ResourceConfigBuilderAttributeModel) TypedConstructorArg() bool {
	switch a.SdkKind {
	case "enum":
		return a.SdkType != ""
	case "identifier", "storage_location":
		return a.SdkType != "" && (a.IsList() || a.IsSet())
	default:
		return false
	}
}

// useMultilineVariable makes the builder wrap the string as a multiline HCL value.
func (a *ResourceConfigBuilderAttributeModel) useMultilineVariable() {
	a.VariableMethod, a.MethodImport = "MultilineWrapperVariable", "config"
}

var excludedAttributeNames = []string{
	resources.ShowOutputAttributeName,
	resources.ParametersAttributeName,
	resources.DescribeOutputAttributeName,
	resources.ShowKeysOutputAttributeName,
}

func (m ResourceConfigBuilderModel) ObjectName() string { return m.Name }

// ModelFromResourceSchemaDetails builds the model of a resource schema without SDK types. The data sources and the provider use it.
func ModelFromResourceSchemaDetails(resourceSchemaDetails genhelpers.ResourceSchemaDetails, preamble *genhelpers.PreambleModel, logger *log.Logger) ResourceConfigBuilderModel {
	return modelFromResourceSchemaDetails(resourceSchemaDetails, nil, preamble, logger)
}

// modelFromResourceSchemaDetails also types the attributes that have an SDK type hint. A resource generated from ssot gets the types from its definition instead.
func modelFromResourceSchemaDetails(resourceSchemaDetails genhelpers.ResourceSchemaDetails, hints genhelpers.SdkTypeHints, preamble *genhelpers.PreambleModel, logger *log.Logger) ResourceConfigBuilderModel {
	attributes := make([]ResourceConfigBuilderAttributeModel, 0)
	for _, attr := range resourceSchemaDetails.Attributes {
		if slices.Contains(excludedAttributeNames, attr.Name) {
			continue
		}
		jsonName := attr.Name
		name := genhelpers.SanitizeAttributeName(attr.Name)

		if v, ok := multilineAttributesOverrides[resourceSchemaDetails.Name]; ok && slices.Contains(v, attr.Name) && attr.AttributeType == schema.TypeString {
			attributes = append(attributes, ResourceConfigBuilderAttributeModel{
				Name:           name,
				JsonName:       jsonName,
				AttributeType:  "string",
				Required:       attr.Required,
				VariableMethod: "MultilineWrapperVariable",
				MethodImport:   "config",
				OriginalType:   attr.AttributeType,
			})
			continue
		}

		// TODO [SNOW-1501905]: support the rest of attribute types
		var attributeType string
		var variableMethod string
		switch attr.AttributeType {
		case schema.TypeBool:
			attributeType = "bool"
			variableMethod = "BoolVariable"
		case schema.TypeInt:
			attributeType = "int"
			variableMethod = "IntegerVariable"
		case schema.TypeFloat:
			attributeType = "float"
			variableMethod = "FloatVariable"
		case schema.TypeString:
			attributeType = "string"
			variableMethod = "StringVariable"
		case schema.TypeList, schema.TypeSet:
			// We only run it for the required attributes because the `With` methods are not yet generated; we don't need to set the `variableMethod`.
			// For now, the `With` method for complex object will still need to be added to _ext file.
			if attr.Required {
				attributeType = handleAttributeTypeForListsAndSets(attr, resourceSchemaDetails.Name, logger)
			}
		}

		attributes = append(attributes, ResourceConfigBuilderAttributeModel{
			Name:           name,
			JsonName:       jsonName,
			AttributeType:  attributeType,
			Required:       attr.Required,
			VariableMethod: variableMethod,
			MethodImport:   "tfconfig",
			OriginalType:   attr.AttributeType,
			SdkValueType:   hints.For(resourceSchemaDetails.Name, attr.Name),
		})
	}

	return ResourceConfigBuilderModel{
		Name:          resourceSchemaDetails.ObjectName(),
		Attributes:    attributes,
		PreambleModel: preamble,
	}
}

// handleAttributeTypeForListsAndSets handles model preparation for list and set attributes.
// For simple types it's handled seamlessly.
// For complex types, we need to define override in complexListAttributesOverrides.
// Also, we need to import package (usually sdk) containing the type representing the given object.
func handleAttributeTypeForListsAndSets(attr genhelpers.SchemaAttribute, resourceName string, logger *log.Logger) string {
	var attributeType string
	switch attr.AttributeSubType {
	case schema.TypeBool:
		attributeType = "[]bool"
	case schema.TypeInt:
		attributeType = "[]int"
	case schema.TypeFloat:
		attributeType = "[]float"
	case schema.TypeString:
		attributeType = handleListTypeOverrides(resourceName, attr.Name, logger)
		if attributeType == "" {
			attributeType = "[]string"
		}
	case schema.TypeMap:
		attributeType = handleListTypeOverrides(resourceName, attr.Name, logger)
	default:
		logger.Printf("[WARN] Attribute's %s sub type could not be determined", attr.Name)
	}
	return attributeType
}

// TODO [SNOW-1501905]: handle attribute overriding in one place
func handleListTypeOverrides(resourceName string, attrName string, logger *log.Logger) string {
	var attributeType string
	if v, ok := complexListAttributesOverrides[resourceName]; ok {
		if t, ok := v[attrName]; ok {
			attributeType = "[]" + t
		} else {
			logger.Printf("[WARN] No complex list attribute override found for resource's %s attribute %s", resourceName, attrName)
		}
	} else {
		logger.Printf("[WARN] No complex list attribute overrides found for resource %s", resourceName)
	}
	return attributeType
}
