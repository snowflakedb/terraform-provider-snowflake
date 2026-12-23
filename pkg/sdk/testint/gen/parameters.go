package gen

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// parameterFields are the request fields of the catalog parameters of the object. They are there when the attributes of
// the statement have the Parameters clause, which the SDK spreads into one field per parameter.
func parameterFields(obj ssot.Object, attrs []*ssot.Attribute, use ssot.ClauseUse) []ssot.SdkRequestField {
	if !slices.ContainsFunc(attrs, func(attr *ssot.Attribute) bool { return attr != nil && attr.IsParameters() }) {
		return nil
	}
	var fields []ssot.SdkRequestField
	for _, param := range defs.ParameterDefsForLevels(obj.ParameterLevelsFor("")...) {
		if !param.Deprecated {
			fields = append(fields, param.SdkRequestField(use))
		}
	}
	return fields
}

// parameterAssertions asserts the parameters a request sets.
func parameterAssertions(obj ssot.Object, fields []ssot.SdkRequestField) []ParameterAssertion {
	level := parametersLevel(obj)
	return collections.Map(fields, func(field ssot.SdkRequestField) ParameterAssertion {
		return ParameterAssertion{Name: field.Name, Level: level, Identifier: field.Attr.Type == ssot.AttrIdentifier}
	})
}

// parametersLevel is the SDK parameter type the object sets its parameters on. A variant sets them on its object.
func parametersLevel(obj ssot.Object) string {
	if names := obj.ParameterAssertionNames(); names.ObjectTypeName != "" {
		return names.ObjectTypeName
	}
	return obj.Name
}

// parameterConstant is the SDK constant of the parameter, such as WarehouseParameterMaxConcurrencyLevel. A variant uses
// the constants of its object.
func parameterConstant(obj ssot.Object, field ssot.SdkRequestField) string {
	prefix := obj.Name
	if names := obj.ParameterAssertionNames(); names.ConstantPrefix != "" {
		prefix = names.ConstantPrefix
	}
	return prefix + "Parameter" + field.Name
}
