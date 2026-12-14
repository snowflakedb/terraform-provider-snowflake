//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// quotaTestCase sets the provider factories on every step, as the steps of the permissive import mode use their own.
func quotaTestCase(t *testing.T, steps ...resource.TestStep) resource.TestCase {
	t.Helper()
	for i := range steps {
		if steps[i].ProtoV6ProviderFactories == nil {
			steps[i].ProtoV6ProviderFactories = TestAccProtoV6ProviderFactories
		}
	}
	return resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Quota),
		Steps:        steps,
	}
}

func TestAcc_Quota_BasicUseCase(t *testing.T) {
	user, userCleanup := testClient().User.CreateUser(t)
	t.Cleanup(userCleanup)
	otherUser, otherUserCleanup := testClient().User.CreateUser(t)
	t.Cleanup(otherUserCleanup)
	excludedUser, excludedUserCleanup := testClient().User.CreateUser(t)
	t.Cleanup(excludedUserCleanup)
	tag, tagCleanup := testClient().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	newId := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	aiFunction := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction}
	snowflakeCocoCli := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainSnowflakeCoco, Instance: "SNOWFLAKE_COCO_CLI"}

	finance := model.QuotaTagValueModel{Tag: tag.ID(), Value: "finance"}
	contractor := model.QuotaTagValueModel{Tag: tag.ID(), Value: "contractor"}

	basic := model.QuotaFromId("test", id)
	configured := model.QuotaFromId("test", id).
		WithComment(comment).
		WithSharedResources(aiFunction, snowflakeCocoCli).
		WithUserTags(sdk.QuotaUserTagsOperatorUnion, finance).
		WithExcludedUserTags(contractor).
		WithIncludedUsers(user.ID().Name()).
		WithExcludedUsers(excludedUser.ID().Name()).
		WithPerUserLimitMonthly(1000).
		WithPerUserLimitWeekly(300).
		WithPerUserLimitDaily(50)
	renamed := model.QuotaFromId("test", newId)

	ref := basic.ResourceReference()

	// after a create, the optional attributes are absent; after an update that unsets them, they hold the empty values
	basicAssertions := func(id sdk.SchemaObjectIdentifier, afterCreate bool) []assert.TestCheckFuncProvider {
		quotaAssert := resourceassert.QuotaResource(t, ref).
			HasDatabaseString(id.DatabaseName()).
			HasSchemaString(id.SchemaName()).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasSharedResources().
			HasUserTagsEmpty().
			HasExcludedUserTags().
			HasIncludedUsersEmpty().
			HasExcludedUsersEmpty()
		if afterCreate {
			quotaAssert.
				HasNoComment().
				HasNoPerUserLimitMonthly().
				HasNoPerUserLimitWeekly().
				HasNoPerUserLimitDaily()
		} else {
			quotaAssert.
				HasCommentEmpty().
				HasPerUserLimitMonthly(0).
				HasPerUserLimitWeekly(0).
				HasPerUserLimitDaily(0)
		}
		return []assert.TestCheckFuncProvider{
			quotaAssert,
			resourceshowoutputassert.QuotaShowOutput(t, ref).
				HasCreatedOnNotEmpty().
				HasName(id.Name()).
				HasDatabaseName(id.DatabaseName()).
				HasSchemaName(id.SchemaName()).
				HasComment("").
				HasOwnerNotEmpty(),
		}
	}

	configuredAssertions := []assert.TestCheckFuncProvider{
		resourceassert.QuotaResource(t, ref).
			HasNameString(id.Name()).
			HasCommentString(comment).
			HasSharedResources(aiFunction, snowflakeCocoCli).
			HasUserTags(sdk.QuotaUserTagsOperatorUnion, finance).
			HasExcludedUserTags(contractor).
			HasIncludedUsers(user.ID().Name()).
			HasExcludedUsers(excludedUser.ID().Name()).
			HasPerUserLimitMonthly(1000).
			HasPerUserLimitWeekly(300).
			HasPerUserLimitDaily(50),
		resourceshowoutputassert.QuotaShowOutput(t, ref).
			HasComment(comment),
		resourceshowoutputassert.QuotaDescribeOutput(t, ref).
			HasConfigPerUserLimit(1000).
			HasScopeSharedResources(
				resourceshowoutputassert.QuotaDescribeSharedResource{Domain: aiFunction.Domain},
				resourceshowoutputassert.QuotaDescribeSharedResource{Domain: snowflakeCocoCli.Domain},
			),
	}

	resource.Test(t, quotaTestCase(t,
		// create with required fields only
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
				},
			},
			Config: accconfig.FromModels(t, basic),
			Check:  assertThat(t, basicAssertions(id, true)...),
		},
		// import with required fields only
		resource.TestStep{
			Config:            accconfig.FromModels(t, basic),
			ResourceName:      ref,
			ImportState:       true,
			ImportStateVerify: true,
		},
		// configure in place
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
				},
			},
			Config: accconfig.FromModels(t, configured),
			Check:  assertThat(t, configuredAssertions...),
		},
		// external changes are detected and reverted
		resource.TestStep{
			PreConfig: func() {
				testClient().Quota.SetPerUserLimit(t, id, 5000, sdk.QuotaCycleMonthly)
				testClient().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainSnowflakeCowork)
				testClient().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorIntersection, *sdk.NewQuotaUserTagRequest(tag.ID(), "finance"))
				testClient().Quota.ExcludeUsersByTag(t, id, *sdk.NewQuotaExcludedUserTagRequest(tag.ID(), "analytics"))
				testClient().Quota.IncludeUsers(t, id, otherUser.ID())
				testClient().Quota.ExcludeUsers(t, id, otherUser.ID())
				testClient().Quota.SetPerUserLimit(t, id, 500, sdk.QuotaCycleWeekly)
			},
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					planchecks.ExpectDrift(ref, "per_user_limit_monthly", sdk.String("1000"), sdk.String("5000")),
					planchecks.ExpectChange(ref, "per_user_limit_monthly", tfjson.ActionUpdate, sdk.String("5000"), sdk.String("1000")),
				},
				PostApplyPostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				},
			},
			Config: accconfig.FromModels(t, configured),
			Check:  assertThat(t, configuredAssertions...),
		},
		// unset everything
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
				},
			},
			Config: accconfig.FromModels(t, basic),
			Check:  assertThat(t, basicAssertions(id, false)...),
		},
		// rename in place
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
				},
			},
			Config: accconfig.FromModels(t, renamed),
			Check:  assertThat(t, basicAssertions(newId, false)...),
		},
	))
}

