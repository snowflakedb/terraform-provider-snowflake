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
	model := modelFromParameters("Widget", widgetParameters())

	require.Equal(t, "Widget", model.Name)
	require.Equal(t, "widget", model.Prefix())
	require.Equal(t, []ParameterModel{
		{FieldName: "data_retention_time_in_days", SqlName: "DATA_RETENTION_TIME_IN_DAYS"},
		{FieldName: "comment_limit", SqlName: "COMMENT_LIMIT"},
	}, model.Parameters)
}

func Test_DefinitionTemplate(t *testing.T) {
	var out strings.Builder
	require.NoError(t, DefinitionTemplate.Execute(&out, modelFromParameters("Widget", widgetParameters())))

	rendered := out.String()
	require.Contains(t, rendered, "var ShowWidgetParametersSchema = map[string]*schema.Schema{")
	require.Contains(t, rendered, `"data_retention_time_in_days": schemas.ParameterListSchema,`)
	require.Contains(t, rendered, `"COMMENT_LIMIT",`)
	require.Contains(t, rendered, "func WidgetParametersToSchema(parameters []*sdk.Parameter, providerCtx *provider.Context) map[string]any {")
	require.Contains(t, rendered, "slices.Contains(widgetParameterNames, parameter.Key)")
}
