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
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/datasources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_Schemas_BasicUseCase_DifferentFiltering(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)

	prefix := strings.ToUpper(random.AlphaN(4))

	idOne := testClient().Ids.RandomDatabaseObjectIdentifierWithPrefix(prefix + "1")
	idTwo := testClient().Ids.RandomDatabaseObjectIdentifierWithPrefix(prefix + "2")
	idThree := testClient().Ids.RandomDatabaseObjectIdentifier()
	idFour := testClient().Ids.RandomDatabaseObjectIdentifierInDatabase(database.ID())

	schemaModel1 := model.Schema("test_1", idOne.DatabaseName(), idOne.Name())
	schemaModel2 := model.Schema("test_2", idTwo.DatabaseName(), idTwo.Name())
	schemaModel3 := model.Schema("test_3", idThree.DatabaseName(), idThree.Name())
	schemaModel4 := model.Schema("test_4", idFour.DatabaseName(), idFour.Name())

	schemasModelLike := datasourcemodel.Schemas("test1").
		WithLike(prefix+"%").
		WithInDatabase(idOne.DatabaseId()).
		WithWithDescribe(false).
		WithWithParameters(false).
		WithDependsOn(schemaModel1.ResourceReference(), schemaModel2.ResourceReference(), schemaModel3.ResourceReference(), schemaModel4.ResourceReference())

	schemasModelStartsWith := datasourcemodel.Schemas("test2").
		WithStartsWith(prefix+"1").
		WithInDatabase(idOne.DatabaseId()).
		WithWithDescribe(false).
		WithWithParameters(false).
		WithDependsOn(schemaModel1.ResourceReference(), schemaModel2.ResourceReference(), schemaModel3.ResourceReference(), schemaModel4.ResourceReference())

	schemasModelLimit := datasourcemodel.Schemas("test3").
		WithRowsAndFrom(1, prefix+"1").
		WithInDatabase(idOne.DatabaseId()).
		WithWithDescribe(false).
		WithWithParameters(false).
		WithDependsOn(schemaModel1.ResourceReference(), schemaModel2.ResourceReference(), schemaModel3.ResourceReference(), schemaModel4.ResourceReference())

	schemasModelInAccount := datasourcemodel.Schemas("test5").
		WithLike(prefix+"%").
		WithInAccount().
		WithWithDescribe(false).
		WithWithParameters(false).
		WithDependsOn(schemaModel1.ResourceReference(), schemaModel2.ResourceReference(), schemaModel3.ResourceReference(), schemaModel4.ResourceReference())

	schemasModelIn := datasourcemodel.Schemas("test4").
		WithInDatabase(idFour.DatabaseId()).
		WithStartsWith(idFour.Name()).
		WithWithDescribe(false).
		WithWithParameters(false).
		WithDependsOn(schemaModel1.ResourceReference(), schemaModel2.ResourceReference(), schemaModel3.ResourceReference(), schemaModel4.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Schema),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, schemaModel1, schemaModel2, schemaModel3, schemaModel4, schemasModelLike),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(schemasModelLike.DatasourceReference(), "schemas.#", "2"),
				),
			},
			{
				Config: config.FromModels(t, schemaModel1, schemaModel2, schemaModel3, schemaModel4, schemasModelStartsWith),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(schemasModelStartsWith.DatasourceReference(), "schemas.#", "1")),
					resourceshowoutputassert.SchemasDatasourceShowOutput(t, schemasModelStartsWith.DatasourceReference()).
						HasName(idOne.Name()),
				),
			},
			{
				Config: config.FromModels(t, schemaModel1, schemaModel2, schemaModel3, schemaModel4, schemasModelLimit),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(schemasModelLimit.DatasourceReference(), "schemas.#", "1")),
					resourceshowoutputassert.SchemasDatasourceShowOutput(t, schemasModelLimit.DatasourceReference()).
						HasName(idOne.Name()),
				),
			},
			{
				Config: config.FromModels(t, schemaModel1, schemaModel2, schemaModel3, schemaModel4, schemasModelIn),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(schemasModelIn.DatasourceReference(), "schemas.#", "1")),
					resourceshowoutputassert.SchemasDatasourceShowOutput(t, schemasModelIn.DatasourceReference()).
						HasName(idFour.Name()),
				),
			},
			{
				Config: config.FromModels(t, schemaModel1, schemaModel2, schemaModel3, schemaModel4, schemasModelInAccount),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(schemasModelInAccount.DatasourceReference(), "schemas.#", "2"),
				),
			},
		},
	})
}

