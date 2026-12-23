package ssot

import (
	"fmt"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// CreateMapping names the resource create helper for one attribute.
// A required attribute with a nil CreateMapping is a create constructor argument.
type CreateMapping interface {
	CreateCall(objectName string, attr Attribute) CreateCall
}

// CreateCall is one generated ApplyCreateOptionals call.
// Target is the argument after the attribute key.
type CreateCall struct {
	Helper string
	Target string
}

// HelperMapping is a create helper called with the attribute key and request.With<Field>.
// The value is the helper function name.
type HelperMapping string

func (m HelperMapping) CreateCall(_ string, attr Attribute) CreateCall {
	return CreateCall{
		Helper: string(m),
		Target: "request.With" + genhelpers.SnakeCaseToCamel(attr.Name),
	}
}

const (
	StringAttributeCreateBuilder                  HelperMapping = "stringAttributeCreateBuilder"
	IntAttributeCreateBuilder                     HelperMapping = "intAttributeCreateBuilder"
	IntAttributeWithSpecialDefaultCreateBuilder   HelperMapping = "intAttributeWithSpecialDefaultCreateBuilder"
	BoolAttributeCreateBuilder                    HelperMapping = "boolAttributeCreateBuilder"
	BooleanStringAttributeCreateBuilder           HelperMapping = "booleanStringAttributeCreateBuilder"
	AccountObjectIdentifierAttributeCreateBuilder HelperMapping = "accountObjectIdentifierAttributeCreateBuilder"
	// StringSetCreateBuilder passes a set of strings as []string.
	StringSetCreateBuilder HelperMapping = "stringSetCreateBuilder"
)

// ListValueCreateMapping is listValueCreate with the name of the per-element mapper function.
type ListValueCreateMapping struct {
	Mapper string
}

func (m ListValueCreateMapping) CreateCall(objectName string, attr Attribute) CreateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q ListValueCreate needs a mapper function", objectName, attr.Name))
	}
	return CreateCall{
		Helper: "listValueCreate",
		Target: fmt.Sprintf("&request.%s, %s", genhelpers.SnakeCaseToCamel(attr.Name), m.Mapper),
	}
}

func ListValueCreate(mapper string) ListValueCreateMapping {
	return ListValueCreateMapping{Mapper: mapper}
}

// SetMappedValueCreate is setMappedValueCreateBuilder with the name of the per-element mapper function.
type SetMappedValueCreateMapping struct {
	Mapper string
}

func (m SetMappedValueCreateMapping) CreateCall(objectName string, attr Attribute) CreateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q SetMappedValueCreate needs a mapper function", objectName, attr.Name))
	}
	return CreateCall{
		Helper: "setMappedValueCreateBuilder",
		Target: fmt.Sprintf("request.With%s, %s", genhelpers.SnakeCaseToCamel(attr.Name), m.Mapper),
	}
}

func SetMappedValueCreate(mapper string) SetMappedValueCreateMapping {
	return SetMappedValueCreateMapping{Mapper: mapper}
}

// AttributeMappedValueCreate is attributeMappedValueCreateBuilder.
// The value is the mapper function name.
type AttributeMappedValueCreate string

func (m AttributeMappedValueCreate) CreateCall(objectName string, attr Attribute) CreateCall {
	if m == "" {
		panic(fmt.Sprintf("object %q: attribute %q attributeMappedValueCreateBuilder needs a mapper function", objectName, attr.Name))
	}
	return CreateCall{
		Helper: "attributeMappedValueCreateBuilder",
		Target: fmt.Sprintf("request.With%s, %s", genhelpers.SnakeCaseToCamel(attr.Name), string(m)),
	}
}

// UpdateMapping names the resource update helper for one attribute.
// An attribute with a nil UpdateMapping is left out of set/unset.
type UpdateMapping interface {
	UpdateCall(objectName string, attr Attribute) UpdateCall
}

// unsetFallbackMapping is an UpdateMapping that sets a fallback value when the configuration removes the attribute,
// instead of UNSET. See Attribute.HasUnsetFallback.
type unsetFallbackMapping interface {
	UpdateMapping
	unsetFallback()
}

