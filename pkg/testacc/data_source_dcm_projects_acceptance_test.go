//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_DcmProjects_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	projectModel := model.DcmProject("test", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithComment(comment).
		WithLogLevelSdk(sdk.LogLevelDebug)

	dcmProjectsModel := datasourcemodel.DcmProjects("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(projectModel.ResourceReference())

	dcmProjectsModelWithoutDescribe := datasourcemodel.DcmProjects("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(projectModel.ResourceReference())

	dcmProjectsModelWithoutParameters := datasourcemodel.DcmProjects("test").
		WithWithParameters(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(projectModel.ResourceReference())

	showOutputAssertions := resourceshowoutputassert.DcmProjectsDatasourceShowOutput(t, dcmProjectsModel.DatasourceReference()).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasComment(comment).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasKind("DCM Project")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, projectModel, dcmProjectsModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModel.DatasourceReference(), "dcm_projects.#", "1")),
					showOutputAssertions,
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutput(t, dcmProjectsModel.DatasourceReference()).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasLastExecutedDeploymentName("").
						HasLastExecutedDeploymentAlias("").
						HasLastExecutedDeploymentPath("").
						HasLastExecutedSourcePath(""),
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModel.DatasourceReference(), "dcm_projects.0.parameters.0.log_level.0.value", string(sdk.LogLevelDebug))),
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModel.DatasourceReference(), "dcm_projects.0.parameters.0.log_level.0.level", string(sdk.ParameterTypeDcmProject))),
				),
			},
			{
				Config: accconfig.FromModels(t, projectModel, dcmProjectsModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModelWithoutDescribe.DatasourceReference(), "dcm_projects.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModelWithoutDescribe.DatasourceReference(), "dcm_projects.0.describe_output.#", "0")),
					resourceparametersassert.DcmProjectsDatasourceParameters(t, dcmProjectsModelWithoutDescribe.DatasourceReference()),
				),
			},
			{
				Config: accconfig.FromModels(t, projectModel, dcmProjectsModelWithoutParameters),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModelWithoutParameters.DatasourceReference(), "dcm_projects.#", "1")),
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutput(t, dcmProjectsModelWithoutParameters.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModelWithoutParameters.DatasourceReference(), "dcm_projects.0.parameters.#", "0")),
				),
			},
		},
	})
}

func TestAcc_DcmProjects_Filtering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())

	firstName, secondName := id1.Name(), id2.Name()
	if firstName > secondName {
		firstName, secondName = secondName, firstName
	}

	model1 := model.DcmProject("test1", id1.DatabaseName(), id1.SchemaName(), id1.Name())
	model2 := model.DcmProject("test2", id2.DatabaseName(), id2.SchemaName(), id2.Name())
	model3 := model.DcmProject("test3", id3.DatabaseName(), id3.SchemaName(), id3.Name())

	likeFirst := datasourcemodel.DcmProjects("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	likePrefix := datasourcemodel.DcmProjects("test").
		WithLike(prefix+"%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	inSchema := datasourcemodel.DcmProjects("test").
		WithInSchema(id1.SchemaId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	inDatabase := datasourcemodel.DcmProjects("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	withLimit := datasourcemodel.DcmProjects("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.DcmProjects("test").
		WithLike(otherCasePrefix+"%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	inAccount := datasourcemodel.DcmProjects("test").
		WithLike(prefix+"%").
		WithInAccount().
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	withLimitFrom := datasourcemodel.DcmProjects("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithRowsAndFrom(1, firstName).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	likePrefixWithoutDescribe := datasourcemodel.DcmProjects("test").
		WithLike(prefix+"%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeFirst.DatasourceReference(), "dcm_projects.#", "1")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				// With more than one result, every item holds its own show and describe output.
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "id", "dcm_projects_read")),
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "dcm_projects.#", "3")),
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutput(t, likePrefix.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "dcm_projects.0.show_output.0.name",
						likePrefix.DatasourceReference(), "dcm_projects.0.describe_output.0.name",
					)),
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), 1),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "dcm_projects.1.show_output.0.name",
						likePrefix.DatasourceReference(), "dcm_projects.1.describe_output.0.name",
					)),
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), 2),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "dcm_projects.2.show_output.0.name",
						likePrefix.DatasourceReference(), "dcm_projects.2.describe_output.0.name",
					)),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefixWithoutDescribe),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dcm_projects.#", "3"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dcm_projects.0.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dcm_projects.1.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dcm_projects.2.describe_output.#", "0"),
				),
			},
			{
				// LIKE is case-insensitive.
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "dcm_projects.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inAccount.DatasourceReference(), "dcm_projects.#", "3")),
			},
			{
				// FROM is applied: the result starts after the given name, so the first name is skipped.
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(withLimitFrom.DatasourceReference(), "dcm_projects.#", "1")),
					resourceshowoutputassert.DcmProjectsDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(secondName),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchema.DatasourceReference(), "dcm_projects.#", "2")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inDatabase.DatasourceReference(), "dcm_projects.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(withLimit.DatasourceReference(), "dcm_projects.#", "1")),
			},
		},
	})
}