// A quota has no Snowflake defaults, so importing it without any configuration leaves nothing to reset.
func TestAcc_Quota_BasicUseCase_Import(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	resourceId := helpers.EncodeResourceIdentifier(id)

	basic := model.QuotaFromId("test", id)
	ref := basic.ResourceReference()

	_, cleanup := testClient().Quota.CreateWithId(t, id)
	t.Cleanup(cleanup)

	resource.Test(t, quotaTestCase(t,
		// import - without optionals
		resource.TestStep{
			Config:             accconfig.FromModels(t, basic),
			ResourceName:       ref,
			ImportState:        true,
			ImportStateId:      resourceId,
			ImportStatePersist: true,
		},
		// the plan after the import is empty
		resource.TestStep{
			Config: accconfig.FromModels(t, basic),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				},
				PostApplyPostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				},
			},
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasDatabaseString(id.DatabaseName()).
					HasSchemaString(id.SchemaName()).
					HasNameString(id.Name()).
					HasFullyQualifiedNameString(id.FullyQualifiedName()).
					HasNoComment().
					HasSharedResources().
					HasUserTagsEmpty().
					HasExcludedUserTags().
					HasIncludedUsersEmpty().
					HasExcludedUsersEmpty().
					HasNoPerUserLimitMonthly().
					HasNoPerUserLimitWeekly().
					HasNoPerUserLimitDaily(),
			),
		},
	))
}