// UpdateCall is one generated ApplySetUnset call.
// Set and Unset say which setters the helper receives from the SET and UNSET request that holds the attribute: the
// With<Field> methods, or with Fields the request fields (&set.<Field>). Mapper is the extra argument after the setters,
// if any, such as a literal. The generator writes the final arguments, because only it knows which request each
// attribute belongs to.
type UpdateCall struct {
	Helper string
	Set    bool
	Unset  bool
	Fields bool
	// Requests passes the requests themselves, set and unset, to a function of the object, and no attribute key.
	// It is for an update that depends on more than one attribute.
	Requests bool
	// Field is the name of the request field or setter when it differs from the attribute, such as SetBody for body.
	Field  string
	Mapper string
}

// SetOnlyMapping is an update helper called with the SET setter.
// The value is the helper function name.
type SetOnlyMapping string

func (m SetOnlyMapping) UpdateCall(_ string, attr Attribute) UpdateCall {
	return UpdateCall{
		Helper: string(m),
		Set:    true,
	}
}

const (
	IntAttributeUpdateSetOnlyBuilder     SetOnlyMapping = "intAttributeUpdateSetOnlyBuilder"
	BooleanAttributeUpdateSetOnlyBuilder SetOnlyMapping = "booleanAttributeUpdateSetOnlyBuilder"
)

// SetUnsetMapping is an update helper called with the SET and UNSET setters.
// The value is the helper function name.
type SetUnsetMapping string

func (m SetUnsetMapping) UpdateCall(_ string, attr Attribute) UpdateCall {
	return UpdateCall{
		Helper: string(m),
		Set:    true,
		Unset:  true,
	}
}

const (
	StringAttributeUpdateBuilder                SetUnsetMapping = "stringAttributeUpdateBuilder"
	IntAttributeUpdateBuilder                   SetUnsetMapping = "intAttributeUpdateBuilder"
	IntAttributeWithSpecialDefaultUpdateBuilder SetUnsetMapping = "intAttributeWithSpecialDefaultUpdateBuilder"
	BooleanStringAttributeUpdateBuilder         SetUnsetMapping = "booleanStringAttributeUpdateBuilder"
)

// ListValueUpdateMapping is listValueUpdateBuilder with the name of the per-element mapper function.
type ListValueUpdateMapping struct {
	Mapper string
}

func (m ListValueUpdateMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q ListValueUpdate needs a mapper function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "listValueUpdateBuilder",
		Set:    true,
		Unset:  true,
		Mapper: m.Mapper,
	}
}

func ListValueUpdate(mapper string) ListValueUpdateMapping {
	return ListValueUpdateMapping{Mapper: mapper}
}

// ListValueUpdateSetOnlyMapping is listValueUpdateSetOnlyBuilder. The list can be set and not unset.
type ListValueUpdateSetOnlyMapping struct {
	Mapper string
}

func (m ListValueUpdateSetOnlyMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q ListValueUpdateSetOnly needs a mapper function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "listValueUpdateSetOnlyBuilder",
		Set:    true,
		Mapper: m.Mapper,
	}
}

func ListValueUpdateSetOnly(mapper string) ListValueUpdateSetOnlyMapping {
	return ListValueUpdateSetOnlyMapping{Mapper: mapper}
}

// SetUnsetFieldsMapping is an update helper called with the fields of the SET and UNSET requests,
// &set.<Field> and &unset.<Field>. The value is the helper function name.
type SetUnsetFieldsMapping string

func (m SetUnsetFieldsMapping) UpdateCall(_ string, _ Attribute) UpdateCall {
	return UpdateCall{
		Helper: string(m),
		Set:    true,
		Unset:  true,
		Fields: true,
	}
}

const (
	AccountObjectIdentifierAttributeUpdate SetUnsetFieldsMapping = "accountObjectIdentifierAttributeUpdate"
)

// StringSetUpdateMapping is stringSetUpdate. A set of strings is held as []string, and an empty set unsets the attribute.
// It updates a nested attribute as one value, so the generator does not skip it.
type StringSetUpdateMapping struct{}

func (StringSetUpdateMapping) UpdateCall(_ string, _ Attribute) UpdateCall {
	return UpdateCall{
		Helper: "stringSetUpdate",
		Set:    true,
		Unset:  true,
		Fields: true,
	}
}

