package sdk

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_NormalizePolicyYamlDefinition(t *testing.T) {
	const definition = `conditions:
  - name: from_corp
    expression: "$CLIENT_IP IN ('203.0.113.0/24')"
actions:
  - type: allow request
    when_any: [from_corp]`
	want, err := NormalizePolicyYamlDefinition(definition)
	require.NoError(t, err)
	require.NotEmpty(t, want)

	t.Run("equivalent definitions", func(t *testing.T) {
		for name, other := range map[string]string{
			"outer whitespace": " \n" + definition + "\n ",
			"indentation width": `conditions:
    - name: from_corp
      expression: "$CLIENT_IP IN ('203.0.113.0/24')"
actions:
    - type: allow request
      when_any: [from_corp]`,
			"key order": `actions:
  - type: allow request
    when_any: [from_corp]
conditions:
  - name: from_corp
    expression: "$CLIENT_IP IN ('203.0.113.0/24')"`,
			"flow versus block": `conditions:
  - name: from_corp
    expression: "$CLIENT_IP IN ('203.0.113.0/24')"
actions:
  - type: allow request
    when_any:
      - from_corp`,
			"comments": "# a comment\n" + definition + "\n# another comment",
			"quoting": `conditions:
  - name: 'from_corp'
    expression: "$CLIENT_IP IN ('203.0.113.0/24')"
actions:
  - type: allow request
    when_any: [from_corp]`,
		} {
			t.Run(name, func(t *testing.T) {
				got, err := NormalizePolicyYamlDefinition(other)
				require.NoError(t, err)
				require.Equal(t, want, got)
			})
		}
	})

	t.Run("different definitions", func(t *testing.T) {
		for name, other := range map[string]string{
			"different value": `conditions:
  - name: from_corp
    expression: "$CLIENT_IP IN ('203.0.113.0/24')"
actions:
  - type: block request
    when_any: [from_corp]`,
			"different case": `conditions:
  - name: from_corp
    expression: "$client_ip IN ('203.0.113.0/24')"
actions:
  - type: allow request
    when_any: [from_corp]`,
			"different list items": `conditions:
  - name: from_corp
    expression: "$CLIENT_IP IN ('203.0.113.0/24')"
actions:
  - type: allow request
    when_any: [from_corp, other]`,
			"missing key": `actions:
  - type: allow request
    when_any: [from_corp]`,
		} {
			t.Run(name, func(t *testing.T) {
				got, err := NormalizePolicyYamlDefinition(other)
				require.NoError(t, err)
				require.NotEqual(t, want, got)
			})
		}
	})

	t.Run("empty and comment only definitions", func(t *testing.T) {
		for _, empty := range []string{"", "  \n\t ", "# only a comment"} {
			got, err := NormalizePolicyYamlDefinition(empty)
			require.NoError(t, err)
			require.Empty(t, got)
		}
	})

	t.Run("invalid definitions return an error", func(t *testing.T) {
		for _, invalid := range []string{"{broken", "conditions: [unclosed", "- a\n- b"} {
			_, err := NormalizePolicyYamlDefinition(invalid)
			require.Error(t, err, invalid)
		}
	})
}
