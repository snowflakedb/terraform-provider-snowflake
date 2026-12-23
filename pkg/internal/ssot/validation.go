package ssot

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
)

// ValidationKind is how many of the fields of a Validation can be set together.
type ValidationKind string

const (
	// ValidationAtLeastOne requires at least one of the fields to be set.
	ValidationAtLeastOne ValidationKind = "at_least_one"
	// ValidationExactlyOne requires exactly one of the fields to be set.
	ValidationExactlyOne ValidationKind = "exactly_one"
	// ValidationConflicting allows at most one of the fields to be set.
	ValidationConflicting ValidationKind = "conflicting"
)

// Validation is a rule over the fields of one parent: the top-level attributes of an object (Object.Validations), or the
// Children of an object attribute (Attribute.Validations). Fields are matched by Name. Each generator applies the rule
// where it can express it, see the README.
type Validation struct {
	Kind ValidationKind
	// Fields are the fields the rule covers. Empty covers every candidate field of an object attribute.
	Fields []Attribute
	// NotInSdk leaves the rule out of the SDK, for a field whose empty value is still sent, such as an empty list that
	// clears it. The Terraform schema still gets the rule.
	NotInSdk bool
}

// SchemaOnly leaves the rule out of the SDK and keeps it in the Terraform schema.
func (v Validation) SchemaOnly() Validation {
	v.NotInSdk = true
	return v
}

// AtLeastOneOf requires at least one of the fields to be set.
func AtLeastOneOf(fields ...Attribute) Validation {
	return Validation{Kind: ValidationAtLeastOne, Fields: fields}
}

// ExactlyOneOf requires exactly one of the fields to be set.
func ExactlyOneOf(fields ...Attribute) Validation {
	return Validation{Kind: ValidationExactlyOne, Fields: fields}
}

// Conflicting allows at most one of the fields to be set.
func Conflicting(fields ...Attribute) Validation {
	return Validation{Kind: ValidationConflicting, Fields: fields}
}

// Names reports whether the validation names the field.
func (v Validation) Names(name string) bool {
	return slices.ContainsFunc(v.Fields, func(field Attribute) bool { return field.Name == name })
}

// ValidationFields are the top-level attributes of one Validation of the object, in Attributes order.
func (obj Object) ValidationFields(v Validation) []Attribute {
	return collections.Filter(obj.Attributes, func(attr Attribute) bool { return v.Names(attr.Name) })
}

// ValidationGroup is a Validation resolved to the fields it names, with the blocks that hold them.
type ValidationGroup struct {
	Kind ValidationKind
	// Parents are the blocks that enclose the arms, outermost first. They are empty for the top-level attributes.
	Parents []Attribute
	Arms    []Attribute
}

// ValidationGroups are the validations that the Terraform schema enforces, in definition order: the rules of the object, and then
// of its single blocks. A rule without a schema form (on a SqlOnly field, or inside a list of objects) is left out.
func (obj Object) ValidationGroups() []ValidationGroup {
	var groups []ValidationGroup
	for _, v := range obj.Validations {
		groups = appendValidationGroup(groups, v, nil, obj.ValidationFields(v))
	}
	for _, attr := range obj.Attributes {
		groups = append(groups, attr.validationGroups(nil)...)
	}
	return groups
}

// ExclusiveGroups are the ValidationGroups that choose between fields. AtLeastOneOf is not one, because it leaves no arm to choose.
func (obj Object) ExclusiveGroups() []ValidationGroup {
	return collections.Filter(obj.ValidationGroups(), func(group ValidationGroup) bool { return group.Kind != ValidationAtLeastOne })
}

func (a Attribute) validationGroups(parents []Attribute) []ValidationGroup {
	if a.SqlOnly || !a.IsSingleBlock() {
		return nil
	}
	parents = append(slices.Clone(parents), a)
	var groups []ValidationGroup
	for _, v := range a.Validations {
		groups = appendValidationGroup(groups, v, parents, a.ValidationFieldsFor(v, ClauseCreate))
	}
	for _, child := range a.NestedFields() {
		groups = append(groups, child.validationGroups(parents)...)
	}
	return groups
}

func appendValidationGroup(groups []ValidationGroup, v Validation, parents []Attribute, arms []Attribute) []ValidationGroup {
	if slices.ContainsFunc(arms, func(arm Attribute) bool { return arm.SqlOnly }) {
		return groups
	}
	return append(groups, ValidationGroup{Kind: v.Kind, Parents: parents, Arms: arms})
}
