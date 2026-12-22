//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// These tests show which resources need an active warehouse in the session, so their tests have to use
// warehouseRequiredProviderFactory. Plain DDL doesn't need one; see the doc of warehouseRequiredProviderFactory for what does.
var noActiveWarehouseError = regexp.MustCompile(`No active warehouse selected in the current session`)

func TestAcc_SnowflakeBehavior_NoActiveWarehouse(t *testing.T) {
	testCases := []struct {
		name string
		// resourceModel is lazy, because some of the models create test objects.
		resourceModel func(t *testing.T) config.ResourceModel
		// expectWarehouseError is true for the resources that need an active warehouse.
		expectWarehouseError bool
	}{
		{
			name: "plain DDL works",
			resourceModel: func(t *testing.T) config.ResourceModel {
				t.Helper()
				return model.Database("test", testClient().Ids.RandomAccountObjectIdentifier().Name())
			},
			expectWarehouseError: false,
		},
		{
			name: "quota",
			resourceModel: func(t *testing.T) config.ResourceModel {
				t.Helper()
				return model.QuotaFromId("test", testClient().Ids.RandomSchemaObjectIdentifier())
			},
			expectWarehouseError: true,
		},
		{
			// snowflake_table reads POLICY_REFERENCES, which is a query.
			name: "table",
			resourceModel: func(t *testing.T) config.ResourceModel {
				t.Helper()
				id := testClient().Ids.RandomSchemaObjectIdentifier()
				columns := []sdk.TableColumnSignature{{Name: "ID", Type: testdatatypes.DataTypeNumber_38_0}}
				return model.Table("test", id.DatabaseName(), id.SchemaName(), id.Name(), columns)
			},
			expectWarehouseError: true,
		},
		{
			name: "dbt project",
			resourceModel: func(t *testing.T) config.ResourceModel {
				t.Helper()
				source := dbtProjectStageTestSource(t, "")
				return model.DbtProjectFromId("test", testClient().Ids.RandomSchemaObjectIdentifier(), source.source)
			},
			expectWarehouseError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			step := resource.TestStep{
				Config: config.FromModels(t, providermodel.SnowflakeProvider().WithNoActiveWarehouse(), tc.resourceModel(t)),
			}
			if tc.expectWarehouseError {
				step.ExpectError = noActiveWarehouseError
			}

			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: noActiveWarehouseProviderFactory,
				TerraformVersionChecks: []tfversion.TerraformVersionCheck{
					tfversion.RequireAbove(tfversion.Version1_5_0),
				},
				Steps: []resource.TestStep{step},
			})
		})
	}
}
