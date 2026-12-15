//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_IcebergTables_BasicUseCase(t *testing.T) {
	table, tableCleanup := testClient().IcebergTable.Create(t)
	t.Cleanup(tableCleanup)

	id := table.ID()

	datasourceModel := datasourcemodel.IcebergTables("test").
		WithLike(id.Name()).
		WithInSchema(id.SchemaId())
	datasourceModelWithoutDescribe := datasourcemodel.IcebergTables("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInSchema(id.SchemaId())
	datasourceModelWithoutParameters := datasourcemodel.IcebergTables("test").
		WithWithParameters(false).
		WithLike(id.Name()).
		WithInSchema(id.SchemaId())

	showOutputAssertions := resourceshowoutputassert.IcebergTablesDatasourceShowOutput(t, datasourceModel.DatasourceReference()).
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasIcebergTableType(sdk.IcebergTableTypeManaged).
		HasCanWriteMetadata(true).
		HasAutoRefreshStatusEmpty()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, datasourceModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(datasourceModel.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(datasourceModel.DatasourceReference(), "iceberg_tables.0.describe_output.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(datasourceModel.DatasourceReference(), "iceberg_tables.0.parameters.#", "1")),
					showOutputAssertions,
					resourceshowoutputassert.IcebergTablesDatasourceDescribeOutput(t, datasourceModel.DatasourceReference()).
						HasName("ID"),
				),
			},
			{
				Config: accconfig.FromModels(t, datasourceModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(datasourceModelWithoutDescribe.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(datasourceModelWithoutDescribe.DatasourceReference(), "iceberg_tables.0.describe_output.#", "0")),
				),
			},
			{
				Config: accconfig.FromModels(t, datasourceModelWithoutParameters),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(datasourceModelWithoutParameters.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(datasourceModelWithoutParameters.DatasourceReference(), "iceberg_tables.0.parameters.#", "0")),
				),
			},
		},
	})
}

func TestAcc_IcebergTables_Filtering(t *testing.T) {
	prefix := testClient().Ids.Alpha()
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)

	_, cleanup1 := testClient().IcebergTable.CreateWithRequest(
		t, sdk.NewCreateIcebergTableRequest(id1,
			sdk.IcebergTableColumnsAndConstraintsRequest{Columns: []sdk.IcebergTableColumnRequest{{Name: "ID", ColumnType: testdatatypes.DataTypeNumber}}}),
	)
	t.Cleanup(cleanup1)
	_, cleanup2 := testClient().IcebergTable.CreateWithRequest(
		t, sdk.NewCreateIcebergTableRequest(id2,
			sdk.IcebergTableColumnsAndConstraintsRequest{Columns: []sdk.IcebergTableColumnRequest{{Name: "ID", ColumnType: testdatatypes.DataTypeNumber}}}),
	)
	t.Cleanup(cleanup2)

	modelByPrefix := datasourcemodel.IcebergTables("by_prefix").
		WithLike(prefix + "%").
		WithInSchema(id1.SchemaId())
	modelById1 := datasourcemodel.IcebergTables("by_id1").
		WithLike(id1.Name()).
		WithInSchema(id1.SchemaId())
	modelBySchema := datasourcemodel.IcebergTables("by_schema").
		WithInSchema(id1.SchemaId()).
		WithStartsWith(prefix)
	modelInDatabase := datasourcemodel.IcebergTables("in_database").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId())
	modelWithLimit := datasourcemodel.IcebergTables("with_limit").
		WithLike(prefix + "%").
		WithInSchema(id1.SchemaId()).
		WithLimit(1)
	modelNoResults := datasourcemodel.IcebergTables("no_results").
		WithLike("non_existent_%").
		WithInSchema(id1.SchemaId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, modelByPrefix, modelById1, modelBySchema, modelInDatabase, modelWithLimit, modelNoResults),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(modelByPrefix.DatasourceReference(), "iceberg_tables.#", "2")),
					assert.Check(resource.TestCheckResourceAttr(modelById1.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(modelBySchema.DatasourceReference(), "iceberg_tables.#", "2")),
					assert.Check(resource.TestCheckResourceAttr(modelInDatabase.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(modelWithLimit.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(modelNoResults.DatasourceReference(), "iceberg_tables.#", "0")),
				),
			},
		},
	})
}

