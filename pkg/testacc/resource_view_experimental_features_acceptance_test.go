//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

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
		WithComment(comment)
	viewModelWithOtherStatement := model.View("test", id.DatabaseName(), id.SchemaName(), id.Name(), otherStatement).
		WithComment(comment)

	var createdOn string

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
				Config: accconfig.FromModels(t, providerModel, viewModelWithOtherStatement),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(viewModelWithOtherStatement.ResourceReference(), plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(viewModelWithOtherStatement.ResourceReference(), "statement", otherStatement),
					resource.TestCheckResourceAttr(viewModelWithOtherStatement.ResourceReference(), "comment", comment),
					func(_ *terraform.State) error {
						view, err := testClient().View.Show(t, id)
						if err != nil {
							return err
						}
						if view.CreatedOn != createdOn {
							return fmt.Errorf("expected the view to be altered, but it was recreated: created_on changed from %s to %s", createdOn, view.CreatedOn)
						}
						stream, err := testClient().Stream.Show(t, streamId)
						if err != nil {
							return err
						}
						if stream.Stale {
							return fmt.Errorf("expected the stream %s on the view to stay readable, but it is stale", streamId.FullyQualifiedName())
						}
						return nil
					},
				),
			},
		},
	})
}