func TestAcc_Quota_CompleteUseCase(t *testing.T) {
	includedUser, includedUserCleanup := testClient().User.CreateUser(t)
	t.Cleanup(includedUserCleanup)
	excludedUser, excludedUserCleanup := testClient().User.CreateUser(t)
	t.Cleanup(excludedUserCleanup)
	tag, tagCleanup := testClient().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	aiClassify := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction, Instance: "AI_CLASSIFY"}
	snowflakeCowork := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainSnowflakeCowork}
	finance := model.QuotaTagValueModel{Tag: tag.ID(), Value: "finance"}
	analytics := model.QuotaTagValueModel{Tag: tag.ID(), Value: "Analytics"}
	contractor := model.QuotaTagValueModel{Tag: tag.ID(), Value: "contractor"}

	complete := model.QuotaFromId("test", id).
		WithComment(comment).
		WithSharedResources(aiClassify, snowflakeCowork).
		WithUserTags(sdk.QuotaUserTagsOperatorIntersection, finance, analytics).
		WithExcludedUserTags(contractor).
		WithIncludedUsers(includedUser.ID().Name()).
		WithExcludedUsers(excludedUser.ID().Name()).
		WithPerUserLimitMonthly(1000).
		WithPerUserLimitWeekly(300).
		WithPerUserLimitDaily(60)

	ref := complete.ResourceReference()

	resource.Test(t, quotaTestCase(t,
		resource.TestStep{
			Config: accconfig.FromModels(t, complete),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasNameString(id.Name()).
					HasCommentString(comment).
					HasSharedResources(aiClassify, snowflakeCowork).
					HasUserTags(sdk.QuotaUserTagsOperatorIntersection, finance, analytics).
					HasExcludedUserTags(contractor).
					HasIncludedUsers(includedUser.ID().Name()).
					HasExcludedUsers(excludedUser.ID().Name()).
					HasPerUserLimitMonthly(1000).
					HasPerUserLimitWeekly(300).
					HasPerUserLimitDaily(60),
				resourceshowoutputassert.QuotaShowOutput(t, ref).
					HasName(id.Name()).
					HasComment(comment),
				resourceshowoutputassert.QuotaDescribeOutput(t, ref).
					HasScopeUserTagsOperator(sdk.QuotaUserTagsOperatorIntersection).
					HasScopeExcludedUserTags(resourceshowoutputassert.QuotaDescribeTag{Tag: tag.ID(), Values: []string{contractor.Value}}),
			),
		},
		// every attribute is read back
		resource.TestStep{
			Config:            accconfig.FromModels(t, complete),
			ResourceName:      ref,
			ImportState:       true,
			ImportStateVerify: true,
		},
	))
}

// Snowflake returns only the name of a Cortex agent, so the agents are neither imported nor checked for external changes.
func TestAcc_Quota_CortexAgent(t *testing.T) {
	agentId := testClient().Ids.RandomSchemaObjectIdentifier()
	t.Cleanup(testClient().CortexAgent.CreateWithId(t, agentId))

	id := testClient().Ids.RandomSchemaObjectIdentifier()

	cortexAgent := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainCortexAgent, Instance: agentId.FullyQualifiedName()}
	aiFunction := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction}
	configured := model.QuotaFromId("test", id).WithSharedResources(cortexAgent, aiFunction)
	ref := configured.ResourceReference()

	resource.Test(t, quotaTestCase(t,
		resource.TestStep{
			Config: accconfig.FromModels(t, configured),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasSharedResources(cortexAgent, aiFunction),
			),
		},
		// the agent stays in the state when the other shared resources are changed externally
		resource.TestStep{
			PreConfig: func() {
				testClient().Quota.RemoveSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
				testClient().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
			},
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
				},
				PostApplyPostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				},
			},
			Config: accconfig.FromModels(t, configured),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasSharedResources(cortexAgent, aiFunction),
			),
		},
		// the agents aren't imported
		resource.TestStep{
			Config:                  accconfig.FromModels(t, configured),
			ResourceName:            ref,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"shared_resources"},
		},
	))
}

func TestAcc_Quota_UserTags(t *testing.T) {
	user, userCleanup := testClient().User.CreateUser(t)
	t.Cleanup(userCleanup)
	tag, tagCleanup := testClient().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()

	finance := model.QuotaTagValueModel{Tag: tag.ID(), Value: "finance"}
	contractor := model.QuotaTagValueModel{Tag: tag.ID(), Value: "contractor"}

	excludedTags := model.QuotaFromId("test", id).
		WithExcludedUserTags(contractor).
		WithIncludedUsers(user.ID().Name())
	bothTags := model.QuotaFromId("test", id).
		WithUserTags(sdk.QuotaUserTagsOperatorUnion, finance).
		WithExcludedUserTags(contractor).
		WithIncludedUsers(user.ID().Name())
	noTags := model.QuotaFromId("test", id).
		WithIncludedUsers(user.ID().Name())

	ref := excludedTags.ResourceReference()

	resource.Test(t, quotaTestCase(t,
		resource.TestStep{
			Config: accconfig.FromModels(t, excludedTags),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasUserTagsEmpty().
					HasExcludedUserTags(contractor).
					HasIncludedUsers(user.ID().Name()),
			),
		},
		resource.TestStep{
			Config:            accconfig.FromModels(t, excludedTags),
			ResourceName:      ref,
			ImportState:       true,
			ImportStateVerify: true,
		},
		// tags that select users and excluded tags are set independently, and the user lists stay
		resource.TestStep{
			Config: accconfig.FromModels(t, bothTags),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasUserTags(sdk.QuotaUserTagsOperatorUnion, finance).
					HasExcludedUserTags(contractor).
					HasIncludedUsers(user.ID().Name()),
			),
		},
		// removing the user tags applies the quota to all users again, which clears the excluded tags and the user lists in
		// Snowflake; they're set again
		resource.TestStep{
			Config: accconfig.FromModels(t, excludedTags),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasUserTagsEmpty().
					HasExcludedUserTags(contractor).
					HasIncludedUsers(user.ID().Name()),
				resourceshowoutputassert.QuotaDescribeOutput(t, ref).
					HasScopeUserTagsOperator(sdk.QuotaUserTagsOperatorAllUsers).
					HasScopeUserTags().
					HasScopeExcludedUserTags(resourceshowoutputassert.QuotaDescribeTag{Tag: tag.ID(), Values: []string{contractor.Value}}),
			),
		},
		resource.TestStep{
			Config: accconfig.FromModels(t, noTags),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasUserTagsEmpty().
					HasExcludedUserTags().
					HasIncludedUsers(user.ID().Name()),
			),
		},
	))
}

