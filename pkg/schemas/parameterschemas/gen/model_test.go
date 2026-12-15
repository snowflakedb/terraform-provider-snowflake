package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func widgetParameters() []ssot.ParameterDef {
	return []ssot.ParameterDef{
		{SqlName: "DATA_RETENTION_TIME_IN_DAYS"},
		{SqlName: "COMMENT_LIMIT"},
	}
}

func Test_modelFromParameters(t *testing.T) {
	model := modelFromParameters("Widget", widgetParameters(), nil)

	require.Equal(t, "Widget", model.Name)
	require.Equal(t, "widget", model.Prefix())
	require.Equal(t, []ParameterModel{
		{FieldName: "data_retention_time_in_days", SqlName: "DATA_RETENTION_TIME_IN_DAYS"},
		{FieldName: "comment_limit", SqlName: "COMMENT_LIMIT"},
	}, model.Parameters)
}

func Test_DefinitionTemplate(t *testing.T) {
	var out strings.Builder
	require.NoError(t, DefinitionTemplate.Execute(&out, modelFromParameters("Widget", widgetParameters(), nil)))

	rendered := out.String()
	require.Contains(t, rendered, "var ShowWidgetParametersSchema = map[string]*schema.Schema{")
	require.Contains(t, rendered, `"data_retention_time_in_days": schemas.ParameterListSchema,`)
	require.Contains(t, rendered, `"COMMENT_LIMIT",`)
	require.Contains(t, rendered, "func WidgetParametersToSchema(parameters []*sdk.Parameter, providerCtx *provider.Context) map[string]any {")
	require.Contains(t, rendered, "slices.Contains(widgetParameterNames, parameter.Key)")
}

func Test_modelFromParameters_acrossVariants(t *testing.T) {
	extra := ssot.ParameterDef{SqlName: "FALLBACK_WIDGET"}

	t.Run("the variants add parameters", func(t *testing.T) {
		model := modelFromParameters("Widget", widgetParameters(), append(widgetParameters(), extra))
		require.Len(t, model.Parameters, 2)
		require.Len(t, model.AcrossVariants, 3)
		require.Equal(t, ParameterModel{FieldName: "fallback_widget", SqlName: "FALLBACK_WIDGET"}, model.AcrossVariants[2])
	})
	t.Run("the variants add nothing", func(t *testing.T) {
		require.Empty(t, modelFromParameters("Widget", widgetParameters(), widgetParameters()).AcrossVariants)
	})
	t.Run("the template emits the union", func(t *testing.T) {
		var out strings.Builder
		require.NoError(t, DefinitionTemplate.Execute(&out, modelFromParameters("Widget", widgetParameters(), append(widgetParameters(), extra))))

		rendered := out.String()
		require.Contains(t, rendered, "func ShowAllWidgetParametersSchema() map[string]*schema.Schema {")
		require.Contains(t, rendered, `"fallback_widget": schemas.ParameterListSchema,`)
		require.Contains(t, rendered, "func AllWidgetParametersToSchema(parameters []*sdk.Parameter, providerCtx *provider.Context) map[string]any {")
	})
	t.Run("the template emits no union without variants", func(t *testing.T) {
		var out strings.Builder
		require.NoError(t, DefinitionTemplate.Execute(&out, modelFromParameters("Widget", widgetParameters(), widgetParameters())))
		require.NotContains(t, out.String(), "ShowAllWidget")
	})
}

func Test_mergeInputs(t *testing.T) {
	legacy := []ParametersSchemaInput{{Name: "Gadget"}, {Name: "Widget"}}

	t.Run("the legacy and the ssot objects", func(t *testing.T) {
		merged := mergeInputs(legacy[:1], []ParametersSchemaInput{{Name: "Widget"}})
		require.Equal(t, []string{"Gadget", "Widget"}, []string{merged[0].ObjectName(), merged[1].ObjectName()})
	})
	t.Run("an object that moved to ssot is removed from the legacy ones", func(t *testing.T) {
		require.Panics(t, func() { mergeInputs(legacy, []ParametersSchemaInput{{Name: "Widget"}}) })
	})
}

func Test_uniqueBySqlName(t *testing.T) {
	a, b := ssot.ParameterDef{SqlName: "A"}, ssot.ParameterDef{SqlName: "B"}
	require.Equal(t, []ssot.ParameterDef{a, b}, uniqueBySqlName([]ssot.ParameterDef{a, b, a, b}))
}
