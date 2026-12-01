package gen

import (
	"fmt"
	"strings"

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
		field := objectAssertColumnField(obj, col)
		if nestedField, ok := findNestedField(out.nested, col.Attr); ok {
			field.ConcreteType, field.UnderlyingType = nestedFieldTypes(nestedFieldGoType(obj, nestedField))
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

// objectAssertColumnField is the SDK field an object assertion reads.
// A SHOW list or set of enums stays []string, as does a columnar DESCRIBE. SdkDescribeDetails stores
// that list as a slice of the enum. A SHOW plain-only column uses its plain kind, with the sdk prefix.
func objectAssertColumnField(obj ssot.Object, col ssot.Column) genhelpers.Field {
	field := col.Field(obj)
	isDescribe := col.Kind == ssot.DescribeOutput
	attr := col.Attr
	concrete, underlying, ok := objectAssertOverrideType(obj, attr, isDescribe)
	if !ok {
		return field
	}
	if isDescribe && attr.IsOptionalColumn() {
		concrete = "*" + concrete
		underlying = "*" + underlying
	}
	field.ConcreteType = concrete
	field.UnderlyingType = underlying
	return field
}

func objectAssertOverrideType(obj ssot.Object, attr *ssot.Attribute, isDescribe bool) (concrete, underlying string, ok bool) {
	g := ssot.ObjectGenerators(obj.Generators...)
	if isDescribe {
		if g.Sdk.DescribeDetails && attr.IsEnumCollection() && attr.Elem.ColumnEnum() != nil {
			return "[]sdk." + attr.Elem.ColumnEnum().Name, "slice", true
		}
		return "", "", false
	}
	for _, plain := range g.Sdk.ShowPlainOnlyFields {
		if plain.Column == attr {
			concrete, underlying = assertionTypesFromSdkKind(plain.Kind)
			return concrete, underlying, true
		}
	}
	return "", "", false
}

// assertionTypesFromSdkKind turns an SDK kind, written without the sdk package prefix, into the
// concrete type and underlying kind an object assertion uses.
func assertionTypesFromSdkKind(kind string) (concrete, underlying string) {
	pointer := ""
	if rest, ok := strings.CutPrefix(kind, "*"); ok {
		pointer = "*"
		kind = rest
	}
	if elem, ok := strings.CutPrefix(kind, "[]"); ok {
		elemConcrete, _ := assertionTypesFromSdkKind(elem)
		return pointer + "[]" + strings.TrimPrefix(elemConcrete, "*"), pointer + "slice"
	}
	switch kind {
	case "string", "int", "bool", "float64", "byte", "any":
		return pointer + kind, pointer + kind
	case "time.Time":
		return pointer + "time.Time", pointer + "struct"
	default:
		if strings.Contains(kind, ".") {
			return pointer + kind, pointer + "struct"
		}
		return pointer + "sdk." + kind, pointer + "struct"
	}
}

func findNestedField(nested []ssot.ObjectAssertNestedField, attr *ssot.Attribute) (ssot.ObjectAssertNestedField, bool) {
	found, err := collections.FindFirst(nested, func(n ssot.ObjectAssertNestedField) bool { return n.Attr == attr })
	if err != nil {
		return ssot.ObjectAssertNestedField{}, false
	}
	return *found, true
}

// nestedFieldGoType is the explicit GoType, or the default for a list, set, or object column.
func nestedFieldGoType(obj ssot.Object, nested ssot.ObjectAssertNestedField) string {
	if nested.GoType != "" {
		return nested.GoType
	}
	if nested.Attr.Type == ssot.AttrObject {
		return ssot.ColumnField(obj, *nested.Attr).ConcreteType
	}
	if nested.Attr.Type != ssot.AttrList && nested.Attr.Type != ssot.AttrSet {
		panic(fmt.Sprintf("object %q: nested column %q is not a list, set, or object, set ObjectAssertNestedGoType", obj.Name, nested.Attr.Name))
	}
	return "[]sdk." + ssot.NestedDetailsElem(obj, nested.Attr)
}

// nestedFieldTypes derives the underlying kind from the Go type of a nested-block field.
func nestedFieldTypes(goType string) (concrete, underlying string) {
	pointer := ""
	base := goType
	if rest, ok := strings.CutPrefix(base, "*"); ok {
		pointer, base = "*", rest
	}
	if strings.HasPrefix(base, "[]") {
		return goType, pointer + "slice"
	}
	return goType, pointer + "struct"
}
