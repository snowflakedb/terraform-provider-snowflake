package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ConfigFieldSet is one d.Set inside the generated SetConfigFields function.
// A list uses setListKeepingNull instead, so an unset list stays null in state.
type ConfigFieldSet struct {
	Name string
	Expr string
	List bool
	// Mapper turns an optional identifier into its string. The set clears the field when the identifier is nil.
	Mapper string
	// KeepNull writes an optional int so that an attribute that was never set stays null, see setOptionalIntKeepingNull.
	KeepNull bool
}

// configFieldSets is the SHOW values copied into state.
// A field is included when it is a resource attribute in ShowColumns, not in the
// set-state list, not CreateOnly, and not a nested block. Names follow Attributes order.
func configFieldSets(obj ssot.Object, m ResourceModel) []ConfigFieldSet {
	excluded := map[string]struct{}{}
	for _, name := range m.SetStateToValueFromConfigFields() {
		excluded[name] = struct{}{}
	}
	sets := make([]ConfigFieldSet, 0)
	for _, attr := range m.Attributes {
		col, ok := findColumn(m.ShowColumns, attr.Name)
		if !ok || attr.CreateOnly || len(attr.Children) > 0 || len(col.Attr.Children) > 0 {
			continue
		}
		if _, skip := excluded[attr.Name]; skip {
			continue
		}
		expr, mapper := configFieldCode(obj, col)
		// TODO [next PRs]: An attribute that is only in DESCRIBE and has no default is not read directly yet, its ext writes it.
		// Generate that read from the DESCRIBE column too, keyed on its OptionalInShow.
		keepNull := false
		if col.Attr.Type == ssot.AttrInt && col.Attr.OptionalInShow {
			if attr.Classified.IntDefault {
				expr = "optionalIntOutputMappingIntDefault(" + expr + ")"
			} else {
				keepNull = true
			}
		}
		sets = append(sets, ConfigFieldSet{Name: attr.Name, Expr: expr, List: attr.TfType == SchemaTypeList, Mapper: mapper, KeepNull: keepNull})
	}
	if len(sets) == 0 {
		return nil
	}
	return sets
}

// configFieldCode is the state expression of a SHOW column. An identifier is written as its name, and an optional one is
// cleared when nil.
func configFieldCode(obj ssot.Object, col ssot.Column) (expr string, mapper string) {
	if col.Attr.Type != ssot.AttrIdentifier {
		return showValueCode(obj, col), ""
	}
	method := "Name"
	if col.Attr.IdentifierType != "AccountObjectIdentifier" {
		method = "FullyQualifiedName"
	}
	field := "obj." + col.GoName()
	if col.Attr.OptionalInShow {
		return field, fmt.Sprintf("(*sdk.%s).%s", col.Attr.IdentifierType, method)
	}
	return field + "." + method + "()", ""
}

func showValueCode(obj ssot.Object, col ssot.Column) string {
	field := "obj." + col.GoName()
	if col.Attr.OptionalInShow {
		return field
	}
	return valueConversionFromClassified(ssot.ClassifyAttribute(obj, *col.Attr)).StateExpression(field)
}
