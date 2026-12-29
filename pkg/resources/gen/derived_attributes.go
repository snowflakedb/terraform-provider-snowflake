package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// DerivedAttributeModel is a resource attribute that SHOW does not return by name: Mapping computes it from the SHOW column.
type DerivedAttributeModel struct {
	Attribute ResourceAttribute
	Column    ssot.Column
	Mapping   string
}

func derivedAttributeModels(obj ssot.Object, attributes []ResourceAttribute, showColumns []ssot.Column) []DerivedAttributeModel {
	models := make([]DerivedAttributeModel, 0, len(obj.DerivedAttributes))
	for _, derived := range obj.DerivedAttributes {
		attribute, ok := findAttribute(attributes, derived.Attribute.Name)
		if !ok {
			panic(fmt.Sprintf("object %q: derived attribute %q is not a resource attribute", obj.Name, derived.Attribute.Name))
		}
		column, ok := findColumn(showColumns, derived.Column.Name)
		if !ok {
			panic(fmt.Sprintf("object %q: the column %q of derived attribute %q is not a SHOW column", obj.Name, derived.Column.Name, derived.Attribute.Name))
		}
		// The flags that applyReadFromShow sets later are not on this copy.
		attribute.HasSnowflakeDefault = derived.Attribute.HasSnowflakeDefault
		models = append(models, DerivedAttributeModel{Attribute: attribute, Column: column, Mapping: string(derived.Mapping)})
	}
	return models
}

func findAttribute(attributes []ResourceAttribute, name string) (ResourceAttribute, bool) {
	for _, attribute := range attributes {
		if attribute.Name == name {
			return attribute, true
		}
	}
	return ResourceAttribute{}, false
}

// derivedAttribute is the derived attribute with the name.
func (m ResourceModel) derivedAttribute(name string) (DerivedAttributeModel, bool) {
	for _, derived := range m.DerivedAttributes {
		if derived.Attribute.Name == name {
			return derived, true
		}
	}
	return DerivedAttributeModel{}, false
}

// ColumnValue is the Go expression of the column in the row, as the plain string that Mapping takes: an optional column is
// empty when nil, and an enum is its value.
func (d DerivedAttributeModel) ColumnValue(row string) string {
	field := row + "." + d.Column.GoName()
	switch {
	case d.Column.Attr.OptionalInShow:
		return "derivedOptionalColumnValue(" + field + ")"
	case d.Column.Attr.Type == ssot.AttrEnum:
		return "string(" + field + ")"
	default:
		return field
	}
}

// Value is the attribute value that the mapping computes from the row.
func (d DerivedAttributeModel) Value(row string) string {
	return d.Mapping + "(" + d.ColumnValue(row) + ")"
}

// StateValue is Value as the schema stores it: a bool attribute is a boolean string.
func (d DerivedAttributeModel) StateValue(value string) string {
	if d.Attribute.Classified.IsBoolString() {
		return "booleanStringFromBool(" + value + ")"
	}
	return value
}

// importCall is the generated import of the derived attribute.
func (d DerivedAttributeModel) importCall(row string) string {
	helper := "importBooleanAttribute"
	if d.Attribute.Classified.IsBoolString() {
		helper = "importBooleanStringAttribute"
	}
	return fmt.Sprintf("%s(d, %q, importPermissiveMode, %s)", helper, d.Attribute.Name, d.Value(row))
}

// externalChange compares the derived value of the saved column with the one of the current row. The saved output holds the
// column as a string, so the normalizer maps it the same way.
func (d DerivedAttributeModel) externalChange(row string, build *ExternalChangeBuild) ExternalChangeMapping {
	local := genhelpers.FirstLetterLowercaseParameterName(genhelpers.SnakeCaseToCamel(d.Attribute.Name)) + "Derived"
	build.Prepare = append(build.Prepare, fmt.Sprintf("%s := %s", local, d.Value(row)))
	return ExternalChangeMapping{
		OutputKey: d.Column.OutputKey(),
		ConfigKey: d.Attribute.Name,
		Compare:   local,
		Set:       d.StateValue(local),
		Normalize: fmt.Sprintf("func(x any) any { return %s(x.(string)) }", d.Mapping),
	}
}

// diffSuppress ignores a config value that equals the value derived from the saved column of show_output.
func (d DerivedAttributeModel) diffSuppress() string {
	return fmt.Sprintf("IgnoreChangeToCurrentSnowflakeValueInShowWithMapping(%q, func(x any) any { return %s })", d.Column.OutputKey(), d.StateValue(d.Mapping+"(x.(string))"))
}

// readsDerivedAttribute reports a derived attribute without a Snowflake default: SetConfigFields writes it from SHOW on every
// read, as it does for a column without a default, so the configuration is not copied over it.
func (m ResourceModel) readsDerivedAttribute(attr ssot.Attribute) bool {
	_, ok := m.derivedAttribute(attr.Name)
	return ok && !attr.HasSnowflakeDefault && !attr.IsFixed()
}

// derivedAttributesWithDefault are the derived attributes that have a Snowflake default: Read keeps their configured value,
// so the import, the external changes and the diff suppressor handle them. The others are written by SetConfigFields.
func (m ResourceModel) derivedAttributesWithDefault() []DerivedAttributeModel {
	var derived []DerivedAttributeModel
	for _, attribute := range m.DerivedAttributes {
		if attribute.Attribute.HasSnowflakeDefault {
			derived = append(derived, attribute)
		}
	}
	return derived
}

// derivedChangeKeys are the names of the derived attributes that can change in place, which mark show_output as computed.
func (m ResourceModel) derivedChangeKeys() []string {
	unchangeable := m.unchangeableAttributeNames()
	var keys []string
	for _, derived := range m.DerivedAttributes {
		if _, skip := unchangeable[derived.Attribute.Name]; !skip {
			keys = append(keys, derived.Attribute.Name)
		}
	}
	return keys
}