func TestAcc_Quota_Domains(t *testing.T) {
	agentId := testClient().Ids.RandomSchemaObjectIdentifier()
	t.Cleanup(testClient().CortexAgent.CreateWithId(t, agentId))
	warehouse, warehouseCleanup := testClient().Warehouse.CreateWarehouse(t)
	t.Cleanup(warehouseCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	ref := model.QuotaFromId("test", id).ResourceReference()

	// Each step replaces the monitored domain in place; the switch to the WAREHOUSE domain checks that removals happen first.
	steps := make([]resource.TestStep, 0)
	for _, sharedResource := range []model.QuotaSharedResourceModel{
		{Domain: sdk.QuotaSharedResourceDomainAiFunction},
		{Domain: sdk.QuotaSharedResourceDomainAiFunction, Instance: "AI_CLASSIFY"},
		{Domain: sdk.QuotaSharedResourceDomainSnowflakeCoco},
		{Domain: sdk.QuotaSharedResourceDomainSnowflakeCoco, Instance: "SNOWFLAKE_COCO_SNOWSIGHT"},
		{Domain: sdk.QuotaSharedResourceDomainCortexAgent},
		{Domain: sdk.QuotaSharedResourceDomainCortexAgent, Instance: agentId.FullyQualifiedName()},
		{Domain: sdk.QuotaSharedResourceDomainSnowflakeCowork},
		{Domain: sdk.QuotaSharedResourceDomainAiGateway},
		{Domain: sdk.QuotaSharedResourceDomainWarehouse},
		{Domain: sdk.QuotaSharedResourceDomainWarehouse, Instance: warehouse.ID().Name()},
	} {
		config := model.QuotaFromId("test", id).WithSharedResources(sharedResource)
		steps = append(steps, resource.TestStep{
			Config: accconfig.FromModels(t, config),
			Check: assertThat(t,
				resourceassert.QuotaResource(t, ref).
					HasSharedResources(sharedResource),
			),
		})
	}
	steps = append(steps, resource.TestStep{
		Config:            accconfig.FromModels(t, model.QuotaFromId("test", id).WithSharedResources(model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainWarehouse, Instance: warehouse.ID().Name()})),
		ResourceName:      ref,
		ImportState:       true,
		ImportStateVerify: true,
	})

	resource.Test(t, quotaTestCase(t, steps...))
}

func TestAcc_Quota_Validations(t *testing.T) {
	warehouse, warehouseCleanup := testClient().Warehouse.CreateWarehouse(t)
	t.Cleanup(warehouseCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()

	resource.Test(t, quotaTestCase(t,
		resource.TestStep{
			Config:      accconfig.FromModels(t, model.QuotaFromId("test", id).WithSharedResources(model.QuotaSharedResourceModel{Domain: "NOT A DOMAIN"})),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("invalid quota shared resource domain"),
		},
		// ALL_USERS removes the user tags; it can't be configured
		resource.TestStep{
			Config: accconfig.FromModels(t, model.QuotaFromId("test", id).WithUserTags(sdk.QuotaUserTagsOperatorAllUsers,
				model.QuotaTagValueModel{Tag: sdk.NewSchemaObjectIdentifier("DB", "SCH", "TAG"), Value: "a"})),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("invalid quota user tags operator"),
		},
		resource.TestStep{
			Config:      accconfig.FromModels(t, model.QuotaFromId("test", id).WithPerUserLimitMonthly(-1)),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("expected per_user_limit_monthly to be at least"),
		},
		resource.TestStep{
			Config: accconfig.FromModels(t, model.QuotaFromId("test", id).WithSharedResources(
				model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction},
				model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainWarehouse, Instance: warehouse.ID().Name()},
			)),
			ExpectError: regexp.MustCompile("different credit types"),
		},
	))
}
