package sdk

import (
	"strings"

	"github.com/goccy/go-yaml"
)

func (r *CreateFeaturePolicyRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

func (v *FeaturePolicyDetails) ID() SchemaObjectIdentifier {
	return v.Id
}

func validateFeaturePolicyDescribed(FeaturePolicyDetails) error {
	return nil
}

func ParseFeaturePolicyBlockedObjectTypesForCreationDescribed(value string) ([]FeaturePolicyObjectType, error) {
	result, err := parseEnumList(value, ToFeaturePolicyObjectType)
	return result, wrapParsingError("blocked_object_types_for_creation", err)
}

// ParseFeaturePolicyPolicyDefinitionDescribed returns the policy definition in the normalized form, because DESCRIBE returns
// the body exactly as it was sent, including the spaces that the SDK adds around it.
func ParseFeaturePolicyPolicyDefinitionDescribed(value string) (string, error) {
	result, err := NormalizeFeaturePolicyDefinition(value)
	return result, wrapParsingError("policy_definition", err)
}

// NormalizeFeaturePolicyDefinition parses the YAML body of a feature policy and renders it in a canonical YAML form
// (sorted mapping keys), so two bodies that differ only in outer whitespace, indentation width, comments, flow versus
// block style, quoting, or key order normalize to the same string. Values stay significant: a different value, a
// different case inside a value, or a different list order normalizes to a different string. An empty body, or one
// that has only comments, normalizes to an empty string. A body that is not a mapping, or that cannot be parsed,
// returns an error.
func NormalizeFeaturePolicyDefinition(definition string) (string, error) {
	data := strings.TrimSpace(definition)
	if data == "" {
		return "", nil
	}

	var m map[string]any
	if err := yaml.Unmarshal([]byte(data), &m); err != nil {
		return "", err
	}
	if len(m) == 0 {
		return "", nil
	}

	b, err := yaml.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
