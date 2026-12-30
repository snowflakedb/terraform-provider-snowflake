//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TestAcc_Experimental_View_CreateOrAlter verifies that with the VIEW_CREATE_OR_ALTER experiment enabled,
// a change to the statement alters the view instead of recreating it, so a stream on the view stays readable.
func TestAcc_Experimental_View_CreateOrAlter(t *testing.T) {
	table, tableCleanup := testClient().Table.CreateWithColumns(t, []sdk.TableColumnRequest{
		*sdk.NewTableColumnRequest("ID", testdatatypes.DataTypeNumber),
		*sdk.NewTableColumnRequest("FOO", testdatatypes.DataTypeNumber),
	})
	t.Cleanup(tableCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	streamId := testClient().Ids.RandomSchemaObjectIdentifier()
	statement := fmt.Sprintf("SELECT id, foo FROM %s", table.ID().FullyQualifiedName())
	otherStatement := fmt.Sprintf("SELECT id, foo FROM %s WHERE id > 0", table.ID().FullyQualifiedName())
	comment := random.Comment()

	providerModel := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ViewCreateOrAlter)
	viewModel := model.View("test", id.DatabaseName(), id.SchemaName(), id.Name(), statement).
		WithComment(comment).
		WithIsSecure("true").
		WithChangeTracking("true")
	viewModelWithOtherStatement := model.View("test", id.DatabaseName(), id.SchemaName(), id.Name(), otherStatement).
		WithComment(comment).
		WithIsSecure("true").
		WithChangeTracking("true")
	viewModelWithoutOptionals := model.View("test", id.DatabaseName(), id.SchemaName(), id.Name(), statement)

	var createdOn string
	// The creation time is known only after the first step, so the assertion is built when the check runs.
	assertNotRecreated := func(s *terraform.State) error {
		return objectassert.View(t, id).HasCreatedOn(createdOn).ToTerraformTestCheckFunc(t, testClient())(s)
	}
	expectUpdate := func(reference string) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(reference, plancheck.ResourceActionUpdate),
			},
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: viewCreateOrAlterProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.View),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, providerModel, viewModel),
				Check: func(_ *terraform.State) error {
					view, err := testClient().View.Show(t, id)
					if err != nil {
						return err
					}
					createdOn = view.CreatedOn
					return nil
				},
			},
			// The stream on the view is created outside Terraform; CREATE OR ALTER VIEW must neither recreate the view nor make the stream stale.
			{
				PreConfig: func() {
					_, streamCleanup := testClient().Stream.CreateOnViewWithRequest(t, sdk.NewCreateOnViewStreamRequest(streamId, id))
					t.Cleanup(streamCleanup)
				},
				Config:           accconfig.FromModels(t, providerModel, viewModelWithOtherStatement),
				ConfigPlanChecks: expectUpdate(viewModelWithOtherStatement.ResourceReference()),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(viewModelWithOtherStatement.ResourceReference(), "statement", otherStatement),
					resource.TestCheckResourceAttr(viewModelWithOtherStatement.ResourceReference(), "comment", comment),
					assertNotRecreated,
					assertThat(t, objectassert.Stream(t, streamId).HasStale(false)),
				),
			},
			// Fields removed from the config together with a statement change are reset.
			{
				Config:           accconfig.FromModels(t, providerModel, viewModelWithoutOptionals),
				ConfigPlanChecks: expectUpdate(viewModelWithoutOptionals.ResourceReference()),
				Check: resource.ComposeAggregateTestCheckFunc(
					assertNotRecreated,
					assertThat(t, objectassert.View(t, id).
						HasComment("").
						HasIsSecure(false).
						HasChangeTracking("OFF")),
				),
			},
		},
	})
}
