package genhelpers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// SdkTypeHint says that a string attribute of a resource that is not generated from ssot holds a value of an SDK type.
// The resource schema has only the string, so the generators cannot tell it. The hint plays the part of the SDK type that
// an ssot definition derives from the enum or the identifier of the attribute.
//
// TODO [SNOW-1501905]: Temporary. SdkTypeHint, SdkTypeHints and the tables that use them exist only for the resources that are not
// defined in ssot yet. When an object is migrated to ssot, its hints are removed, because the definition has the types. Remove this file
// together with the last table, when no resource is generated from its schema anymore.
type SdkTypeHint struct {
	SdkType string
	SdkKind string
}

// EnumHint is an attribute holding a value of the SDK enum with the given name, without the sdk prefix.
func EnumHint(name string) SdkTypeHint {
	return SdkTypeHint{SdkType: "sdk." + name, SdkKind: "enum"}
}

// IdentifierHint is an attribute holding an identifier of the given SDK type, without the sdk prefix, such as AccountObjectIdentifier.
func IdentifierHint(name string) SdkTypeHint {
	return SdkTypeHint{SdkType: "sdk." + name, SdkKind: "identifier"}
}

// StorageLocationHint is an attribute holding the path of an sdk.StorageLocation.
func StorageLocationHint() SdkTypeHint {
	return SdkTypeHint{SdkType: "sdk.StorageLocation", SdkKind: "storage_location"}
}

// SdkTypeHints are the hints by resource name, as in the resource schema definitions, and then by attribute name.
// For a list or a set, the hint describes one element, like SdkValueType does for a collection.
// Temporary, see SdkTypeHint. Validate rejects the hints of a resource that is generated from ssot, so a migrated object cannot keep stale ones.
type SdkTypeHints map[string]map[string]SdkTypeHint

// For returns the SDK type of the attribute, or an empty one when the attribute has no hint.
func (h SdkTypeHints) For(resource, attribute string) SdkValueType {
	hint, ok := h[resource][attribute]
	if !ok {
		return SdkValueType{}
	}
	return SdkValueType{SdkType: hint.SdkType, SdkKind: hint.SdkKind}
}

// Validate panics when a hint cannot be applied: the resource or the attribute does not exist, the attribute does not hold a string,
// the hint is incomplete, or the resource is generated from ssot, where the type comes from the definition.
func (h SdkTypeHints) Validate(schemas []ResourceSchemaDetails, generatedFromSsot func(resource string) bool) {
	for _, resource := range sortedKeys(h) {
		details := slices.IndexFunc(schemas, func(s ResourceSchemaDetails) bool { return s.Name == resource })
		if details < 0 {
			panic(fmt.Sprintf("sdk type hints: resource %q has no resource schema", resource))
		}
		if generatedFromSsot != nil && generatedFromSsot(resource) {
			panic(fmt.Sprintf("sdk type hints: resource %q is generated from ssot, so its types come from the definition; remove the hints", resource))
		}
		for _, attribute := range sortedKeys(h[resource]) {
			hint := h[resource][attribute]
			if !strings.HasPrefix(hint.SdkType, "sdk.") || len(hint.SdkType) == len("sdk.") || (hint.SdkKind != "enum" && hint.SdkKind != "identifier" && hint.SdkKind != "storage_location") {
				panic(fmt.Sprintf("sdk type hints: %s.%s has an incomplete hint %+v", resource, attribute, hint))
			}
			schemaIdx := slices.IndexFunc(schemas[details].Attributes, func(a SchemaAttribute) bool { return a.Name == attribute })
			if schemaIdx < 0 {
				panic(fmt.Sprintf("sdk type hints: resource %q has no attribute %q", resource, attribute))
			}
			if !holdsString(schemas[details].Attributes[schemaIdx]) {
				panic(fmt.Sprintf("sdk type hints: %s.%s is not a string, or a list or a set of strings", resource, attribute))
			}
		}
	}
}

func holdsString(attr SchemaAttribute) bool {
	switch attr.AttributeType {
	case schema.TypeString:
		return true
	case schema.TypeList, schema.TypeSet:
		return attr.AttributeSubType == schema.TypeString
	default:
		return false
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
