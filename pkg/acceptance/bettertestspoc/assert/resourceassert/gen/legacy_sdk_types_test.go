package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_modelFromResourceSchemaDetails_sdkTypeHints(t *testing.T) {
	details := genhelpers.ResourceSchemaDetails{Name: "Widget", Attributes: []genhelpers.SchemaAttribute{
		{Name: "name", AttributeType: schema.TypeString, Required: true},
		{Name: "log_level", AttributeType: schema.TypeString},
		{Name: "network_policy", AttributeType: schema.TypeString},
		{Name: "families", AttributeType: schema.TypeList, AttributeSubType: schema.TypeString},
		{Name: "tags", AttributeType: schema.TypeSet, AttributeSubType: schema.TypeString},
		{Name: "comment", AttributeType: schema.TypeString},
	}}
	hints := genhelpers.SdkTypeHints{"Widget": {
		"log_level":      genhelpers.EnumHint("LogLevel"),
		"network_policy": genhelpers.IdentifierHint("AccountObjectIdentifier"),
		"families":       genhelpers.EnumHint("PoolFamily"),
		"tags":           genhelpers.IdentifierHint("SchemaObjectIdentifier"),
	}}

	model := modelFromResourceSchemaDetails(details, hints, nil, nil)
	byName := map[string]ResourceAttributeAssertionModel{}
	for _, attr := range model.Attributes {
		byName[attr.Name] = attr
	}
	require.Equal(t, genhelpers.SdkValueType{SdkType: "sdk.LogLevel", SdkKind: "enum"}, byName["log_level"].SdkValueType)
	require.Empty(t, byName["comment"].SdkValueType)

	t.Run("without hints the model is untyped", func(t *testing.T) {
		for _, attr := range modelFromResourceSchemaDetails(details, nil, nil, nil).Attributes {
			require.Empty(t, attr.SdkValueType, attr.Name)
		}
		for _, attr := range ModelFromResourceSchemaDetails(details, nil, nil).Attributes {
			require.Empty(t, attr.SdkValueType, attr.Name)
		}
	})

	t.Run("the template emits the typed variants", func(t *testing.T) {
		var out strings.Builder
		require.NoError(t, AssertionsTemplate.Execute(&out, model))
		require.Contains(t, out.String(), "HasLogLevelEnum(expected sdk.LogLevel)")
		require.Contains(t, out.String(), "HasNetworkPolicySdk(expected sdk.AccountObjectIdentifier)")
		require.Contains(t, out.String(), "HasFamiliesEnum(expected ...sdk.PoolFamily)")
		require.Contains(t, out.String(), "ListContainsExactlyStringValuesInOrder(\"families\"")
		require.Contains(t, out.String(), "HasTagsSdk(expected ...sdk.SchemaObjectIdentifier)")
		require.Contains(t, out.String(), "SetContainsExactlyStringValues(\"tags\"")
		require.Contains(t, out.String(), "value.FullyQualifiedName()")
		require.NotContains(t, out.String(), "HasCommentEnum")
	})
}
