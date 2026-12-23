package gen

import (
	"log"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ResourceAssertionsModel struct {
	Name       string
	Attributes []ResourceAttributeAssertionModel
	// ExclusiveArms are the assertions of the arms of the exclusive groups of an ssot object that opts in with ssot.ResourceAssertExclusiveArms.
	ExclusiveArms []ExclusiveArmAssertionModel

	*genhelpers.PreambleModel
}

func (m ResourceAssertionsModel) ObjectName() string { return m.Name }

type ResourceAttributeAssertionModel struct {
	Name         string
	IsCollection bool
	IsRequired   bool

	Type    string
	SubType string

	ExpectedType                 string
	AssertionCreator             string
	ShouldGenerateTypedAssertion bool

	genhelpers.SdkValueType
}

// ParamName is the name of the argument that holds the expected value in a generated method.
func (a ResourceAttributeAssertionModel) ParamName() string {
	return genhelpers.FirstLetterLowercase(genhelpers.SnakeCaseToCamel(a.Name))
}

// ParamType is the type of the argument that holds the expected value. A collection is one slice argument.
func (a ResourceAttributeAssertionModel) ParamType() string {
	elem := strings.TrimPrefix(a.ExpectedType, "...")
	if a.SdkType != "" {
		elem = a.SdkType
	}
	if a.IsCollection {
		return "[]" + elem
	}
	return elem
}

var excludedAttributeNames = []string{
	resources.ShowOutputAttributeName,
	resources.ParametersAttributeName,
	resources.DescribeOutputAttributeName,
	resources.ShowKeysOutputAttributeName,
}

// ModelFromResourceSchemaDetails builds the model of a resource schema without SDK types.
func ModelFromResourceSchemaDetails(resourceSchemaDetails genhelpers.ResourceSchemaDetails, preamble *genhelpers.PreambleModel, logger *log.Logger) ResourceAssertionsModel {
	return modelFromResourceSchemaDetails(resourceSchemaDetails, nil, preamble, logger)
}

// modelFromResourceSchemaDetails also types the attributes that have an SDK type hint. A resource generated from ssot gets the types from its definition instead.
func modelFromResourceSchemaDetails(resourceSchemaDetails genhelpers.ResourceSchemaDetails, hints genhelpers.SdkTypeHints, preamble *genhelpers.PreambleModel, _ *log.Logger) ResourceAssertionsModel {
	attributes := make([]ResourceAttributeAssertionModel, 0)
	for _, attr := range resourceSchemaDetails.Attributes {
		if slices.Contains(excludedAttributeNames, attr.Name) || attr.WriteOnly {
			continue
		}

		expectedType, assertionCreator := getExpectedTypeAndAssertionCreator(attr)
		var subType string
		if attr.AttributeSubType != schema.TypeInvalid {
			subType = genhelpers.ResourceSchemaTypeToString(attr.AttributeSubType)
		}
		attributes = append(attributes, ResourceAttributeAssertionModel{
			Name:         attr.Name,
			IsCollection: attr.AttributeType == schema.TypeList || attr.AttributeType == schema.TypeSet,
			IsRequired:   attr.Required,

			Type:    genhelpers.ResourceSchemaTypeToString(attr.AttributeType),
			SubType: subType,

			ExpectedType:                 expectedType,
			AssertionCreator:             assertionCreator,
			ShouldGenerateTypedAssertion: assertionCreator != "",
			SdkValueType:                 hints.For(resourceSchemaDetails.Name, attr.Name),
		})
	}

	return ResourceAssertionsModel{
		Name:          resourceSchemaDetails.ObjectName(),
		Attributes:    attributes,
		PreambleModel: preamble,
	}
}

func getExpectedTypeAndAssertionCreator(attr genhelpers.SchemaAttribute) (expectedType string, assertionCreator string) {
	switch attr.AttributeType {
	case schema.TypeBool:
		expectedType = "bool"
		assertionCreator = "BoolValueSet"
	case schema.TypeInt:
		expectedType = "int"
		assertionCreator = "IntValueSet"
	case schema.TypeFloat:
		expectedType = "float64"
		assertionCreator = "FloatValueSet"
	case schema.TypeString:
		expectedType = "string"
		assertionCreator = "StringValueSet"
	case schema.TypeSet:
		expectedType, assertionCreator = getExpectedTypeAndAssertionCreatorForSet(attr)
	case schema.TypeList:
		expectedType, assertionCreator = getExpectedTypeAndAssertionCreatorForList(attr)
	case schema.TypeMap:
		// map type is not currently supported
	case schema.TypeInvalid:
	}
	return
}

func getExpectedTypeAndAssertionCreatorForSet(attr genhelpers.SchemaAttribute) (expectedType string, assertionCreator string) {
	switch attr.AttributeSubType {
	case schema.TypeBool:
		expectedType = "...bool"
		assertionCreator = "SetContainsExactlyBoolValues"
	case schema.TypeInt:
		expectedType = "...int"
		assertionCreator = "SetContainsExactlyIntValues"
	case schema.TypeFloat:
		expectedType = "...float64"
		assertionCreator = "SetContainsExactlyFloatValues"
	case schema.TypeString:
		expectedType = "...string"
		assertionCreator = "SetContainsExactlyStringValues"
	default:
		// other types are not currently supported
	}
	return
}

func getExpectedTypeAndAssertionCreatorForList(attr genhelpers.SchemaAttribute) (expectedType string, assertionCreator string) {
	switch attr.AttributeSubType {
	case schema.TypeBool:
		expectedType = "...bool"
		assertionCreator = "ListContainsExactlyBoolValuesInOrder"
	case schema.TypeInt:
		expectedType = "...int"
		assertionCreator = "ListContainsExactlyIntValuesInOrder"
	case schema.TypeFloat:
		expectedType = "...float64"
		assertionCreator = "ListContainsExactlyFloatValuesInOrder"
	case schema.TypeString:
		expectedType = "...string"
		assertionCreator = "ListContainsExactlyStringValuesInOrder"
	default:
		// other types are not currently supported
	}
	return
}
