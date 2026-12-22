package sdk

import (
	"strings"

	"github.com/goccy/go-yaml"
)

// NormalizePolicyYamlDefinition parses the YAML body of a policy and renders it in a canonical YAML form
// (sorted mapping keys), so two bodies that differ only in outer whitespace, indentation width, comments, flow versus
// block style, quoting, or key order normalize to the same string. Values stay significant: a different value, a
// different case inside a value, or a different list order normalizes to a different string. An empty body, or one
// that has only comments, normalizes to an empty string. A body that is not a mapping, or that cannot be parsed,
// returns an error.
// Policies with a YAML body (feature policy, ingress policy) share it.
func NormalizePolicyYamlDefinition(definition string) (string, error) {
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
