//go:build account_level_tests

package testacc

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	acchelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

// An account can have one maintenance policy attached, so these tests change the account and have to run on their own.
func TestAcc_MaintenancePolicies_OnAccount(t *testing.T) {
	policy, policyCleanup := testClient().MaintenancePolicy.Create(t)
	t.Cleanup(policyCleanup)

	maintenancePoliciesModel := datasourcemodel.MaintenancePolicies("test").
		WithOnAccount()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Attach the policy to the account and read it with the on filter.
			{
				PreConfig: func() {
					accountPolicies, err := testClient().MaintenancePolicy.ShowOnAccount(t)
					require.NoError(t, err)
					require.Empty(t, accountPolicies, "the account already has a maintenance policy attached, and only one is allowed")
					t.Cleanup(testClient().MaintenancePolicy.AttachToAccount(t, policy.ID()))
				},
				Config: accconfig.FromModels(t, maintenancePoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(maintenancePoliciesModel.DatasourceReference(), "maintenance_policies.#", "1")),
					resourceshowoutputassert.MaintenancePoliciesDatasourceShowOutput(t, maintenancePoliciesModel.DatasourceReference()).
						HasName(policy.Name).
						HasDatabaseName(policy.DatabaseName).
						HasSchemaName(policy.SchemaName).
						HasOptions(`{"target_scopes":["APPLICATIONS"]}`).
						HasSetOn("ACCOUNT"),
				),
			},
		},
	})
}

func TestAcc_MaintenancePolicies_OnApplication(t *testing.T) {
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	testClient().Stage.PutOnStageWithContent(t, stage.ID(), "manifest.yml", "")
	testClient().Stage.PutOnStageWithContent(t, stage.ID(), "setup.sql", "CREATE APPLICATION ROLE IF NOT EXISTS APP_HELLO_SNOWFLAKE;")
	applicationPackage, packageCleanup := testClient().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(packageCleanup)
	testClient().ApplicationPackage.RegisterVersion(t, applicationPackage.ID(), stage.ID(), "V1")
	application, applicationCleanup := testClient().Application.CreateApplication(t, applicationPackage.ID(), "V1")
	t.Cleanup(applicationCleanup)

	policy, policyCleanup := testClient().MaintenancePolicy.Create(t)
	t.Cleanup(policyCleanup)

	maintenancePoliciesModel := datasourcemodel.MaintenancePolicies("test").
		WithOnApplication(application.ID())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Attach the policy to the application and read it with the on filter.
			{
				PreConfig: func() {
					t.Cleanup(testClient().MaintenancePolicy.AttachToApplication(t, application.ID(), policy.ID()))
				},
				Config: accconfig.FromModels(t, maintenancePoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(maintenancePoliciesModel.DatasourceReference(), "maintenance_policies.#", "1")),
					resourceshowoutputassert.MaintenancePoliciesDatasourceShowOutput(t, maintenancePoliciesModel.DatasourceReference()).
						HasName(policy.Name).
						HasOptions("").
						HasSetOn("APPLICATION"),
				),
			},
		},
	})
}

func TestAcc_MaintenancePolicies_InApplicationPackage(t *testing.T) {
	applicationPackage, packageCleanup := testClient().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(packageCleanup)
	schema, schemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, applicationPackage.ID())
	t.Cleanup(schemaCleanup)
	id := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	_, policyCleanup := testClient().MaintenancePolicy.CreateWithRequest(t, sdk.NewCreateMaintenancePolicyRequest(id, acchelpers.MaintenancePolicySchedule))
	t.Cleanup(policyCleanup)

	maintenancePoliciesModel := datasourcemodel.MaintenancePolicies("test").
		WithInApplicationPackage(applicationPackage.ID())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Find the policy created in a schema of the application package.
			{
				Config: accconfig.FromModels(t, maintenancePoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(maintenancePoliciesModel.DatasourceReference(), "maintenance_policies.#", "1")),
					resourceshowoutputassert.MaintenancePoliciesDatasourceShowOutput(t, maintenancePoliciesModel.DatasourceReference()).
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()),
				),
			},
		},
	})
}
