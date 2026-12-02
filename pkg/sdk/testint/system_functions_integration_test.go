//go:build non_account_level_tests

package testint

import (
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_GetTag(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	tagTest, tagCleanup := testClientHelper().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)

	t.Run("masking policy tag", func(t *testing.T) {
		maskingPolicyTest, maskingPolicyCleanup := testClientHelper().MaskingPolicy.CreateMaskingPolicy(t)
		t.Cleanup(maskingPolicyCleanup)

		tagValue := random.String()
		err := client.MaskingPolicies.Alter(ctx, sdk.NewAlterMaskingPolicyRequest(maskingPolicyTest.ID()).
			WithSetTags([]sdk.TagAssociation{{Name: tagTest.ID(), Value: tagValue}}))
		require.NoError(t, err)
		s, err := client.SystemFunctions.GetTag(ctx, sdk.NewGetTagRequest(*sdk.NewGetTagArgumentsRequest(tagTest.ID(), maskingPolicyTest.ID(), sdk.ObjectTypeMaskingPolicy)))
		require.NoError(t, err)
		assert.Equal(t, &tagValue, s.Tag)
	})

	t.Run("masking policy with no set tag", func(t *testing.T) {
		maskingPolicyTest, maskingPolicyCleanup := testClientHelper().MaskingPolicy.CreateMaskingPolicy(t)
		t.Cleanup(maskingPolicyCleanup)

		s, err := client.SystemFunctions.GetTag(ctx, sdk.NewGetTagRequest(*sdk.NewGetTagArgumentsRequest(tagTest.ID(), maskingPolicyTest.ID(), sdk.ObjectTypeMaskingPolicy)))
		require.NoError(t, err)
		assert.Nil(t, s.Tag)
	})
}

func TestInt_PipeStatus(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
	t.Cleanup(schemaCleanup)

	table, tableCleanup := testClientHelper().Table.CreateInSchema(t, schema.ID())
	t.Cleanup(tableCleanup)

	stage, stageCleanup := testClientHelper().Stage.CreateStageInSchema(t, schema.ID())
	t.Cleanup(stageCleanup)

	copyStatement := testClientHelper().Pipe.CopyStatement(t, table, stage)
	pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
	t.Cleanup(pipeCleanup)

	pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
	require.NoError(t, err)
	require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

	// Pause the pipe
	err = client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(true)))
	require.NoError(t, err)

	pipeExecutionState, err = client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
	require.NoError(t, err)
	require.Equal(t, sdk.PipeExecutionStatePaused, pipeExecutionState.ExecutionState)

	// Unpause the pipe
	err = client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(false)))
	require.NoError(t, err)

	pipeExecutionState, err = client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
	require.NoError(t, err)
	require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)
}

func TestInt_PipeForceResume(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	role, roleCleanup := testClientHelper().Role.CreateRole(t)
	t.Cleanup(roleCleanup)

	schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
	t.Cleanup(schemaCleanup)

	table, tableCleanup := testClientHelper().Table.CreateInSchema(t, schema.ID())
	t.Cleanup(tableCleanup)

	stage, stageCleanup := testClientHelper().Stage.CreateStageInSchema(t, schema.ID())
	t.Cleanup(stageCleanup)

	copyStatement := testClientHelper().Pipe.CopyStatement(t, table, stage)
	pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
	t.Cleanup(pipeCleanup)

	pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
	require.NoError(t, err)
	require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

	err = client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(true)))
	require.NoError(t, err)

	// Move the ownership to the role and back to the currently used role by the client
	err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(*sdk.NewOwnershipGrantOnRequest().WithObject(sdk.Object{ObjectType: sdk.ObjectTypePipe, Name: pipe.ID()}), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
	require.NoError(t, err)

	currentRole := testClientHelper().Context.CurrentRole(t)

	err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(*sdk.NewOwnershipGrantOnRequest().WithObject(sdk.Object{ObjectType: sdk.ObjectTypePipe, Name: pipe.ID()}), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(currentRole)))
	require.NoError(t, err)

	// Try to resume with ALTER (error)
	err = client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(false)))
	require.ErrorContains(t, err, fmt.Sprintf("Pipe %s cannot be resumed as ownership had changed. Resuming pipe may load files inserted by previous owner into table. To forceresume pipe use SYSTEM$PIPE_FORCE_RESUME('%s')", pipe.Name, pipe.Name))

	// Resume with system func (success)
	err = client.SystemFunctions.PipeForceResume(ctx, sdk.NewPipeForceResumeRequest(*sdk.NewPipeForceResumeArgumentsRequest(pipe.ID())))
	require.NoError(t, err)

	pipeExecutionState, err = client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
	require.NoError(t, err)
	require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)
}

