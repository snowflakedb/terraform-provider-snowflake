//go:build non_account_level_tests

package testint

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// quotaWebhookUrl is never called: admin summaries are sent only when users cross their limits.
const quotaWebhookUrl = "https://hooks.slack.com/services/T00000000/B00000000/AAAAAAAAAAAAAAAAAAAAAAAA"

func TestInt_Quotas(t *testing.T) {
	_ = testenvs.GetOrSkipTest(t, testenvs.TestQuotas)

	client := testClient(t)
	ctx := testContext(t)

	createQuota := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		quota, cleanup := testClientHelper().Quota.Create(t)
		t.Cleanup(cleanup)
		return quota.ID()
	}
	// enabling enforcement on a quota that only applies to a new user can't block anyone else
	quotaScopedToNewUser := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		id := createQuota(t)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		testClientHelper().Quota.IncludeUsers(t, id, user.ID())
		return id
	}
	// the SNOWFLAKE application calls the procedures of custom and cycle-start actions, so it needs usage on them and their schema
	grantSchemaToSnowflakeApplication := func(t *testing.T, schemaId sdk.DatabaseObjectIdentifier) {
		t.Helper()
		t.Cleanup(testClientHelper().Grant.GrantUsageOnDatabaseToSnowflakeApplication(t, schemaId.DatabaseId()))
		t.Cleanup(testClientHelper().Grant.GrantUsageOnSchemaToSnowflakeApplication(t, schemaId))
	}
	grantProcedureToSnowflakeApplication := func(t *testing.T, procedureId sdk.SchemaObjectIdentifierWithArguments) {
		t.Helper()
		t.Cleanup(testClientHelper().Grant.GrantUsageOnProcedureToSnowflakeApplication(t, procedureId))
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.Quotas.Create(ctx, sdk.NewCreateQuotaRequest(id))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Quota.DropFunc(t, id))

		assertThatObject(
			t, objectassert.Quota(t, id).
				HasCreatedOnNotEmpty().
				HasName(id.Name()).
				HasDatabaseName(id.DatabaseName()).
				HasSchemaName(id.SchemaName()).
				HasOwnerNotEmpty().
				HasNoComment(),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()
		err := client.Quotas.Create(ctx, sdk.NewCreateQuotaRequest(id).WithIfNotExists(true).WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Quota.DropFunc(t, id))

		assertThatObject(
			t, objectassert.Quota(t, id).
				HasName(id.Name()).
				HasComment(comment),
		)

		// IF NOT EXISTS keeps the existing quota
		err = client.Quotas.Create(ctx, sdk.NewCreateQuotaRequest(id).WithIfNotExists(true).WithComment(random.Comment()))
		require.NoError(t, err)
		assertThatObject(
			t, objectassert.Quota(t, id).
				HasComment(comment),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createQuota(t)
		comment := random.Comment()

		err := client.Quotas.Create(ctx, sdk.NewCreateQuotaRequest(id).WithOrReplace(true).WithComment(comment))
		require.NoError(t, err)
		assertThatObject(
			t, objectassert.Quota(t, id).
				HasComment(comment),
		)
	})

	t.Run("show: like, in, and limit", func(t *testing.T) {
		id := createQuota(t)
		otherId := createQuota(t)

		shown, err := client.Quotas.Show(ctx, sdk.NewShowQuotaRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id.Name())}).
			WithIn(sdk.In{Schema: id.SchemaId()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, shown, 1)
		assertThatObject(
			t, objectassert.QuotaFromObject(t, &shown[0]).
				HasName(id.Name()).
				HasDatabaseName(id.DatabaseName()).
				HasSchemaName(id.SchemaName()),
		)

		inDatabase, err := client.Quotas.Show(ctx, sdk.NewShowQuotaRequest().WithIn(sdk.In{Database: id.DatabaseId()}))
		require.NoError(t, err)
		ids := collections.Map(inDatabase, func(quota sdk.Quota) sdk.SchemaObjectIdentifier { return quota.ID() })
		assert.Contains(t, ids, id)
		assert.Contains(t, ids, otherId)

		inAccount, err := client.Quotas.Show(ctx, sdk.NewShowQuotaRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id.Name())}).
			WithIn(sdk.In{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)
	})

	t.Run("describe: new quota", func(t *testing.T) {
		id := createQuota(t)

		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasId(id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasNoSharedResources().
						HasNoIncludedUsers().
						HasNoExcludedUsers().
						HasNoSelectionTags().
						HasNoExclusionTags(),
				).
				HasConfigWith(
					objectassert.NewQuotaConfigAssert().
						HasNoPerUserLimit().
						HasNoPerUserLimitWeekly().
						HasNoPerUserLimitDaily().
						HasBlockEnforcementEnabled(false).
						HasPerUserBlockNotificationsEnabled(true).
						HasNoAdminEmails(),
				).
				HasNoNotificationThresholds().
				HasNoNotificationIntegrations().
				HasNoCustomActions().
				HasNoCycleStartAction(),
		)
	})

	t.Run("describe: complete", func(t *testing.T) {
		id := createQuota(t)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		integration, integrationCleanup := testClientHelper().NotificationIntegration.CreateWebhook(t, quotaWebhookUrl)
		t.Cleanup(integrationCleanup)
		t.Cleanup(testClientHelper().Grant.GrantUsageOnIntegrationToSnowflakeApplication(t, integration.ID()))
		actionProcedure, actionProcedureCleanup := testClientHelper().Procedure.Create(t, testdatatypes.DataTypeVarchar)
		t.Cleanup(actionProcedureCleanup)
		cycleStartProcedure, cycleStartProcedureCleanup := testClientHelper().Procedure.Create(t)
		t.Cleanup(cycleStartProcedureCleanup)
		grantSchemaToSnowflakeApplication(t, testClientHelper().Ids.SchemaId())
		grantProcedureToSnowflakeApplication(t, actionProcedure.ID())
		grantProcedureToSnowflakeApplication(t, cycleStartProcedure.ID())

		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		testClientHelper().Quota.IncludeUsers(t, id, user.ID())
		testClientHelper().Quota.SetPerUserLimit(t, id, 1000, sdk.QuotaCycleMonthly)
		testClientHelper().Quota.SetPerUserLimit(t, id, 500, sdk.QuotaCycleWeekly)
		testClientHelper().Quota.SetPerUserLimit(t, id, 120, sdk.QuotaCycleDaily)
		_, err := client.Quotas.SetBlockEnforcementEnabled(ctx, sdk.NewSetBlockEnforcementEnabledQuotaRequest(id,
			*sdk.NewQuotaSetBlockEnforcementEnabledArgsRequest(false).WithNotifyUsers(true)))
		require.NoError(t, err)
		_, err = client.Quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails(helpers.VerifiedEmail)))
		require.NoError(t, err)
		_, err = client.Quotas.AddNotificationThreshold(ctx, sdk.NewAddNotificationThresholdQuotaRequest(id,
			*sdk.NewQuotaAddNotificationThresholdArgsRequest(80, sdk.QuotaSpendStrategyProjected, true, sdk.QuotaCycleMonthly)))
		require.NoError(t, err)
		_, err = client.Quotas.AddNotificationIntegration(ctx, sdk.NewAddNotificationIntegrationQuotaRequest(id, *sdk.NewQuotaAddNotificationIntegrationArgsRequest(integration.ID())))
		require.NoError(t, err)
		_, err = client.Quotas.AddCustomAction(ctx, sdk.NewAddCustomActionQuotaRequest(id,
			*sdk.NewQuotaAddCustomActionArgsRequest(actionProcedure.ID(), nil, sdk.QuotaSpendStrategyActual, 100)))
		require.NoError(t, err)
		_, err = client.Quotas.SetCycleStartAction(ctx, sdk.NewSetCycleStartActionQuotaRequest(id, *sdk.NewQuotaSetCycleStartActionArgsRequest(cycleStartProcedure.ID(), nil)))
		require.NoError(t, err)

		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasId(id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
					HasNormalizedDomain(sdk.QuotaSharedResourceDomainAiFunction).
					HasWholeDomain(true),
				).
				HasIncludedUsersWith(quotaScopeUser(user.ID())).
				HasNoExcludedUsers().
				HasNoSelectionTags().
				HasNoExclusionTags(),
			).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasQuotaIdNotEmpty().
				HasRefreshTier("TIER_1H").
				HasPerUserLimit(1000).
				HasPerUserLimitWeekly(500).
				HasPerUserLimitDaily(120).
				HasBlockEnforcementEnabled(false).
				HasPerUserBlockNotificationsEnabled(true).
				HasAdminEmails(helpers.VerifiedEmail).
				HasNoAdminLastSentAt(),
			).
			HasNotificationThresholdsWith(quotaThreshold(80, sdk.QuotaSpendStrategyProjected, true, sdk.QuotaCycleMonthly)).
			HasNotificationIntegrationsWith(objectassert.NewQuotaNotificationIntegrationAssert().
				HasIntegrationName(integration.ID().Name()).
				HasAddedTimestampNotEmpty(),
			).
			HasCustomActionsWith(quotaCustomAction(actionProcedure.ID(), sdk.QuotaSpendStrategyActual, 100).HasNoProcedureArgs()).
			HasCycleStartActionWith(objectassert.NewQuotaCycleStartActionAssert().
				HasProcedureId(cycleStartProcedure.ID()).
				HasNoProcedureArgs(),
			),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.Quotas.DescribeDetails(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorContains(t, err, "Unknown user-defined function")
	})

	t.Run("alter: set and unset comment", func(t *testing.T) {
		id := createQuota(t)
		comment := random.Comment()

		err := client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithSet(*sdk.NewQuotaSetRequest().WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(
			t, objectassert.Quota(t, id).
				HasComment(comment),
		)

		err = client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithUnset(*sdk.NewQuotaUnsetRequest().WithComment(true)))
		require.NoError(t, err)
		assertThatObject(
			t, objectassert.Quota(t, id).
				HasNoComment(),
		)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createQuota(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		t.Cleanup(testClientHelper().Quota.DropFunc(t, newId))

		err := client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithRenameTo(newId))
		require.NoError(t, err)

		_, err = client.Quotas.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
		assertThatObject(
			t, objectassert.Quota(t, newId).
				HasName(newId.Name()).
				HasDatabaseName(newId.DatabaseName()).
				HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("alter: rename to another schema", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		id := createQuota(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		t.Cleanup(testClientHelper().Quota.DropFunc(t, newId))

		err := client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithRenameTo(newId))
		require.NoError(t, err)

		_, err = client.Quotas.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
		assertThatObject(
			t, objectassert.Quota(t, newId).
				HasName(newId.Name()).
				HasDatabaseName(newId.DatabaseName()).
				HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("alter: rename keeps the configuration", func(t *testing.T) {
		id := createQuota(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		t.Cleanup(testClientHelper().Quota.DropFunc(t, newId))
		procedure, procedureCleanup := testClientHelper().Procedure.Create(t)
		t.Cleanup(procedureCleanup)
		grantSchemaToSnowflakeApplication(t, testClientHelper().Ids.SchemaId())
		grantProcedureToSnowflakeApplication(t, procedure.ID())
		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		testClientHelper().Quota.SetPerUserLimit(t, id, 1000, sdk.QuotaCycleMonthly)
		_, err := client.Quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails(helpers.VerifiedEmail)))
		require.NoError(t, err)
		_, err = client.Quotas.SetCycleStartAction(ctx, sdk.NewSetCycleStartActionQuotaRequest(id, *sdk.NewQuotaSetCycleStartActionArgsRequest(procedure.ID(), nil)))
		require.NoError(t, err)

		err = client.Quotas.Alter(ctx, sdk.NewAlterQuotaRequest(id).WithRenameTo(newId))
		require.NoError(t, err)

		assertThatObject(t, objectassert.QuotaDetails(t, newId).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
					HasNormalizedDomain(sdk.QuotaSharedResourceDomainAiFunction).
					HasWholeDomain(true),
				),
			).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasPerUserLimit(1000).
				HasAdminEmails(helpers.VerifiedEmail),
			).
			HasCycleStartActionWith(objectassert.NewQuotaCycleStartActionAssert().HasProcedureId(procedure.ID())),
		)
	})

	t.Run("drop: basic", func(t *testing.T) {
		id := createQuota(t)

		err := client.Quotas.Drop(ctx, sdk.NewDropQuotaRequest(id))
		require.NoError(t, err)
		_, err = client.Quotas.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("drop: if exists", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.Quotas.Drop(ctx, sdk.NewDropQuotaRequest(id))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)

		err = client.Quotas.Drop(ctx, sdk.NewDropQuotaRequest(id).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("add and remove shared resources: AI domain", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainSnowflakeCoco)
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesWith(
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCoco).
								HasWholeDomain(true),
						),
				),
		)

		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesInAnyOrder(
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCoco).
								HasWholeDomain(true),
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainAiFunction).
								HasWholeDomain(false).
								HasName("AI_CLASSIFY"),
						),
				),
		)

		testClientHelper().Quota.RemoveSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesWith(
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCoco).
								HasWholeDomain(true),
						),
				),
		)

		testClientHelper().Quota.RemoveSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainSnowflakeCoco)
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	t.Run("add and remove shared resources: Cortex Agent", func(t *testing.T) {
		id := createQuota(t)
		agentId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		t.Cleanup(testClientHelper().CortexAgent.CreateWithId(t, agentId))

		testClientHelper().Quota.AddSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainCortexAgent, agentId)
		// GET_QUOTA_SCOPE returns the agent's name only; DescribeDetails resolves its identifier
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesWith(
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainCortexAgent).
								HasWholeDomain(false).
								HasName(agentId.Name()).
								HasCortexAgentId(agentId),
						),
				),
		)

		testClientHelper().Quota.RemoveSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainCortexAgent, agentId)
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	t.Run("add and remove shared resources: warehouse", func(t *testing.T) {
		id := createQuota(t)
		warehouse, warehouseCleanup := testClientHelper().Warehouse.CreateWarehouse(t)
		t.Cleanup(warehouseCleanup)

		testClientHelper().Quota.AddSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainWarehouse, warehouse.ID())
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesWith(
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainWarehouse).
								HasWholeDomain(false).
								HasName(warehouse.ID().Name()),
						),
				),
		)

		testClientHelper().Quota.RemoveSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainWarehouse, warehouse.ID())
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	// ADD_SHARED_RESOURCE takes one resource per call, but a quota holds several
	t.Run("add and remove shared resources: several at once", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_COMPLETE")
		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainSnowflakeCoco, "SNOWFLAKE_COCO_CLI")
		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainSnowflakeCowork)

		// GET_QUOTA_SCOPE returns SNOWFLAKE COCO, SNOWFLAKE COWORK, and their instances by their former names
		aiClassify := func() *objectassert.QuotaScopeSharedResourceAssert {
			return objectassert.NewQuotaScopeSharedResourceAssert().
				HasNormalizedDomain(sdk.QuotaSharedResourceDomainAiFunction).
				HasName("AI_CLASSIFY")
		}
		aiComplete := func() *objectassert.QuotaScopeSharedResourceAssert {
			return objectassert.NewQuotaScopeSharedResourceAssert().
				HasNormalizedDomain(sdk.QuotaSharedResourceDomainAiFunction).
				HasName("AI_COMPLETE")
		}
		snowflakeCoco := objectassert.NewQuotaScopeSharedResourceAssert().
			HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCoco).
			HasDomain("CORTEX_CODE").
			HasName("CORTEX_CODE_CLI")
		snowflakeCowork := objectassert.NewQuotaScopeSharedResourceAssert().
			HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCowork).
			HasDomain("SNOWFLAKE_INTELLIGENCE").
			HasWholeDomain(true)
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesInAnyOrder(aiClassify(), aiComplete(), snowflakeCoco, snowflakeCowork),
				),
		)

		testClientHelper().Quota.RemoveSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_COMPLETE")
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesInAnyOrder(aiClassify(), snowflakeCoco, snowflakeCowork),
				),
		)
	})

	t.Run("add shared resources: Snowflake rejects mixed credit types", func(t *testing.T) {
		id := createQuota(t)
		warehouse, warehouseCleanup := testClientHelper().Warehouse.CreateWarehouse(t)
		t.Cleanup(warehouseCleanup)

		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		_, err := client.Quotas.AddSharedResource(ctx, sdk.NewAddSharedResourceQuotaRequest(id,
			*sdk.NewQuotaAddSharedResourceArgsRequest().WithWarehouse(*sdk.NewQuotaAddSharedResourceArgsWarehouseRequest(warehouse.ID()))))
		require.ErrorContains(t, err, "different credit types")
	})

	t.Run("add shared resources: Snowflake rejects an instance of a whole domain", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		_, err := client.Quotas.AddSharedResource(ctx, sdk.NewAddSharedResourceQuotaRequest(id,
			*sdk.NewQuotaAddSharedResourceArgsRequest().WithAiFunction(*sdk.NewQuotaAddSharedResourceArgsAiFunctionRequest("AI_CLASSIFY"))))
		require.ErrorContains(t, err, "Cannot add individual resources")
	})

	// the instance method calls and SYSTEM$REFERENCE escape double quotes inside names
	t.Run("add and remove shared resources: names with double quotes", func(t *testing.T) {
		quota, cleanup := testClientHelper().Quota.CreateWithId(t, testClientHelper().Ids.RandomSchemaObjectIdentifierContaining(`"`))
		t.Cleanup(cleanup)
		id := quota.ID()
		warehouseId := testClientHelper().Ids.RandomAccountObjectIdentifierContaining(`"`)
		_, warehouseCleanup := testClientHelper().Warehouse.CreateWarehouseWithRequest(t, sdk.NewCreateWarehouseRequest(warehouseId).WithInitiallySuspended(true))
		t.Cleanup(warehouseCleanup)

		testClientHelper().Quota.AddSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainWarehouse, warehouseId)
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(
					objectassert.NewQuotaScopeAssert().
						HasSharedResourcesWith(
							objectassert.NewQuotaScopeSharedResourceAssert().
								HasNormalizedDomain(sdk.QuotaSharedResourceDomainWarehouse).
								HasName(warehouseId.Name()),
						),
				),
		)

		testClientHelper().Quota.RemoveSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainWarehouse, warehouseId)
		assertThatObject(
			t, objectassert.QuotaDetails(t, id).
				HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	t.Run("add and remove shared resources: whole warehouse and Cortex Agent domains", func(t *testing.T) {
		// warehouses and Cortex Agents use different credit types, so each domain needs its own quota
		for _, tc := range []struct {
			domain sdk.QuotaSharedResourceDomain
			name   string
		}{
			{domain: sdk.QuotaSharedResourceDomainWarehouse, name: "[ALL-WAREHOUSES]"},
			{domain: sdk.QuotaSharedResourceDomainCortexAgent, name: "[ALL-AGENTS]"},
		} {
			t.Run(string(tc.domain), func(t *testing.T) {
				id := createQuota(t)

				testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, tc.domain)
				assertThatObject(t, objectassert.QuotaDetails(t, id).
					HasScopeWith(objectassert.NewQuotaScopeAssert().
						HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
							HasNormalizedDomain(tc.domain).
							HasWholeDomain(true).
							HasName(tc.name),
						),
					),
				)

				testClientHelper().Quota.RemoveSharedResourceWholeDomain(t, id, tc.domain)
				assertThatObject(t, objectassert.QuotaDetails(t, id).
					HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
				)
			})
		}
	})

	// GET_QUOTA_SCOPE returns SNOWFLAKE COCO and SNOWFLAKE COWORK by their former names, but they are removed by the current ones
	t.Run("add and remove shared resources: Snowflake CoCo instance and whole Snowflake CoWork domain", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainSnowflakeCoco, "SNOWFLAKE_COCO_CLI")
		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainSnowflakeCowork)
		snowflakeCowork := objectassert.NewQuotaScopeSharedResourceAssert().
			HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCowork).
			HasWholeDomain(true)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesInAnyOrder(
					objectassert.NewQuotaScopeSharedResourceAssert().
						HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCoco).
						HasName("CORTEX_CODE_CLI"),
					snowflakeCowork,
				),
			),
		)

		testClientHelper().Quota.RemoveSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainSnowflakeCoco, "SNOWFLAKE_COCO_CLI")
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasSharedResourcesWith(snowflakeCowork)),
		)

		testClientHelper().Quota.RemoveSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainSnowflakeCowork)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	// DescribeDetails can't tell which agent the quota monitors when another one in the account has the same name
	t.Run("add shared resources: Cortex Agent with a name used in another schema", func(t *testing.T) {
		id := createQuota(t)
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		agentId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		t.Cleanup(testClientHelper().CortexAgent.CreateWithId(t, agentId))
		t.Cleanup(testClientHelper().CortexAgent.CreateWithId(t, sdk.NewSchemaObjectIdentifierInSchema(schema.ID(), agentId.Name())))

		testClientHelper().Quota.AddSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainCortexAgent, agentId)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
					HasNormalizedDomain(sdk.QuotaSharedResourceDomainCortexAgent).
					HasName(agentId.Name()).
					HasNoCortexAgentId(),
				),
			),
		)
	})

	t.Run("add and remove shared resources: Cortex Agent name with double quotes", func(t *testing.T) {
		id := createQuota(t)
		agentId := testClientHelper().Ids.RandomSchemaObjectIdentifierContaining(`"`)
		t.Cleanup(testClientHelper().CortexAgent.CreateWithId(t, agentId))

		testClientHelper().Quota.AddSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainCortexAgent, agentId)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
					HasName(agentId.Name()).
					HasCortexAgentId(agentId),
				),
			),
		)

		testClientHelper().Quota.RemoveSharedResourceWithId(t, id, sdk.QuotaSharedResourceDomainCortexAgent, agentId)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	// unlike adding an instance to a whole domain, adding the whole domain to its instances replaces them
	t.Run("add shared resources: whole domain after its instances", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
					HasNormalizedDomain(sdk.QuotaSharedResourceDomainAiFunction).
					HasWholeDomain(true).
					HasName("[ALL-CORTEX AI FUNCTIONS]"),
				),
			),
		)
	})

	t.Run("add shared resources: the same instance twice", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		testClientHelper().Quota.AddSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().HasName("AI_CLASSIFY")),
			),
		)
	})

	t.Run("remove shared resources: not added", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.RemoveSharedResourceByName(t, id, sdk.QuotaSharedResourceDomainAiFunction, "AI_CLASSIFY")
		testClientHelper().Quota.RemoveSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})

	t.Run("include users", func(t *testing.T) {
		id := createQuota(t)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		otherUser, otherUserCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(otherUserCleanup)

		// names are resolved case-insensitively
		testClientHelper().Quota.IncludeUsers(t, id, sdk.NewAccountObjectIdentifier(strings.ToLower(user.ID().Name())))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasIncludedUsersWith(quotaScopeUser(user.ID())),
			),
		)

		// the list accumulates
		testClientHelper().Quota.IncludeUsers(t, id, otherUser.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasIncludedUsersInAnyOrder(quotaScopeUser(user.ID()), quotaScopeUser(otherUser.ID())),
			),
		)

		// an empty array clears it
		testClientHelper().Quota.IncludeUsers(t, id)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoIncludedUsers()),
		)
	})

	t.Run("exclude users", func(t *testing.T) {
		id := createQuota(t)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		otherUser, otherUserCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(otherUserCleanup)

		testClientHelper().Quota.ExcludeUsers(t, id, user.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasExcludedUsersWith(quotaScopeUser(user.ID())),
			),
		)

		// the list accumulates
		testClientHelper().Quota.ExcludeUsers(t, id, otherUser.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasExcludedUsersInAnyOrder(quotaScopeUser(user.ID()), quotaScopeUser(otherUser.ID())),
			),
		)

		// an empty array clears it
		testClientHelper().Quota.ExcludeUsers(t, id)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoExcludedUsers()),
		)
	})

	t.Run("set user tags", func(t *testing.T) {
		id := createQuota(t)
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)

		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorIntersection,
			*sdk.NewQuotaUserTagRequest(tag.ID(), "finance"), *sdk.NewQuotaUserTagRequest(tag.ID(), "Analytics"))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasUserTagsWith(objectassert.NewQuotaScopeUserTagsAssert().HasOperator(sdk.QuotaUserTagsOperatorIntersection)).
				HasSelectionTagsInAnyOrder(quotaScopeTag(tag.ID(), "finance", "Analytics")),
			),
		)

		// the tags are replaced
		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorUnion, *sdk.NewQuotaUserTagRequest(tag.ID(), "finance"))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasUserTagsWith(objectassert.NewQuotaScopeUserTagsAssert().HasOperator(sdk.QuotaUserTagsOperatorUnion)).
				HasSelectionTagsInAnyOrder(quotaScopeTag(tag.ID(), "finance")),
			),
		)

		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorUnion)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasUserTagsWith(objectassert.NewQuotaScopeUserTagsAssert().HasOperator(sdk.QuotaUserTagsOperatorUnion)).
				HasNoSelectionTags(),
			),
		)
	})

	t.Run("set user tags: several tags", func(t *testing.T) {
		id := createQuota(t)
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		otherTag, otherTagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(otherTagCleanup)

		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorUnion,
			*sdk.NewQuotaUserTagRequest(tag.ID(), "finance"), *sdk.NewQuotaUserTagRequest(otherTag.ID(), "emea"))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSelectionTagsInAnyOrder(quotaScopeTag(tag.ID(), "finance"), quotaScopeTag(otherTag.ID(), "emea")),
			),
		)
	})

	t.Run("set, add, and remove the user scope", func(t *testing.T) {
		id := createQuota(t)
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		otherRole, otherRoleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(otherRoleCleanup)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		otherUser, otherUserCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(otherUserCleanup)
		userTags := func(values ...string) sdk.QuotaUserScopeUserTagsRequest {
			return *sdk.NewQuotaUserScopeUserTagsRequest(collections.Map(values, func(value string) sdk.QuotaUserScopeTagRequest {
				return *sdk.NewQuotaUserScopeTagRequest(tag.ID(), value)
			}))
		}
		roles := func(roles ...*sdk.Role) sdk.QuotaUserScopeRolesRequest {
			return *sdk.NewQuotaUserScopeRolesRequest(collections.Map(roles, func(role *sdk.Role) string { return role.ID().Name() }))
		}
		scopeUserNames := func(users []sdk.QuotaUserScopeUser) []string {
			return collections.Map(users, func(user sdk.QuotaUserScopeUser) string { return user.Name })
		}
		tagValues := func(tags []sdk.QuotaScopeTag) []string {
			var values []string
			for _, tag := range tags {
				values = append(values, tag.TagValues...)
			}
			return values
		}
		describeScope := func() sdk.QuotaUserScopeDetails {
			t.Helper()
			raw, err := client.Quotas.GetQuotaScopeV2(ctx, sdk.NewGetQuotaScopeV2QuotaRequest(id))
			require.NoError(t, err)
			scope, err := sdk.ParseQuotaScopeV2(*raw)
			require.NoError(t, err)
			return scope.Users
		}

		// SET_QUOTA_USER_SCOPE returns the resulting scope
		raw, err := client.Quotas.SetQuotaUserScope(ctx, sdk.NewSetQuotaUserScopeQuotaRequest(id, *sdk.NewQuotaSetQuotaUserScopeArgsRequest(
			*sdk.NewQuotaSetUserScopeRequest().
				WithAppliesTo(*sdk.NewQuotaUserScopeAppliesToRequest(sdk.QuotaUserScopeTypeGroupOfUsers).
					WithOperator(*sdk.NewQuotaUserScopeOperatorValueRequest(sdk.QuotaUserScopeOperatorUnion)).
					WithUserTags(userTags("finance")).
					WithRoles(roles(role))).
				WithExcludedBy(*sdk.NewQuotaUserScopeTagsAndRolesRequest().WithRoles(roles(otherRole))).
				WithUsernames(*sdk.NewQuotaUserScopeUsernamesRequest().WithIncluded(*sdk.NewQuotaUserScopeIncludedUsersRequest([]string{user.ID().Name()}))),
		)))
		require.NoError(t, err)
		returned, err := sdk.ParseQuotaUserScope(*raw)
		require.NoError(t, err)
		scope := describeScope()
		assert.Equal(t, scope, *returned)
		assert.Equal(t, sdk.QuotaUserScopeTypeGroupOfUsers, scope.AppliesTo.Type)
		assert.Equal(t, sdk.QuotaUserScopeOperatorUnion, scope.AppliesTo.Operator)
		require.Len(t, scope.AppliesTo.UserTags, 1)
		assert.Equal(t, tag.ID(), scope.AppliesTo.UserTags[0].TagId())
		assert.Equal(t, []string{"finance"}, scope.AppliesTo.UserTags[0].TagValues)
		assert.Equal(t, []string{role.ID().Name()}, scope.AppliesTo.Roles)
		assert.Equal(t, []string{otherRole.ID().Name()}, scope.ExcludedBy.Roles)
		assert.Equal(t, []string{user.ID().Name()}, scopeUserNames(scope.Usernames.Included))

		// ADD_QUOTA_USER_SCOPE adds to the lists it's given
		_, err = client.Quotas.AddQuotaUserScope(ctx, sdk.NewAddQuotaUserScopeQuotaRequest(id, *sdk.NewQuotaAddQuotaUserScopeArgsRequest(
			*sdk.NewQuotaUserScopeChangeRequest().
				WithAppliesTo(*sdk.NewQuotaUserScopeTagsAndRolesRequest().WithUserTags(userTags("eu"))).
				WithUsernames(*sdk.NewQuotaUserScopeUsernamesRequest().WithExcluded(*sdk.NewQuotaUserScopeExcludedUsersRequest([]string{otherUser.ID().Name()}))),
		)))
		require.NoError(t, err)
		scope = describeScope()
		assert.ElementsMatch(t, []string{"finance", "eu"}, tagValues(scope.AppliesTo.UserTags))
		assert.Equal(t, []string{role.ID().Name()}, scope.AppliesTo.Roles)
		assert.Equal(t, []string{otherUser.ID().Name()}, scopeUserNames(scope.Usernames.Excluded))

		// REMOVE_QUOTA_USER_SCOPE removes from the lists it's given
		_, err = client.Quotas.RemoveQuotaUserScope(ctx, sdk.NewRemoveQuotaUserScopeQuotaRequest(id, *sdk.NewQuotaRemoveQuotaUserScopeArgsRequest(
			*sdk.NewQuotaUserScopeChangeRequest().
				WithAppliesTo(*sdk.NewQuotaUserScopeTagsAndRolesRequest().WithUserTags(userTags("finance"))).
				WithExcludedBy(*sdk.NewQuotaUserScopeTagsAndRolesRequest().WithRoles(roles(otherRole))),
		)))
		require.NoError(t, err)
		scope = describeScope()
		assert.Equal(t, []string{"eu"}, tagValues(scope.AppliesTo.UserTags))
		assert.Empty(t, scope.ExcludedBy.Roles)

		// with SET_QUOTA_USER_SCOPE, an empty list clears it, and the lists that aren't passed stay
		_, err = client.Quotas.SetQuotaUserScope(ctx, sdk.NewSetQuotaUserScopeQuotaRequest(id, *sdk.NewQuotaSetQuotaUserScopeArgsRequest(
			*sdk.NewQuotaSetUserScopeRequest().
				WithUsernames(*sdk.NewQuotaUserScopeUsernamesRequest().WithIncluded(*sdk.NewQuotaUserScopeIncludedUsersRequest([]string{}))),
		)))
		require.NoError(t, err)
		scope = describeScope()
		assert.Empty(t, scope.Usernames.Included)
		assert.Equal(t, []string{otherUser.ID().Name()}, scopeUserNames(scope.Usernames.Excluded))
		assert.Equal(t, []string{role.ID().Name()}, scope.AppliesTo.Roles)

		// ALL_USERS clears the tags and roles that select users
		_, err = client.Quotas.SetQuotaUserScope(ctx, sdk.NewSetQuotaUserScopeQuotaRequest(id, *sdk.NewQuotaSetQuotaUserScopeArgsRequest(
			*sdk.NewQuotaSetUserScopeRequest().WithAppliesTo(*sdk.NewQuotaUserScopeAppliesToRequest(sdk.QuotaUserScopeTypeAllUsers)),
		)))
		require.NoError(t, err)
		scope = describeScope()
		assert.Equal(t, sdk.QuotaUserScopeTypeAllUsers, scope.AppliesTo.Type)
		assert.Empty(t, scope.AppliesTo.UserTags)
		assert.Empty(t, scope.AppliesTo.Roles)
		assert.Equal(t, []string{otherUser.ID().Name()}, scopeUserNames(scope.Usernames.Excluded))
	})

	// switching from the tags that select users to SET_USER_TAGS([], 'ALL_USERS') resets the scope: the quota applies to all users,
	// and the selection tags, the excluded tags, and both user lists are cleared
	t.Run("set user tags: all users after selection tags", func(t *testing.T) {
		id := createQuota(t)
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		excludedUser, excludedUserCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(excludedUserCleanup)
		testClientHelper().Quota.IncludeUsers(t, id, user.ID())
		testClientHelper().Quota.ExcludeUsers(t, id, excludedUser.ID())
		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorUnion, *sdk.NewQuotaUserTagRequest(tag.ID(), "finance"))
		testClientHelper().Quota.ExcludeUsersByTag(t, id, *sdk.NewQuotaExcludedUserTagRequest(tag.ID(), "contractor"))

		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorAllUsers)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasUserTagsWith(objectassert.NewQuotaScopeUserTagsAssert().HasOperator(sdk.QuotaUserTagsOperatorAllUsers)).
				HasNoSelectionTags().
				HasNoExclusionTags().
				HasNoIncludedUsers().
				HasNoExcludedUsers(),
			),
		)
	})

	// without selection tags, SET_USER_TAGS([], 'ALL_USERS') keeps the user lists, but it still clears the excluded tags
	t.Run("set user tags: all users without selection tags", func(t *testing.T) {
		id := createQuota(t)
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		excludedUser, excludedUserCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(excludedUserCleanup)
		testClientHelper().Quota.IncludeUsers(t, id, user.ID())
		testClientHelper().Quota.ExcludeUsers(t, id, excludedUser.ID())
		testClientHelper().Quota.ExcludeUsersByTag(t, id, *sdk.NewQuotaExcludedUserTagRequest(tag.ID(), "contractor"))

		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorAllUsers)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasUserTagsWith(objectassert.NewQuotaScopeUserTagsAssert().HasOperator(sdk.QuotaUserTagsOperatorAllUsers)).
				HasNoExclusionTags().
				HasIncludedUsersWith(quotaScopeUser(user.ID())).
				HasExcludedUsersWith(quotaScopeUser(excludedUser.ID())),
			),
		)
	})

	t.Run("exclude users by tag", func(t *testing.T) {
		id := createQuota(t)
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		testClientHelper().Quota.IncludeUsers(t, id, user.ID())
		testClientHelper().Quota.SetUserTags(t, id, sdk.QuotaUserTagsOperatorUnion, *sdk.NewQuotaUserTagRequest(tag.ID(), "finance"))

		// excluded tags are kept apart from the tags that select users, and the user lists stay
		testClientHelper().Quota.ExcludeUsersByTag(t, id, *sdk.NewQuotaExcludedUserTagRequest(tag.ID(), "contractor"))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasExclusionTagsInAnyOrder(quotaScopeTag(tag.ID(), "contractor")).
				HasSelectionTagsInAnyOrder(quotaScopeTag(tag.ID(), "finance")).
				HasIncludedUsersWith(quotaScopeUser(user.ID())),
			),
		)

		// the excluded tags are replaced
		testClientHelper().Quota.ExcludeUsersByTag(t, id, *sdk.NewQuotaExcludedUserTagRequest(tag.ID(), "intern"))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasExclusionTagsInAnyOrder(quotaScopeTag(tag.ID(), "intern")),
			),
		)

		// an empty array clears them
		testClientHelper().Quota.ExcludeUsersByTag(t, id)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasNoExclusionTags().
				HasSelectionTagsInAnyOrder(quotaScopeTag(tag.ID(), "finance")),
			),
		)
	})

	t.Run("set and remove user limit overrides", func(t *testing.T) {
		id := createQuota(t)
		user, userCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(userCleanup)
		otherUser, otherUserCleanup := testClientHelper().User.CreateUser(t)
		t.Cleanup(otherUserCleanup)
		setOverride := func(cycle sdk.QuotaCycle, limit int, expiresOn string, users ...string) {
			t.Helper()
			args := sdk.NewQuotaSetUserQuotaOverrideArgsRequest(users, cycle, limit)
			if expiresOn != "" {
				args.WithExpiresOn(expiresOn)
			}
			_, err := client.Quotas.SetUserQuotaOverride(ctx, sdk.NewSetUserQuotaOverrideQuotaRequest(id, *args))
			require.NoError(t, err)
		}
		listOverrides := func() []sdk.QuotaUserQuotaOverride {
			t.Helper()
			overrides, err := client.Quotas.ListUserQuotaOverrides(ctx, sdk.NewListUserQuotaOverridesQuotaRequest(id))
			require.NoError(t, err)
			return overrides
		}
		overrideFor := func(userId int, cycle sdk.QuotaCycle) *sdk.QuotaUserQuotaOverride {
			t.Helper()
			for _, override := range listOverrides() {
				if override.UserId == userId && override.Cycle == cycle {
					return &override
				}
			}
			return nil
		}

		expiresOn := time.Now().UTC().AddDate(1, 0, 0).Format(time.DateOnly)
		setOverride(sdk.QuotaCycleMonthly, 2500, expiresOn, user.ID().Name(), otherUser.ID().Name())
		// names are resolved case-insensitively
		setOverride(sdk.QuotaCycleDaily, 300, "", strings.ToLower(user.ID().Name()))
		overrides := listOverrides()
		require.Len(t, overrides, 3)
		// LIST_USER_QUOTA_OVERRIDES returns USER_NAME as NULL, so the user is found by its only daily override
		var userId int
		for _, override := range overrides {
			if override.Cycle == sdk.QuotaCycleDaily {
				userId = override.UserId
			}
		}
		daily := overrideFor(userId, sdk.QuotaCycleDaily)
		require.NotNil(t, daily)
		assert.Equal(t, 300, daily.OverrideValue)
		assert.Nil(t, daily.ExpiryDate)
		monthly := overrideFor(userId, sdk.QuotaCycleMonthly)
		require.NotNil(t, monthly)
		assert.Equal(t, 2500, monthly.OverrideValue)
		require.NotNil(t, monthly.ExpiryDate)
		assert.Equal(t, expiresOn, monthly.ExpiryDate.UTC().Format(time.DateOnly))

		// an override for the same user and cycle is replaced
		setOverride(sdk.QuotaCycleDaily, 400, "", user.ID().Name())
		assert.Len(t, listOverrides(), 3)
		assert.Equal(t, 400, overrideFor(userId, sdk.QuotaCycleDaily).OverrideValue)

		_, err := client.Quotas.RemoveUserQuotaOverride(ctx, sdk.NewRemoveUserQuotaOverrideQuotaRequest(id, *sdk.NewQuotaRemoveUserQuotaOverrideArgsRequest(user.ID().Name(), sdk.QuotaCycleDaily)))
		require.NoError(t, err)
		assert.Nil(t, overrideFor(userId, sdk.QuotaCycleDaily))
		assert.Len(t, listOverrides(), 2)

		_, err = client.Quotas.RemoveUserQuotaOverridesByUser(ctx, sdk.NewRemoveUserQuotaOverridesByUserQuotaRequest(id, *sdk.NewQuotaRemoveUserQuotaOverridesByUserArgsRequest(otherUser.ID().Name())))
		require.NoError(t, err)
		assert.Len(t, listOverrides(), 1)

		_, err = client.Quotas.RemoveUserQuotaOverridesByCycle(ctx, sdk.NewRemoveUserQuotaOverridesByCycleQuotaRequest(id, *sdk.NewQuotaRemoveUserQuotaOverridesByCycleArgsRequest(sdk.QuotaCycleMonthly)))
		require.NoError(t, err)
		assert.Empty(t, listOverrides())

		setOverride(sdk.QuotaCycleWeekly, 500, "", user.ID().Name(), otherUser.ID().Name())
		_, err = client.Quotas.RemoveAllUserQuotaOverrides(ctx, sdk.NewRemoveAllUserQuotaOverridesQuotaRequest(id))
		require.NoError(t, err)
		assert.Empty(t, listOverrides())
	})

	t.Run("set and unset per-user limits", func(t *testing.T) {
		id := createQuota(t)

		// without the cycle, the limit is monthly
		_, err := client.Quotas.SetPerUserLimit(ctx, sdk.NewSetPerUserLimitQuotaRequest(id, *sdk.NewQuotaSetPerUserLimitArgsRequest(2000)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasPerUserLimit(2000)),
		)

		testClientHelper().Quota.SetPerUserLimit(t, id, 1000, sdk.QuotaCycleMonthly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasPerUserLimit(1000)),
		)

		testClientHelper().Quota.SetPerUserLimit(t, id, 500, sdk.QuotaCycleWeekly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasPerUserLimitWeekly(500)),
		)

		testClientHelper().Quota.SetPerUserLimit(t, id, 120, sdk.QuotaCycleDaily)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasPerUserLimitDaily(120)),
		)

		testClientHelper().Quota.UnsetPerUserLimit(t, id, sdk.QuotaCycleMonthly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasNoPerUserLimit().
				HasPerUserLimitWeekly(500).
				HasPerUserLimitDaily(120),
			),
		)

		testClientHelper().Quota.UnsetPerUserLimit(t, id, sdk.QuotaCycleWeekly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasNoPerUserLimitWeekly().
				HasPerUserLimitDaily(120),
			),
		)

		testClientHelper().Quota.UnsetPerUserLimit(t, id, sdk.QuotaCycleDaily)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasNoPerUserLimitDaily()),
		)
	})

	t.Run("set per-user limits: bounds", func(t *testing.T) {
		id := createQuota(t)

		testClientHelper().Quota.SetPerUserLimit(t, id, 1000000000, sdk.QuotaCycleMonthly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasPerUserLimit(1000000000)),
		)

		for _, limit := range []int{0, 1000000001} {
			_, err := client.Quotas.SetPerUserLimit(ctx, sdk.NewSetPerUserLimitQuotaRequest(id, *sdk.NewQuotaSetPerUserLimitArgsRequest(limit)))
			require.ErrorContains(t, err, "Invalid per-user limit")
		}
	})

	t.Run("set block enforcement", func(t *testing.T) {
		id := quotaScopedToNewUser(t)
		testClientHelper().Quota.AddSharedResourceWholeDomain(t, id, sdk.QuotaSharedResourceDomainAiFunction)
		setBlockEnforcement := func(enabled bool, notifyUsers bool) {
			t.Helper()
			_, err := client.Quotas.SetBlockEnforcementEnabled(ctx, sdk.NewSetBlockEnforcementEnabledQuotaRequest(id,
				*sdk.NewQuotaSetBlockEnforcementEnabledArgsRequest(enabled).WithNotifyUsers(notifyUsers)))
			require.NoError(t, err)
		}

		setBlockEnforcement(true, false)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasBlockEnforcementEnabled(true).
				HasPerUserBlockNotificationsEnabled(false),
			),
		)

		setBlockEnforcement(false, true)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasBlockEnforcementEnabled(false).
				HasPerUserBlockNotificationsEnabled(true),
			),
		)
	})

	// the one-argument form also disables the per-user block notifications
	t.Run("set block enforcement: without notify users", func(t *testing.T) {
		id := createQuota(t)

		_, err := client.Quotas.SetBlockEnforcementEnabled(ctx, sdk.NewSetBlockEnforcementEnabledQuotaRequest(id,
			*sdk.NewQuotaSetBlockEnforcementEnabledArgsRequest(false)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().
				HasBlockEnforcementEnabled(false).
				HasPerUserBlockNotificationsEnabled(false),
			),
		)
	})

	t.Run("add and remove notification thresholds", func(t *testing.T) {
		id := createQuota(t)
		addThreshold := func(threshold int, strategy sdk.QuotaSpendStrategy, notifyUser bool, cycle sdk.QuotaCycle) {
			t.Helper()
			_, err := client.Quotas.AddNotificationThreshold(ctx, sdk.NewAddNotificationThresholdQuotaRequest(id,
				*sdk.NewQuotaAddNotificationThresholdArgsRequest(threshold, strategy, notifyUser, cycle)))
			require.NoError(t, err)
		}

		addThreshold(80, sdk.QuotaSpendStrategyProjected, true, sdk.QuotaCycleMonthly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationThresholdsWith(quotaThreshold(80, sdk.QuotaSpendStrategyProjected, true, sdk.QuotaCycleMonthly)),
		)

		addThreshold(80, sdk.QuotaSpendStrategyProjected, false, sdk.QuotaCycleDaily)
		addThreshold(1000, sdk.QuotaSpendStrategyActual, false, sdk.QuotaCycleWeekly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationThresholdsInAnyOrder(
				quotaThreshold(80, sdk.QuotaSpendStrategyProjected, true, sdk.QuotaCycleMonthly),
				quotaThreshold(80, sdk.QuotaSpendStrategyProjected, false, sdk.QuotaCycleDaily),
				quotaThreshold(1000, sdk.QuotaSpendStrategyActual, false, sdk.QuotaCycleWeekly),
			),
		)

		// Snowflake keeps one threshold per threshold, spend strategy, and cycle: adding it again replaces it
		addThreshold(80, sdk.QuotaSpendStrategyProjected, false, sdk.QuotaCycleMonthly)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationThresholdsInAnyOrder(
				quotaThreshold(80, sdk.QuotaSpendStrategyProjected, false, sdk.QuotaCycleMonthly),
				quotaThreshold(80, sdk.QuotaSpendStrategyProjected, false, sdk.QuotaCycleDaily),
				quotaThreshold(1000, sdk.QuotaSpendStrategyActual, false, sdk.QuotaCycleWeekly),
			),
		)

		_, err := client.Quotas.RemoveNotificationThreshold(ctx, sdk.NewRemoveNotificationThresholdQuotaRequest(id,
			*sdk.NewQuotaRemoveNotificationThresholdArgsRequest(80, sdk.QuotaSpendStrategyProjected).WithCycle(sdk.QuotaCycleDaily)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationThresholdsInAnyOrder(
				quotaThreshold(80, sdk.QuotaSpendStrategyProjected, false, sdk.QuotaCycleMonthly),
				quotaThreshold(1000, sdk.QuotaSpendStrategyActual, false, sdk.QuotaCycleWeekly),
			),
		)

		// without the cycle, the monthly threshold is removed
		_, err = client.Quotas.RemoveNotificationThreshold(ctx, sdk.NewRemoveNotificationThresholdQuotaRequest(id,
			*sdk.NewQuotaRemoveNotificationThresholdArgsRequest(80, sdk.QuotaSpendStrategyProjected)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationThresholdsWith(quotaThreshold(1000, sdk.QuotaSpendStrategyActual, false, sdk.QuotaCycleWeekly)),
		)
	})

	t.Run("add notification thresholds: bounds", func(t *testing.T) {
		id := createQuota(t)

		for _, threshold := range []int{0, 1001} {
			_, err := client.Quotas.AddNotificationThreshold(ctx, sdk.NewAddNotificationThresholdQuotaRequest(id,
				*sdk.NewQuotaAddNotificationThresholdArgsRequest(threshold, sdk.QuotaSpendStrategyActual, false, sdk.QuotaCycleMonthly)))
			require.ErrorContains(t, err, "Unsupported threshold")
		}
		assertThatObject(t, objectassert.QuotaDetails(t, id).HasNoNotificationThresholds())
	})

	// quotas accept webhook and queue integrations, not email ones
	t.Run("add and remove notification integrations", func(t *testing.T) {
		id := createQuota(t)
		webhook, webhookCleanup := testClientHelper().NotificationIntegration.CreateWebhook(t, quotaWebhookUrl)
		t.Cleanup(webhookCleanup)
		t.Cleanup(testClientHelper().Grant.GrantUsageOnIntegrationToSnowflakeApplication(t, webhook.ID()))
		queue, queueCleanup := testClientHelper().NotificationIntegration.CreateWithAmazonPush(t)
		t.Cleanup(queueCleanup)
		t.Cleanup(testClientHelper().Grant.GrantUsageOnIntegrationToSnowflakeApplication(t, queue.ID()))
		addIntegration := func(integrationId sdk.AccountObjectIdentifier) {
			t.Helper()
			_, err := client.Quotas.AddNotificationIntegration(ctx, sdk.NewAddNotificationIntegrationQuotaRequest(id, *sdk.NewQuotaAddNotificationIntegrationArgsRequest(integrationId)))
			require.NoError(t, err)
		}
		removeIntegration := func(integrationId sdk.AccountObjectIdentifier) {
			t.Helper()
			_, err := client.Quotas.RemoveNotificationIntegration(ctx, sdk.NewRemoveNotificationIntegrationQuotaRequest(id, *sdk.NewQuotaRemoveNotificationIntegrationArgsRequest(integrationId)))
			require.NoError(t, err)
		}
		integration := func(integrationId sdk.AccountObjectIdentifier) *objectassert.QuotaNotificationIntegrationAssert {
			return objectassert.NewQuotaNotificationIntegrationAssert().
				HasIntegrationName(integrationId.Name()).
				HasAddedTimestampNotEmpty()
		}

		addIntegration(webhook.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationIntegrationsWith(integration(webhook.ID())),
		)

		addIntegration(queue.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationIntegrationsInAnyOrder(integration(webhook.ID()), integration(queue.ID())),
		)

		removeIntegration(webhook.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNotificationIntegrationsWith(integration(queue.ID())),
		)

		removeIntegration(queue.ID())
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNoNotificationIntegrations(),
		)
	})

	t.Run("add notification integrations: Snowflake rejects an email integration", func(t *testing.T) {
		id := createQuota(t)
		integration, integrationCleanup := testClientHelper().NotificationIntegration.Create(t)
		t.Cleanup(integrationCleanup)
		t.Cleanup(testClientHelper().Grant.GrantUsageOnIntegrationToSnowflakeApplication(t, integration.ID()))

		_, err := client.Quotas.AddNotificationIntegration(ctx, sdk.NewAddNotificationIntegrationQuotaRequest(id, *sdk.NewQuotaAddNotificationIntegrationArgsRequest(integration.ID())))
		require.ErrorContains(t, err, "Invalid notification integration")
	})

	// admin emails must be verified emails of users in the account; helpers.VerifiedEmail is the only one verified in the test
	// accounts, so the list of several emails repeats it
	t.Run("set admin emails", func(t *testing.T) {
		id := createQuota(t)

		_, err := client.Quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails(helpers.VerifiedEmail)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasAdminEmails(helpers.VerifiedEmail)),
		)

		_, err = client.Quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails(helpers.VerifiedEmail, helpers.VerifiedEmail)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasAdminEmails(helpers.VerifiedEmail, helpers.VerifiedEmail)),
		)

		// an empty list clears them
		_, err = client.Quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails()))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasNoAdminEmails()),
		)
	})

	t.Run("set admin emails: Snowflake rejects an unverified email", func(t *testing.T) {
		id := createQuota(t)

		_, err := client.Quotas.SetAdminEmails(ctx, sdk.NewSetAdminEmailsQuotaRequest(id, *sdk.NewQuotaSetAdminEmailsArgsRequestFromEmails(helpers.VerifiedEmail, "not-verified@example.com")))
		require.ErrorContains(t, err, "are not allowed")
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasConfigWith(objectassert.NewQuotaConfigAssert().HasNoAdminEmails()),
		)
	})

	t.Run("add and remove custom actions", func(t *testing.T) {
		id := createQuota(t)
		// the first argument receives the IDs of the users who crossed the threshold; extra arguments fill the remaining ones
		procedure, procedureCleanup := testClientHelper().Procedure.Create(t, testdatatypes.DataTypeVarchar)
		t.Cleanup(procedureCleanup)
		procedureWithArgument, procedureWithArgumentCleanup := testClientHelper().Procedure.Create(t, testdatatypes.DataTypeVarchar, testdatatypes.DataTypeVarchar)
		t.Cleanup(procedureWithArgumentCleanup)
		grantSchemaToSnowflakeApplication(t, testClientHelper().Ids.SchemaId())
		grantProcedureToSnowflakeApplication(t, procedure.ID())
		grantProcedureToSnowflakeApplication(t, procedureWithArgument.ID())
		addAction := func(procedureId sdk.SchemaObjectIdentifierWithArguments, arguments []string, strategy sdk.QuotaSpendStrategy, threshold int) error {
			t.Helper()
			_, err := client.Quotas.AddCustomAction(ctx, sdk.NewAddCustomActionQuotaRequest(id,
				*sdk.NewQuotaAddCustomActionArgsRequest(procedureId, arguments, strategy, threshold)))
			return err
		}

		require.NoError(t, addAction(procedure.ID(), nil, sdk.QuotaSpendStrategyActual, 100))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCustomActionsWith(quotaCustomAction(procedure.ID(), sdk.QuotaSpendStrategyActual, 100).HasNoProcedureArgs()),
		)

		require.NoError(t, addAction(procedure.ID(), nil, sdk.QuotaSpendStrategyProjected, 100))
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCustomActionsInAnyOrder(
				quotaCustomAction(procedure.ID(), sdk.QuotaSpendStrategyActual, 100),
				quotaCustomAction(procedure.ID(), sdk.QuotaSpendStrategyProjected, 100),
			),
		)

		require.NoError(t, addAction(procedureWithArgument.ID(), []string{"it's"}, sdk.QuotaSpendStrategyProjected, 90))
		allActions := func() []*objectassert.QuotaCustomActionAssert {
			return []*objectassert.QuotaCustomActionAssert{
				quotaCustomAction(procedure.ID(), sdk.QuotaSpendStrategyActual, 100),
				quotaCustomAction(procedure.ID(), sdk.QuotaSpendStrategyProjected, 100),
				quotaCustomAction(procedureWithArgument.ID(), sdk.QuotaSpendStrategyProjected, 90).HasProcedureArgs("it's"),
			}
		}
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCustomActionsInAnyOrder(allActions()...),
		)

		// the number of extra arguments must match the procedure's remaining parameters
		err := addAction(procedure.ID(), []string{"extra"}, sdk.QuotaSpendStrategyActual, 50)
		require.ErrorContains(t, err, "ARGUMENTS_SIZE_MISMATCH")
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCustomActionsInAnyOrder(allActions()...),
		)

		// removing by threshold and procedure removes the actions of both spend strategies;
		// the procedure is passed as the PROCEDURE_FQN returned by GET_CUSTOM_ACTIONS
		details, err := testClientHelper().Quota.DescribeDetails(t, id)
		require.NoError(t, err)
		idx := slices.IndexFunc(details.CustomActions, func(action sdk.QuotaCustomAction) bool { return action.Threshold == 100 })
		require.GreaterOrEqual(t, idx, 0)
		_, err = client.Quotas.RemoveCustomActions(ctx, sdk.NewRemoveCustomActionsQuotaRequest(id,
			*sdk.NewQuotaRemoveCustomActionsArgsRequest().WithThreshold(100).WithProcedureFqn(details.CustomActions[idx].ProcedureFqn)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCustomActionsWith(quotaCustomAction(procedureWithArgument.ID(), sdk.QuotaSpendStrategyProjected, 90).HasProcedureArgs("it's")),
		)

		_, err = client.Quotas.RemoveCustomActions(ctx, sdk.NewRemoveCustomActionsQuotaRequest(id, *sdk.NewQuotaRemoveCustomActionsArgsRequest()))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNoCustomActions(),
		)
	})

	// without the procedure, the actions of every procedure and spend strategy at the threshold are removed
	t.Run("remove custom actions: by threshold", func(t *testing.T) {
		id := createQuota(t)
		procedure, procedureCleanup := testClientHelper().Procedure.Create(t, testdatatypes.DataTypeVarchar)
		t.Cleanup(procedureCleanup)
		grantSchemaToSnowflakeApplication(t, testClientHelper().Ids.SchemaId())
		grantProcedureToSnowflakeApplication(t, procedure.ID())
		addAction := func(strategy sdk.QuotaSpendStrategy, threshold int) {
			t.Helper()
			_, err := client.Quotas.AddCustomAction(ctx, sdk.NewAddCustomActionQuotaRequest(id,
				*sdk.NewQuotaAddCustomActionArgsRequest(procedure.ID(), nil, strategy, threshold)))
			require.NoError(t, err)
		}

		addAction(sdk.QuotaSpendStrategyActual, 100)
		addAction(sdk.QuotaSpendStrategyProjected, 100)
		addAction(sdk.QuotaSpendStrategyActual, 90)

		_, err := client.Quotas.RemoveCustomActions(ctx, sdk.NewRemoveCustomActionsQuotaRequest(id, *sdk.NewQuotaRemoveCustomActionsArgsRequest().WithThreshold(100)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCustomActionsWith(quotaCustomAction(procedure.ID(), sdk.QuotaSpendStrategyActual, 90)),
		)
	})

	t.Run("set and remove the cycle-start action", func(t *testing.T) {
		id := createQuota(t)
		procedure, procedureCleanup := testClientHelper().Procedure.Create(t)
		t.Cleanup(procedureCleanup)
		grantSchemaToSnowflakeApplication(t, testClientHelper().Ids.SchemaId())
		grantProcedureToSnowflakeApplication(t, procedure.ID())

		_, err := client.Quotas.SetCycleStartAction(ctx, sdk.NewSetCycleStartActionQuotaRequest(id, *sdk.NewQuotaSetCycleStartActionArgsRequest(procedure.ID(), nil)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCycleStartActionWith(objectassert.NewQuotaCycleStartActionAssert().
				HasProcedureId(procedure.ID()).
				HasNoProcedureArgs(),
			),
		)

		_, err = client.Quotas.RemoveCycleStartAction(ctx, sdk.NewRemoveCycleStartActionQuotaRequest(id))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasNoCycleStartAction(),
		)
	})

	t.Run("set the cycle-start action: with arguments", func(t *testing.T) {
		id := createQuota(t)
		procedure, procedureCleanup := testClientHelper().Procedure.Create(t, testdatatypes.DataTypeVarchar)
		t.Cleanup(procedureCleanup)
		grantSchemaToSnowflakeApplication(t, testClientHelper().Ids.SchemaId())
		grantProcedureToSnowflakeApplication(t, procedure.ID())

		_, err := client.Quotas.SetCycleStartAction(ctx, sdk.NewSetCycleStartActionQuotaRequest(id, *sdk.NewQuotaSetCycleStartActionArgsRequest(procedure.ID(), []string{"it's"})))
		require.NoError(t, err)
		assertThatObject(t, objectassert.QuotaDetails(t, id).
			HasCycleStartActionWith(objectassert.NewQuotaCycleStartActionAssert().
				HasProcedureId(procedure.ID()).
				HasProcedureArgs("it's"),
			),
		)
	})
}

