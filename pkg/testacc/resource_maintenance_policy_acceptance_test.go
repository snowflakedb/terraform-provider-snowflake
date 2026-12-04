//go:build non_account_level_tests

package testacc

import (
	"testing"

	tfjson "github.com/hashicorp/terraform-json"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	acchelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_MaintenancePolicy_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	schedule := acchelpers.MaintenancePolicySchedule
	otherSchedule := "USING CRON 0 3 * * SUN America/Los_Angeles"
	externalSchedule := "USING CRON 0 4 * * MON UTC"
	comment := random.Comment()
	externalComment := random.Comment()

	basic := model.MaintenancePolicyFromId("t", id, schedule)
	withOptionals := model.MaintenancePolicyFromId("t", id, otherSchedule).
		WithComment(comment)
	ref := basic.ResourceReference()

	assertBasic := maintenancePolicyAssertions(t, ref, id, schedule, "")
	assertWithOptionals := maintenancePolicyAssertions(t, ref, id, otherSchedule, comment)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.MaintenancePolicy),
		Steps: []resource.TestStep{
			// Create the policy with only the required fields.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import the policy created with only the required fields.
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedMaintenancePolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasScheduleString(schedule).
						HasCommentEmpty(),
					resourceshowoutputassert.ImportedMaintenancePolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasKind("MAINTENANCE_POLICY").
						HasComment(""),
					resourceshowoutputassert.ImportedMaintenancePolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasSchedule(schedule).
						HasComment(""),
				),
			},
			// Update the schedule and set the comment.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "schedule", tfjson.ActionUpdate, sdk.String(schedule), sdk.String(otherSchedule)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import the policy with all fields set.
			{
				Config:            config.FromModels(t, withOptionals),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedMaintenancePolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasScheduleString(otherSchedule).
						HasCommentString(comment),
					resourceshowoutputassert.ImportedMaintenancePolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceshowoutputassert.ImportedMaintenancePolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasSchedule(otherSchedule).
						HasComment(comment),
				),
			},
			// Restore the schedule and unset the comment.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "schedule", tfjson.ActionUpdate, sdk.String(otherSchedule), sdk.String(schedule)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Destroy the policy.
			{
				Config:  config.FromModels(t, basic),
				Destroy: true,
			},
			// Create the policy with all fields set.
			{
				PreConfig: func() {
					_, err := testClient().MaintenancePolicy.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Detect the schedule and comment changed outside Terraform and restore them.
			{
				PreConfig: func() {
					testClient().MaintenancePolicy.Alter(t, sdk.NewAlterMaintenancePolicyRequest(id).
						WithSet(*sdk.NewMaintenancePolicySetRequest().
							WithSchedule(externalSchedule).
							WithComment(externalComment)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "schedule", sdk.String(otherSchedule), sdk.String(externalSchedule)),
						planchecks.ExpectChange(ref, "schedule", tfjson.ActionUpdate, sdk.String(externalSchedule), sdk.String(otherSchedule)),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_MaintenancePolicy_ExternalDrop(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	schedule := acchelpers.MaintenancePolicySchedule

	basic := model.MaintenancePolicyFromId("t", id, schedule)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.MaintenancePolicy),
		Steps: []resource.TestStep{
			// Create the policy.
			{
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, maintenancePolicyAssertions(t, ref, id, schedule, "")...),
			},
			// Recreate the policy after it was dropped outside Terraform.
			{
				PreConfig: func() {
					testClient().MaintenancePolicy.DropFunc(t, id)()
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, maintenancePolicyAssertions(t, ref, id, schedule, "")...),
			},
		},
	})
}

func maintenancePolicyAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, schedule string, comment string) []assert.TestCheckFuncProvider {
	t.Helper()
	resourceCheck := resourceassert.MaintenancePolicyResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasFullyQualifiedNameString(id.FullyQualifiedName()).
		HasScheduleString(schedule)
	if comment == "" {
		resourceCheck = resourceCheck.HasCommentEmpty()
	} else {
		resourceCheck = resourceCheck.HasCommentString(comment)
	}
	showCheck := resourceshowoutputassert.MaintenancePolicyShowOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("MAINTENANCE_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasSetOn("").
		HasComment(comment)
	describeCheck := resourceshowoutputassert.MaintenancePolicyDescribeOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasSchedule(schedule).
		HasComment(comment)
	showObject := objectassert.MaintenancePolicy(t, id).
		HasName(id.Name()).
		HasKind("MAINTENANCE_POLICY").
		HasComment(comment)
	details := objectassert.MaintenancePolicyDetails(t, id).
		HasSchedule(schedule).
		HasComment(comment)
	return []assert.TestCheckFuncProvider{resourceCheck, showCheck, describeCheck, showObject, details}
}