func TestInt_GetIcebergTableInformation(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// We test only one variant of the iceberg tables here. See more tests in the iceberg table integration tests.
	icebergTable, icebergTableCleanup := testClientHelper().IcebergTable.Create(t)
	t.Cleanup(icebergTableCleanup)

	t.Run("get iceberg table information", func(t *testing.T) {
		info, err := client.SystemFunctions.GetIcebergTableInformation(ctx, sdk.NewGetIcebergTableInformationRequest(*sdk.NewGetIcebergTableInformationArgumentsRequest(icebergTable.ID())))
		require.NoError(t, err)
		require.NotNil(t, info)
		// Assert not empty because Snowflake returns a temporary location like
		// s3://sfc-prod2-xyz/iceberg/path/to/file/file.metadata.json
		assert.NotEmpty(t, info.MetadataLocation)
	})

	t.Run("get iceberg table information fails when the table does not exist", func(t *testing.T) {
		_, err := client.SystemFunctions.GetIcebergTableInformation(ctx, sdk.NewGetIcebergTableInformationRequest(*sdk.NewGetIcebergTableInformationArgumentsRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier())))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})
}

func TestInt_GetClusteringInformation(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	t.Run("clustered table - using the defined clustering key", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.IcebergTables.Create(ctx, sdk.NewCreateIcebergTableRequest(id, sdk.IcebergTableColumnsAndConstraintsRequest{
			Columns: []sdk.IcebergTableColumnRequest{
				{Name: "ID", ColumnType: testdatatypes.DataTypeNumber},
				{Name: "REGION", ColumnType: testdatatypes.DataTypeVarcharIceberg},
			},
		}).WithClusterBy([]string{"REGION"}))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().IcebergTable.DropFunc(t, id))

		info, err := client.SystemFunctions.GetClusteringInformation(ctx, sdk.NewGetClusteringInformationRequest(*sdk.NewGetClusteringInformationArgumentsRequest(id)))
		require.NoError(t, err)
		require.NotNil(t, info)
		assert.Equal(t, "LINEAR(REGION)", info.ClusterByKeys)
		if strings.EqualFold(info.Version, "Classic") { // Partition depth histogram is available only for Classic clustering (Optima clustering excludes it: https://docs.snowflake.com/en/sql-reference/functions/system_clustering_information#usage-notes)
			assert.NotNil(t, info.PartitionDepthHistogram)
		}
		assert.Empty(t, info.ClusteringErrors)
	})

	t.Run("unclustered table - using explicit columns", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.IcebergTables.Create(ctx, sdk.NewCreateIcebergTableRequest(id, sdk.IcebergTableColumnsAndConstraintsRequest{
			Columns: []sdk.IcebergTableColumnRequest{
				{Name: "ID", ColumnType: testdatatypes.DataTypeNumber},
				{Name: "region", ColumnType: testdatatypes.DataTypeVarcharIceberg},
			},
		}))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().IcebergTable.DropFunc(t, id))

		info, err := client.SystemFunctions.GetClusteringInformation(ctx, sdk.NewGetClusteringInformationRequest(*sdk.NewGetClusteringInformationArgumentsRequest(id).WithColumns([]sdk.ClusteringInformationColumnRequest{*sdk.NewClusteringInformationColumnRequest().WithName("region")})))
		require.NoError(t, err)
		require.NotNil(t, info)
		assert.Equal(t, `LINEAR("region")`, info.ClusterByKeys)
	})

	t.Run("unclustered table - without columns returns an error", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.IcebergTables.Create(ctx, sdk.NewCreateIcebergTableRequest(id, sdk.IcebergTableColumnsAndConstraintsRequest{
			Columns: []sdk.IcebergTableColumnRequest{
				{Name: "ID", ColumnType: testdatatypes.DataTypeNumber},
				{Name: "REGION", ColumnType: testdatatypes.DataTypeVarcharIceberg},
			},
		}))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().IcebergTable.DropFunc(t, id))

		_, err = client.SystemFunctions.GetClusteringInformation(ctx, sdk.NewGetClusteringInformationRequest(*sdk.NewGetClusteringInformationArgumentsRequest(id)))
		require.ErrorIs(t, err, sdk.ErrTableNotClustered)
	})
}

func TestInt_BcrBundles(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	t.Run("get bundle status", func(t *testing.T) {
		status, err := client.SystemFunctions.BehaviorChangeBundleStatus(ctx, sdk.NewBehaviorChangeBundleStatusRequest(*sdk.NewBehaviorChangeBundleArgumentsRequest("2025_01")))
		require.NoError(t, err)
		assert.Equal(t, sdk.BehaviorChangeBundleStatusReleased, status.Status)
	})

	t.Run("enable non-existing bundle", func(t *testing.T) {
		err := client.SystemFunctions.EnableBehaviorChangeBundle(ctx, sdk.NewEnableBehaviorChangeBundleRequest(*sdk.NewBehaviorChangeBundleArgumentsRequest("non-existing-bundle")))
		require.ErrorContains(t, err, "Invalid Change Bundle 'non-existing-bundle'")
	})

	t.Run("disable non-existing bundle", func(t *testing.T) {
		err := client.SystemFunctions.DisableBehaviorChangeBundle(ctx, sdk.NewDisableBehaviorChangeBundleRequest(*sdk.NewBehaviorChangeBundleArgumentsRequest("non-existing-bundle")))
		require.ErrorContains(t, err, "Invalid Change Bundle 'non-existing-bundle'")
	})
}

func TestInt_GetSnowflakeEgressIpRanges(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	ranges, err := client.SystemFunctions.GetSnowflakeEgressIpRanges(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, ranges.Ranges)
	for _, r := range ranges.Ranges {
		_, _, err := net.ParseCIDR(r.Ipv4Prefix)
		assert.NoError(t, err)
	}
}