// SNOW-4757913: SHOW ICEBERG TABLES returns a non-JSON placeholder as partition_specs (and -1 as current_partition_spec_id) when Snowflake cannot build the
// partition specs of a table, which used to fail the whole data source. Snowflake builds the specs from the current schema, so adding a column named like
// the field of a non-identity partition (here, "CREATION_TIME_day" for DAY(CREATION_TIME)) makes it return the placeholder, without any external storage.
func TestAcc_IcebergTables_PartitionSpecsUnavailable_migrateFromVersion_2_25_0(t *testing.T) {
	prefix := testClient().Ids.Alpha()
	clashingId := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	healthyId := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)

	createPartitionedTable := func(id sdk.SchemaObjectIdentifier) func() {
		_, cleanup := testClient().IcebergTable.CreateWithRequest(
			t, sdk.NewCreateIcebergTableRequest(id, sdk.IcebergTableColumnsAndConstraintsRequest{Columns: []sdk.IcebergTableColumnRequest{
				{Name: "COUNTRY_CODE", ColumnType: testdatatypes.DataTypeVarcharIceberg},
				{Name: "CREATION_TIME", ColumnType: testdatatypes.DataTypeTimestampNTZ_6},
			}}).WithPartitionBy([]sdk.IcebergTablePartitionExpressionRequest{
				{Identity: sdk.Pointer("COUNTRY_CODE")},
				{Day: &sdk.IcebergTablePartitionDayRequest{Args: sdk.IcebergTablePartitionTimeArgsRequest{Column: "CREATION_TIME"}}},
			}),
		)
		return cleanup
	}
	t.Cleanup(createPartitionedTable(clashingId))
	t.Cleanup(createPartitionedTable(healthyId))

	// The partition field of DAY(CREATION_TIME) is named CREATION_TIME_day, so Snowflake can no longer build the specs of the table.
	testClient().IcebergTable.Alter(t, sdk.NewAlterIcebergTableRequest(clashingId).
		WithAddColumnAction(*sdk.NewIcebergTableAddColumnActionRequest("CREATION_TIME_day", testdatatypes.DataTypeVarcharIceberg)))

	allTablesModel := datasourcemodel.IcebergTables("all").
		WithLike(prefix + "%").
		WithInSchema(clashingId.SchemaId())
	clashingTableModel := datasourcemodel.IcebergTables("clashing").
		WithLike(clashingId.Name()).
		WithInSchema(clashingId.SchemaId())
	healthyTableModel := datasourcemodel.IcebergTables("healthy").
		WithLike(healthyId.Name()).
		WithInSchema(healthyId.SchemaId())

	providerModel := providermodel.SnowflakeProvider().
		WithPreviewFeaturesEnabled(string(previewfeatures.IcebergTablesDatasource))

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// In v2.25.0 the data source fails for the whole schema, because of the one table with unavailable partition specs.
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.25.0"),
				Config:            accconfig.FromModels(t, providerModel, allTablesModel),
				ExpectError:       regexp.MustCompile(`failed to unmarshal PartitionSpecs: invalid character 'E' looking for beginning of value`),
			},
			// The current version reads all the tables.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, allTablesModel, clashingTableModel, healthyTableModel),
				Check: assertThat(
					t,
					// A table with unavailable partition specs does not fail the read of the other tables.
					assert.Check(resource.TestCheckResourceAttr(allTablesModel.DatasourceReference(), "iceberg_tables.#", "2")),
					assert.Check(resource.TestCheckResourceAttr(clashingTableModel.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(clashingTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.name", clashingId.Name())),
					assert.Check(resource.TestCheckResourceAttr(clashingTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.current_partition_spec_id", "-1")),
					assert.Check(resource.TestCheckResourceAttr(clashingTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.partition_specs.#", "0")),
					assert.Check(resource.TestCheckResourceAttr(healthyTableModel.DatasourceReference(), "iceberg_tables.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(healthyTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.name", healthyId.Name())),
					assert.Check(resource.TestCheckResourceAttr(healthyTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.current_partition_spec_id", "0")),
					assert.Check(resource.TestCheckResourceAttr(healthyTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.partition_specs.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(healthyTableModel.DatasourceReference(), "iceberg_tables.0.show_output.0.partition_specs.0.fields.#", "2")),
				),
			},
		},
	})
}

func TestAcc_IcebergTables_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, datasourcemodel.IcebergTables("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}