func (StringSetUpdateMapping) updatesWholeValue() {}

// StringSetUpdate is the mapping of a set of strings.
var StringSetUpdate = StringSetUpdateMapping{}

// SetOnlyFieldsMapping is an update helper called with the field of the SET request, &set.<Field>. It never unsets the
// attribute. The value is the helper function name.
type SetOnlyFieldsMapping string

func (m SetOnlyFieldsMapping) UpdateCall(_ string, _ Attribute) UpdateCall {
	return UpdateCall{
		Helper: string(m),
		Set:    true,
		Fields: true,
	}
}

const (
	BooleanStringAttributeUpdateSetOnly SetOnlyFieldsMapping = "booleanStringAttributeUpdateSetOnly"
	// StringAttributeUpdateSetOnly sets an empty string too (StringAllowEmpty).
	StringAttributeUpdateSetOnly SetOnlyFieldsMapping = "stringAttributeUpdateSetOnly"
)

// AttributeMappedValueUpdateMapping is attributeMappedValueUpdate with the name of the function that turns the Terraform
// value into the SDK value. An attribute that is removed from the configuration is unset. It also serves a nested
// attribute that is updated as one value, such as a block that the SDK takes as a string.
type AttributeMappedValueUpdateMapping struct {
	Mapper string
}

func (m AttributeMappedValueUpdateMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q AttributeMappedValueUpdate needs a mapper function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "attributeMappedValueUpdate",
		Set:    true,
		Unset:  true,
		Fields: true,
		Mapper: m.Mapper,
	}
}

func AttributeMappedValueUpdate(mapper string) AttributeMappedValueUpdateMapping {
	return AttributeMappedValueUpdateMapping{Mapper: mapper}
}

// WholeValueUpdateMapping is implemented by an UpdateMapping that updates a nested attribute as one value. The generator
// skips every other nested attribute, because their fields are not updated one by one yet.
type WholeValueUpdateMapping interface {
	UpdateMapping
	updatesWholeValue()
}

func (AttributeMappedValueUpdateMapping) updatesWholeValue() {}

// UpdatesWholeValue reports whether the mapping updates a nested attribute as one value.
func UpdatesWholeValue(mapping UpdateMapping) bool {
	_, ok := mapping.(WholeValueUpdateMapping)
	return ok
}

// StringAttributeUpdateSetOnlyNotEmptyMapping is stringAttributeUpdateSetOnlyNotEmpty: the value is set when it changes,
// and it is never unset. Field is the request field when it differs from the attribute.
type StringAttributeUpdateSetOnlyNotEmptyMapping struct {
	Field string
}

func (m StringAttributeUpdateSetOnlyNotEmptyMapping) UpdateCall(_ string, _ Attribute) UpdateCall {
	return UpdateCall{
		Helper: "stringAttributeUpdateSetOnlyNotEmpty",
		Set:    true,
		Fields: true,
		Field:  m.Field,
	}
}

func StringAttributeUpdateSetOnlyNotEmpty(field string) StringAttributeUpdateSetOnlyNotEmptyMapping {
	return StringAttributeUpdateSetOnlyNotEmptyMapping{Field: field}
}

// BooleanStringAttributeUnsetFallbackUpdateMapping is booleanStringAttributeUnsetFallbackUpdate. A boolean string that is
// removed from the configuration is set to Fallback, because the object has no UNSET for it.
type BooleanStringAttributeUnsetFallbackUpdateMapping struct {
	Fallback bool
}

func (m BooleanStringAttributeUnsetFallbackUpdateMapping) UpdateCall(_ string, _ Attribute) UpdateCall {
	return UpdateCall{
		Helper: "booleanStringAttributeUnsetFallbackUpdate",
		Set:    true,
		Fields: true,
		Mapper: strconv.FormatBool(m.Fallback),
	}
}

func (BooleanStringAttributeUnsetFallbackUpdateMapping) unsetFallback() {}

func BooleanStringAttributeUnsetFallbackUpdate(fallback bool) BooleanStringAttributeUnsetFallbackUpdateMapping {
	return BooleanStringAttributeUnsetFallbackUpdateMapping{Fallback: fallback}
}

