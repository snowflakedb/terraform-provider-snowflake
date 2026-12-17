package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func helperNames(helpers []FilterHelper) []string {
	names := make([]string, len(helpers))
	for i, helper := range helpers {
		names[i] = helper.Name
	}
	return names
}

func renderFilters(t *testing.T, model DatasourceModel) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, FiltersTemplate.Execute(&b, model))
	return b.String()
}

func Test_FilterHelpersFor(t *testing.T) {
	t.Run("no block filters", func(t *testing.T) {
		require.Empty(t, FilterHelpersFor(ssot.DataSourceFilters{Like: true, StartsWith: true, Terse: true, History: true}))
	})
	t.Run("in", func(t *testing.T) {
		require.Equal(t, []string{"EmptyIn", "InDatabase", "InSchema", "InAccount"}, helperNames(FilterHelpersFor(ssot.DataSourceFilters{In: ssot.DataSourceInPlain})))
	})
	t.Run("extended in", func(t *testing.T) {
		require.Equal(t,
			[]string{"EmptyIn", "InDatabase", "InSchema", "InAccount", "InApplication", "InApplicationPackage"},
			helperNames(FilterHelpersFor(ssot.DataSourceFilters{In: ssot.DataSourceInExtended})),
		)
	})
	t.Run("extended in without schema", func(t *testing.T) {
		require.Equal(t,
			[]string{"EmptyIn", "InDatabase", "InAccount", "InApplication", "InApplicationPackage"},
			helperNames(FilterHelpersFor(ssot.DataSourceFilters{In: ssot.DataSourceInExtendedWithoutSchema})),
		)
	})
	t.Run("in account is a plain attribute", func(t *testing.T) {
		require.Empty(t, FilterHelpersFor(ssot.DataSourceFilters{In: ssot.DataSourceInAccount}))
	})
	t.Run("on", func(t *testing.T) {
		require.Equal(t, []string{"EmptyOn", "OnAccount", "OnUser"}, helperNames(FilterHelpersFor(ssot.DataSourceFilters{On: ssot.DataSourceOnPlain})))
	})
	t.Run("on with application", func(t *testing.T) {
		require.Equal(t, []string{"EmptyOn", "OnAccount", "OnApplication"}, helperNames(FilterHelpersFor(ssot.DataSourceFilters{On: ssot.DataSourceOnWithApplication})))
	})
	t.Run("limit", func(t *testing.T) {
		require.Equal(t, []string{"Limit", "RowsAndFrom"}, helperNames(FilterHelpersFor(ssot.DataSourceFilters{Limit: true})))
	})
}

func Test_ModelFromSsotObject_filterHelpers(t *testing.T) {
	model := ModelFromSsotObject(widgetObject(ssot.SdkShow(ssot.SdkShowOptionalLike(), ssot.SdkShowOptionalIn(), ssot.SdkShowOptionalLimit())))

	require.Equal(t, []string{"EmptyIn", "InDatabase", "InSchema", "InAccount", "Limit", "RowsAndFrom"}, helperNames(model.FilterHelpers))
	require.Empty(t, ModelFromSsotObject(widgetObject(ssot.SdkShow(ssot.SdkShowOptionalLike()))).FilterHelpers)
}

func Test_FiltersTemplate(t *testing.T) {
	model := DatasourceModel{FilterHelpers: FilterHelpersFor(ssot.DataSourceFilters{In: ssot.DataSourceInExtended, On: ssot.DataSourceOnPlain, Limit: true})}
	model.Name = "Widgets"

	got := renderFilters(t, model)

	require.Contains(t, got, `func (w *WidgetsModel) WithEmptyIn() *WidgetsModel {`)
	require.Contains(t, got, `func (w *WidgetsModel) WithInDatabase(databaseId sdk.AccountObjectIdentifier) *WidgetsModel {`)
	require.Contains(t, got, `"database": tfconfig.StringVariable(databaseId.Name()),`)
	require.Contains(t, got, `"schema": tfconfig.StringVariable(schemaId.FullyQualifiedName()),`)
	require.Contains(t, got, `"account": tfconfig.BoolVariable(true),`)
	require.Contains(t, got, `"application_package": tfconfig.StringVariable(applicationPackageId.Name()),`)
	require.Contains(t, got, `return w.WithOnValue(`)
	require.Contains(t, got, `"user": tfconfig.StringVariable(userId.Name()),`)
	require.Contains(t, got, `func (w *WidgetsModel) WithRowsAndFrom(rows int, from string) *WidgetsModel {`)
	require.Contains(t, got, `"rows": tfconfig.IntegerVariable(rows),`)
	require.Contains(t, got, `"from": tfconfig.StringVariable(from),`)
	require.NotContains(t, got, "WithOnApplication")
}

func Test_FiltersTemplate_withoutHelpers(t *testing.T) {
	model := DatasourceModel{}
	model.Name = "Widgets"

	require.NotContains(t, renderFilters(t, model), "func ")
}
