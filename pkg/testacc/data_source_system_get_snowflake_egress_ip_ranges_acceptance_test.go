//go:build non_account_level_tests

package testacc

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_SystemGetSnowflakeEgressIpRanges_BasicUseCase(t *testing.T) {
	datasourceModel := datasourcemodel.SystemGetSnowflakeEgressIpRanges("test")
	ref := datasourceModel.DatasourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, datasourceModel),
				Check: assertThat(t,
					resourceshowoutputassert.SystemGetSnowflakeEgressIpRangesDatasourceIpRanges(t, ref).
						HasIpRangesNotEmpty(),
					resourceshowoutputassert.SystemGetSnowflakeEgressIpRangesDatasourceIpRange(t, ref, 0).
						HasIpv4PrefixInCidrFormat().
						HasEffectiveInRfc3339().
						HasExpiresInRfc3339(),
				),
			},
		},
	})
}