func TestAcc_Schemas_CompleteUseCase(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(databaseCleanup)

	id := testClient().Ids.RandomDatabaseObjectIdentifierInDatabase(database.ID())
	comment := random.Comment()

	viewId := testClient().Ids.RandomSchemaObjectIdentifierInSchema(id)
	statement := "SELECT ROLE_NAME FROM INFORMATION_SCHEMA.APPLICABLE_ROLES"
	columnNames := []string{"ROLE_NAME"}

	schemaModel := model.Schema("test", id.DatabaseName(), id.Name()).
		WithComment(comment).
		WithIsTransient(datasources.BooleanTrue).
		WithWithManagedAccess(datasources.BooleanTrue)

	viewModel := model.View("test", viewId.DatabaseName(), viewId.SchemaName(), viewId.Name(), statement).
		WithColumnNames(columnNames...).
		WithDependsOn(schemaModel.ResourceReference())

	schemasModel := datasourcemodel.Schemas("test").
		WithLike(id.Name()).
		WithStartsWith(id.Name()).
		WithInDatabase(database.ID()).
		WithLimit(1).
		WithDependsOn(schemaModel.ResourceReference(), viewModel.ResourceReference())

	schemasModelWithoutAdditional := datasourcemodel.Schemas("test").
		WithLike(id.Name()).
		WithStartsWith(id.Name()).
		WithInDatabase(database.ID()).
		WithLimit(1).
		WithWithDescribe(false).
		WithWithParameters(false).
		WithDependsOn(schemaModel.ResourceReference(), viewModel.ResourceReference())

	schemasModelWithoutDescribe := datasourcemodel.Schemas("test").
		WithLike(id.Name()).
		WithStartsWith(id.Name()).
		WithInDatabase(database.ID()).
		WithLimit(1).
		WithWithDescribe(false).
		WithDependsOn(schemaModel.ResourceReference(), viewModel.ResourceReference())

	schemasModelWithoutParameters := datasourcemodel.Schemas("test").
		WithLike(id.Name()).
		WithStartsWith(id.Name()).
		WithInDatabase(database.ID()).
		WithLimit(1).
		WithWithParameters(false).
		WithDependsOn(schemaModel.ResourceReference(), viewModel.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: activeWarehouseSetOnUserProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Schema),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, schemaModel, viewModel, schemasModelWithoutAdditional),
				Check: assertThat(
					t,
					resourceshowoutputassert.SchemasDatasourceShowOutput(t, schemasModelWithoutAdditional.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasIsDefault(false).
						HasIsCurrent(true).
						HasDatabaseName(id.DatabaseName()).
						HasOwnerNotEmpty().
						HasComment(comment).
						HasOptions("TRANSIENT, MANAGED ACCESS").
						HasRetentionTimeNotEmpty().
						HasOwnerRoleTypeNotEmpty(),

					assert.Check(resource.TestCheckResourceAttr(schemasModelWithoutAdditional.DatasourceReference(), "schemas.0.describe_output.#", "0")),
					assert.Check(resource.TestCheckResourceAttr(schemasModelWithoutAdditional.DatasourceReference(), "schemas.0.parameters.#", "0")),
				),
			},
			{
				Config: config.FromModels(t, schemaModel, viewModel, schemasModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(schemasModelWithoutDescribe.DatasourceReference(), "schemas.0.describe_output.#", "0")),
					resourceparametersassert.SchemasDatasourceParameters(t, schemasModelWithoutDescribe.DatasourceReference()),
				),
			},
			{
				Config: config.FromModels(t, schemaModel, viewModel, schemasModelWithoutParameters),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttrSet(schemasModelWithoutParameters.DatasourceReference(), "schemas.0.describe_output.#")),
					assert.Check(resource.TestCheckResourceAttr(schemasModelWithoutParameters.DatasourceReference(), "schemas.0.parameters.#", "0")),
				),
			},
			{
				Config: config.FromModels(t, schemaModel, viewModel, schemasModel),
				Check: assertThat(
					t,
					resourceshowoutputassert.SchemasDatasourceShowOutput(t, schemasModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasIsDefault(false).
						HasIsCurrent(true).
						HasDatabaseName(id.DatabaseName()).
						HasOwnerNotEmpty().
						HasComment(comment).
						HasOptions("TRANSIENT, MANAGED ACCESS").
						HasRetentionTimeNotEmpty().
						HasOwnerRoleTypeNotEmpty(),

					resourceparametersassert.SchemasDatasourceParameters(t, schemasModel.DatasourceReference()).
						HasAllDefaultParameters(),

					resourceshowoutputassert.SchemasDatasourceDescribeOutput(t, schemasModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasNameNotEmpty().
						HasKind("VIEW"),
				),
			},
		},
	})
}

func TestAcc_Schemas_InApplication(t *testing.T) {
	applicationPackage, cleanup := testClient().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(cleanup)

	inApplicationPackage := datasourcemodel.Schemas("test").
		WithWithDescribe(false).
		WithWithParameters(false).
		WithInApplicationPackage(applicationPackage.ID())
	inMissingApplication := datasourcemodel.Schemas("test").
		WithInApplication(testClient().Ids.RandomAccountObjectIdentifier())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, inApplicationPackage),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttrWith(inApplicationPackage.DatasourceReference(), "schemas.#", func(value string) error {
					if value == "0" {
						return fmt.Errorf("expected the schemas of the application package, got none")
					}
					return nil
				})),
			},
			{
				Config:      config.FromModels(t, inMissingApplication),
				ExpectError: regexp.MustCompile("does not exist"),
			},
		},
	})
}

func TestAcc_Schemas_SchemaNotFound_WithPostConditions(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      schemasWithPostcondition(),
				ExpectError: regexp.MustCompile("there should be at least one schema"),
			},
		},
	})
}

func schemasWithPostcondition() string {
	return `
data "snowflake_schemas" "test" {
  like = "non-existing-schema"

  lifecycle {
    postcondition {
      condition     = length(self.schemas) > 0
      error_message = "there should be at least one schema"
    }
  }
}
`
}

func TestAcc_Schemas_BadCombination(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config:      schemasDatasourceConfigDbAndSchema(),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func schemasDatasourceConfigDbAndSchema() string {
	return fmt.Sprintf(`
data "snowflake_schemas" "test" {
  in {
    database = "%s"
    application = "foo"
    application_package = "bar"
  }
}
`, TestDatabaseName)
}
