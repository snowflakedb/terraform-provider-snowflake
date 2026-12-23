package gen

import (
	"fmt"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// valueFor is the value a request sends for an attribute, from the SSOT test and expected values and the type.
// It is a fixture when the value needs an existing object. It panics when the SSOT should hold a test value.
// The Go expression of a value comes from the SSOT, which knows the types. A value differs from the Default, so that the
// request changes what Snowflake reports, and a SET value differs from what CREATE sent.
func valueFor(obj ssot.Object, field ssot.SdkRequestField) Value {
	attr := *field.Attr
	set := field.Use == ssot.ClauseSet
	if field.ValueType == "StringAllowEmpty" {
		panic(fmt.Sprintf("object %q: attribute %q is a StringAllowEmpty, which the integration tests generator does not support yet", obj.Name, attr.Name))
	}
	if attr.TestValue != nil {
		if set && field.Required {
			panic(fmt.Sprintf("object %q: attribute %q needs a second test value to change it in SET; not supported yet", obj.Name, attr.Name))
		}
		return Value{Literal: field.SdkLiteral(attr.TestValue.Items...)}
	}
	switch attr.Type {
	case ssot.AttrInt:
		return Value{Literal: field.SdkLiteral(intValue(obj, attr, set))}
	case ssot.AttrBool:
		// The opposite of the default, so the value is visible; true when the default is not recorded.
		value := true
		if item, ok := singleItem(attr.Default); ok {
			value = !item.(bool)
		}
		return Value{Literal: field.SdkLiteral(value)}
	case ssot.AttrEnum:
		if value, ok := enumValue(attr, set && field.Required); ok {
			return Value{Literal: field.SdkLiteral(value)}
		}
	case ssot.AttrString:
		if attr.Name == "comment" {
			return Value{Literal: "random.Comment()"}
		}
	case ssot.AttrIdentifier:
		fixture := &Fixture{
			Field:   field.Name,
			Type:    field.ValueType,
			SdkType: field.ValueIsSdkType(),
		}
		if attr.RelatedResource != nil {
			fixture.Helper = attr.RelatedResource.Name
		}
		return Value{Fixture: fixture}
	case ssot.AttrList, ssot.AttrSet:
		if attr.Elem != nil && attr.Elem.Type == ssot.AttrIdentifier {
			return Value{Fixture: &Fixture{
				Field:   field.Name,
				Type:    attr.Elem.IdentifierType,
				SdkType: true,
				Slice:   true,
			}}
		}
	}
	panic(fmt.Sprintf("object %q: attribute %q has no test value; add TestValue to its SSOT definition, with the documentation source", obj.Name, attr.Name))
}

// intValue is one more than the Default, or Min, or 1 without one; SET sends one more again. A value above Max is
// mirrored below the Default instead, such as Default - 1.
func intValue(obj ssot.Object, attr ssot.Attribute, set bool) int {
	value := 1
	if attr.Min != nil {
		value = *attr.Min
	}
	def, hasDefault := singleItem(attr.Default)
	if hasDefault {
		value = def.(int) + 1
	}
	if set {
		value++
	}
	if attr.Max != nil && value > *attr.Max {
		if !hasDefault {
			panic(fmt.Sprintf("object %q: attribute %q: the test value %d is above Max %d; add TestValue to its SSOT definition", obj.Name, attr.Name, value, *attr.Max))
		}
		value = 2*def.(int) - value
	}
	return value
}

// enumValue is the first canonical value of the enum that is not the Default, so the value is visible. A required field
// sends the first in CREATE and the second in SET, so that SET changes it.
func enumValue(attr ssot.Attribute, second bool) (string, bool) {
	if attr.Enum == nil {
		return "", false
	}
	def, _ := singleItem(attr.Default)
	candidates := slices.DeleteFunc(slices.Clone(attr.Enum.Values), func(v string) bool { return v == "" || any(v) == def })
	i := 0
	if second {
		i = 1
	}
	if i >= len(candidates) {
		return "", false
	}
	return candidates[i], true
}

// singleItem is the item of a value that is one fixed value, such as DefaultValue(600).
func singleItem(spec *ssot.TestValueSpec) (any, bool) {
	if spec == nil || spec.None || spec.NotEmpty || spec.OneOf || len(spec.Items) != 1 {
		return nil, false
	}
	return spec.Items[0], true
}
