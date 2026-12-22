package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/stretchr/testify/require"
)

func Test_withLegacySdkTypes(t *testing.T) {
	newDetails := func() []SdkObjectShowOutputDetails {
		return []SdkObjectShowOutputDetails{{SdkObjectDetails: genhelpers.SdkObjectDetails{StructDetails: genhelpers.StructDetails{
			Name: "sdk.Widget",
			Fields: []genhelpers.Field{
				{Name: "Kind", ConcreteType: "string", UnderlyingType: "string"},
				{Name: "Count", ConcreteType: "int", UnderlyingType: "int"},
				{Name: "Comment", ConcreteType: "string", UnderlyingType: "string"},
			},
		}}}}
	}
	notFromSsot := func(string) bool { return false }

	t.Run("types the hinted string field and renders the typed variant", func(t *testing.T) {
		hints := map[string]map[string]genhelpers.SdkTypeHint{"Widget": {"Kind": genhelpers.EnumHint("PolicyKind")}}
		model := ModelFromSdkObjectDetails(withLegacySdkTypes(newDetails(), hints, notFromSsot)[0], nil, nil)
		byName := map[string]ResourceShowOutputAssertionModel{}
		for _, attr := range model.Attributes {
			byName[attr.Name] = attr
		}
		require.Equal(t, "sdk.PolicyKind", byName["Kind"].EnumType)
		require.Empty(t, byName["Comment"].EnumType)
		require.Empty(t, byName["Count"].EnumType)

		var out strings.Builder
		require.NoError(t, AssertionsTemplate.Execute(&out, model))
		require.Contains(t, out.String(), "HasKindEnum(expected sdk.PolicyKind)")
		require.Contains(t, out.String(), `StringValueSet("kind", string(expected))`)
		require.Contains(t, out.String(), "HasKind(expected string)")
		require.NotContains(t, out.String(), "HasCommentEnum")
	})

	t.Run("without hints the model is untyped", func(t *testing.T) {
		model := ModelFromSdkObjectDetails(withLegacySdkTypes(newDetails(), nil, notFromSsot)[0], nil, nil)
		for _, attr := range model.Attributes {
			require.Empty(t, attr.EnumType, attr.Name)
		}
	})

	tests := map[string]struct {
		hints map[string]map[string]genhelpers.SdkTypeHint
		ssot  func(string) bool
		want  string
	}{
		"unknown struct":      {hints: map[string]map[string]genhelpers.SdkTypeHint{"Missing": {"Kind": genhelpers.EnumHint("X")}}, want: "no output assertion of the sdk struct"},
		"unknown field":       {hints: map[string]map[string]genhelpers.SdkTypeHint{"Widget": {"Missing": genhelpers.EnumHint("X")}}, want: `has no field "Missing"`},
		"field is not string": {hints: map[string]map[string]genhelpers.SdkTypeHint{"Widget": {"Count": genhelpers.EnumHint("X")}}, want: "not a string"},
		"not an enum hint":    {hints: map[string]map[string]genhelpers.SdkTypeHint{"Widget": {"Kind": genhelpers.IdentifierHint("X")}}, want: "needs an enum hint"},
		"generated from ssot": {hints: map[string]map[string]genhelpers.SdkTypeHint{"Widget": {"Kind": genhelpers.EnumHint("X")}}, ssot: func(name string) bool { return name == "sdk.Widget" }, want: "generated from ssot"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ssot := tt.ssot
			if ssot == nil {
				ssot = notFromSsot
			}
			func() {
				defer func() { require.Contains(t, recover(), tt.want) }()
				withLegacySdkTypes(newDetails(), tt.hints, ssot)
			}()
		})
	}
}
