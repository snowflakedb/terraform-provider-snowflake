package gen

import (
	"strings"
	"testing"

	resourceassertgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert/gen"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_modelFromResourceSchemaDetails_sdkTypeHints(t *testing.T) {
	details := genhelpers.ResourceSchemaDetails{Name: "Widget", Attributes: []genhelpers.SchemaAttribute{
		{Name: "name", AttributeType: schema.TypeString, Required: true},
		{Name: "log_level", AttributeType: schema.TypeString},
		{Name: "size", AttributeType: schema.TypeString, Required: true},
		{Name: "network_policy", AttributeType: schema.TypeString},
		{Name: "families", AttributeType: schema.TypeSet, AttributeSubType: schema.TypeString},
		{Name: "comment", AttributeType: schema.TypeString},
	}}
	hints := genhelpers.SdkTypeHints{"Widget": {
		"log_level":      genhelpers.EnumHint("LogLevel"),
		"size":           genhelpers.EnumHint("WarehouseSize"),
		"network_policy": genhelpers.IdentifierHint("AccountObjectIdentifier"),
		"families":       genhelpers.EnumHint("PoolFamily"),
	}}

	model := modelFromResourceSchemaDetails(details, hints, nil, nil)
	byName := map[string]ResourceConfigBuilderAttributeModel{}
	for _, attr := range model.Attributes {
		byName[attr.Name] = attr
	}
	require.Equal(t, genhelpers.SdkValueType{SdkType: "sdk.LogLevel", SdkKind: "enum"}, byName["log_level"].SdkValueType)
	require.Equal(t, genhelpers.SdkValueType{SdkType: "sdk.AccountObjectIdentifier", SdkKind: "identifier"}, byName["network_policy"].SdkValueType)
	require.Equal(t, genhelpers.SdkValueType{SdkType: "sdk.PoolFamily", SdkKind: "enum"}, byName["families"].SdkValueType)
	require.Empty(t, byName["comment"].SdkValueType)
	require.Empty(t, byName["name"].SdkValueType)

	t.Run("without hints the model is untyped", func(t *testing.T) {
		for _, attr := range modelFromResourceSchemaDetails(details, nil, nil, nil).Attributes {
			require.Empty(t, attr.SdkValueType, attr.Name)
		}
		for _, attr := range ModelFromResourceSchemaDetails(details, nil, nil).Attributes {
			require.Empty(t, attr.SdkValueType, attr.Name)
		}
	})

	t.Run("the templates emit the typed variants", func(t *testing.T) {
		var definition, builders strings.Builder
		require.NoError(t, DefinitionTemplate.Execute(&definition, model))
		require.NoError(t, BuildersTemplate.Execute(&builders, model))
		require.Contains(t, builders.String(), "WithLogLevelEnum(logLevel sdk.LogLevel)")
		require.Contains(t, builders.String(), "WithNetworkPolicySdk(networkPolicy sdk.AccountObjectIdentifier)")
		require.Contains(t, builders.String(), "WithFamiliesEnum(families ...sdk.PoolFamily)")
		// A required enum is typed in the constructor, while a required string without a hint is not.
		require.Contains(t, definition.String(), "size sdk.WarehouseSize,")
		require.Contains(t, definition.String(), "name string,")
		require.Contains(t, definition.String(), "WithSizeEnum(size)")
	})
}

func Test_legacySdkTypes_modelAndAssertionTablesAreEqual(t *testing.T) {
	require.Equal(t, resourceassertgen.LegacySdkTypes(), LegacySdkTypes())
}
