//go:build account_level_tests

// These tests are temporarily moved to account level tests due to flakiness caused by changes in the higher-level parameters.
// Some tests might be also affected due to STATEMENT_TIMEOUT_IN_SECONDS being set on warehouse level and messing with the results.

package testacc

import (
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_Tasks_BasicUseCase_DifferentFiltering(t *testing.T) {
	prefix := testClient().Ids.AlphaN(4)
	rootTaskId := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	childTaskId := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	standaloneTaskId := testClient().Ids.RandomSchemaObjectIdentifier()

	_, rootTaskCleanup := testClient().Task.CreateWithRequest(t, sdk.NewCreateTaskRequest(rootTaskId, "SELECT 1"))
	t.Cleanup(rootTaskCleanup)

	_, childTaskCleanup := testClient().Task.CreateWithRequest(t, sdk.NewCreateTaskRequest(childTaskId, "SELECT 1").WithAfter([]sdk.SchemaObjectIdentifier{rootTaskId}))
	t.Cleanup(childTaskCleanup)

	_, standaloneTaskCleanup := testClient().Task.CreateWithRequest(t, sdk.NewCreateTaskRequest(standaloneTaskId, "SELECT 1"))
	t.Cleanup(standaloneTaskCleanup)

	tasksLikeExact := datasourcemodel.Tasks("test").
		WithWithParameters(false).
		WithLike(rootTaskId.Name()).
		WithInDatabase(rootTaskId.DatabaseId())

	tasksLikePrefix := datasourcemodel.Tasks("test").
		WithWithParameters(false).
		WithLike(prefix + "%").
		WithInDatabase(rootTaskId.DatabaseId())

	tasksStartsWithPrefix := datasourcemodel.Tasks("test").
		WithWithParameters(false).
		WithStartsWith(prefix).
		WithInDatabase(rootTaskId.DatabaseId())

	tasksLimitRows := datasourcemodel.Tasks("test").
		WithWithParameters(false).
		WithLimitRows(1).
		WithInDatabase(rootTaskId.DatabaseId())

	tasksRootOnlyLikePrefix := datasourcemodel.Tasks("test").
		WithWithParameters(false).
		WithLike(prefix + "%").
		WithInDatabase(rootTaskId.DatabaseId()).
		WithRootOnly(true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, tasksLikeExact),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(tasksLikeExact.DatasourceReference(), "tasks.#", "1")),
					resourceshowoutputassert.TasksDatasourceShowOutput(t, tasksLikeExact.DatasourceReference()).
						HasName(rootTaskId.Name()),
				),
			},
			{
				Config: accconfig.FromModels(t, tasksLikePrefix),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(tasksLikePrefix.DatasourceReference(), "tasks.#", "2"),
				),
			},
			{
				Config: accconfig.FromModels(t, tasksStartsWithPrefix),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(tasksStartsWithPrefix.DatasourceReference(), "tasks.#", "2"),
				),
			},
			{
				Config: accconfig.FromModels(t, tasksLimitRows),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(tasksLimitRows.DatasourceReference(), "tasks.#", "1"),
				),
			},
			{
				Config: accconfig.FromModels(t, tasksRootOnlyLikePrefix),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(tasksRootOnlyLikePrefix.DatasourceReference(), "tasks.#", "1")),
					resourceshowoutputassert.TasksDatasourceShowOutput(t, tasksRootOnlyLikePrefix.DatasourceReference()).
						HasName(rootTaskId.Name()),
				),
			},
		},
	})
}

// execute_as_user is omitted: it needs IMPERSONATE on the user and the owner role granted to that user.
// Covered by TestAcc_Task_ExecuteAsUser so this portable complete smoke stays free of that setup.
func TestAcc_Tasks_CompleteUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	_, rootTaskCleanup := testClient().Task.CreateWithRequest(t, sdk.NewCreateTaskRequest(id, "SELECT 1").
		WithSchedule("1 MINUTE").
		WithComment(comment).
		WithAllowOverlappingExecution(true).
		WithWarehouse(*sdk.NewCreateTaskWarehouseRequest().WithWarehouse(testClient().Ids.WarehouseId())))
	t.Cleanup(rootTaskCleanup)

	datasourceModelWithoutParameters := datasourcemodel.Tasks("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithWithParameters(false)

	datasourceModelWithParameters := datasourcemodel.Tasks("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithWithParameters(true)

	commonShowOutputAsserts := resourceshowoutputassert.TasksDatasourceShowOutput(t, datasourceModelWithoutParameters.DatasourceReference()).
		HasName(id.Name()).
		HasSchemaName(id.SchemaName()).
		HasDatabaseName(id.DatabaseName()).
		HasCreatedOnNotEmpty().
		HasIdNotEmpty().
		HasOwnerNotEmpty().
		HasComment(comment).
		HasWarehouse(testClient().Ids.WarehouseId()).
		HasSchedule("1 MINUTE").
		HasPredecessors().
		HasDefinition("SELECT 1").
		HasCondition("").
		HasAllowOverlappingExecution(true).
		HasErrorIntegrationEmpty().
		HasExecuteAsUserEmpty().
		HasLastCommittedOn("").
		HasLastSuspendedOn("").
		HasOwnerRoleType("ROLE").
		HasConfig("").
		HasBudget("").
		HasTaskRelations(sdk.TaskRelations{}).
		HasTargetCompletionIntervalEmpty().
		HasLastSuspendedReason("")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, datasourceModelWithoutParameters),
				Check: assertThat(
					t,
					commonShowOutputAsserts,
					assert.Check(resource.TestCheckResourceAttr(datasourceModelWithoutParameters.DatasourceReference(), "tasks.0.parameters.#", "0")),
				),
			},
			{
				Config: accconfig.FromModels(t, datasourceModelWithParameters),
				Check: assertThat(
					t,
					commonShowOutputAsserts,
					resourceparametersassert.TasksDatasourceParameters(t, datasourceModelWithParameters.DatasourceReference()).
						HasAllDefaults(),
				),
			},
		},
	})
}
