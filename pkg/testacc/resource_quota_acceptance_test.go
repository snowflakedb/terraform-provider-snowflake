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
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	acchelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// quotaDefaultedBooleanStrings are the attributes that hold default after a create when they are not configured, while the enforcing
// import reads the value Snowflake has. The plan after the import is empty anyway, see TestAcc_Quota_BasicUseCase_Import; the
// permissive import writes default, see TestAcc_Quota_BasicUseCase.
var quotaDefaultedBooleanStrings = []string{"block_enforcement_enabled", "notify_blocked_users"}

// quotaActionProcedures are the procedures that the quota actions call, granted to the SNOWFLAKE application.
type quotaActionProcedures struct {
	// action and actionWithArgument take the IDs of the users who crossed the threshold as the first argument; actionWithArgument takes
	// one more argument, which the action passes.
	action             sdk.SchemaObjectIdentifierWithArguments
	actionWithArgument sdk.SchemaObjectIdentifierWithArguments
	// cycleStart takes no arguments.
	cycleStart sdk.SchemaObjectIdentifierWithArguments
}

func createQuotaActionProcedures(t *testing.T) quotaActionProcedures {
	t.Helper()
	action, actionCleanup := testClient().Procedure.Create(t, testdatatypes.DataTypeVarchar)
	t.Cleanup(actionCleanup)
	actionWithArgument, actionWithArgumentCleanup := testClient().Procedure.Create(t, testdatatypes.DataTypeVarchar, testdatatypes.DataTypeVarchar)
	t.Cleanup(actionWithArgumentCleanup)
	cycleStart, cycleStartCleanup := testClient().Procedure.Create(t)
	t.Cleanup(cycleStartCleanup)

	t.Cleanup(testClient().Grant.GrantUsageOnDatabaseToSnowflakeApplication(t, action.ID().DatabaseId()))
	t.Cleanup(testClient().Grant.GrantUsageOnSchemaToSnowflakeApplication(t, action.ID().SchemaId()))
	for _, procedure := range []*sdk.Procedure{action, actionWithArgument, cycleStart} {
		t.Cleanup(testClient().Grant.GrantUsageOnProcedureToSnowflakeApplication(t, procedure.ID()))
	}
	return quotaActionProcedures{action: action.ID(), actionWithArgument: actionWithArgument.ID(), cycleStart: cycleStart.ID()}
}

