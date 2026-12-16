//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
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

func TestAcc_DbtProjects_BasicUseCase(t *testing.T) {
	const (
		dbtVersion         = "1.10.15"
		defaultTarget      = "prod"
		defaultEnvironment = "dev"
	)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	from := testClient().DbtProjectPutSource(t, stage)

	networkRule, networkRuleCleanup := testClient().NetworkRule.Create(t)
	t.Cleanup(networkRuleCleanup)
	integration, integrationCleanup := testClient().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integrationCleanup)

	projectModel := model.DbtProjectFromId("test", id, dbtProjectSource(t, from)).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integration).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)

	dbtProjectsModel := datasourcemodel.DbtProjects("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(projectModel.ResourceReference())

	dbtProjectsModelWithoutDescribe := datasourcemodel.DbtProjects("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(projectModel.ResourceReference())

	showOutputAssertions := resourceshowoutputassert.DbtProjectsDatasourceShowOutput(t, dbtProjectsModel.DatasourceReference()).
		HasCreatedOnNotEmpty().
		HasUpdatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(comment).
		HasDbtVersion(dbtVersion).
		HasDefaultTarget(defaultTarget).
		HasDefaultEnvironment(defaultEnvironment).
		HasDefaultWriteback(false).
		HasAutoCompile(false).
		HasExternalAccessIntegrations(integration).
		HasLastDeployedFrom("").
		HasDefaultVersion("LIVE").
		HasDefaultVersionName("").
		HasDefaultVersionAlias("").
		HasDefaultVersionLocationUri(dbtProjectLocationUri(id)).
		HasDefaultVersionSourceLocationUri(from)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, projectModel, dbtProjectsModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dbtProjectsModel.DatasourceReference(), "dbt_projects.#", "1")),
					showOutputAssertions,
					resourceshowoutputassert.DbtProjectsDatasourceDescribeOutput(t, dbtProjectsModel.DatasourceReference()).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasDbtVersion(dbtVersion).
						HasDefaultTarget(defaultTarget).
						HasDefaultEnvironment(defaultEnvironment).
						HasDefaultWriteback(false).
						HasAutoCompile(false).
						HasExternalAccessIntegrations(integration).
						HasLastDeployedFrom("").
						HasDefaultVersion("LIVE").
						HasDefaultVersionName("").
						HasDefaultVersionAlias("").
						HasDefaultVersionLocationUri(dbtProjectLocationUri(id)).
						HasDefaultVersionSourceLocationUri(from),
					// The Snowflake version of the project depends on the account, so only its presence is checked.
					assert.Check(resource.TestCheckResourceAttrSet(dbtProjectsModel.DatasourceReference(), "dbt_projects.0.show_output.0.dbt_snowflake_version")),
					assert.Check(resource.TestCheckResourceAttrSet(dbtProjectsModel.DatasourceReference(), "dbt_projects.0.describe_output.0.dbt_snowflake_version")),
				),
			},
			{
				Config: accconfig.FromModels(t, projectModel, dbtProjectsModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(dbtProjectsModelWithoutDescribe.DatasourceReference(), "dbt_projects.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(dbtProjectsModelWithoutDescribe.DatasourceReference(), "dbt_projects.0.describe_output.#", "0")),
					resourceshowoutputassert.DbtProjectsDatasourceShowOutput(t, dbtProjectsModelWithoutDescribe.DatasourceReference()).
						HasName(id.Name()),
				),
			},
		},
	})
}

func TestAcc_DbtProjects_Filtering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	from := testClient().DbtProjectPutSource(t, stage)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())
	// A name without the prefix, so that a missing like or starts_with filter changes the counts.
	id4 := testClient().Ids.RandomSchemaObjectIdentifier()

	firstName, secondName := id1.Name(), id2.Name()
	if firstName > secondName {
		firstName, secondName = secondName, firstName
	}

	model1 := model.DbtProjectFromId("test1", id1, dbtProjectSource(t, from)).WithAutoCompileBool(false)
	model2 := model.DbtProjectFromId("test2", id2, dbtProjectSource(t, from)).WithAutoCompileBool(false)
	model3 := model.DbtProjectFromId("test3", id3, dbtProjectSource(t, from)).WithAutoCompileBool(false)
	model4 := model.DbtProjectFromId("test4", id4, dbtProjectSource(t, from)).WithAutoCompileBool(false)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference(), model4.ResourceReference()}

	likeFirst := datasourcemodel.DbtProjects("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.DbtProjects("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.DbtProjects("test").
		WithInSchema(id1.SchemaId()).
		WithStartsWith(prefix).
		WithDependsOn(dependsOn...)
	inSchemaOnly := datasourcemodel.DbtProjects("test").
		WithInSchema(id1.SchemaId()).
		WithDependsOn(dependsOn...)
	inDatabase := datasourcemodel.DbtProjects("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.DbtProjects("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.DbtProjects("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.DbtProjects("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.DbtProjects("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithRowsAndFrom(1, firstName).
		WithDependsOn(dependsOn...)
	likePrefixWithoutDescribe := datasourcemodel.DbtProjects("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(dependsOn...)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, likeFirst),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeFirst.DatasourceReference(), "dbt_projects.#", "1")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, likePrefix),
				// With more than one result, every item holds its own show and describe output.
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "id", "dbt_projects_read")),
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "dbt_projects.#", "3")),
					resourceshowoutputassert.DbtProjectsDatasourceDescribeOutput(t, likePrefix.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "dbt_projects.0.show_output.0.name",
						likePrefix.DatasourceReference(), "dbt_projects.0.describe_output.0.name",
					)),
					resourceshowoutputassert.DbtProjectsDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), 1),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "dbt_projects.1.show_output.0.name",
						likePrefix.DatasourceReference(), "dbt_projects.1.describe_output.0.name",
					)),
					resourceshowoutputassert.DbtProjectsDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), 2),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "dbt_projects.2.show_output.0.name",
						likePrefix.DatasourceReference(), "dbt_projects.2.describe_output.0.name",
					)),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, likePrefixWithoutDescribe),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dbt_projects.#", "3"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dbt_projects.0.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dbt_projects.1.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "dbt_projects.2.describe_output.#", "0"),
				),
			},
			{
				// LIKE is case-insensitive.
				Config: accconfig.FromModels(t, model1, model2, model3, model4, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "dbt_projects.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inAccount.DatasourceReference(), "dbt_projects.#", "3")),
			},
			{
				// Snowflake applies FROM in SHOW DBT PROJECTS: the result starts after firstName.
				Config: accconfig.FromModels(t, model1, model2, model3, model4, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(withLimitFrom.DatasourceReference(), "dbt_projects.#", "1")),
					resourceshowoutputassert.DbtProjectsDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(secondName),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchema.DatasourceReference(), "dbt_projects.#", "2")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, inSchemaOnly),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchemaOnly.DatasourceReference(), "dbt_projects.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, inDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inDatabase.DatasourceReference(), "dbt_projects.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, model4, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(withLimit.DatasourceReference(), "dbt_projects.#", "1")),
			},
		},
	})
}

func TestAcc_DbtProjects_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, datasourcemodel.DbtProjects("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_DbtProjects_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	dbtProjectsModel := datasourcemodel.DbtProjects("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, dbtProjectsModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(dbtProjectsModel.DatasourceReference(), "dbt_projects.#", "0")),
			},
		},
	})
}
