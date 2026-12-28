//go:build account_level_tests

package testacc

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_Database_DefaultMetadataWriteFormat(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	withoutFormat := model.Database("test", id.Name())
	withIceberg := model.Database("test", id.Name()).WithDefaultMetadataWriteFormatEnum(sdk.DefaultMetadataWriteFormatIceberg)
	withSnowflake := model.Database("test", id.Name()).WithDefaultMetadataWriteFormatEnum(sdk.DefaultMetadataWriteFormatSnowflake)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Database),
		Steps: []resource.TestStep{
			// Create - without the parameter (Snowflake default)
			{
				Config: accconfig.FromModels(t, withoutFormat),
				Check: assertThat(t,
					objectparametersassert.DatabaseParameters(t, id).
						HasDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatSnowflake).
						HasDefaultMetadataWriteFormatLevel(""),
					resourceassert.DatabaseResource(t, withoutFormat.ResourceReference()).
						HasNameString(id.Name()),
				),
			},
			// Set to ICEBERG
			{
				Config: accconfig.FromModels(t, withIceberg),
				Check: assertThat(t,
					objectparametersassert.DatabaseParameters(t, id).
						HasDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatIceberg).
						HasDefaultMetadataWriteFormatLevel(sdk.ParameterTypeDatabase),
					resourceassert.DatabaseResource(t, withIceberg.ResourceReference()).
						HasDefaultMetadataWriteFormatEnum(sdk.DefaultMetadataWriteFormatIceberg),
				),
			},
			// Import
			{
				Config:            accconfig.FromModels(t, withIceberg),
				ResourceName:      withIceberg.ResourceReference(),
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"drop_public_schema_on_creation", // create-only; not returned by Snowflake
				},
			},
			// Change to SNOWFLAKE (explicitly set to the default value)
			{
				Config: accconfig.FromModels(t, withSnowflake),
				Check: assertThat(t,
					objectparametersassert.DatabaseParameters(t, id).
						HasDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatSnowflake).
						HasDefaultMetadataWriteFormatLevel(sdk.ParameterTypeDatabase),
					resourceassert.DatabaseResource(t, withSnowflake.ResourceReference()).
						HasDefaultMetadataWriteFormatEnum(sdk.DefaultMetadataWriteFormatSnowflake),
				),
			},
			// Remove from the config (unset)
			{
				Config: accconfig.FromModels(t, withoutFormat),
				Check: assertThat(t,
					objectparametersassert.DatabaseParameters(t, id).
						HasDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatSnowflake).
						HasDefaultMetadataWriteFormatLevel(""),
				),
			},
		},
	})
}
