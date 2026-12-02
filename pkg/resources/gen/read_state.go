package gen

// SetStateToValueFromConfigFields is the field list for setStateToValuesFromConfig.
// Names follow Attributes order. The helper copies string, int, and sets of string or
// int. A float attribute is stored as a string. An optional bool element is a
// string. An attribute read from SHOW is left out because SetConfigFields writes it (see readFromShow).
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
	if attr.Required || readFromShow(attr.Name) || attr.DeprecatedExpr != "" || len(attr.Children) > 0 || attr.CreateOnly {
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

// readFromShow reports a string, int, or set attribute that Read always takes from SHOW instead of the config.
// Only the comment: Snowflake returns it exactly as set, or empty when unset.
// Other such attributes can come back with a default or in a different form, which would show a diff on every plan.
// Required attributes and lists are always taken from SHOW anyway.
func readFromShow(name string) bool {
	return name == "comment"
}