// AttributeMappedValueUpdateSetOnlyAlwaysMapping is attributeMappedValueUpdateSetOnlyAlways: the mapped value is set
// whenever the attribute changes, and it is never unset.
type AttributeMappedValueUpdateSetOnlyAlwaysMapping struct {
	Mapper string
}

func (m AttributeMappedValueUpdateSetOnlyAlwaysMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q AttributeMappedValueUpdateSetOnlyAlways needs a mapper function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "attributeMappedValueUpdateSetOnlyAlways",
		Set:    true,
		Fields: true,
		Mapper: m.Mapper,
	}
}

func AttributeMappedValueUpdateSetOnlyAlways(mapper string) AttributeMappedValueUpdateSetOnlyAlwaysMapping {
	return AttributeMappedValueUpdateSetOnlyAlwaysMapping{Mapper: mapper}
}

// IntAttributeUnsetFallbackUpdateWithZeroDefaultMapping is intAttributeUnsetFallbackUpdateWithZeroDefault. An int that is
// removed from the configuration is set to Fallback, because the object has no UNSET for it.
type IntAttributeUnsetFallbackUpdateWithZeroDefaultMapping struct {
	Fallback int
}

func (m IntAttributeUnsetFallbackUpdateWithZeroDefaultMapping) UpdateCall(_ string, _ Attribute) UpdateCall {
	return UpdateCall{
		Helper: "intAttributeUnsetFallbackUpdateWithZeroDefault",
		Set:    true,
		Fields: true,
		Mapper: strconv.Itoa(m.Fallback),
	}
}

func (IntAttributeUnsetFallbackUpdateWithZeroDefaultMapping) unsetFallback() {}

func IntAttributeUnsetFallbackUpdateWithZeroDefault(fallback int) IntAttributeUnsetFallbackUpdateWithZeroDefaultMapping {
	return IntAttributeUnsetFallbackUpdateWithZeroDefaultMapping{Fallback: fallback}
}

// IntAttributeWithSpecialDefaultUnsetFallbackUpdateMapping is intAttributeWithSpecialDefaultUnsetFallbackUpdate. A value
// that is removed from the configuration is set to Fallback, because the UNSET of the attribute does not work.
// Fallback is a Go expression, such as a number or a constant.
type IntAttributeWithSpecialDefaultUnsetFallbackUpdateMapping struct {
	Fallback string
}

