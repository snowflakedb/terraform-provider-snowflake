//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_CortexSearchService_basic(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	tableId := testClient().Ids.RandomSchemaObjectIdentifier()
	newWarehouse, newWarehouseCleanup := testClient().Warehouse.CreateWarehouse(t)
	t.Cleanup(newWarehouseCleanup)

	dataTypeVarchar32, _ := datatypes.ParseDataType("VARCHAR(32)")

	tableModelBasic := model.Table("t", TestDatabaseName, TestSchemaName, tableId.Name(), []sdk.TableColumnSignature{
		{Name: "ID", Type: testdatatypes.DataTypeNumber_38_0},
		{Name: "SOME_TEXT", Type: testdatatypes.DataTypeVarchar},
	}).WithChangeTracking(true)

	tableModelComplete := model.Table("t", TestDatabaseName, TestSchemaName, tableId.Name(), []sdk.TableColumnSignature{
		{Name: "ID", Type: testdatatypes.DataTypeNumber_38_0},
		{Name: "SOME_TEXT", Type: testdatatypes.DataTypeVarchar},
		{Name: "SOME_OTHER_TEXT", Type: dataTypeVarchar32},
	}).WithChangeTracking(true)

	cssModel := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", TestWarehouseName).
		WithComment("Terraform acceptance test").
		WithDependsOn(tableModelBasic.ResourceReference())

	cssModelWithAttributes := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", newWarehouse.ID().Name()).
		WithAttributes("SOME_OTHER_TEXT").
		WithComment("Terraform acceptance test - updated").
		WithEmbeddingModel("snowflake-arctic-embed-m-v1.5").
		WithPrimaryKey("SOME_TEXT").
		WithAutoSuspend(3600).
		WithRequestLogging(r.BooleanTrue).
		WithDependsOn(tableModelComplete.ResourceReference())

	cssModelPrimaryKeyUpdated := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", newWarehouse.ID().Name()).
		WithAttributes("SOME_OTHER_TEXT").
		WithComment("Terraform acceptance test - updated").
		WithEmbeddingModel("snowflake-arctic-embed-m-v1.5").
		WithPrimaryKey("SOME_OTHER_TEXT").
		WithAutoSuspend(7200).
		WithRequestLogging(r.BooleanFalse).
		WithDependsOn(tableModelComplete.ResourceReference())

	cssModelPrimaryKeyUnset := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", newWarehouse.ID().Name()).
		WithAttributes("SOME_OTHER_TEXT").
		WithComment("Terraform acceptance test - updated").
		WithEmbeddingModel("snowflake-arctic-embed-m-v1.5").
		WithDependsOn(tableModelComplete.ResourceReference())

	cssModelPrimaryKeyRestored := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", newWarehouse.ID().Name()).
		WithAttributes("SOME_OTHER_TEXT").
		WithComment("Terraform acceptance test - updated").
		WithEmbeddingModel("snowflake-arctic-embed-m-v1.5").
		WithPrimaryKey("SOME_TEXT").
		WithAutoSuspend(3600).
		WithRequestLogging(r.BooleanTrue).
		WithDependsOn(tableModelComplete.ResourceReference())

	cssModelAttributesUnset := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", newWarehouse.ID().Name()).
		WithComment("Terraform acceptance test - updated").
		WithEmbeddingModel("snowflake-arctic-embed-m-v1.5").
		WithPrimaryKey("SOME_TEXT").
		WithAutoSuspend(3600).
		WithRequestLogging(r.BooleanTrue).
		WithDependsOn(tableModelComplete.ResourceReference())

	cssModelForImport := model.CortexSearchService("css", TestDatabaseName, TestSchemaName, id.Name(), "SOME_TEXT",
		fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName()), "2 minutes", newWarehouse.ID().Name()).
		WithAttributes("SOME_OTHER_TEXT").
		WithComment("Terraform acceptance test - updated").
		WithPrimaryKey("SOME_TEXT").
		WithAutoSuspend(3600).
		WithRequestLogging(r.BooleanTrue).
		WithDependsOn(tableModelComplete.ResourceReference())

	resourceName := "snowflake_cortex_search_service.css"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: warehouseRequiredProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.CortexSearchService),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, tableModelBasic, cssModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr(resourceName, "database", TestDatabaseName),
					resource.TestCheckResourceAttr(resourceName, "schema", TestSchemaName),
					resource.TestCheckResourceAttr(resourceName, "on", "SOME_TEXT"),
					resource.TestCheckNoResourceAttr(resourceName, "attributes"),
					resource.TestCheckResourceAttr(resourceName, "warehouse", TestWarehouseName),
					resource.TestCheckResourceAttr(resourceName, "target_lag", "2 minutes"),
					resource.TestCheckResourceAttr(resourceName, "comment", "Terraform acceptance test"),
					resource.TestCheckResourceAttr(resourceName, "query", fmt.Sprintf("select SOME_TEXT from %s", tableId.FullyQualifiedName())),
					resource.TestCheckResourceAttrSet(resourceName, "created_on"),
					resource.TestCheckNoResourceAttr(resourceName, "embedding_model"),
					resource.TestCheckNoResourceAttr(resourceName, "primary_key"),
					resource.TestCheckNoResourceAttr(resourceName, "auto_suspend"),
					resource.TestCheckResourceAttr(resourceName, "request_logging", r.BooleanDefault),

					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.created_on"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.database_name", TestDatabaseName),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.schema_name", TestSchemaName),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.target_lag", "2 minutes"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.warehouse", TestWarehouseName),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.search_column", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.attribute_columns.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.columns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.columns.0", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.definition", fmt.Sprintf("select SOME_TEXT from %s", tableId.FullyQualifiedName())),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.comment", "Terraform acceptance test"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.service_query_url"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.data_timestamp"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.source_data_num_rows"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.indexing_state"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.indexing_error", ""),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.embedding_model", "snowflake-arctic-embed-m-v1.5"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.serving_state"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.scoring_profile_count"),
				),
			},
			{
				Config: accconfig.FromModels(t, tableModelComplete, cssModelWithAttributes),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr(resourceName, "database", TestDatabaseName),
					resource.TestCheckResourceAttr(resourceName, "schema", TestSchemaName),
					resource.TestCheckResourceAttr(resourceName, "on", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "attributes.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "attributes.0", "SOME_OTHER_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "warehouse", newWarehouse.ID().Name()),
					resource.TestCheckResourceAttr(resourceName, "target_lag", "2 minutes"),
					resource.TestCheckResourceAttr(resourceName, "comment", "Terraform acceptance test - updated"),
					resource.TestCheckResourceAttr(resourceName, "query", fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName())),
					resource.TestCheckResourceAttrSet(resourceName, "created_on"),
					resource.TestCheckResourceAttr(resourceName, "embedding_model", "snowflake-arctic-embed-m-v1.5"),
					resource.TestCheckResourceAttr(resourceName, "primary_key.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "primary_key.0", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "auto_suspend", "3600"),
					resource.TestCheckResourceAttr(resourceName, "request_logging", r.BooleanTrue),

					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.created_on"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.database_name", TestDatabaseName),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.schema_name", TestSchemaName),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.target_lag", "2 minutes"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.warehouse", newWarehouse.ID().Name()),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.search_column", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.attribute_columns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.attribute_columns.0", "SOME_OTHER_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.columns.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.columns.0", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.columns.1", "SOME_OTHER_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.definition", fmt.Sprintf("select SOME_TEXT, SOME_OTHER_TEXT from %s", tableId.FullyQualifiedName())),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.comment", "Terraform acceptance test - updated"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.service_query_url"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.data_timestamp"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.source_data_num_rows"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.indexing_state"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.indexing_error", ""),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.embedding_model", "snowflake-arctic-embed-m-v1.5"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.serving_state"),
					resource.TestCheckResourceAttrSet(resourceName, "describe_output.0.scoring_profile_count"),
				),
			},
			// primary_key, auto_suspend, and request_logging are updated in place
			{
				Config: accconfig.FromModels(t, tableModelComplete, cssModelPrimaryKeyUpdated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "primary_key.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "primary_key.0", "SOME_OTHER_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "auto_suspend", "7200"),
					resource.TestCheckResourceAttr(resourceName, "request_logging", r.BooleanFalse),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.primary_key_columns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.primary_key_columns.0", "SOME_OTHER_TEXT"),
				),
			},
			// removing primary_key, auto_suspend, and request_logging from the config resets them
			{
				Config: accconfig.FromModels(t, tableModelComplete, cssModelPrimaryKeyUnset),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "primary_key.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "auto_suspend", "0"),
					resource.TestCheckResourceAttr(resourceName, "request_logging", r.BooleanDefault),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.primary_key_columns.#", "0"),
				),
			},
			// setting primary_key, auto_suspend, and request_logging again
			{
				Config: accconfig.FromModels(t, tableModelComplete, cssModelPrimaryKeyRestored),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "primary_key.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "primary_key.0", "SOME_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "auto_suspend", "3600"),
					resource.TestCheckResourceAttr(resourceName, "request_logging", r.BooleanTrue),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.primary_key_columns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.primary_key_columns.0", "SOME_TEXT"),
				),
			},
			// removing attributes from the config unsets them in place
			{
				Config: accconfig.FromModels(t, tableModelComplete, cssModelAttributesUnset),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "attributes.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.attribute_columns.#", "0"),
				),
			},
			// setting attributes again updates them in place
			{
				Config: accconfig.FromModels(t, tableModelComplete, cssModelPrimaryKeyRestored),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "attributes.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "attributes.0", "SOME_OTHER_TEXT"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.attribute_columns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "describe_output.0.attribute_columns.0", "SOME_OTHER_TEXT"),
				),
			},
			// test import
			{
				Config:            accconfig.FromModels(t, tableModelComplete, cssModelForImport),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// auto_suspend and request_logging are not returned on SHOW/DESCRIBE, so they cannot be read back on import
				ImportStateVerifyIgnore: []string{"attributes", "on", "query", "target_lag", "warehouse", "describe_output.0.data_timestamp", "auto_suspend", "request_logging"},
			},
		},
	})
}