// quotaTestCase sets the provider factories on every step, as the steps of the permissive import mode use their own.
// Creating a quota and changing its shared resources require an active warehouse in the session, hence warehouseRequiredProviderFactory.
func quotaTestCase(t *testing.T, steps ...resource.TestStep) resource.TestCase {
	t.Helper()
	for i := range steps {
		if steps[i].ProtoV6ProviderFactories == nil {
			steps[i].ProtoV6ProviderFactories = warehouseRequiredProviderFactory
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

// Quotas accept webhook and queue integrations (not email ones), and verified admin emails only; acchelpers.VerifiedEmail is verified
// in the accounts the tests run in. The webhook is never called: admin summaries are sent only when users cross their limits.
func createQuotaNotificationIntegration(t *testing.T) sdk.AccountObjectIdentifier {
	t.Helper()
	integration, integrationCleanup := testClient().NotificationIntegration.CreateWebhook(t, "https://hooks.slack.com/services/T00000000/B00000000/AAAAAAAAAAAAAAAAAAAAAAAA")
	t.Cleanup(integrationCleanup)
	t.Cleanup(testClient().Grant.GrantUsageOnIntegrationToSnowflakeApplication(t, integration.ID()))
	return integration.ID()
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

	integrationId := createQuotaNotificationIntegration(t)
	procedures := createQuotaActionProcedures(t)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	newId := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	aiFunction := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction}
	snowflakeCocoCli := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainSnowflakeCoco, Instance: "SNOWFLAKE_COCO_CLI"}

	finance := model.QuotaTagValueModel{Tag: tag.ID(), Value: "finance"}
	contractor := model.QuotaTagValueModel{Tag: tag.ID(), Value: "contractor"}
	threshold := model.QuotaNotificationThresholdModel{Threshold: 80, SpendStrategy: sdk.QuotaSpendStrategyProjected, NotifyUser: true, Cycle: sdk.QuotaCycleMonthly}

	// REMOVE_CUSTOM_ACTIONS removes the actions of both spend strategies at a threshold, so the change below makes the provider add the
	// unchanged ACTUAL action at the threshold 100 again
	actions := []model.QuotaCustomActionModel{
		{Procedure: procedures.action, SpendStrategy: sdk.QuotaSpendStrategyActual, Threshold: 100},
		{Procedure: procedures.action, SpendStrategy: sdk.QuotaSpendStrategyProjected, Threshold: 100},
	}
	changedActions := []model.QuotaCustomActionModel{
		{Procedure: procedures.action, SpendStrategy: sdk.QuotaSpendStrategyActual, Threshold: 100},
		{Procedure: procedures.actionWithArgument, SpendStrategy: sdk.QuotaSpendStrategyProjected, Threshold: 90, Arguments: []string{"it's"}},
	}

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	basic := model.QuotaFromId("test", id)
	configuredQuota := func() *model.QuotaModel {
		return model.QuotaFromId("test", id).
			WithComment(comment).
			WithSharedResources(aiFunction, snowflakeCocoCli).
			WithUserTags(sdk.QuotaUserTagsOperatorUnion, finance).
			WithExcludedUserTags(contractor).
			WithIncludedUsers(user.ID().Name()).
			WithExcludedUsers(excludedUser.ID().Name()).
			WithPerUserLimitMonthly(1000).
			WithPerUserLimitWeekly(300).
			WithPerUserLimitDaily(50).
			WithBlockEnforcementEnabled(r.BooleanTrue).
			WithNotificationThresholds(threshold).
			WithNotificationIntegrationsSdk(integrationId).
			WithAdminEmails(acchelpers.VerifiedEmail)
	}
	configured := configuredQuota().
		WithCustomActions(actions...).
		WithCycleStartAction(procedures.cycleStart)
	configuredWithChangedActions := configuredQuota().
		WithCustomActions(changedActions...).
		WithCycleStartAction(procedures.action, "it's")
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
				HasPerUserLimitDaily(0).
				HasBlockEnforcementEnabled(r.BooleanDefault).
				HasNotifyBlockedUsers(r.BooleanDefault).
				HasNotificationThresholds().
				HasNotificationIntegrationsEmpty().
				HasAdminEmailsEmpty().
				HasCustomActions().
				HasCycleStartActionEmpty()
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

	configuredAssertions := func(actions []model.QuotaCustomActionModel, cycleStartProcedure sdk.SchemaObjectIdentifierWithArguments, cycleStartArguments ...string) []assert.TestCheckFuncProvider {
		return []assert.TestCheckFuncProvider{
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
				HasPerUserLimitDaily(50).
				HasBlockEnforcementEnabled(r.BooleanTrue).
				HasNotifyBlockedUsers(r.BooleanDefault).
				HasNotificationThresholds(threshold).
				HasNotificationIntegrations(integrationId.Name()).
				HasAdminEmails(acchelpers.VerifiedEmail).
				HasCustomActions(actions...).
				HasCycleStartAction(cycleStartProcedure, cycleStartArguments...),
			resourceshowoutputassert.QuotaShowOutput(t, ref).
				HasComment(comment),
			resourceshowoutputassert.QuotaGetMethodsOutput(t, ref).
				HasConfigPerUserLimit(1000).
				HasScopeSharedResources(
					resourceshowoutputassert.QuotaGetMethodsSharedResource{Domain: aiFunction.Domain},
					resourceshowoutputassert.QuotaGetMethodsSharedResource{Domain: snowflakeCocoCli.Domain},
				).
				HasCustomActions(actions...).
				HasCycleStartAction(&cycleStartProcedure, cycleStartArguments...),
		}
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
		// import with required fields only, permissive mode: the attributes the configuration omits keep default, so the plan is empty
		resource.TestStep{
			ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
			Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, basic),
			ResourceName:             ref,
			ImportState:              true,
			ImportStateKind:          resource.ImportBlockWithID,
		},
		// configure in place
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
				},
			},
			Config: accconfig.FromModels(t, configured),
			Check:  assertThat(t, configuredAssertions(actions, procedures.cycleStart)...),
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
				// the actions at the threshold 100 are removed, an action that is not configured is added, and the cycle-start action is changed
				testClient().Quota.RemoveCustomActions(t, id, procedures.action, 100)
				testClient().Quota.AddCustomAction(t, id, procedures.actionWithArgument, []string{"external"}, sdk.QuotaSpendStrategyActual, 50)
				testClient().Quota.SetCycleStartAction(t, id, procedures.action, []string{"external"})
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
			Check:  assertThat(t, configuredAssertions(actions, procedures.cycleStart)...),
		},
		// one of the actions and the cycle-start action are changed in place, the arguments are set
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
				},
			},
			Config: accconfig.FromModels(t, configuredWithChangedActions),
			Check:  assertThat(t, configuredAssertions(changedActions, procedures.action, "it's")...),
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

