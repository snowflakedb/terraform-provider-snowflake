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
		if derived, ok := m.derivedAttribute(attr.Name); ok && !attr.HasSnowflakeDefault {
			sets = append(sets, ConfigFieldSet{Name: attr.Name, Expr: derived.StateValue(derived.Value("obj"))})
			continue
		}
		if attr.ShowValueAdjusted {
			continue
		}
		col, ok := findAttributeColumn(m.ShowColumns, attr.Name, attr.ShowKey)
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

// describeFieldSets are the DESCRIBE values that the generated HandleExternalChangesInDescribe writes into state on every
// read, as SetConfigFields does for SHOW. An attribute is included when DESCRIBE reports it and SHOW does not, it is not
// required (SetDescribeOutput reads those), it has no Snowflake default (those are compared as external changes), and it is
// a plain string, enum, int, or set of strings.
func describeFieldSets(obj ssot.Object, m ResourceModel) []ConfigFieldSet {
	if !m.Hooks.HandleExternalChangesInDescribe.Generate || !m.Hooks.DescribeInSdk.Present {
		return nil
	}
	identity := m.identityNames()
	var sets []ConfigFieldSet
	for _, attr := range m.Attributes {
		if attr.Required || attr.HasSnowflakeDefault || attr.CreateOnly || len(attr.Children) > 0 {
			continue
		}
		if _, skip := identity[attr.Name]; skip {
			continue
		}
		if _, inShow := findColumn(m.ShowColumns, attr.Name); inShow {
			continue
		}
		col, ok := findColumn(m.DescribeColumns, attr.Name)
		if !ok || col.Attr.OptionalInShow || !describeColumnSupported(col) {
			continue
		}
		field := "details." + col.GoName()
		expr := field
		if col.Attr.Type != ssot.AttrSet {
			expr = valueConversionFromClassified(ssot.ClassifyAttribute(obj, *col.Attr)).StateExpression(field)
		}
		sets = append(sets, ConfigFieldSet{Name: attr.Name, Expr: expr})
	}
	return sets
}

// describeColumnSupported is a column whose value is written as it is: a string, an enum, an int, or a set of strings.
func describeColumnSupported(col ssot.Column) bool {
	switch col.Attr.Type {
	case ssot.AttrString, ssot.AttrEnum, ssot.AttrInt:
		return true
	case ssot.AttrSet:
		return col.Attr.Elem != nil && col.Attr.Elem.Type == ssot.AttrString
	default:
		return false
	}
}

// findAttributeColumn is the column of an attribute: the one with its name, or else the one named like its SHOW key, such as
// the to column of the accounts of a share.
func findAttributeColumn(columns []ssot.Column, name, showKey string) (ssot.Column, bool) {
	if col, ok := findColumn(columns, name); ok {
		return col, true
	}
	if showKey == "" || showKey == name {
		return ssot.Column{}, false
	}
	return findColumn(columns, showKey)
}

// identifierMethod is the method that writes an identifier into state: the name of an account object, the fully qualified
// name of any other.
func identifierMethod(identifierType string) string {
	if identifierType == "AccountObjectIdentifier" {
		return "Name"
	}
	return "FullyQualifiedName"
}

// configFieldCode is the state expression of a SHOW column. An identifier is written as its name, and an optional one is
// cleared when nil. A list or a set of identifiers is mapped to their names, because d.Set cannot write SDK identifiers into
// a list of strings.
func configFieldCode(obj ssot.Object, col ssot.Column) (expr string, mapper string) {
	if (col.Attr.Type == ssot.AttrSet || col.Attr.Type == ssot.AttrList) && col.Attr.Elem != nil && col.Attr.Elem.Type == ssot.AttrIdentifier {
		if col.Attr.OptionalInShow {
			panic(fmt.Sprintf("object %q: the optional list of identifiers %q is not generated", obj.Name, col.Attr.Name))
		}
		return fmt.Sprintf("collections.Map(obj.%s, sdk.%s.%s)", col.GoName(), col.Attr.Elem.IdentifierType, identifierMethod(col.Attr.Elem.IdentifierType)), ""
	}
	if col.Attr.Type != ssot.AttrIdentifier {
		return showValueCode(obj, col), ""
	}
	method := identifierMethod(col.Attr.IdentifierType)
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
