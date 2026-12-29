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
		col, ok := findColumn(m.ShowColumns, attr.Name)
		if !ok || attr.CreateOnly || len(attr.Children) > 0 || len(col.Attr.Children) > 0 {
			continue
		}
		if _, skip := excluded[attr.Name]; skip {
			continue
		}
		// TODO [next PRs]: Support a list of identifiers and a list of enums, as collections.Map(obj.<Column>, <Identifier>.Name or
		// FullyQualifiedName) and enumStrings(obj.<Column>). Until then, the failover and replication groups write their lists in
		// SetConfigFieldsExt, because a generated d.Set cannot write a slice of SDK values into a list of strings. A SHOW column
		// that the ext fills from another query (allowed_accounts, allowed_databases, allowed_shares) also needs a way to be left out
		// of the generated write.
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