func quotaScopeUser(userId sdk.AccountObjectIdentifier) *objectassert.QuotaScopeUserAssert {
	return objectassert.NewQuotaScopeUserAssert().HasUserName(userId.Name())
}

func quotaScopeTag(tagId sdk.SchemaObjectIdentifier, values ...string) *objectassert.QuotaScopeTagAssert {
	return objectassert.NewQuotaScopeTagAssert().HasTagId(tagId).HasTagValuesInAnyOrder(values...)
}

func quotaThreshold(threshold int, strategy sdk.QuotaSpendStrategy, notifyUser bool, cycle sdk.QuotaCycle) *objectassert.QuotaNotificationThresholdAssert {
	return objectassert.NewQuotaNotificationThresholdAssert().
		HasThreshold(threshold).
		HasSpendStrategy(strategy).
		HasNotifyUser(notifyUser).
		HasCycle(cycle).
		HasAddedTimestampNotEmpty()
}

func quotaCustomAction(procedureId sdk.SchemaObjectIdentifierWithArguments, strategy sdk.QuotaSpendStrategy, threshold int) *objectassert.QuotaCustomActionAssert {
	return objectassert.NewQuotaCustomActionAssert().
		HasProcedureId(procedureId).
		HasSpendStrategy(strategy).
		HasThreshold(threshold).
		HasActionIdNotEmpty().
		HasAddedTimestampNotEmpty()
}
