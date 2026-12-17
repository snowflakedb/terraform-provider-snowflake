package gen

import (
	"testing"

	resourcemodelgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model/gen"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func widgetObject(sdkOptions ...ssot.SdkOption) ssot.Object {
	return ssot.Object{
		Name:       "Widget",
		NamePlural: "Widgets",
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{{Name: "name", Readonly: true}}},
		Describe:   ssot.OutputSpec{Columns: []*ssot.Attribute{{Name: "created_on", Readonly: true}}},
		Generators: []ssot.GeneratorOption{ssot.WithSdk(sdkOptions...), ssot.WithDataSource(), ssot.WithDataSourceModel()},
	}
}

func attributeNames(model DatasourceModel) []string {
	names := make([]string, len(model.Attributes))
	for i, attribute := range model.Attributes {
		names[i] = attribute.JsonName
	}
	return names
}

func Test_ModelFromSsotObject_attributes(t *testing.T) {
	model := ModelFromSsotObject(widgetObject(
		ssot.SdkShow(ssot.SdkShowOptionalLike(), ssot.SdkShowOptionalExtendedIn(), ssot.SdkShowOptionalStartsWith(), ssot.SdkShowOptionalLimit()),
		ssot.SdkDescribe(),
		ssot.SdkShowParameters(),
	))

	require.Equal(t, "Widgets", model.Name)
	require.Equal(t, []string{"in", "like", "limit", "starts_with", "widgets", "with_describe", "with_parameters"}, attributeNames(model), "sorted by name, the switches among them")

	byName := map[string]resourcemodelgen.ResourceConfigBuilderAttributeModel{}
	for _, attribute := range model.Attributes {
		byName[attribute.JsonName] = attribute
	}
	require.Equal(t, schema.TypeString, byName["like"].OriginalType)
	require.Equal(t, "StringVariable", byName["like"].VariableMethod)
	require.Equal(t, schema.TypeBool, byName["with_describe"].OriginalType)
	require.Equal(t, "BoolVariable", byName["with_describe"].VariableMethod)
	require.Equal(t, schema.TypeList, byName["in"].OriginalType, "a block has no With method")
	require.Empty(t, byName["in"].VariableMethod)
	require.Equal(t, schema.TypeList, byName["widgets"].OriginalType)
}

func Test_ModelFromSsotObject_theSwitchesFollowTheSdk(t *testing.T) {
	require.Equal(t, []string{"widgets"}, attributeNames(ModelFromSsotObject(widgetObject(ssot.SdkShow()))))
	require.Equal(t, []string{"widgets", "with_describe"}, attributeNames(ModelFromSsotObject(widgetObject(ssot.SdkShow(), ssot.SdkDescribe()))))
	require.Equal(t, []string{"widgets", "with_parameters"}, attributeNames(ModelFromSsotObject(widgetObject(ssot.SdkShow(), ssot.SdkShowParameters()))))
}

func Test_mergeModels(t *testing.T) {
	named := func(name string) DatasourceModel {
		return DatasourceModel{ResourceConfigBuilderModel: resourcemodelgen.ResourceConfigBuilderModel{Name: name}}
	}
	legacy := []DatasourceModel{named("Gadgets"), named("Widgets")}
	adapted := []DatasourceModel{named("Widgets")}

	require.Len(t, mergeModels(legacy[:1], adapted), 2)
	require.Panics(t, func() { mergeModels(legacy, adapted) }, "an object that moved to ssot is removed from the legacy ones")
}

func Test_legacyModels(t *testing.T) {
	details := []genhelpers.ResourceSchemaDetails{{Name: "Gadgets"}, {Name: "Widgets"}}

	t.Run("the listed helpers go to their object", func(t *testing.T) {
		models := legacyModels(details, map[string][]FilterHelper{"Widgets": {FilterInDatabase, FilterLimit}})

		require.Empty(t, models[0].FilterHelpers)
		require.Equal(t, []string{"InDatabase", "Limit"}, helperNames(models[1].FilterHelpers))
	})
	t.Run("an object that is not a legacy one panics", func(t *testing.T) {
		require.Panics(t, func() { legacyModels(details, map[string][]FilterHelper{"Sprockets": {FilterLimit}}) })
	})
}
