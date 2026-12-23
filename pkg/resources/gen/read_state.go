package gen

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// SetStateToValueFromConfigFields is the field list for setStateToValuesFromConfig.
// Names follow Attributes order. The helper copies string, int, and sets of string or
// int. A float attribute is stored as a string. An optional bool element is a
// string. An attribute read from SHOW is left out because SetConfigFields writes it (see readFromShow).
// A fixed attribute is left out: the user cannot set it, so there is no configuration value to copy. SetConfigFields
// writes it from SHOW, and the describe step writes one that only DESCRIBE reports.
// A deprecated attribute is left out. A nested block or a list is left out. A create-only bool is left out: its changes
// are ignored after creation.
func (m ResourceModel) SetStateToValueFromConfigFields() []string {
	names := make([]string, 0, len(m.Attributes))
	for _, attr := range m.Attributes {
		if setStateField(attr) {
			names = append(names, attr.Name)
		}
	}
	return names
}

func setStateField(attr ResourceAttribute) bool {
	if attr.Required || attr.ReadFromShow || attr.FixedValue != "" || attr.DeprecatedExpr != "" || len(attr.Children) > 0 || attr.CreateOnly {
		return false
	}
	switch attr.TfType {
	case SchemaTypeString, SchemaTypeInt:
		return true
	case SchemaTypeSet:
		if attr.Elem == nil {
			return false
		}
		return attr.Elem.TfType == SchemaTypeString || attr.Elem.TfType == SchemaTypeInt
	default:
		return false
	}
}

// readFromShow reports an optional attribute with a SHOW column that Read takes from SHOW on every read instead of the
// config: Snowflake does not default it, so it returns the value as set, or empty when unset.
func readFromShow(attr ssot.Attribute, hasShowColumn bool) bool {
	return hasShowColumn && !attr.Required && !attr.IsFixed() && !attr.HasSnowflakeDefault &&
		len(attr.Children) == 0 && attr.Type != ssot.AttrList && attr.Type != ssot.AttrSet && attr.Type != ssot.AttrObject
}
