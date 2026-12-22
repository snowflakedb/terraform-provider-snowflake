//go:build non_account_level_tests

package testacc

import (
	"testing"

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
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_IngressPolicy_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	externalComment := random.Comment()

	basic := model.IngressPolicyFromId("t", id, acchelpers.IngressPolicyAllowCorporateDefinition)
	withComment := model.IngressPolicyFromId("t", id, acchelpers.IngressPolicyAllowCorporateDefinition).
		WithComment(comment)
	withChangedDefinition := model.IngressPolicyFromId("t", id, acchelpers.IngressPolicyAllowOfficeDefinition).
		WithComment(comment)
	// The same definition with another indentation width and a comment is the same parsed YAML.
	reformatted := model.IngressPolicyFromId("t", id, `# reformatted
conditions:
    - name: from_office
      expression: $CLIENT_IP IN ('198.51.100.0/24')
actions:
    - type: allow request
      when_any:
          - name: from_office`).
		WithComment(comment)
	ref := basic.ResourceReference()

	assertBasic := ingressPolicyAssertions(t, ref, id, "", acchelpers.IngressPolicyAllowCorporateDefinition)
	assertWithComment := ingressPolicyAssertions(t, ref, id, comment, acchelpers.IngressPolicyAllowCorporateDefinition)
	assertChanged := ingressPolicyAssertions(t, ref, id, comment, acchelpers.IngressPolicyAllowOfficeDefinition)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.IngressPolicy),
		Steps: []resource.TestStep{
			// Create the policy with the policy definition only.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import the policy with the policy definition only.
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedIngressPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentEmpty().
						HasPolicyDefinitionString(acchelpers.IngressPolicyAllowCorporateDefinition),
					resourceshowoutputassert.ImportedIngressPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasKind("INGRESS_POLICY").
						HasComment(""),
					resourceshowoutputassert.ImportedIngressPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasPolicyDefinition(acchelpers.IngressPolicyAllowCorporateDefinition),
				),
			},
			// Set the comment.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withComment),
				Check:  assertThat(t, assertWithComment...),
			},
			// Change the policy definition.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "policy_definition", tfjson.ActionUpdate, sdk.String(acchelpers.IngressPolicyAllowCorporateDefinition), sdk.String(acchelpers.IngressPolicyAllowOfficeDefinition)),
					},
				},
				Config: config.FromModels(t, withChangedDefinition),
				Check:  assertThat(t, assertChanged...),
			},
			// Import the policy with every field set.
			{
				Config:            config.FromModels(t, withChangedDefinition),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedIngressPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasCommentString(comment).
						HasPolicyDefinitionString(acchelpers.IngressPolicyAllowOfficeDefinition),
					resourceshowoutputassert.ImportedIngressPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceshowoutputassert.ImportedIngressPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasPolicyDefinition(acchelpers.IngressPolicyAllowOfficeDefinition),
				),
			},
			// A reformatted policy definition that parses to the same YAML does not cause a diff.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, reformatted),
				Check: assertThat(t,
					objectassert.IngressPolicyDetails(t, id).
						HasPolicyDefinition(acchelpers.IngressPolicyAllowOfficeDefinition),
				),
			},
			// Unset the comment and set the original policy definition.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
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
			// Create the policy with every field set.
			{
				PreConfig: func() {
					_, err := testClient().IngressPolicy.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, withComment),
				Check:  assertThat(t, assertWithComment...),
			},
			// Revert external changes of the comment and the policy definition.
			{
				PreConfig: func() {
					testClient().IngressPolicy.Alter(t, sdk.NewAlterIngressPolicyRequest(id).
						WithSet(*sdk.NewIngressPolicySetRequest().WithComment(externalComment)))
					testClient().IngressPolicy.Alter(t, sdk.NewAlterIngressPolicyRequest(id).
						WithSetPolicyDefinition(*sdk.NewIngressPolicyAlterPolicyDefinitionRequest(acchelpers.IngressPolicyAllowOfficeDefinition)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "policy_definition", sdk.String(acchelpers.IngressPolicyAllowCorporateDefinition), sdk.String(acchelpers.IngressPolicyAllowOfficeDefinition)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "policy_definition", tfjson.ActionUpdate, sdk.String(acchelpers.IngressPolicyAllowOfficeDefinition), sdk.String(acchelpers.IngressPolicyAllowCorporateDefinition)),
					},
				},
				Config: config.FromModels(t, withComment),
				Check:  assertThat(t, assertWithComment...),
			},
		},
	})
}

func ingressPolicyAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, comment string, describedPolicyDefinition string) []assert.TestCheckFuncProvider {
	t.Helper()
	resourceCheck := resourceassert.IngressPolicyResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasPolicyDefinitionString(describedPolicyDefinition).
		HasFullyQualifiedNameString(id.FullyQualifiedName())
	showCheck := resourceshowoutputassert.IngressPolicyShowOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("INGRESS_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	describeCheck := resourceshowoutputassert.IngressPolicyDescribeOutput(t, ref).
		HasName(id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(comment).
		HasPolicyDefinition(describedPolicyDefinition)
	showObject := objectassert.IngressPolicy(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("INGRESS_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	details := objectassert.IngressPolicyDetails(t, id).
		HasName(id.Name()).
		HasComment(comment).
		HasPolicyDefinition(describedPolicyDefinition)
	if comment == "" {
		resourceCheck = resourceCheck.HasCommentEmpty()
	} else {
		resourceCheck = resourceCheck.HasCommentString(comment)
	}
	return []assert.TestCheckFuncProvider{resourceCheck, showCheck, describeCheck, showObject, details}
}