func TestAcc_DcmProjects_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, datasourcemodel.DcmProjects("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_DcmProjects_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	dcmProjectsModel := datasourcemodel.DcmProjects("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, dcmProjectsModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(dcmProjectsModel.DatasourceReference(), "dcm_projects.#", "0")),
			},
		},
	})
}

func TestAcc_DcmProjects_Deployed(t *testing.T) {
	schema, schemaCleanup := testClient().Schema.CreateSchema(t)
	t.Cleanup(schemaCleanup)
	stage, stageCleanup := testClient().Stage.CreateStageInSchema(t, schema.ID())
	t.Cleanup(stageCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	tableId := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	from := testClient().DcmProjectPutSource(t, stage.ID(), fmt.Sprintf("DEFINE TABLE %s (ID INT);\n", tableId.FullyQualifiedName()))
	const alias = "my_update"

	projectModel := model.DcmProject("test", id.DatabaseName(), id.SchemaName(), id.Name())
	dcmProjectsModel := datasourcemodel.DcmProjects("test").
		WithLike(id.Name()).
		WithInSchema(id.SchemaId()).
		WithDependsOn(projectModel.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// A project without a deployment has no deployment details.
			{
				Config: accconfig.FromModels(t, projectModel, dcmProjectsModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModel.DatasourceReference(), "dcm_projects.#", "1")),
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutput(t, dcmProjectsModel.DatasourceReference()).
						HasLastExecutedDeploymentName("").
						HasLastExecutedDeploymentAlias("").
						HasLastExecutedDeploymentPath("").
						HasLastExecutedSourcePath(""),
				),
			},
			// The deployment that was made outside Terraform shows up in the show and describe output.
			{
				PreConfig: func() {
					testClient().DcmProject.Deploy(t, sdk.NewExecuteDeployDcmProjectRequest(id, from).WithAlias(alias))
				},
				Config: accconfig.FromModels(t, projectModel, dcmProjectsModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dcmProjectsModel.DatasourceReference(), "dcm_projects.#", "1")),
					assert.Check(resource.TestCheckResourceAttrSet(dcmProjectsModel.DatasourceReference(), "dcm_projects.0.show_output.0.last_executed_deployment_time")),
					assert.Check(resource.TestCheckResourceAttrSet(dcmProjectsModel.DatasourceReference(), "dcm_projects.0.describe_output.0.last_executed_deployment_time")),
					resourceshowoutputassert.DcmProjectsDatasourceDescribeOutput(t, dcmProjectsModel.DatasourceReference()).
						HasLastExecutedDeploymentName("DEPLOYMENT$1").
						HasLastExecutedDeploymentAlias(alias).
						HasLastExecutedSourcePath(from),
				),
			},
		},
	})
}