// Importing a quota in the enforcing mode writes the Snowflake values of block_enforcement_enabled and notify_blocked_users, so the plan
// after the import shows the change to default for the attributes that the configuration omits. Applying it sends nothing to Snowflake,
// because the values are the Snowflake defaults. The permissive mode doesn't show the change, see TestAcc_Quota_BasicUseCase.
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
		// the plan after the import shows the attributes that the configuration omits
		resource.TestStep{
			Config: accconfig.FromModels(t, basic),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					planchecks.ExpectChange(ref, "block_enforcement_enabled", tfjson.ActionUpdate, sdk.String(r.BooleanFalse), sdk.String(r.BooleanDefault)),
					planchecks.ExpectChange(ref, "notify_blocked_users", tfjson.ActionUpdate, sdk.String(r.BooleanTrue), sdk.String(r.BooleanDefault)),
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
					HasNoPerUserLimitDaily().
					HasBlockEnforcementEnabled(r.BooleanDefault).
					HasNotifyBlockedUsers(r.BooleanDefault),
				resourceshowoutputassert.QuotaGetMethodsOutput(t, ref).
					HasConfigBlockEnforcementEnabled(false).
					HasConfigPerUserBlockNotificationsEnabled(true),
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

	integrationId := createQuotaNotificationIntegration(t)
	procedures := createQuotaActionProcedures(t)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	aiClassify := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction, Instance: "AI_CLASSIFY"}
	snowflakeCowork := model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainSnowflakeCowork}
	finance := model.QuotaTagValueModel{Tag: tag.ID(), Value: "finance"}
	analytics := model.QuotaTagValueModel{Tag: tag.ID(), Value: "Analytics"}
	contractor := model.QuotaTagValueModel{Tag: tag.ID(), Value: "contractor"}

	thresholds := []model.QuotaNotificationThresholdModel{
		{Threshold: 80, SpendStrategy: sdk.QuotaSpendStrategyProjected, NotifyUser: true, Cycle: sdk.QuotaCycleMonthly},
		{Threshold: 80, SpendStrategy: sdk.QuotaSpendStrategyProjected, NotifyUser: false, Cycle: sdk.QuotaCycleDaily},
		{Threshold: 100, SpendStrategy: sdk.QuotaSpendStrategyActual, NotifyUser: false, Cycle: sdk.QuotaCycleWeekly},
	}

	actions := []model.QuotaCustomActionModel{
		{Procedure: procedures.action, SpendStrategy: sdk.QuotaSpendStrategyActual, Threshold: 100},
		{Procedure: procedures.action, SpendStrategy: sdk.QuotaSpendStrategyProjected, Threshold: 100},
		{Procedure: procedures.actionWithArgument, SpendStrategy: sdk.QuotaSpendStrategyProjected, Threshold: 90, Arguments: []string{"it's"}},
	}

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	complete := model.QuotaFromId("test", id).
		WithComment(comment).
		WithSharedResources(aiClassify, snowflakeCowork).
		WithUserTags(sdk.QuotaUserTagsOperatorIntersection, finance, analytics).
		WithExcludedUserTags(contractor).
		WithIncludedUsers(includedUser.ID().Name()).
		WithExcludedUsers(excludedUser.ID().Name()).
		WithPerUserLimitMonthly(1000).
		WithPerUserLimitWeekly(300).
		WithPerUserLimitDaily(60).
		WithBlockEnforcementEnabled(r.BooleanTrue).
		WithNotifyBlockedUsers(r.BooleanFalse).
		WithNotificationThresholds(thresholds...).
		WithNotificationIntegrationsSdk(integrationId).
		WithAdminEmails(acchelpers.VerifiedEmail).
		WithCustomActions(actions...).
		WithCycleStartAction(procedures.action, "it's")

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
					HasPerUserLimitDaily(60).
					HasBlockEnforcementEnabled(r.BooleanTrue).
					HasNotifyBlockedUsers(r.BooleanFalse).
					HasNotificationThresholds(thresholds...).
					HasNotificationIntegrations(integrationId.Name()).
					HasAdminEmails(acchelpers.VerifiedEmail).
					HasCustomActions(actions...).
					HasCycleStartAction(procedures.action, "it's"),
				resourceshowoutputassert.QuotaShowOutput(t, ref).
					HasName(id.Name()).
					HasComment(comment),
				resourceshowoutputassert.QuotaGetMethodsOutput(t, ref).
					HasScopeUserTagsOperator(sdk.QuotaUserTagsOperatorIntersection).
					HasScopeExcludedUserTags(resourceshowoutputassert.QuotaGetMethodsTag{Tag: tag.ID(), Values: []string{contractor.Value}}).
					HasConfigBlockEnforcementEnabled(true).
					HasConfigPerUserBlockNotificationsEnabled(false).
					HasNotificationThresholds(thresholds...).
					HasCustomActions(actions...).
					HasCycleStartAction(&procedures.action, "it's"),
			),
		},
		// enforcing mode: every attribute is read back
		resource.TestStep{
			Config:            accconfig.FromModels(t, complete),
			ResourceName:      ref,
			ImportState:       true,
			ImportStateVerify: true,
		},
		// permissive mode: the attributes that are set to the values Snowflake has are not changed
		resource.TestStep{
			ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
			Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, complete),
			ResourceName:             ref,
			ImportState:              true,
			ImportStateKind:          resource.ImportBlockWithID,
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
			ImportStateVerifyIgnore: append([]string{"shared_resources"}, quotaDefaultedBooleanStrings...),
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
			Config:                  accconfig.FromModels(t, excludedTags),
			ResourceName:            ref,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: quotaDefaultedBooleanStrings,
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
				resourceshowoutputassert.QuotaGetMethodsOutput(t, ref).
					HasScopeUserTagsOperator(sdk.QuotaUserTagsOperatorAllUsers).
					HasScopeUserTags().
					HasScopeExcludedUserTags(resourceshowoutputassert.QuotaGetMethodsTag{Tag: tag.ID(), Values: []string{contractor.Value}}),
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
		Config:                  accconfig.FromModels(t, model.QuotaFromId("test", id).WithSharedResources(model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainWarehouse, Instance: warehouse.ID().Name()})),
		ResourceName:            ref,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: quotaDefaultedBooleanStrings,
	})

	resource.Test(t, quotaTestCase(t, steps...))
}

