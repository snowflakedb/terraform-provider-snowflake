//go:build non_account_level_tests

package testacc

import (
	"regexp"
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

func TestAcc_FeaturePolicy_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	externalComment := random.Comment()

	const (
		policyDefinition         = acchelpers.FeaturePolicyBlockTemporaryTablesDefinition
		externalPolicyDefinition = acchelpers.FeaturePolicyBlockTemporaryTasksDefinition
	)
	configuredPolicyDefinition := policyDefinition + "\n"
	describedPolicyDefinition := acchelpers.FeaturePolicyNormalizedDefinition(t, policyDefinition)
	describedExternalPolicyDefinition := acchelpers.FeaturePolicyNormalizedDefinition(t, externalPolicyDefinition)

	basic := model.FeaturePolicyFromId("t", id).
		WithBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks)
	withOptionals := model.FeaturePolicyFromId("t", id).
		WithBlockedObjectTypesForCreation("TABLE", "views").
		WithComment(comment).
		WithPolicyDefinitionMultiline(policyDefinition)
	// The same definition with another indentation width, a comment, and a flow style value is the same parsed YAML.
	reformatted := model.FeaturePolicyFromId("t", id).
		WithBlockedObjectTypesForCreation("TABLE", "views").
		WithComment(comment).
		WithPolicyDefinitionMultiline("# reformatted\nblocked_creation_rules:\n    - {object_type: TABLE, block_when: \"$IS_TEMPORARY\"}")
	ref := basic.ResourceReference()

	// After an apply, the state keeps the configured blocked object types instead of the ones Snowflake returns.
	assertBasic := featurePolicyAssertions(t, ref, id, []string{"TASKS"}, []sdk.FeaturePolicyObjectType{sdk.FeaturePolicyObjectTypeTasks}, "", "")
	assertWithOptionals := featurePolicyAssertions(t, ref, id, []string{"TABLE", "views"}, []sdk.FeaturePolicyObjectType{sdk.FeaturePolicyObjectTypeTables, sdk.FeaturePolicyObjectTypeViews}, comment, describedPolicyDefinition)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.FeaturePolicy),
		Steps: []resource.TestStep{
			// Create the policy with the blocked object types only.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import the policy with the blocked object types only.
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedFeaturePolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks).
						HasCommentEmpty().
						HasPolicyDefinitionEmpty(),
					resourceshowoutputassert.ImportedFeaturePolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasKind("FEATURE_POLICY").
						HasComment(""),
					resourceshowoutputassert.ImportedFeaturePolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks).
						HasPolicyDefinition(""),
				),
			},
			// Set the comment and the policy definition, and change the blocked object types with an alias and a lowercase value.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "blocked_object_types_for_creation", tfjson.ActionUpdate, []string{"TASKS"}, []string{"TABLE", "views"}),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectChange(ref, "policy_definition", tfjson.ActionUpdate, nil, sdk.String(configuredPolicyDefinition)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import the policy with every optional field set.
			{
				Config:            config.FromModels(t, withOptionals),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				// Import reads the plural uppercase types, while the state keeps the configured alias and lowercase value.
				ImportStateVerifyIgnore: []string{"blocked_object_types_for_creation"},
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedFeaturePolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTables, sdk.FeaturePolicyObjectTypeViews).
						HasCommentString(comment).
						HasPolicyDefinitionString(describedPolicyDefinition),
					resourceshowoutputassert.ImportedFeaturePolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceshowoutputassert.ImportedFeaturePolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTables, sdk.FeaturePolicyObjectTypeViews).
						HasPolicyDefinition(describedPolicyDefinition),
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
					objectassert.FeaturePolicyDetails(t, id).
						HasPolicyDefinition(describedPolicyDefinition),
				),
			},
			// Unset the comment and the policy definition, and change the blocked object types back.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "blocked_object_types_for_creation", tfjson.ActionUpdate, []string{"TABLES", "VIEWS"}, []string{"TASKS"}),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
						planchecks.ExpectChange(ref, "policy_definition", tfjson.ActionUpdate, sdk.String(describedPolicyDefinition), nil),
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
					_, err := testClient().FeaturePolicy.Show(t, id)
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
				// Import reads the plural uppercase types, while the state keeps the configured alias and lowercase value.
				ImportStateVerifyIgnore: []string{"blocked_object_types_for_creation"},
			},
			// Revert external changes of the blocked object types, the comment, and the policy definition.
			{
				PreConfig: func() {
					testClient().FeaturePolicy.Alter(t, sdk.NewAlterFeaturePolicyRequest(id).
						WithSet(*sdk.NewFeaturePolicySetRequest().
							WithBlockedObjectTypesForCreation([]sdk.FeaturePolicyObjectTypeListItem{{Value: sdk.FeaturePolicyObjectTypeStages}}).
							WithComment(externalComment)))
					testClient().FeaturePolicy.Alter(t, sdk.NewAlterFeaturePolicyRequest(id).
						WithSetPolicyDefinition(*sdk.NewFeaturePolicyAlterPolicyDefinitionRequest(*sdk.NewFeaturePolicyPolicyDefinitionRequest(externalPolicyDefinition))))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetDrift(ref, "blocked_object_types_for_creation", []string{"TABLE", "views"}, []string{"STAGES"}),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "policy_definition", sdk.String(describedPolicyDefinition), sdk.String(describedExternalPolicyDefinition)),
						planchecks.ExpectSetChange(ref, "blocked_object_types_for_creation", tfjson.ActionUpdate, []string{"STAGES"}, []string{"TABLE", "views"}),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "policy_definition", tfjson.ActionUpdate, sdk.String(describedExternalPolicyDefinition), sdk.String(configuredPolicyDefinition)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func featurePolicyAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, configuredBlockedObjectTypes []string, blockedObjectTypes []sdk.FeaturePolicyObjectType, comment string, describedPolicyDefinition string) []assert.TestCheckFuncProvider {
	t.Helper()
	resourceCheck := resourceassert.FeaturePolicyResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasBlockedObjectTypesForCreation(configuredBlockedObjectTypes...).
		HasFullyQualifiedNameString(id.FullyQualifiedName())
	showCheck := resourceshowoutputassert.FeaturePolicyShowOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("FEATURE_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	describeCheck := resourceshowoutputassert.FeaturePolicyDescribeOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasComment(comment).
		HasBlockedObjectTypesForCreationEnum(blockedObjectTypes...).
		HasPolicyDefinition(describedPolicyDefinition)
	showObject := objectassert.FeaturePolicy(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("FEATURE_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(comment)
	details := objectassert.FeaturePolicyDetails(t, id).
		HasName(id.Name()).
		HasComment(comment).
		HasBlockedObjectTypesForCreation(blockedObjectTypes...).
		HasPolicyDefinition(describedPolicyDefinition)
	if comment == "" {
		resourceCheck = resourceCheck.HasCommentEmpty()
	} else {
		resourceCheck = resourceCheck.HasCommentString(comment)
	}
	if describedPolicyDefinition == "" {
		resourceCheck = resourceCheck.HasPolicyDefinitionEmpty()
	} else {
		resourceCheck = resourceCheck.HasPolicyDefinitionString(describedPolicyDefinition)
	}
	return []assert.TestCheckFuncProvider{resourceCheck, showCheck, describeCheck, showObject, details}
}

func TestAcc_FeaturePolicy_Rename(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	renamedId := sdk.NewSchemaObjectIdentifier(id.DatabaseName(), id.SchemaName(), testClient().Ids.Alpha())

	basic := model.FeaturePolicyFromId("t", id).WithBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks)
	renamed := model.FeaturePolicyFromId("t", renamedId).WithBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks)
	ref := basic.ResourceReference()
	blockedObjectTypes := []sdk.FeaturePolicyObjectType{sdk.FeaturePolicyObjectTypeTasks}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.FeaturePolicy),
		Steps: []resource.TestStep{
			// Create the policy with the original name.
			{
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, featurePolicyAssertions(t, ref, id, []string{"TASKS"}, blockedObjectTypes, "", "")...),
			},
			// Rename the policy in place.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, renamed),
				Check:  assertThat(t, featurePolicyAssertions(t, ref, renamedId, []string{"TASKS"}, blockedObjectTypes, "", "")...),
			},
		},
	})
}

func TestAcc_FeaturePolicy_Validations(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	withoutRules := model.FeaturePolicyFromId("t", id).WithComment("comment")
	withInvalidObjectType := model.FeaturePolicyFromId("t", id).WithBlockedObjectTypesForCreation("INVALID")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.FeaturePolicy),
		Steps: []resource.TestStep{
			// Reject a policy without blocked object types and without a policy definition.
			{
				Config:      config.FromModels(t, withoutRules),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("one of\\s+`blocked_object_types_for_creation,policy_definition`\\s+must\\s+be\\s+specified"),
			},
			// Reject an unknown blocked object type.
			{
				Config:      config.FromModels(t, withInvalidObjectType),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("invalid feature policy object type:\\s+INVALID"),
			},
		},
	})
}
