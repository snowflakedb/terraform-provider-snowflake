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

func TestAcc_PrivacyPolicy_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	externalComment := random.Comment()

	const (
		bodyAnalysts    = "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"
		bodyConditional = "CASE WHEN CURRENT_ROLE() = 'ADMIN' THEN NO_PRIVACY_POLICY() ELSE PRIVACY_BUDGET(BUDGET_NAME => 'analysts', BUDGET_LIMIT => 50) END"
	)

	// body is updated in place with its own SET. comment is SET/UNSET and cannot share that SET.
	basic := model.PrivacyPolicy("t", id.DatabaseName(), id.SchemaName(), id.Name(), bodyAnalysts)
	withOptionals := model.PrivacyPolicy("t", id.DatabaseName(), id.SchemaName(), id.Name(), bodyConditional).
		WithComment(comment)
	commentUnset := model.PrivacyPolicy("t", id.DatabaseName(), id.SchemaName(), id.Name(), bodyConditional)
	ref := basic.ResourceReference()

	assertBasic := privacyPolicyAssertions(t, ref, id, bodyAnalysts, "")
	assertWithOptionals := privacyPolicyAssertions(t, ref, id, bodyConditional, comment)
	assertCommentUnset := privacyPolicyAssertions(t, ref, id, bodyConditional, "")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.PrivacyPolicy),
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
					resourceassert.ImportedPrivacyPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasBodyString(bodyAnalysts).
						HasCommentEmpty(),
					resourceshowoutputassert.ImportedPrivacyPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasKind("PRIVACY_POLICY").
						HasComment(""),
					resourceshowoutputassert.ImportedPrivacyPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasSignature("()").
						HasReturnType("PRIVACY_BUDGET").
						HasBody(bodyAnalysts),
				),
			},
			// Update the body and set the comment in place.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "body", tfjson.ActionUpdate, sdk.String(bodyAnalysts), sdk.String(bodyConditional)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import the policy with the comment set.
			{
				Config:            config.FromModels(t, withOptionals),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedPrivacyPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasBodyString(bodyConditional).
						HasCommentString(comment),
					resourceshowoutputassert.ImportedPrivacyPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceshowoutputassert.ImportedPrivacyPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasBody(bodyConditional),
				),
			},
			// Unset the comment and keep the body.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
						planchecks.ExpectNoChangeOnField(ref, "body"),
					},
				},
				Config: config.FromModels(t, commentUnset),
				Check:  assertThat(t, assertCommentUnset...),
			},
			// Destroy the policy.
			{
				Config:  config.FromModels(t, commentUnset),
				Destroy: true,
			},
			// Create the policy again with every field set.
			{
				PreConfig: func() {
					_, err := testClient().PrivacyPolicy.Show(t, id)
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
			// Import the policy created with every field set.
			{
				Config:            config.FromModels(t, withOptionals),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Revert external changes of the body and the comment.
			{
				PreConfig: func() {
					testClient().PrivacyPolicy.Alter(t, sdk.NewAlterPrivacyPolicyRequest(id).
						WithSet(*sdk.NewPrivacyPolicySetRequest().WithSetBody(bodyAnalysts)))
					testClient().PrivacyPolicy.Alter(t, sdk.NewAlterPrivacyPolicyRequest(id).
						WithSet(*sdk.NewPrivacyPolicySetRequest().WithComment(externalComment)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "body", sdk.String(bodyConditional), sdk.String(bodyAnalysts)),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "body", tfjson.ActionUpdate, sdk.String(bodyAnalysts), sdk.String(bodyConditional)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_PrivacyPolicy_Rename(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	renamedId := sdk.NewSchemaObjectIdentifier(id.DatabaseName(), id.SchemaName(), testClient().Ids.Alpha())

	const body = "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"

	basic := model.PrivacyPolicy("t", id.DatabaseName(), id.SchemaName(), id.Name(), body)
	renamed := model.PrivacyPolicy("t", id.DatabaseName(), id.SchemaName(), renamedId.Name(), body)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.PrivacyPolicy),
		Steps: []resource.TestStep{
			// Create the policy under its original name.
			{
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, privacyPolicyAssertions(t, ref, id, body, "")...),
			},
			// Rename the policy in place.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, renamed),
				Check:  assertThat(t, privacyPolicyAssertions(t, ref, renamedId, body, "")...),
			},
		},
	})
}

func privacyPolicyAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, body string, comment string) []assert.TestCheckFuncProvider {
	t.Helper()
	resourceCheck := resourceassert.PrivacyPolicyResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasBodyString(body).
		HasFullyQualifiedNameString(id.FullyQualifiedName())
	showCheck := resourceshowoutputassert.PrivacyPolicyShowOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("PRIVACY_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	describeCheck := resourceshowoutputassert.PrivacyPolicyDescribeOutput(t, ref).
		HasName(id.Name()).
		HasSignature("()").
		HasReturnType("PRIVACY_BUDGET").
		HasBody(body)
	showObject := objectassert.PrivacyPolicy(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("PRIVACY_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	details := objectassert.PrivacyPolicyDetails(t, id).
		HasName(id.Name()).
		HasSignature("()").
		HasReturnType("PRIVACY_BUDGET").
		HasBody(body)
	if comment == "" {
		resourceCheck = resourceCheck.HasCommentEmpty()
	} else {
		resourceCheck = resourceCheck.HasCommentString(comment)
	}
	return []assert.TestCheckFuncProvider{resourceCheck, showCheck, describeCheck, showObject, details}
}