// The provider validates only the enum values; everything else is left to Snowflake.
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
		// Snowflake keeps one threshold per threshold, spend strategy, and cycle
		resource.TestStep{
			Config: accconfig.FromModels(t, model.QuotaFromId("test", id).WithNotificationThresholds(
				model.QuotaNotificationThresholdModel{Threshold: 80, SpendStrategy: sdk.QuotaSpendStrategyProjected, NotifyUser: true, Cycle: sdk.QuotaCycleMonthly},
				model.QuotaNotificationThresholdModel{Threshold: 80, SpendStrategy: sdk.QuotaSpendStrategyProjected, NotifyUser: false, Cycle: sdk.QuotaCycleMonthly},
			)),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("more than one element with the threshold 80"),
		},
		resource.TestStep{
			Config:      accconfig.FromModels(t, model.QuotaFromId("test", id).WithBlockEnforcementEnabled("maybe")),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("to be one of"),
		},
		resource.TestStep{
			Config:      accconfig.FromModels(t, model.QuotaFromId("test", id).WithNotifyBlockedUsers("maybe")),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("to be one of"),
		},
		resource.TestStep{
			Config:      accconfig.FromModels(t, model.QuotaFromId("test", id).WithPerUserLimitMonthly(-1)),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("expected per_user_limit_monthly to be at least"),
		},
		resource.TestStep{
			Config: accconfig.FromModels(t, model.QuotaFromId("test", id).WithCustomActions(
				model.QuotaCustomActionModel{Procedure: sdk.NewSchemaObjectIdentifierWithArguments("DB", "SCH", "PROC"), SpendStrategy: "MAYBE", Threshold: 100},
			)),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("invalid quota spend strategy"),
		},
		resource.TestStep{
			Config:      accconfig.FromModels(t, model.QuotaFromId("test", id).WithCycleStartActions(model.QuotaCycleStartActionModel{Procedure: "not a procedure"})),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("unable to parse identifier"),
		},
		resource.TestStep{
			Config: accconfig.FromModels(t, model.QuotaFromId("test", id).WithCycleStartActions(
				model.QuotaCycleStartActionModel{Procedure: sdk.NewSchemaObjectIdentifierWithArguments("DB", "SCH", "PROC").FullyQualifiedName()},
				model.QuotaCycleStartActionModel{Procedure: sdk.NewSchemaObjectIdentifierWithArguments("DB", "SCH", "OTHER").FullyQualifiedName()},
			)),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile("Too many cycle_start_action blocks"),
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

// notify_blocked_users is a boolean string: when it is not set, the provider puts default in the state, which means the Snowflake
// default (notifying). Snowflake can't unset it, so going back to default sets the default value. An explicit value that Snowflake
// already has is not a change.
func TestAcc_Quota_NotifyBlockedUsers(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	// an empty value leaves the attribute out of the configuration
	newModel := func(notify string) *model.QuotaModel {
		m := model.QuotaFromId("test", id).
			WithSharedResources(model.QuotaSharedResourceModel{Domain: sdk.QuotaSharedResourceDomainAiFunction}).
			WithBlockEnforcementEnabled(r.BooleanTrue)
		if notify != "" {
			m.WithNotifyBlockedUsers(notify)
		}
		return m
	}
	notSet := ""
	ref := newModel(r.BooleanTrue).ResourceReference()

	assertions := func(state string, notified bool) resource.TestCheckFunc {
		return assertThat(t,
			resourceassert.QuotaResource(t, ref).
				HasBlockEnforcementEnabled(r.BooleanTrue).
				HasNotifyBlockedUsers(state),
			resourceshowoutputassert.QuotaGetMethodsOutput(t, ref).
				HasConfigPerUserBlockNotificationsEnabled(notified),
		)
	}
	emptyPlanChecks := resource.ConfigPlanChecks{
		PreApply:             []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.Test(t, quotaTestCase(t,
		resource.TestStep{
			Config: accconfig.FromModels(t, newModel(r.BooleanFalse)),
			Check:  assertions(r.BooleanFalse, false),
		},
		// not setting it means notifying, so Snowflake is changed
		resource.TestStep{
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
			},
			Config: accconfig.FromModels(t, newModel(notSet)),
			Check:  assertions(r.BooleanDefault, true),
		},
		// default and true are the same: no change
		resource.TestStep{
			ConfigPlanChecks: emptyPlanChecks,
			Config:           accconfig.FromModels(t, newModel(r.BooleanTrue)),
			Check:            assertions(r.BooleanDefault, true),
		},
		// an external change is detected
		resource.TestStep{
			PreConfig: func() {
				testClient().Quota.SetBlockEnforcementEnabled(t, id, true, false)
			},
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate)},
			},
			Config: accconfig.FromModels(t, newModel(notSet)),
			Check:  assertions(r.BooleanDefault, true),
		},
	))
}
