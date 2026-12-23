package gen

import (
	"fmt"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// AssertionsFromSsotObject builds the assertion model for one object: the identifier, the attributes, the computed
// attributes, the parameters when the object generates them, and fully_qualified_name, ordered by name.
func AssertionsFromSsotObject(obj ssot.Object) ResourceAssertionsModel {
	classify := func(attr ssot.Attribute) ssot.ClassifiedField { return ssot.ClassifyAttribute(obj, attr) }
	fields := slices.Concat(
		ssot.IdentityFields(obj),
		collections.Map(obj.ResourceAttributes(), classify),
		collections.Map(obj.ComputedAttributes, classify),
		collections.Map(defs.ParameterAttributes(obj), func(parameter ssot.ParameterDef) ssot.ClassifiedField {
			return ssot.ClassifyParameter(parameter.FieldName(), parameter.Kind)
		}),
		[]ssot.ClassifiedField{{Name: resources.FullyQualifiedNameAttributeName, Storage: ssot.AttrString}},
	)
	model := ResourceAssertionsModel{
		Name: obj.Name,
		Attributes: genhelpers.OrderByNameWithPreferredFront(collections.Map(fields, assertionAttributeFromField), func(attr ResourceAttributeAssertionModel) string {
			return attr.Name
		}),
	}
	if !ssot.ObjectGenerators(obj.Generators...).ResourceAssert.SkipExclusiveArms {
		model.ExclusiveArms = exclusiveArmsFromSsotObject(obj)
	}
	return model
}

func assertionAttributeFromField(field ssot.ClassifiedField) ResourceAttributeAssertionModel {
	return assertionAttributeFromSchema(field.Name, genhelpers.SchemaAttribute{
		Name:             field.Name,
		AttributeType:    schemaType(field.Storage),
		AttributeSubType: schemaType(field.Elem),
		Required:         field.Required,
	}, field.SdkType, field.SdkKind)
}

func schemaType(storage ssot.AttributeType) schema.ValueType {
	switch storage {
	case ssot.AttrBool:
		return schema.TypeBool
	case ssot.AttrInt:
		return schema.TypeInt
	case ssot.AttrString:
		return schema.TypeString
	case ssot.AttrList:
		return schema.TypeList
	case ssot.AttrSet:
		return schema.TypeSet
	case "":
		return schema.TypeInvalid
	default:
		panic(fmt.Sprintf("unsupported storage %q", storage))
	}
}

func assertionAttributeFromSchema(name string, attr genhelpers.SchemaAttribute, sdkType, sdkKind string) ResourceAttributeAssertionModel {
	expectedType, assertionCreator := getExpectedTypeAndAssertionCreator(attr)
	var subType string
	if attr.AttributeSubType != schema.TypeInvalid {
		subType = genhelpers.ResourceSchemaTypeToString(attr.AttributeSubType)
	}
	return ResourceAttributeAssertionModel{
		Name:                         name,
		IsCollection:                 attr.AttributeType == schema.TypeList || attr.AttributeType == schema.TypeSet,
		IsRequired:                   attr.Required,
		Type:                         genhelpers.ResourceSchemaTypeToString(attr.AttributeType),
		SubType:                      subType,
		ExpectedType:                 expectedType,
		AssertionCreator:             assertionCreator,
		ShouldGenerateTypedAssertion: assertionCreator != "",
		SdkValueType:                 genhelpers.SdkValueType{SdkType: sdkType, SdkKind: sdkKind},
	}
}
