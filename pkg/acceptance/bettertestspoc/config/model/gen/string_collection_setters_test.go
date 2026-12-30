package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_withStringCollectionSetters(t *testing.T) {
	original := stringCollectionSetters
	t.Cleanup(func() { stringCollectionSetters = original })
	stringCollectionSetters = map[string][]string{"Tag": {"allowed_values"}}

	model := ResourceConfigBuilderModel{Name: "Tag", Attributes: []ResourceConfigBuilderAttributeModel{
		{Name: "allowed_values", JsonName: "allowed_values", OriginalType: schema.TypeSet},
		{Name: "comment", JsonName: "comment", OriginalType: schema.TypeString},
	}}
	got := withStringCollectionSetters(model, "Tag")
	require.True(t, got.Attributes[0].StringElem)
	require.False(t, got.Attributes[1].StringElem)
	require.False(t, withStringCollectionSetters(model, "Unlisted").Attributes[0].StringElem)
}

func Test_validateStringCollectionSetters(t *testing.T) {
	collection := func(name string, attrType schema.ValueType, sub schema.ValueType, required bool) genhelpers.SchemaAttribute {
		return genhelpers.SchemaAttribute{Name: name, AttributeType: attrType, AttributeSubType: sub, Required: required}
	}
	original := stringCollectionSetters
	t.Cleanup(func() { stringCollectionSetters = original })
	validate := func(entries map[string][]string, attributes ...genhelpers.SchemaAttribute) {
		stringCollectionSetters = entries
		validateStringCollectionSetters([]genhelpers.ResourceSchemaDetails{{Name: "Widget", Attributes: attributes}})
	}

	require.NotPanics(t, func() {
		validate(map[string][]string{"Widget": {"names", "tags"}}, collection("names", schema.TypeList, schema.TypeString, false), collection("tags", schema.TypeSet, schema.TypeString, false))
	})
	require.PanicsWithValue(t, `string collection setters name the unknown resource "Missing"`, func() {
		validate(map[string][]string{"Missing": {"names"}})
	})
	require.PanicsWithValue(t, `string collection setters of "Widget" name the unknown attribute "other"`, func() {
		validate(map[string][]string{"Widget": {"other"}}, collection("names", schema.TypeList, schema.TypeString, false))
	})
	require.NotPanics(t, func() {
		validate(map[string][]string{"Widget": {"names"}}, collection("names", schema.TypeList, schema.TypeString, true))
	})
	require.PanicsWithValue(t, `string collection setters of "Widget" name "numbers", which is not a list or set of plain strings`, func() {
		validate(map[string][]string{"Widget": {"numbers"}}, collection("numbers", schema.TypeSet, schema.TypeInt, false))
	})
	require.Panics(t, func() {
		validate(map[string][]string{"Widget": {"comment"}}, collection("comment", schema.TypeString, schema.TypeInvalid, false))
	})
}
