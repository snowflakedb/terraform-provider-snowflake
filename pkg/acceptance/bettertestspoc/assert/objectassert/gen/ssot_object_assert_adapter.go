package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// SnowflakeObjectAssertionsFromSsot builds the SHOW or DESCRIBE object assertion model for one object.
// Columns become genhelpers.Field values, then ModelFromSdkObjectDetails, the same mapper the reflected path uses.
func SnowflakeObjectAssertionsFromSsot(obj ssot.Object, kind ssot.OutputKind) SnowflakeObjectAssertionsModel {
	return ModelFromSdkObjectDetails(objectAssertionDetailsFromSsot(obj, kind), nil, nil)
}

// objectAssertOutput is the object assertion options of one output.
type objectAssertOutput struct {
	skip                 []*ssot.Attribute
	nested               []ssot.ObjectAssertNestedField
	noIdentifiableObject bool
	fromObjectIDExpr     string
}

func objectAssertOutputOf(g ssot.ObjectAssertGenerator, kind ssot.OutputKind) objectAssertOutput {
	if kind == ssot.DescribeOutput {
		return objectAssertOutput{g.DescribeSkipFields, g.DescribeNestedFields, g.NoIdentifiableObject, g.DescribeFromObjectIDExpr}
	}
	return objectAssertOutput{g.ShowSkipFields, g.ShowNestedFields, g.ShowNoIdentifiableObject, g.ShowFromObjectIDExpr}
}

func objectAssertionDetailsFromSsot(obj ssot.Object, kind ssot.OutputKind) genhelpers.SdkObjectDetails {
	g := ssot.ObjectGenerators(obj.Generators...)
	out := objectAssertOutputOf(g.ObjectAssert, kind)
	fields := collections.Map(obj.OutputColumns(kind), func(col ssot.Column) genhelpers.Field {
		field := col.Field(obj)
		field.ConcreteType, field.UnderlyingType = columnGoType(obj, col)
		if nested, ok := findNestedField(out.nested, col.Attr); ok {
			// ObjectAssertNestedGoType replaces the default nested struct.
			goType := nested.GoType
			if goType == "" {
				goType = nestedGoType(obj, col)
			}
			field.ConcreteType, field.UnderlyingType = goTypeKinds(goType)
		}
		return field
	})
	details := genhelpers.SdkObjectDetails{
		IdType:               "sdk." + obj.IdType,
		IsDataSourceOutput:   kind == ssot.DescribeOutput,
		NoIdentifiableObject: out.noIdentifiableObject,
		FromObjectIDExpr:     out.fromObjectIDExpr,
		SkipFields:           ssot.ColumnFieldNames(out.skip),
		NestedAssertFields:   ssot.ColumnFieldNames(collections.Map(out.nested, func(n ssot.ObjectAssertNestedField) *ssot.Attribute { return n.Attr })),
		StructDetails:        genhelpers.StructDetails{Name: obj.OutputStruct(kind), Fields: fields},
	}
	if kind == ssot.DescribeOutput {
		if fetch, ok := obj.DescribeFetch(); ok {
			details.DescribeOverride = &genhelpers.DescribeOverrideDef{ClientName: fetch.ClientName, MethodName: fetch.Method}
		}
		return details
	}
	details.NoShowById = g.ObjectAssert.NoShowById
	details.ObjectTypeName = g.ObjectAssert.ShowObjectTypeName
	if parent := g.ObjectAssert.ShowByParentId; parent != nil {
		details.ShowByParentId = &genhelpers.ShowByParentIdDef{
			ParentIdType:   parent.ParentIdType,
			ClientName:     parent.ClientName,
			ShowMethodName: parent.ShowMethodName,
		}
	}
	if fromBase, ok := obj.ShowFromBase(); ok {
		details.ShowProjection = &genhelpers.ShowProjectionDef{ClientName: fromBase.ClientName, Method: fromBase.Method}
		if details.ObjectTypeName == "" {
			details.ObjectTypeName = fromBase.ClientName
		}
	}
	return details
}

func findNestedField(nested []ssot.ObjectAssertNestedField, attr *ssot.Attribute) (ssot.ObjectAssertNestedField, bool) {
	found, err := collections.FindFirst(nested, func(n ssot.ObjectAssertNestedField) bool { return n.Attr == attr })
	if err != nil {
		return ssot.ObjectAssertNestedField{}, false
	}
	return *found, true
}
