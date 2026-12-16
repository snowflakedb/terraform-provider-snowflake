//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"strings"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_ComputePools_CompleteUseCase(t *testing.T) {
	application := createApp(t)

	id := testClient().Ids.RandomAccountObjectIdentifier()
	comment := random.Comment()
	firstBackupFamily, secondBackupFamily := sdk.ComputePoolInstanceFamilyCpuX64M, sdk.ComputePoolInstanceFamilyCpuX64L

	computePoolModel := model.ComputePool("test", id.Name(), string(sdk.ComputePoolInstanceFamilyCpuX64S), 2, 1).
		WithForApplication(application.ID().FullyQualifiedName()).
		WithAutoResume("true").
		WithInitiallySuspended("true").
		WithAutoSuspendSecs(6767).
		WithBackupInstanceFamilies(firstBackupFamily, secondBackupFamily).
		WithComment(comment)

	dataSourceModel := datasourcemodel.ComputePools("test").
		WithLike(id.Name()).
		WithDependsOn(computePoolModel.ResourceReference())

	dataSourceModelWithoutOptionals := datasourcemodel.ComputePools("test").
		WithLike(id.Name()).
		WithWithDescribe(false).
		WithDependsOn(computePoolModel.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, computePoolModel, dataSourceModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dataSourceModel.DatasourceReference(), "compute_pools.#", "1")),

					resourceshowoutputassert.ComputePoolsDatasourceShowOutput(t, dataSourceModel.DatasourceReference()).
						HasName(id.Name()).
						HasState(sdk.ComputePoolStateSuspended).
						HasMinNodes(1).
						HasMaxNodes(2).
						HasInstanceFamily(sdk.ComputePoolInstanceFamilyCpuX64S).
						HasNumServices(0).
						HasNumJobs(0).
						HasAutoSuspendSecs(6767).
						HasAutoResume(true).
						HasActiveNodes(0).
						HasIdleNodes(0).
						HasTargetNodes(0).
						HasCreatedOnNotEmpty().
						HasResumedOnNotEmpty().
						HasUpdatedOnNotEmpty().
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasIsExclusive(true).
						HasApplication(application.ID()).
						HasBackupInstanceFamilies(string(firstBackupFamily), string(secondBackupFamily)),
					resourceshowoutputassert.ComputePoolsDatasourceDescribeOutput(t, dataSourceModel.DatasourceReference()).
						HasName(id.Name()).
						HasState(sdk.ComputePoolStateSuspended).
						HasMinNodes(1).
						HasMaxNodes(2).
						HasInstanceFamily(sdk.ComputePoolInstanceFamilyCpuX64S),
					assert.Check(resource.TestCheckResourceAttr(dataSourceModel.DatasourceReference(), "compute_pools.0.describe_output.0.backup_instance_families.#", "2")),
					assert.Check(resource.TestCheckResourceAttr(dataSourceModel.DatasourceReference(), "compute_pools.0.describe_output.0.backup_instance_families.0", string(firstBackupFamily))),
					assert.Check(resource.TestCheckResourceAttr(dataSourceModel.DatasourceReference(), "compute_pools.0.describe_output.0.backup_instance_families.1", string(secondBackupFamily))),
					resourceshowoutputassert.ComputePoolsDatasourceDescribeOutput(t, dataSourceModel.DatasourceReference()).
						HasNumServices(0).
						HasNumJobs(0).
						HasAutoSuspendSecs(6767).
						HasAutoResume(true).
						HasActiveNodes(0).
						HasIdleNodes(0).
						HasTargetNodes(0).
						HasCreatedOnNotEmpty().
						HasResumedOnNotEmpty().
						HasUpdatedOnNotEmpty().
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasIsExclusive(true),
					resourceshowoutputassert.ComputePoolsDatasourceDescribeOutput(t, dataSourceModel.DatasourceReference()).
						HasApplication(application.ID()).
						HasErrorCode("").
						HasStatusMessage(""),
				),
			},
			{
				Config: accconfig.FromModels(t, computePoolModel, dataSourceModelWithoutOptionals),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dataSourceModelWithoutOptionals.DatasourceReference(), "compute_pools.#", "1")),

					resourceshowoutputassert.ComputePoolsDatasourceShowOutput(t, dataSourceModelWithoutOptionals.DatasourceReference()).
						HasName(id.Name()).
						HasState(sdk.ComputePoolStateSuspended).
						HasMinNodes(1).
						HasMaxNodes(2).
						HasInstanceFamily(sdk.ComputePoolInstanceFamilyCpuX64S).
						HasNumServices(0).
						HasNumJobs(0).
						HasAutoSuspendSecs(6767).
						HasAutoResume(true).
						HasActiveNodes(0).
						HasIdleNodes(0).
						HasTargetNodes(0).
						HasCreatedOnNotEmpty().
						HasResumedOnNotEmpty().
						HasUpdatedOnNotEmpty().
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasIsExclusive(true).
						HasApplication(application.ID()).
						HasBackupInstanceFamilies(string(firstBackupFamily), string(secondBackupFamily)),
					assert.Check(resource.TestCheckResourceAttr(dataSourceModelWithoutOptionals.DatasourceReference(), "compute_pools.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_ComputePools_BasicUseCase_DifferentFiltering(t *testing.T) {
	prefix := random.AlphaUpperN(4)
	idOne := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)
	idTwo := testClient().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)
	idThree := testClient().Ids.RandomAccountObjectIdentifier()

	cpModel1 := model.ComputePool("test", idOne.Name(), string(sdk.ComputePoolInstanceFamilyCpuX64Xs), 1, 1)
	cpModel2 := model.ComputePool("test1", idTwo.Name(), string(sdk.ComputePoolInstanceFamilyCpuX64Xs), 1, 1)
	cpModel3 := model.ComputePool("test2", idThree.Name(), string(sdk.ComputePoolInstanceFamilyCpuX64Xs), 1, 1)
	computePoolsWithLikeModel := datasourcemodel.ComputePools("test").
		WithLike(idOne.Name()).
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())
	computePoolsWithStartsWithModel := datasourcemodel.ComputePools("test").
		WithStartsWith(prefix).
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())
	computePoolsWithLimitModel := datasourcemodel.ComputePools("test").
		WithRowsAndFrom(1, prefix).
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())
	computePoolsWithLowerCaseLikeModel := datasourcemodel.ComputePools("test").
		WithLike(strings.ToLower(prefix)+"%").
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())
	computePoolsWithRowsOnlyLimitModel := datasourcemodel.ComputePools("test").
		WithLike(prefix+"%").
		WithLimit(1).
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())
	computePoolsWithDescribeModel := datasourcemodel.ComputePools("test").
		WithStartsWith(prefix).
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())
	computePoolsWithoutDescribeModel := datasourcemodel.ComputePools("test").
		WithStartsWith(prefix).
		WithWithDescribe(false).
		WithDependsOn(cpModel1.ResourceReference(), cpModel2.ResourceReference(), cpModel3.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ComputePool),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithLikeModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(computePoolsWithLikeModel.DatasourceReference(), "compute_pools.#", "1"),
				),
			},
			{
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithStartsWithModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(computePoolsWithStartsWithModel.DatasourceReference(), "compute_pools.#", "2"),
				),
			},
			{
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithLimitModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(computePoolsWithLimitModel.DatasourceReference(), "compute_pools.#", "1"),
				),
			},
			{
				// LIKE is case-insensitive and supports wildcards.
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithLowerCaseLikeModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(computePoolsWithLowerCaseLikeModel.DatasourceReference(), "compute_pools.#", "2"),
				),
			},
			{
				// The limit without from.
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithRowsOnlyLimitModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(computePoolsWithRowsOnlyLimitModel.DatasourceReference(), "compute_pools.#", "1"),
				),
			},
			{
				// With more than one result, every item holds its own show and describe output.
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithDescribeModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(computePoolsWithDescribeModel.DatasourceReference(), "id", "compute_pools_read")),
					assert.Check(resource.TestCheckResourceAttr(computePoolsWithDescribeModel.DatasourceReference(), "compute_pools.#", "2")),
					resourceshowoutputassert.ComputePoolsDatasourceShowOutput(t, computePoolsWithDescribeModel.DatasourceReference()),
					resourceshowoutputassert.ComputePoolsDatasourceDescribeOutput(t, computePoolsWithDescribeModel.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttrPair(
						computePoolsWithDescribeModel.DatasourceReference(), "compute_pools.0.show_output.0.name",
						computePoolsWithDescribeModel.DatasourceReference(), "compute_pools.0.describe_output.0.name",
					)),
					resourceshowoutputassert.ComputePoolsDatasourceShowOutputOnIdx(t, computePoolsWithDescribeModel.DatasourceReference(), 1),
					resourceshowoutputassert.ComputePoolsDatasourceDescribeOutputOnIdx(t, computePoolsWithDescribeModel.DatasourceReference(), 1),
					assert.Check(resource.TestCheckResourceAttrPair(
						computePoolsWithDescribeModel.DatasourceReference(), "compute_pools.1.show_output.0.name",
						computePoolsWithDescribeModel.DatasourceReference(), "compute_pools.1.describe_output.0.name",
					)),
				),
			},
			{
				Config: accconfig.FromModels(t, cpModel1, cpModel2, cpModel3, computePoolsWithoutDescribeModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(computePoolsWithoutDescribeModel.DatasourceReference(), "compute_pools.#", "2")),
					resourceshowoutputassert.ComputePoolsDatasourceShowOutput(t, computePoolsWithoutDescribeModel.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttr(computePoolsWithoutDescribeModel.DatasourceReference(), "compute_pools.0.describe_output.#", "0")),
					resourceshowoutputassert.ComputePoolsDatasourceShowOutputOnIdx(t, computePoolsWithoutDescribeModel.DatasourceReference(), 1),
					assert.Check(resource.TestCheckResourceAttr(computePoolsWithoutDescribeModel.DatasourceReference(), "compute_pools.1.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_ComputePools_NotFound_WithPostConditions(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ConfigDirectory: ConfigurationDirectory("TestAcc_ComputePools/non_existing"),
				ExpectError:     regexp.MustCompile("there should be at least one compute pool"),
			},
		},
	})
}
