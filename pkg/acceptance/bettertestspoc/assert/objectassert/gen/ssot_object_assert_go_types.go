package gen

import (
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// columnGoType is the Go type, with the sdk package prefix, and the underlying kind of the field that the SDK struct holds
// for the column. It is the type of Field, except where the SDK generator stores the column in another way: a SHOW
// plain-only column has its plain kind, a column with a paired kind has that kind, and a list or set
// of enums in the DESCRIBE details is a slice of the enum.
func columnGoType(obj ssot.Object, c ssot.Column) (concrete, underlying string) {
	sdk := ssot.ObjectGenerators(obj.Generators...).Sdk
	if c.Kind == ssot.ShowOutput {
		for _, plain := range sdk.ShowPlainOnlyFields {
			if plain.Column == c.Attr {
				return goTypeKinds(plain.Kind)
			}
		}
	}
	if c.Attr.PairedPlainKind != "" {
		// The SDK struct holds the override, while the database column stays a string.
		return goTypeKinds(c.Attr.PairedPlainKind)
	}
	if c.Kind == ssot.DescribeOutput && sdk.DescribeDetails && c.Attr.IsEnumCollection() && c.Attr.Elem.ColumnEnum() != nil {
		concrete, underlying = "[]sdk."+c.Attr.Elem.ColumnEnum().Name, "slice"
		if c.Attr.IsOptionalColumn() {
			return "*" + concrete, "*" + underlying
		}
		return concrete, underlying
	}
	field := c.Field(obj)
	return field.ConcreteType, field.UnderlyingType
}

// nestedGoType is the Go type of a column whose value is a nested struct: the details struct of an object column, or a
// slice of the element details struct of a list or set column. Any other column panics.
func nestedGoType(obj ssot.Object, c ssot.Column) string {
	switch c.Attr.Type {
	case ssot.AttrObject:
		return c.Field(obj).ConcreteType
	case ssot.AttrList, ssot.AttrSet:
		return "[]sdk." + ssot.NestedDetailsElem(obj, c.Attr)
	default:
		panic(fmt.Sprintf("object %q: column %q is not a list, set, or object, so it has no nested struct", obj.Name, c.Attr.Name))
	}
}

// goTypeKinds is a Go type with the sdk prefix and its underlying kind, such as []sdk.X and slice. A type written without a
// package, such as an SDK kind, gets the sdk prefix. A pointer keeps its star on both.
func goTypeKinds(goType string) (concrete, underlying string) {
	pointer := ""
	if rest, ok := strings.CutPrefix(goType, "*"); ok {
		pointer = "*"
		goType = rest
	}
	if elem, ok := strings.CutPrefix(goType, "[]"); ok {
		elemConcrete, _ := goTypeKinds(elem)
		return pointer + "[]" + strings.TrimPrefix(elemConcrete, "*"), pointer + "slice"
	}
	switch goType {
	case "string", "int", "bool", "float64", "byte", "any":
		return pointer + goType, pointer + goType
	case "time.Time":
		return pointer + "time.Time", pointer + "struct"
	default:
		if strings.Contains(goType, ".") {
			return pointer + goType, pointer + "struct"
		}
		return pointer + "sdk." + goType, pointer + "struct"
	}
}
