//go:build account_level_tests

package testacc

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// SNOWFLAKE COWORK instances are Snowflake Intelligence objects, and an account can have only one, so this can't run in parallel
// with other tests creating one.
func TestAcc_Quota_SnowflakeCoworkInstance(t *testing.T) {
	intelligenceId, intelligenceCleanup := testClient().SnowflakeIntelligence.Create(t)
	t.Cleanup(intelligenceCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	sharedResource := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainSnowflakeCowork, Instance: intelligenceId.Name()}
	quotaModel := model.QuotaFromId("test", id).WithSharedResources(sharedResource)
	ref := quotaModel.ResourceReference()

	resource.Test(t, resource.TestCase{
		// Creating a quota requires an active warehouse in the session.
		ProtoV6ProviderFactories: warehouseRequiredProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Quota),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, quotaModel),
				Check: assertThat(t,
					resourceassert.QuotaResource(t, ref).
						HasSharedResources(sharedResource),
				),
			},
			{
				Config:            accconfig.FromModels(t, quotaModel),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
