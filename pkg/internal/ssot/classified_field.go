package ssot

import (
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// ClassifiedField is one attribute or parameter as a test generator should see it.
// Storage is the Terraform storage kind. Elem is set for a list or set.
// The resource generator and the create and update helper deduction read it too, so every generator agrees on how
// Terraform holds an attribute.
type ClassifiedField struct {
	Name     string
	Storage  AttributeType
	Elem     AttributeType
	Required bool
	// IntDefault marks an optional int whose Min allows 0. It is held with a sentinel default, because 0 is a value.
	IntDefault bool
	ForceNew   bool // set on identity fields when the object does not support RENAME TO
	// Children are the fields of a single block, in Children order, without the SqlOnly ones.
	Children []ClassifiedField
	genhelpers.SdkValueType
}

// IdentityFields returns the required name fields for obj.IdType,
// in New<IdType> argument order.
func IdentityFields(obj Object) []ClassifiedField {
	forceNew := !obj.SupportsRenameTo
	name := stringField("name", true)
	name.ForceNew = forceNew
	database := stringField("database", true)
	database.ForceNew = forceNew
	schemaName := stringField("schema", true)
	schemaName.ForceNew = forceNew
	switch obj.IdType {
	case "AccountObjectIdentifier":
		return []ClassifiedField{name}
	case "DatabaseObjectIdentifier":
		return []ClassifiedField{database, name}
	case "SchemaObjectIdentifier", "SchemaObjectIdentifierWithArguments":
		return []ClassifiedField{database, schemaName, name}
	default:
		panic(fmt.Sprintf("object %q: unsupported IdType %q", obj.Name, obj.IdType))
	}
}

// IsBoolString is an optional bool held as a boolean string, because a native bool cannot tell unset from false.
func (f ClassifiedField) IsBoolString() bool {
	return f.Storage == AttrString && f.SdkKind == "bool"
}

// Classify is ClassifyAttribute without an object, for the callers that have only the attribute.
func (a Attribute) Classify() ClassifiedField {
	return ClassifyAttribute(Object{}, a)
}

// ClassifyAttribute classifies one attribute: how Terraform holds it in state, and the SDK value it maps to.
func ClassifyAttribute(obj Object, attr Attribute) ClassifiedField {
	field := classifyStorage(obj, attr)
	if attr.IsSingleBlock() {
		field.Children = collections.Map(attr.NestedFields(), func(child Attribute) ClassifiedField { return ClassifyAttribute(obj, child) })
	}
	return field
}

func classifyStorage(obj Object, attr Attribute) ClassifiedField {
	switch attr.Type {
	case AttrInt:
		return ClassifiedField{Name: attr.Name, Storage: AttrInt, Required: attr.Required, IntDefault: !attr.Required && attr.Min != nil && *attr.Min <= 0}
	case AttrBool:
		// A required bool, or one marked NativeBool, stays a native bool. Any other bool is a boolean string.
		if attr.Required || attr.NativeBool {
			return ClassifiedField{Name: attr.Name, Storage: AttrBool, Required: attr.Required}
		}
		return ClassifiedField{Name: attr.Name, Storage: AttrString, SdkValueType: genhelpers.SdkValueType{SdkType: "bool", SdkKind: "bool"}}
	case AttrEnum:
		sdkType := ""
		if attr.Enum != nil {
			sdkType = "sdk." + attr.Enum.SdkTypeName()
		}
		return ClassifiedField{
			Name:         attr.Name,
			Storage:      AttrString,
			Required:     attr.Required,
			SdkValueType: genhelpers.SdkValueType{SdkType: sdkType, SdkKind: "enum"},
		}
	case AttrIdentifier:
		return ClassifiedField{
			Name:         attr.Name,
			Storage:      AttrString,
			Required:     attr.Required,
			SdkValueType: genhelpers.SdkValueType{SdkType: "sdk." + attr.IdentifierType, SdkKind: "identifier"},
		}
	case AttrString, AttrFloat, AttrTime:
		// A float and a time are held as a string too.
		return stringField(attr.Name, attr.Required)
	case AttrObject:
		// A single block is a list of at most one object in the Terraform state.
		return ClassifiedField{Name: attr.Name, Storage: AttrList, Required: attr.Required}
	case AttrList:
		return collectionField(obj, attr, AttrList)
	case AttrSet:
		return collectionField(obj, attr, AttrSet)
	default:
		panic(fmt.Sprintf("object %q: attribute %q has unknown type %q", obj.Name, attr.Name, attr.Type))
	}
}

// ClassifyParameter classifies one catalog parameter by name and kind.
// Primitive kinds stay on the storage type.
func ClassifyParameter(name, kind string) ClassifiedField {
	switch kind {
	case string(AttrBool):
		return ClassifiedField{Name: name, Storage: AttrBool}
	case string(AttrInt):
		return ClassifiedField{Name: name, Storage: AttrInt}
	case string(AttrString), "StringAllowEmpty", string(AttrFloat):
		return stringField(name, false)
	}
	if strings.HasSuffix(kind, "Identifier") {
		return ClassifiedField{
			Name:         name,
			Storage:      AttrString,
			SdkValueType: genhelpers.SdkValueType{SdkType: "sdk." + kind, SdkKind: "identifier"},
		}
	}
	return ClassifiedField{
		Name:         name,
		Storage:      AttrString,
		SdkValueType: genhelpers.SdkValueType{SdkType: "sdk." + kind, SdkKind: "enum"},
	}
}

func collectionField(obj Object, attr Attribute, storage AttributeType) ClassifiedField {
	if attr.Elem == nil || attr.IsObjectList() {
		// Nested block (list/set of objects, or a list/set with no scalar Elem): nothing to classify as an element. The
		// generator consuming this (model builder, resource assertion) decides what a Storage with no Elem means —
		// e.g. an unsupported-type stub, or a Required constructor using a generator-level type
		// override (ModelRequestType) since there is no mechanical mapping from a nested block to
		// a concrete Go request type. A malformed definition is rejected by validation, not here.
		return ClassifiedField{Name: attr.Name, Storage: storage, Required: attr.Required}
	}
	var elem AttributeType
	switch attr.Elem.Type {
	case AttrString, AttrEnum, AttrIdentifier:
		elem = AttrString
	case AttrBool:
		// A collection element is never required, so an element bool is a boolean string.
		elem = AttrString
	case AttrInt:
		elem = AttrInt
	default:
		panic(fmt.Sprintf("object %q: attribute %q has unsupported elem type %q", obj.Name, attr.Name, attr.Elem.Type))
	}
	field := ClassifiedField{Name: attr.Name, Storage: storage, Elem: elem, Required: attr.Required}
	// For a collection, SdkValueType describes the element: Storage tells it is held as a list or a set of them.
	// TODO [next PRs]: type collections of bools too. No definition has one yet. The templates map elements by SdkKind, so only string-backed ones work: int and float collections stay untyped.
	switch {
	case attr.Elem.Type == AttrEnum && attr.Elem.Enum != nil:
		field.SdkValueType = genhelpers.SdkValueType{SdkType: "sdk." + attr.Elem.Enum.SdkTypeName(), SdkKind: "enum"}
	case attr.Elem.Type == AttrIdentifier && attr.Elem.IdentifierType != "":
		field.SdkValueType = genhelpers.SdkValueType{SdkType: "sdk." + attr.Elem.IdentifierType, SdkKind: "identifier"}
	}
	return field
}

func stringField(name string, required bool) ClassifiedField {
	return ClassifiedField{Name: name, Storage: AttrString, Required: required}
}