func (m IntAttributeWithSpecialDefaultUnsetFallbackUpdateMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Fallback == "" {
		panic(fmt.Sprintf("object %q: attribute %q IntAttributeWithSpecialDefaultUnsetFallbackUpdate needs a fallback", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "intAttributeWithSpecialDefaultUnsetFallbackUpdate",
		Set:    true,
		Fields: true,
		Mapper: m.Fallback,
	}
}

func (IntAttributeWithSpecialDefaultUnsetFallbackUpdateMapping) unsetFallback() {}

func IntAttributeWithSpecialDefaultUnsetFallbackUpdate(fallback string) IntAttributeWithSpecialDefaultUnsetFallbackUpdateMapping {
	return IntAttributeWithSpecialDefaultUnsetFallbackUpdateMapping{Fallback: fallback}
}

// CustomUpdateMapping calls a function of package resources with the data and the SET and UNSET requests that hold the
// attribute: function(d, set, unset). It is for an update that decides by other attributes, such as one that only
// applies to some warehouse types, or that fills a SET attribute from a field of a nested block. The function does the
// whole update of the attribute. An object whose ALTER has no UNSET block passes the SET request only: function(d, set).
type CustomUpdateMapping struct {
	Function string
}

func (m CustomUpdateMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Function == "" {
		panic(fmt.Sprintf("object %q: attribute %q CustomUpdate needs a function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper:   m.Function,
		Set:      true,
		Unset:    true,
		Requests: true,
	}
}

func (CustomUpdateMapping) updatesWholeValue() {}

func CustomUpdate(function string) CustomUpdateMapping {
	return CustomUpdateMapping{Function: function}
}

// SetValueUpdateMapping is setValueUpdate with the name of the function that turns one element of the Terraform set into
// the SDK value. An empty set unsets the attribute. It updates a nested attribute as one value, so the generator does not
// skip it.
type SetValueUpdateMapping struct {
	Mapper string
}

func (m SetValueUpdateMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Mapper == "" {
		panic(fmt.Sprintf("object %q: attribute %q SetValueUpdate needs a mapper function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "setValueUpdate",
		Set:    true,
		Unset:  true,
		Fields: true,
		Mapper: m.Mapper,
	}
}

func (SetValueUpdateMapping) updatesWholeValue() {}

func SetValueUpdate(mapper string) SetValueUpdateMapping {
	return SetValueUpdateMapping{Mapper: mapper}
}

// SingleBlockAttributeUpdateMapping is singleBlockAttributeUpdate with the name of the function that fills the SDK request
// from the nested fields of the block. A removed block unsets the attribute. It updates a nested attribute as one value.
type SingleBlockAttributeUpdateMapping struct {
	Fill string
}

func (m SingleBlockAttributeUpdateMapping) UpdateCall(objectName string, attr Attribute) UpdateCall {
	if m.Fill == "" {
		panic(fmt.Sprintf("object %q: attribute %q SingleBlockAttributeUpdate needs a fill function", objectName, attr.Name))
	}
	return UpdateCall{
		Helper: "singleBlockAttributeUpdate",
		Set:    true,
		Unset:  true,
		Fields: true,
		Mapper: m.Fill,
	}
}

func (SingleBlockAttributeUpdateMapping) updatesWholeValue() {}

func SingleBlockAttributeUpdate(fill string) SingleBlockAttributeUpdateMapping {
	return SingleBlockAttributeUpdateMapping{Fill: fill}
}

// CollectionMapperName is the hand-written per-element mapper for a list or set.
// stem is the request stem, so allowed_accounts on ReplicationGroup is toReplicationGroupAllowedAccounts,
// and allowed_methods in the AuthenticationPolicy mfa_policy block is toAuthenticationPolicyMfaPolicyAllowedMethods.
// A list or set of enums has no hand-written mapper, see CollectionMapper.
func CollectionMapperName(stem string, attr Attribute) string {
	return "to" + stem + genhelpers.SnakeCaseToCamel(attr.Name)
}

// CollectionMapper is the per-element mapper expression of a list or set. A collection of enums adapts the enum converter,
// enumFromAny(sdk.To<Enum>), the way a single enum passes sdk.To<Enum>. Any other collection uses the hand-written
// CollectionMapperName.
func CollectionMapper(stem string, attr Attribute) string {
	if attr.IsEnumCollection() && attr.Elem.Enum != nil && attr.Elem.Enum.Name != "" {
		return "enumFromAny(sdk.To" + attr.Elem.Enum.Name + ")"
	}
	return CollectionMapperName(stem, attr)
}

// DeducedCreateCall is the create helper omission produces, picked by Classify.
// A required or read-only attribute has none: a required field is a constructor argument.
// An enum uses sdk.To plus Enum.Name. A list or set uses CollectionMapper.
func (a Attribute) DeducedCreateCall(stem string) (CreateCall, bool) {
	if a.Required || a.Readonly {
		return CreateCall{}, false
	}
	switch classified := a.Classify(); {
	case classified.Storage == AttrBool:
		return BoolAttributeCreateBuilder.CreateCall(stem, a), true
	case classified.IsBoolString():
		return BooleanStringAttributeCreateBuilder.CreateCall(stem, a), true
	case classified.Storage == AttrInt && classified.IntDefault:
		return IntAttributeWithSpecialDefaultCreateBuilder.CreateCall(stem, a), true
	case classified.Storage == AttrInt:
		return IntAttributeCreateBuilder.CreateCall(stem, a), true
	case a.Type == AttrString:
		return StringAttributeCreateBuilder.CreateCall(stem, a), true
	case classified.SdkKind == "enum" && a.Enum != nil && a.Enum.Name != "":
		return fieldMapperCall("attributeMappedValueCreateBuilder", a, "sdk.To"+a.Enum.Name), true
	case classified.SdkKind == "identifier" && a.IdentifierType == "AccountObjectIdentifier":
		return AccountObjectIdentifierAttributeCreateBuilder.CreateCall(stem, a), true
	case classified.Storage == AttrList && classified.Elem != "":
		return ListValueCreate(CollectionMapper(stem, a)).CreateCall(stem, a), true
	case classified.Storage == AttrSet && a.IsStringCollection():
		return StringSetCreateBuilder.CreateCall(stem, a), true
	case classified.Storage == AttrSet:
		return fieldMapperCall("setMappedValueCreateBuilder", a, CollectionMapper(stem, a)), true
	default:
		return CreateCall{}, false
	}
}

// DeducedUpdateCall is the update helper omission produces, picked by Classify.
// setOnly is true when the attribute is in the SET block and not in the UNSET block.
// An enum uses sdk.To plus Enum.Name. A set of enums, and a list of enums or account object identifiers, use CollectionMapper.
func (a Attribute) DeducedUpdateCall(stem string, setOnly bool) (UpdateCall, bool) {
	if !a.CanUpdate() {
		return UpdateCall{}, false
	}
	switch classified := a.Classify(); {
	case classified.Storage == AttrInt && (a.Required || setOnly):
		return IntAttributeUpdateSetOnlyBuilder.UpdateCall(stem, a), true
	case classified.Storage == AttrInt && classified.IntDefault:
		return IntAttributeWithSpecialDefaultUpdateBuilder.UpdateCall(stem, a), true
	case classified.Storage == AttrInt:
		return IntAttributeUpdateBuilder.UpdateCall(stem, a), true
	case classified.Storage == AttrBool:
		return BooleanAttributeUpdateSetOnlyBuilder.UpdateCall(stem, a), true
	case classified.IsBoolString() && setOnly:
		return BooleanStringAttributeUpdateSetOnly.UpdateCall(stem, a), true
	case classified.IsBoolString():
		return BooleanStringAttributeUpdateBuilder.UpdateCall(stem, a), true
	case a.Type == AttrString && setOnly:
		return StringAttributeUpdateSetOnlyNotEmpty(a.SetSql.Field).UpdateCall(stem, a), true
	case a.Type == AttrString:
		return StringAttributeUpdateBuilder.UpdateCall(stem, a), true
	case classified.SdkKind == "enum" && a.Enum != nil && a.Enum.Name != "" && !setOnly:
		return AttributeMappedValueUpdate("sdk.To"+a.Enum.Name).UpdateCall(stem, a), true
	case classified.SdkKind == "identifier" && a.IdentifierType == "AccountObjectIdentifier" && !setOnly:
		return AccountObjectIdentifierAttributeUpdate.UpdateCall(stem, a), true
	case classified.Storage == AttrSet && a.IsStringCollection() && !setOnly:
		return StringSetUpdate.UpdateCall(stem, a), true
	case classified.Storage == AttrSet && a.IsEnumCollection() && !setOnly:
		return SetValueUpdate(CollectionMapper(stem, a)).UpdateCall(stem, a), true
	case classified.Storage == AttrList && setOnly && a.isMappedCollection():
		return ListValueUpdateSetOnly(CollectionMapper(stem, a)).UpdateCall(stem, a), true
	case classified.Storage == AttrList && a.isMappedCollection():
		return ListValueUpdate(CollectionMapper(stem, a)).UpdateCall(stem, a), true
	default:
		return UpdateCall{}, false
	}
}

// CanUpdate reports whether the generated ApplySetUnset writes the attribute: it changes in place, and SkipUpdate does not
// leave it to other code.
func (a Attribute) CanUpdate() bool {
	return a.ChangesInPlace() && !a.SkipUpdate
}

func (a Attribute) isMappedCollection() bool {
	return a.IsEnumCollection() || (a.Elem != nil && a.Elem.Type == AttrIdentifier && a.Elem.IdentifierType == "AccountObjectIdentifier")
}

func fieldMapperCall(helper string, attr Attribute, mapper string) CreateCall {
	return CreateCall{
		Helper: helper,
		Target: fmt.Sprintf("request.With%s, %s", genhelpers.SnakeCaseToCamel(attr.Name), mapper),
	}
}
