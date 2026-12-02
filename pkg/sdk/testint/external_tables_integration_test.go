//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_ExternalTables(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	stage, stageCleanup := testClientHelper().Stage.CreateStageWithURL(t)
	t.Cleanup(stageCleanup)

	tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)

	defaultColumns := func() []sdk.ExternalTableColumnRequest {
		return []sdk.ExternalTableColumnRequest{
			*sdk.NewExternalTableColumnRequest("filename", testdatatypes.DataTypeString, *sdk.NewAsExpressionRequest("metadata$filename::string")),
			*sdk.NewExternalTableColumnRequest("city", testdatatypes.DataTypeString, *sdk.NewAsExpressionRequest("value:city:findname::string")),
			*sdk.NewExternalTableColumnRequest("time", testdatatypes.DataTypeTimestampLTZ, *sdk.NewAsExpressionRequest("to_timestamp_ltz(value:time::int)")),
			*sdk.NewExternalTableColumnRequest("weather", testdatatypes.DataTypeVariant, *sdk.NewAsExpressionRequest("value:weather::variant")),
		}
	}

	columns := defaultColumns()
	columnsWithPartition := append(defaultColumns(), []sdk.ExternalTableColumnRequest{
		*sdk.NewExternalTableColumnRequest("weather_date", testdatatypes.DataTypeDate, *sdk.NewAsExpressionRequest("to_date(to_timestamp(value:time::int))")),
		*sdk.NewExternalTableColumnRequest("part_date", testdatatypes.DataTypeDate, *sdk.NewAsExpressionRequest("parse_json(metadata$external_table_partition):weather_date::date")),
	}...)

	minimalCreateExternalTableReq := func(id sdk.SchemaObjectIdentifier) *sdk.CreateExternalTableRequest {
		return sdk.NewCreateExternalTableRequest(
			id,
			stage.Location(),
		).WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithFileFormatType(sdk.ExternalTableFileFormatTypeJson))
	}

	createExternalTableWithManualPartitioningReq := func(id sdk.SchemaObjectIdentifier) *sdk.CreateWithManualPartitioningExternalTableRequest {
		return sdk.NewCreateWithManualPartitioningExternalTableRequest(
			id,
			stage.Location(),
		).
			WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithFileFormatType(sdk.ExternalTableFileFormatTypeJson)).
			WithOrReplace(true).
			WithColumns(columnsWithPartition).
			WithPartitionBy([]string{"part_date"}).
			WithCopyGrants(true).
			WithComment("some_comment").
			WithTag([]sdk.TagAssociation{{Name: tag.ID(), Value: "tag-value"}})
	}

	t.Run("Create: minimal", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, minimalCreateExternalTableReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		externalTable, err := client.ExternalTables.ShowByID(ctx, externalTableID)
		require.NoError(t, err)
		assert.Equal(t, externalTableID.Name(), externalTable.Name)
	})

	t.Run("Create: with raw file format", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, sdk.NewCreateExternalTableRequest(externalTableID, stage.Location()).WithRawFileFormat(*sdk.NewRawFileFormatRequest("TYPE = JSON")))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		externalTable, err := client.ExternalTables.ShowByID(ctx, externalTableID)
		require.NoError(t, err)
		assert.Equal(t, externalTableID.Name(), externalTable.Name)
	})

	t.Run("Create: complete", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		name := externalTableID.Name()
		err := client.ExternalTables.Create(
			ctx,
			sdk.NewCreateExternalTableRequest(
				externalTableID,
				stage.Location(),
			).
				WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithFileFormatType(sdk.ExternalTableFileFormatTypeJson)).
				WithOrReplace(true).
				WithColumns(columns).
				WithPartitionBy([]string{"filename"}).
				WithRefreshOnCreate(false).
				WithAutoRefresh(false).
				WithPattern("weather-nyc/weather_2_3_0.json.gz").
				WithCopyGrants(true).
				WithComment("some_comment").
				WithTag([]sdk.TagAssociation{{Name: tag.ID(), Value: "tag-value"}}),
		)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		externalTable, err := client.ExternalTables.ShowByID(ctx, externalTableID)
		require.NoError(t, err)
		assert.Equal(t, name, externalTable.Name)
	})

	t.Run("Create: infer schema", func(t *testing.T) {
		fileFormat, fileFormatCleanup := testClientHelper().FileFormat.CreateCsv(t)
		t.Cleanup(fileFormatCleanup)

		err := client.Sessions.UseWarehouse(ctx, sdk.NewUseWarehouseSessionRequest(testClientHelper().Ids.WarehouseId()))
		require.NoError(t, err)

		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		query := fmt.Sprintf(`SELECT ARRAY_AGG(OBJECT_CONSTRUCT(*)) WITHIN GROUP (ORDER BY order_id) FROM TABLE (INFER_SCHEMA(location => '%s', FILE_FORMAT=>'%s', ignore_case => true))`, stage.Location(), fileFormat.ID().FullyQualifiedName())
		err = client.ExternalTables.CreateUsingTemplate(
			ctx,
			sdk.NewCreateUsingTemplateExternalTableRequest(
				id,
				stage.Location(),
			).
				WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithName(fileFormat.ID().FullyQualifiedName())).
				WithQuery([]string{query}).
				WithAutoRefresh(false),
		)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, id))

		_, err = client.ExternalTables.ShowByID(ctx, id)
		require.NoError(t, err)
	})

	t.Run("Create with manual partitioning: complete", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		name := externalTableID.Name()
		err := client.ExternalTables.CreateWithManualPartitioning(ctx, createExternalTableWithManualPartitioningReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		externalTable, err := client.ExternalTables.ShowByID(ctx, externalTableID)
		require.NoError(t, err)
		assert.Equal(t, name, externalTable.Name)
	})

	t.Run("Create delta lake: complete", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		name := externalTableID.Name()
		err := client.ExternalTables.CreateDeltaLake(
			ctx,
			sdk.NewCreateDeltaLakeExternalTableRequest(
				externalTableID,
				stage.Location(),
			).
				WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithFileFormatType(sdk.ExternalTableFileFormatTypeParquet)).
				WithOrReplace(true).
				WithColumns(columnsWithPartition).
				WithPartitionBy([]string{"filename"}).
				WithAutoRefresh(false).
				WithRefreshOnCreate(false).
				WithCopyGrants(true).
				WithComment("some_comment").
				WithTag([]sdk.TagAssociation{{Name: tag.ID(), Value: "tag-value"}}),
		)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		externalTable, err := client.ExternalTables.ShowByID(ctx, externalTableID)
		require.NoError(t, err)
		assert.Equal(t, name, externalTable.Name)
	})

	t.Run("Alter: refresh", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, minimalCreateExternalTableReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		err = client.ExternalTables.Alter(
			ctx,
			sdk.NewAlterExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithRefresh(*sdk.NewRefreshExternalTableRequest().WithPath("weather-nyc")),
		)
		require.NoError(t, err)
	})

	t.Run("Alter: add files", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(
			ctx,
			minimalCreateExternalTableReq(externalTableID).
				WithPattern("weather-nyc/weather_2_3_0.json.gz"),
		)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		err = client.ExternalTables.Alter(
			ctx,
			sdk.NewAlterExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithAddFiles([]sdk.ExternalTableFileRequest{*sdk.NewExternalTableFileRequest("weather-nyc/weather_0_0_0.json.gz")}),
		)
		require.NoError(t, err)
	})

	t.Run("Alter: remove files", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(
			ctx,
			minimalCreateExternalTableReq(externalTableID).
				WithPattern("weather-nyc/weather_2_3_0.json.gz"),
		)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		err = client.ExternalTables.Alter(
			ctx,
			sdk.NewAlterExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithAddFiles([]sdk.ExternalTableFileRequest{*sdk.NewExternalTableFileRequest("weather-nyc/weather_0_0_0.json.gz")}),
		)
		require.NoError(t, err)

		err = client.ExternalTables.Alter(
			ctx,
			sdk.NewAlterExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithRemoveFiles([]sdk.ExternalTableFileRequest{*sdk.NewExternalTableFileRequest("weather-nyc/weather_0_0_0.json.gz")}),
		)
		require.NoError(t, err)
	})

	t.Run("Alter: set auto refresh", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, minimalCreateExternalTableReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		err = client.ExternalTables.Alter(
			ctx,
			sdk.NewAlterExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithAutoRefresh(true),
		)
		require.NoError(t, err)
	})

	t.Run("Alter: add partitions", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.CreateWithManualPartitioning(ctx, createExternalTableWithManualPartitioningReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		err = client.ExternalTables.AlterPartitions(
			ctx,
			sdk.NewAlterPartitionsExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithAddPartitions([]sdk.PartitionRequest{*sdk.NewPartitionRequest("part_date", "2019-06-25")}).
				WithLocation("2019/06"),
		)
		require.NoError(t, err)
	})

	t.Run("Alter: drop partitions", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.CreateWithManualPartitioning(ctx, createExternalTableWithManualPartitioningReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		err = client.ExternalTables.AlterPartitions(
			ctx,
			sdk.NewAlterPartitionsExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithAddPartitions([]sdk.PartitionRequest{*sdk.NewPartitionRequest("part_date", "2019-06-25")}).
				WithLocation("2019/06"),
		)
		require.NoError(t, err)

		err = client.ExternalTables.AlterPartitions(
			ctx,
			sdk.NewAlterPartitionsExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithDropPartition(true).
				WithLocation("2019/06"),
		)
		require.NoError(t, err)
	})

	t.Run("Drop", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, minimalCreateExternalTableReq(externalTableID))
		require.NoError(t, err)

		err = client.ExternalTables.Drop(
			ctx,
			sdk.NewDropExternalTableRequest(externalTableID).
				WithIfExists(true).
				WithDropOption(*sdk.NewExternalTableDropOptionRequest().WithCascade(true)),
		)
		require.NoError(t, err)

		_, err = client.ExternalTables.ShowByID(ctx, externalTableID)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("Show", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		name := externalTableID.Name()
		err := client.ExternalTables.Create(ctx, minimalCreateExternalTableReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		et, err := client.ExternalTables.Show(
			ctx,
			sdk.NewShowExternalTableRequest().
				WithTerse(true).
				WithLike(sdk.Like{Pattern: sdk.String(name)}).
				WithIn(sdk.In{Database: testClientHelper().Ids.DatabaseId()}).
				WithStartsWith(name).
				WithLimitFrom(sdk.LimitFrom{Rows: sdk.Int(1)}),
		)
		require.NoError(t, err)
		assert.Len(t, et, 1)
		assert.Equal(t, externalTableID, et[0].ID())
	})

	t.Run("Show: stage on non-existing bucket with null region", func(t *testing.T) {
		nonExistingBucketURL := fmt.Sprintf("s3://%s/", random.AlphaLowerN(40))
		stageOnNonExistingBucket, stageOnNonExistingBucketCleanup := testClientHelper().Stage.CreateStageOnS3WithRequest(t,
			sdk.NewCreateOnS3StageRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier(), *sdk.NewExternalS3StageParamsRequest(nonExistingBucketURL)),
		)
		t.Cleanup(stageOnNonExistingBucketCleanup)

		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, sdk.NewCreateExternalTableRequest(externalTableID, stageOnNonExistingBucket.Location()).
			WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithFileFormatType(sdk.ExternalTableFileFormatTypeJson)).
			WithRefreshOnCreate(false).
			WithAutoRefresh(false),
		)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		externalTable, err := client.ExternalTables.ShowByID(ctx, externalTableID)
		require.NoError(t, err)
		assert.Equal(t, externalTableID, externalTable.ID())
		assert.Empty(t, externalTable.Region)
	})

	t.Run("Describe: columns", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		req := minimalCreateExternalTableReq(externalTableID)
		err := client.ExternalTables.Create(ctx, req)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		d, err := client.ExternalTables.DescribeColumns(ctx, sdk.NewDescribeColumnsExternalTableRequest(externalTableID))
		require.NoError(t, err)

		assert.Len(t, d, len(req.GetColumns())+1) // +1 because there's underlying Value column
		assert.Contains(t, d, sdk.ExternalTableColumnDetails{
			Name:       "VALUE",
			Type:       testdatatypes.DataTypeVariant,
			TypeRaw:    "VARIANT",
			Kind:       "COLUMN",
			IsNullable: true,
			Default:    nil,
			IsPrimary:  false,
			IsUnique:   false,
			Check:      nil,
			Expression: nil,
			Comment:    sdk.String("The value of this row"),
			PolicyName: nil,
		})
	})

	t.Run("Describe: stage", func(t *testing.T) {
		externalTableID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.ExternalTables.Create(ctx, minimalCreateExternalTableReq(externalTableID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, externalTableID))

		d, err := client.ExternalTables.DescribeStage(ctx, sdk.NewDescribeStageExternalTableRequest(externalTableID))
		require.NoError(t, err)

		assert.Contains(t, d, sdk.ExternalTableStageDetails{
			ParentProperty:  "STAGE_FILE_FORMAT",
			Property:        "TIME_FORMAT",
			PropertyType:    "String",
			PropertyValue:   "AUTO",
			PropertyDefault: "AUTO",
		})
	})
}

func TestInt_ExternalTablesShowByID(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	stage, stageCleanup := testClientHelper().Stage.CreateStageWithURL(t)
	t.Cleanup(stageCleanup)

	createExternalTableHandle := func(t *testing.T, id sdk.SchemaObjectIdentifier) {
		t.Helper()

		request := sdk.NewCreateExternalTableRequest(id, stage.Location()).WithFileFormat(*sdk.NewExternalTableFileFormatRequest().WithFileFormatType(sdk.ExternalTableFileFormatTypeJson))
		err := client.ExternalTables.Create(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ExternalTable.DropFunc(t, id))
	}

	t.Run("show by id - same name in different schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())

		createExternalTableHandle(t, id1)
		createExternalTableHandle(t, id2)

		e1, err := client.ExternalTables.ShowByID(ctx, id1)
		require.NoError(t, err)
		require.Equal(t, id1, e1.ID())

		e2, err := client.ExternalTables.ShowByID(ctx, id2)
		require.NoError(t, err)
		require.Equal(t, id2, e2.ID())
	})
}
