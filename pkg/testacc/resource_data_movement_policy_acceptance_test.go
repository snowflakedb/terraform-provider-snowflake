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

func TestAcc_DataMovementPolicy_BasicUseCase(t *testing.T) {
	// Snowflake upper-cases rule names in ENFORCE_RULES and ALERT_RULES, and the test database name has lower-case letters.
	// The policy shares the rule schema, so import can qualify the rule names that DESCRIBE returns.
	database, databaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(databaseCleanup)
	schema, schemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, database.ID())
	t.Cleanup(schemaCleanup)

	enforceRule, enforceRuleCleanup := testClient().DataMovementPolicy.CreateRuleInSchema(t, sdk.DataMovementRuleTypeCopyIntoExternalStage, schema.ID())
	t.Cleanup(enforceRuleCleanup)
	alertRule, alertRuleCleanup := testClient().DataMovementPolicy.CreateRuleInSchema(t, sdk.DataMovementRuleTypeProgrammaticFetch, schema.ID())
	t.Cleanup(alertRuleCleanup)
	externalEnforceRule, externalEnforceRuleCleanup := testClient().DataMovementPolicy.CreateRuleInSchema(t, sdk.DataMovementRuleTypeAgentAccess, schema.ID())
	t.Cleanup(externalEnforceRuleCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	comment := random.Comment()
	externalComment := random.Comment()

	basic := model.DataMovementPolicyFromId("t", id)
	withOptionals := model.DataMovementPolicyFromId("t", id).
		WithEnforceRules(enforceRule).
		WithAlertRules(alertRule).
		WithComment(comment)
	ref := basic.ResourceReference()

	assertBasic := dataMovementPolicyAssertions(t, ref, id, nil, nil, "")
	assertWithOptionals := dataMovementPolicyAssertions(t, ref, id, &enforceRule, &alertRule, comment)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DataMovementPolicy),
		Steps: []resource.TestStep{
			// Create - without optionals
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import - without optionals
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedDataMovementPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasEnforceRulesEmpty().
						HasAlertRulesEmpty().
						HasCommentEmpty(),
					resourceshowoutputassert.ImportedDataMovementPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasKind("DATA_MOVEMENT_POLICY").
						HasComment(""),
					resourceshowoutputassert.ImportedDataMovementPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasNoEnforceRules().
						HasNoAlertRules().
						HasComment(""),
				),
			},
			// Update - set optionals
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "enforce_rules", tfjson.ActionUpdate, nil, []string{enforceRule.FullyQualifiedName()}),
						planchecks.ExpectSetChange(ref, "alert_rules", tfjson.ActionUpdate, nil, []string{alertRule.FullyQualifiedName()}),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import - with optionals
			{
				Config:            config.FromModels(t, withOptionals),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedDataMovementPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasEnforceRules(enforceRule.FullyQualifiedName()).
						HasAlertRules(alertRule.FullyQualifiedName()).
						HasCommentString(comment),
					resourceshowoutputassert.ImportedDataMovementPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceshowoutputassert.ImportedDataMovementPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasEnforceRules(enforceRule.Name()).
						HasAlertRules(alertRule.Name()).
						HasComment(comment),
				),
			},
			// Update - unset optionals
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "enforce_rules", tfjson.ActionUpdate, []string{enforceRule.FullyQualifiedName()}, nil),
						planchecks.ExpectSetChange(ref, "alert_rules", tfjson.ActionUpdate, []string{alertRule.FullyQualifiedName()}, nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Destroy - ensure the policy is removed
			{
				Config:  config.FromModels(t, basic),
				Destroy: true,
			},
			// Create - with optionals
			{
				PreConfig: func() {
					_, err := testClient().DataMovementPolicy.Show(t, id)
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
			// Update - external changes
			{
				PreConfig: func() {
					err := testClient().DataMovementPolicy.Alter(t, sdk.NewAlterDataMovementPolicyRequest(id).
						WithSet(*sdk.NewDataMovementPolicySetRequest().
							WithEnforceRules([]sdk.SchemaObjectIdentifier{externalEnforceRule}).
							WithComment(externalComment)))
					require.NoError(t, err)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetDrift(ref, "enforce_rules", []string{enforceRule.FullyQualifiedName()}, []string{externalEnforceRule.FullyQualifiedName()}),
						planchecks.ExpectSetChange(ref, "enforce_rules", tfjson.ActionUpdate, []string{externalEnforceRule.FullyQualifiedName()}, []string{enforceRule.FullyQualifiedName()}),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectNoChangeOnField(ref, "alert_rules"),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func dataMovementPolicyAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, enforceRule *sdk.SchemaObjectIdentifier, alertRule *sdk.SchemaObjectIdentifier, comment string) []assert.TestCheckFuncProvider {
	t.Helper()
	resourceCheck := resourceassert.DataMovementPolicyResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasFullyQualifiedNameString(id.FullyQualifiedName())
	showCheck := resourceshowoutputassert.DataMovementPolicyShowOutput(t, ref).
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("DATA_MOVEMENT_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	describeCheck := resourceshowoutputassert.DataMovementPolicyDescribeOutput(t, ref).
		HasComment(comment)
	showObject := objectassert.DataMovementPolicy(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("DATA_MOVEMENT_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	details := objectassert.DataMovementPolicyDetails(t, id).
		HasComment(comment)

	if enforceRule == nil {
		resourceCheck = resourceCheck.HasEnforceRulesEmpty()
		describeCheck = describeCheck.HasNoEnforceRules()
		details = details.HasNoEnforceRules()
	} else {
		resourceCheck = resourceCheck.HasEnforceRules(enforceRule.FullyQualifiedName())
		describeCheck = describeCheck.HasEnforceRules(enforceRule.Name())
		details = details.HasEnforceRules(enforceRule.Name())
	}
	if alertRule == nil {
		resourceCheck = resourceCheck.HasAlertRulesEmpty()
		describeCheck = describeCheck.HasNoAlertRules()
		details = details.HasNoAlertRules()
	} else {
		resourceCheck = resourceCheck.HasAlertRules(alertRule.FullyQualifiedName())
		describeCheck = describeCheck.HasAlertRules(alertRule.Name())
		details = details.HasAlertRules(alertRule.Name())
	}
	if comment == "" {
		resourceCheck = resourceCheck.HasCommentEmpty()
	} else {
		resourceCheck = resourceCheck.HasCommentString(comment)
	}
	return []assert.TestCheckFuncProvider{resourceCheck, showCheck, describeCheck, showObject, details}
}
