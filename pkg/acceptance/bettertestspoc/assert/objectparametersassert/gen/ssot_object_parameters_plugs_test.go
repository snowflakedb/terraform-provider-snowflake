package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/stretchr/testify/require"
)

func Test_objectParametersFromSsot_schema(t *testing.T) {
	objectAssertions := objectParametersFromSsot(defs.Schema, catalogParameters(defs.Schema))
	resourceAssertions := objectParametersFromSsot(defs.Schema, defs.ResourceParameters(defs.Schema))

	require.Equal(t, objectAssertions, resourceAssertions, "every schema parameter is a resource parameter")
	require.Equal(t, "Schema", objectAssertions.Name)
	require.Equal(t, "sdk.DatabaseObjectIdentifier", objectAssertions.IdType)
	require.Empty(t, objectAssertions.ParameterConstantPrefix)
	require.Empty(t, objectAssertions.ObjectTypeName)
	require.Len(t, objectAssertions.Parameters, len(defs.ParameterDefsForLevel(ssot.ParameterLevelSchema)))
}

func Test_objectParametersFromSsot_variantUsesBaseNames(t *testing.T) {
	base := ssot.Object{Name: "Warehouse"}
	obj := ssot.Object{
		Name:       "WarehouseAdaptive",
		IdType:     "AccountObjectIdentifier",
		Variant:    &ssot.ObjectVariant{Of: &base},
		Generators: []ssot.GeneratorOption{ssot.WithObjectParametersAssert()},
	}
	got := objectParametersFromSsot(obj, nil)
	require.Equal(t, "WarehouseAdaptive", got.Name)
	require.Equal(t, "Warehouse", got.ParameterConstantPrefix)
	require.Equal(t, "Warehouse", got.ObjectTypeName)
}

func Test_schemaIsOptedIntoBothParameterAssertionGenerators(t *testing.T) {
	require.Contains(t, parameterObjectNames(SnowflakeObjectParametersForAssertions()), "Schema")
	require.Contains(t, parameterObjectNames(SnowflakeResourceParametersForAssertions()), "Schema")
}

func Test_SnowflakeResourceParametersForAssertions_usesResourceParameters(t *testing.T) {
	// A table resource exposes three of the table parameters, and the object assertions keep the whole level.
	byName := func(parameters []SnowflakeObjectParameters) map[string]SnowflakeObjectParameters {
		out := make(map[string]SnowflakeObjectParameters, len(parameters))
		for _, p := range parameters {
			out[p.ObjectName()] = p
		}
		return out
	}
	resourceTable := byName(SnowflakeResourceParametersForAssertions())["Table"]
	require.Len(t, resourceTable.Parameters, len(defs.Table.ResourceParameters))
	require.Less(t, len(resourceTable.Parameters), len(catalogParameters(defs.Table)))
	require.NotContains(t, parameterObjectNames(SnowflakeObjectParametersForAssertions()), "CodeBundle", "no parameters at its level")
}

func parameterObjectNames(parameters []SnowflakeObjectParameters) []string {
	return collections.Map(parameters, func(p SnowflakeObjectParameters) string { return p.ObjectName() })
}

func Test_objectParametersFromSsot_dataSourceName(t *testing.T) {
	require.Equal(t, "Schemas", objectParametersFromSsot(defs.Schema, catalogParameters(defs.Schema)).DataSourceName)
	require.Equal(t, "Warehouses", objectParametersFromSsot(defs.Warehouse, catalogParameters(defs.Warehouse)).DataSourceName)
	require.Empty(t, objectParametersFromSsot(defs.WarehouseInteractive, catalogParameters(defs.WarehouseInteractive)).DataSourceName, "a variant is covered by its base")
}

func Test_SnowflakeResourceParametersForAssertions_baseOfVariantsAssertsAllVariantParameters(t *testing.T) {
	byName := func(parameters []SnowflakeObjectParameters) SnowflakeObjectParameters {
		for _, p := range parameters {
			if p.ObjectName() == "Warehouse" {
				return p
			}
		}
		t.Fatal("Warehouse not found")
		return SnowflakeObjectParameters{}
	}
	resourceWarehouse := byName(SnowflakeResourceParametersForAssertions())
	objectWarehouse := byName(SnowflakeObjectParametersForAssertions())

	require.Len(t, resourceWarehouse.Parameters, len(defs.ParameterDefsForLevels(defs.Warehouse.ShowParametersLevels(defs.VariantsOf(defs.Warehouse))...)))
	require.Len(t, objectWarehouse.Parameters, len(defs.ParameterDefsForLevel(defs.Warehouse.ParameterLevel())), "real warehouse parameters stay at the level of the object")
	require.Greater(t, len(resourceWarehouse.Parameters), len(objectWarehouse.Parameters))
}
