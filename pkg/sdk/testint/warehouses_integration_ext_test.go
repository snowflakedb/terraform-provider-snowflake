//go:build account_level_tests

package testint

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func init() {
	// CREATE WAREHOUSE starts the new warehouse and makes it the current one of the session. The default resource
	// constraint depends on the region and on when the organization was created; this account has none.
	warehousesIntTests.Suite.Get(case_warehouses_create_basic).Create.modifyAssertions(func(a *objectassert.WarehouseAssert, _ *sdk.CreateWarehouseRequest) {
		a.HasStateOneOf(sdk.WarehouseStateResuming, sdk.WarehouseStateStarted).
			HasIsCurrent(true).
			HasNoResourceConstraint()
	})

	// The complete create sends INITIALLY_SUSPENDED = TRUE.
	warehousesIntTests.Suite.Get(case_warehouses_create_complete).Create.modifyAssertions(func(a *objectassert.WarehouseAssert, _ *sdk.CreateWarehouseRequest) {
		a.HasStateOneOf(sdk.WarehouseStateSuspended, sdk.WarehouseStateSuspending).
			HasIsCurrent(true)
	})

	// An adaptive warehouse has no servers of its own to start.
	warehousesIntTests.Suite.Get(case_warehouses_create_basic_adaptive).Create.modifyAssertions(func(a *objectassert.WarehouseAdaptiveAssert, _ *sdk.CreateAdaptiveWarehouseRequest) {
		a.HasState(sdk.WarehouseStateEnabled).
			HasIsCurrent(true)
	})

	warehousesIntTests.Suite.Get(case_warehouses_create_complete_adaptive).Create.modifyAssertions(func(a *objectassert.WarehouseAdaptiveAssert, _ *sdk.CreateAdaptiveWarehouseRequest) {
		a.HasState(sdk.WarehouseStateEnabled).
			HasIsCurrent(true)
	})

	// CreateInteractivePreservingSession keeps the warehouse of the session, so the new one is not current.
	warehousesIntTests.Suite.Get(case_warehouses_create_basic_interactive).Create.modifyAssertions(func(a *objectassert.WarehouseInteractiveAssert, _ *sdk.CreateInteractiveWarehouseRequest) {
		a.HasStateOneOf(sdk.WarehouseStateResuming, sdk.WarehouseStateStarted).
			HasIsCurrent(false)
	})

	warehousesIntTests.Suite.Get(case_warehouses_create_complete_interactive).Create.modifyAssertions(func(a *objectassert.WarehouseInteractiveAssert, req *sdk.CreateInteractiveWarehouseRequest) {
		a.HasStateOneOf(sdk.WarehouseStateSuspended, sdk.WarehouseStateSuspending).
			HasIsCurrent(false).
			HasTables(req.Tables...)
	})

	// TODO [SNOW-1473453]: UNSET leaves no AUTO_SUSPEND instead of 600, or 3600 for an interactive warehouse.
	warehousesIntTests.Suite.Get(case_warehouses_alter_invalid_unset_auto_suspend).Unset.modifyAssertions(func(a *objectassert.WarehouseAssert, _ *sdk.WarehouseUnsetRequest) {
		a.HasNoAutoSuspend()
	})

	warehousesIntTests.Suite.Get(case_warehouses_alter_invalid_unset_auto_suspend_interactive).Unset.modifyAssertions(func(a *objectassert.WarehouseInteractiveAssert, _ *sdk.WarehouseInteractiveUnsetRequest) {
		a.HasNoAutoSuspend()
	})

	warehousesIntTests.Suite.AddCustomCase("parameters_defaults", warehousesIntTests.parametersDefaults)
	warehousesIntTests.Suite.AddCustomCase("create_with_or_replace_and_tag", warehousesIntTests.createWithOrReplaceAndTag)
	warehousesIntTests.Suite.AddCustomCase("alter_resource_constraint", warehousesIntTests.alterResourceConstraint)
	warehousesIntTests.Suite.AddCustomCase("alter_empty_comment", warehousesIntTests.alterEmptyComment)
	warehousesIntTests.Suite.AddCustomCase("alter_skipped_fields", warehousesIntTests.alterSkippedFields)
	warehousesIntTests.Suite.AddCustomCase("alter_warehouse_type", warehousesIntTests.alterWarehouseType)
	warehousesIntTests.Suite.AddCustomCase("alter_adaptive", warehousesIntTests.alterAdaptive)
	warehousesIntTests.Suite.AddCustomCase("alter_suspend_resume", warehousesIntTests.alterSuspendResume)
	warehousesIntTests.Suite.AddCustomCase("alter_abort_all_queries", warehousesIntTests.alterAbortAllQueries)
	warehousesIntTests.Suite.AddCustomCase("show_experimental", warehousesIntTests.showExperimental)
	warehousesIntTests.Suite.AddCustomCase("create_interactive_preserving_session", warehousesIntTests.createInteractivePreservingSession)
	warehousesIntTests.Suite.AddCustomCase("alter_interactive_size", warehousesIntTests.alterInteractiveSize)
	warehousesIntTests.Suite.AddCustomCase("alter_interactive_tables", warehousesIntTests.alterInteractiveTables)
	warehousesIntTests.Suite.AddCustomCase("alter_interactive_type", warehousesIntTests.alterInteractiveType)
	warehousesIntTests.Suite.AddCustomCase("alter_interactive_auto_suspend_zero", warehousesIntTests.alterInteractiveAutoSuspendZero)
	warehousesIntTests.Suite.AddCustomCase("alter_with_running_query", warehousesIntTests.alterWithRunningQuery)
	warehousesIntTests.Suite.AddCustomCase("suspend_if_started", warehousesIntTests.suspendIfStarted)
	warehousesIntTests.Suite.AddCustomCase("show_like_starts_with_limit", warehousesIntTests.showLikeStartsWithLimit)
}

// Fixtures and manual cases of the generated file.

func (c *warehousesIntTestsContext) createTables(t *testing.T) []sdk.SchemaObjectIdentifier {
	t.Helper()
	table, tableCleanup := testClientHelper().Table.CreateInteractiveTable(t)
	t.Cleanup(tableCleanup)
	return []sdk.SchemaObjectIdentifier{table.ID()}
}

func (c *warehousesIntTestsContext) createFallbackWarehouse(t *testing.T) sdk.AccountObjectIdentifier {
	t.Helper()
	return warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
}

// showStartsWith is show_starts_with, which ext writes because SHOW WAREHOUSES ignores STARTS WITH (SNOW-4491301). It
// asserts what Snowflake does today: SHOW returns the warehouse with the prefix, and the control warehouse without it.
// When Snowflake applies the filter, the control assertion fails, and the generated case can replace this one.
func (c *warehousesIntTestsContext) showStartsWith(t *testing.T) {
	prefix := testClientHelper().Ids.Alpha()
	matching := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix))
	control := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())

	ids := warehousesShow(t).ids(t, intTestShowFilter{StartsWith: prefix})
	require.Contains(t, ids, matching)
	// TODO [SNOW-4491301]: generate show_starts_with again when Snowflake applies STARTS WITH in SHOW WAREHOUSES.
	require.Contains(t, ids, control, "SNOW-4491301: STARTS WITH filtered out the control warehouse, so Snowflake applies it now; "+
		"remove the manual case of show_starts_with from the SSOT definition")
}

// showLimit is show_limit, which ext writes because SHOW WAREHOUSES ignores LIMIT (SNOW-4491301). Snowflake applies
// STARTS WITH only together with LIMIT, and LIMIT never. Each assertion fails once Snowflake applies LIMIT, which is the
// signal to generate the case again.
func (c *warehousesIntTestsContext) showLimit(t *testing.T) {
	prefix := testClientHelper().Ids.Alpha()
	matching := []sdk.AccountObjectIdentifier{
		warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)),
		warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)),
	}

	// TODO [SNOW-4491301]: generate show_limit again when Snowflake applies LIMIT in SHOW WAREHOUSES.
	require.ElementsMatch(t, matching, warehousesShow(t).ids(t, intTestShowFilter{StartsWith: prefix, Limit: 1}), "SNOW-4491301: STARTS WITH "+
		"with LIMIT 1 did not return both matching warehouses, so Snowflake applies LIMIT now; remove the manual case of show_limit from the SSOT definition")
	require.Greater(t, len(warehousesShow(t).ids(t, intTestShowFilter{Limit: 1})), 1, "SNOW-4491301: LIMIT 1 alone limited the result, "+
		"so Snowflake applies it now; remove the manual case of show_limit from the SSOT definition")
}

// Helpers.

// createStarted creates a started MEDIUM warehouse, the smallest size a snowpark-optimized warehouse can have, so a test
// can convert it.
func (c *warehousesIntTestsContext) createStarted(t *testing.T) sdk.AccountObjectIdentifier {
	t.Helper()
	id := warehousesHelper(t).create(t, sdk.NewCreateWarehouseRequest(testClientHelper().Ids.RandomAccountObjectIdentifier()).
		WithWarehouseSize(sdk.WarehouseSizeMedium))
	testClientHelper().Warehouse.WaitForState(t, id, sdk.WarehouseStateStarted)
	return id
}

// suspendsIssued counts the suspensions of the warehouse in the query history. The last 1000 queries keep those of one
// test even when other integration tests run in parallel.
func (c *warehousesIntTestsContext) suspendsIssued(t *testing.T, id sdk.AccountObjectIdentifier) int {
	t.Helper()
	suspend := fmt.Sprintf("ALTER WAREHOUSE %s SUSPEND", id.FullyQualifiedName())
	return len(collections.Filter(testClientHelper().InformationSchema.GetQueryHistory(t, 1000), func(query helpers.QueryHistory) bool {
		return strings.Contains(query.QueryText, suspend)
	}))
}

func (c *warehousesIntTestsContext) waitForState(t *testing.T, id sdk.AccountObjectIdentifier, states ...sdk.WarehouseState) {
	t.Helper()

	require.Eventually(t, func() bool {
		warehouse, err := testClient(t).Warehouses.ShowByID(testContext(t), id)

		return err == nil && slices.Contains(states, warehouse.State)
	}, 10*time.Second, time.Second)
}

// startLongRunningQuery runs a query on the warehouse of the session, which is the one created last.
func (c *warehousesIntTestsContext) startLongRunningQuery(t *testing.T) {
	t.Helper()

	go testClient(t).ExecForTests(testContext(t), "CALL SYSTEM$WAIT(15);") //nolint:errcheck // the test does not care how the query ends, as long as it runs for a while
	time.Sleep(3 * time.Second)
}

// Custom cases.

// parametersDefaults asserts the documented defaults of the parameters of a new standard and interactive warehouse. The
// generated set and unset cases compare the parameters after UNSET with the ones before SET, so they rely on them.
func (c *warehousesIntTestsContext) parametersDefaults(t *testing.T) {
	id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
	interactiveID := warehousesInteractiveHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())

	assertThatObject(t, objectparametersassert.WarehouseParameters(t, id).
		HasMaxConcurrencyLevel(8).
		HasStatementQueuedTimeoutInSeconds(0).
		HasStatementTimeoutInSeconds(172800))
	assertThatObject(t, objectparametersassert.WarehouseInteractiveParameters(t, interactiveID).
		HasMaxConcurrencyLevel(8).
		HasStatementQueuedTimeoutInSeconds(0).
		HasStatementTimeoutInSeconds(5).
		HasFallbackWarehouse(""))
}

func (c *warehousesIntTestsContext) createWithOrReplaceAndTag(t *testing.T) {
	tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)
	id := testClientHelper().Ids.RandomAccountObjectIdentifier()

	warehousesCreate(t).withSDK(t, sdk.NewCreateWarehouseRequest(id).
		WithOrReplace(true).
		WithTag([]sdk.TagAssociation{{Name: tag.ID(), Value: "v1"}}))
	warehousesHelper(t).dropSafelyOnCleanup(t, id)

	value, err := testClientHelper().Tag.GetForObject(t, tag.ID(), id, sdk.ObjectTypeWarehouse)
	require.NoError(t, err)
	require.Equal(t, sdk.Pointer("v1"), value)
}

// alterResourceConstraint covers a snowpark-optimized warehouse, the only type with a resource constraint. UNSET restores
// MEMORY_16X, its default.
func (c *warehousesIntTestsContext) alterResourceConstraint(t *testing.T) {
	// A snowpark-optimized warehouse is at least MEDIUM.
	id := warehousesHelper(t).create(t, sdk.NewCreateWarehouseRequest(testClientHelper().Ids.RandomAccountObjectIdentifier()).
		WithWarehouseType(sdk.WarehouseTypeSnowparkOptimized).
		WithWarehouseSize(sdk.WarehouseSizeMedium).
		WithResourceConstraint(sdk.WarehouseResourceConstraintMemory1X))
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasType(sdk.WarehouseTypeSnowparkOptimized).
		HasSize(sdk.WarehouseSizeMedium).
		HasResourceConstraint(sdk.WarehouseResourceConstraintMemory1X).
		HasNoGeneration())

	warehousesAlter(t).unset(t, id, sdk.NewWarehouseUnsetRequest().WithResourceConstraint(true))
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasResourceConstraint(sdk.WarehouseResourceConstraintMemory16X))

	warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().WithResourceConstraint(sdk.WarehouseResourceConstraintMemory1X))
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasResourceConstraint(sdk.WarehouseResourceConstraintMemory1X))
}

// alterEmptyComment proves that Snowflake reports an empty comment as no comment.
func (c *warehousesIntTestsContext) alterEmptyComment(t *testing.T) {
	id := warehousesHelper(t).create(t, sdk.NewCreateWarehouseRequest(testClientHelper().Ids.RandomAccountObjectIdentifier()).
		WithComment(""))
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasComment(""))

	warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().WithComment("abc"))
	// The SDK rejects an empty comment in SET.
	_, err := testClient(t).ExecForTests(testContext(t), fmt.Sprintf("ALTER WAREHOUSE %s SET COMMENT = ''", id.FullyQualifiedName()))
	require.NoError(t, err)
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasComment(""))
}

func (c *warehousesIntTestsContext) alterSkippedFields(t *testing.T) {
	id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())

	warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().
		WithWarehouseSize(sdk.WarehouseSizeMedium).
		WithWaitForCompletion(true))
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasSize(sdk.WarehouseSizeMedium))
}

// alterWarehouseType covers when AlterWithSuspend suspends the warehouse: to change the type of a started warehouse,
// but not to set the type it has, not to unset the type, and not when the warehouse is suspended.
func (c *warehousesIntTestsContext) alterWarehouseType(t *testing.T) {
	t.Run("started", func(t *testing.T) {
		id := c.createStarted(t)

		warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().WithWarehouseType(sdk.WarehouseTypeStandard))
		require.Zero(t, c.suspendsIssued(t, id), "setting the type the warehouse has must not suspend it")

		warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().WithWarehouseType(sdk.WarehouseTypeSnowparkOptimized))
		suspends := c.suspendsIssued(t, id)
		require.Positive(t, suspends, "changing the type must suspend the warehouse")
		// AlterWithSuspend resumes the warehouse, so a suspension by the UNSET would be in the history.
		testClientHelper().Warehouse.WaitForState(t, id, sdk.WarehouseStateStarted)

		warehousesAlter(t).unset(t, id, sdk.NewWarehouseUnsetRequest().WithWarehouseType(true))
		require.Equal(t, suspends, c.suspendsIssued(t, id), "unsetting the type must not suspend the warehouse")
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasType(sdk.WarehouseTypeStandard).
			HasStateOneOf(sdk.WarehouseStateStarted, sdk.WarehouseStateResuming))
	})

	t.Run("suspended", func(t *testing.T) {
		// A snowpark-optimized warehouse is at least MEDIUM.
		id := warehousesHelper(t).create(t, sdk.NewCreateWarehouseRequest(testClientHelper().Ids.RandomAccountObjectIdentifier()).
			WithWarehouseSize(sdk.WarehouseSizeMedium).
			WithInitiallySuspended(true))

		warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().WithWarehouseType(sdk.WarehouseTypeSnowparkOptimized))
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasType(sdk.WarehouseTypeSnowparkOptimized).
			HasState(sdk.WarehouseStateSuspended))

		warehousesAlter(t).unset(t, id, sdk.NewWarehouseUnsetRequest().WithWarehouseType(true))
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasType(sdk.WarehouseTypeStandard))
	})
}

func (c *warehousesIntTestsContext) alterAdaptive(t *testing.T) {
	id := c.createStarted(t)

	warehousesAdaptiveAlter(t).set(t, id, sdk.NewWarehouseAdaptiveSetRequest().WithWarehouseType(sdk.WarehouseTypeAdaptive))
	require.Zero(t, c.suspendsIssued(t, id), "the conversion to ADAPTIVE must not suspend the warehouse")
	assertThatObject(t, objectassert.WarehouseAdaptive(t, id).
		HasType(sdk.WarehouseTypeAdaptive).
		HasState(sdk.WarehouseStateEnabled))

	warehousesAlter(t).set(t, id, sdk.NewWarehouseSetRequest().
		WithWarehouseType(sdk.WarehouseTypeStandard).
		WithWarehouseSize(sdk.WarehouseSizeMedium))
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasType(sdk.WarehouseTypeStandard).
		HasSize(sdk.WarehouseSizeMedium).
		HasGeneration(sdk.WarehouseGenerationStandardGen2))
}

// alterSuspendResume proves that Snowflake rejects a suspend of a suspended warehouse and a resume of a started one, but
// not a resume IF SUSPENDED, and that an adaptive warehouse rejects all of them.
func (c *warehousesIntTestsContext) alterSuspendResume(t *testing.T) {
	t.Run("standard", func(t *testing.T) {
		id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
		alter := func(req *sdk.AlterWarehouseRequest) error { return testClient(t).Warehouses.Alter(testContext(t), req) }

		require.NoError(t, alter(sdk.NewAlterWarehouseRequest(id).WithSuspend(true)))
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasStateOneOf(sdk.WarehouseStateSuspended, sdk.WarehouseStateSuspending))
		require.ErrorContains(t, alter(sdk.NewAlterWarehouseRequest(id).WithSuspend(true)), "090064 (22000): Invalid state.")

		require.NoError(t, alter(sdk.NewAlterWarehouseRequest(id).WithResume(true)))
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasStateOneOf(sdk.WarehouseStateStarted, sdk.WarehouseStateResuming))
		require.ErrorContains(t, alter(sdk.NewAlterWarehouseRequest(id).WithResume(true)), "090063 (22000): Invalid state.")
		require.NoError(t, alter(sdk.NewAlterWarehouseRequest(id).WithResume(true).WithIfSuspended(true)))
	})

	t.Run("adaptive", func(t *testing.T) {
		id := warehousesAdaptiveHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())

		for _, req := range []*sdk.AlterWarehouseRequest{
			sdk.NewAlterWarehouseRequest(id).WithSuspend(true),
			sdk.NewAlterWarehouseRequest(id).WithResume(true),
			sdk.NewAlterWarehouseRequest(id).WithResume(true).WithIfSuspended(true),
		} {
			require.ErrorContains(t, testClient(t).Warehouses.Alter(testContext(t), req), "Invalid operation Command not supported on an Adaptive Warehouse.")
		}
		assertThatObject(t, objectassert.WarehouseAdaptive(t, id).
			HasState(sdk.WarehouseStateEnabled))
	})
}

func (c *warehousesIntTestsContext) alterAbortAllQueries(t *testing.T) {
	id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
	go testClient(t).ExecForTests(testContext(t), "CALL SYSTEM$WAIT(15);") //nolint:errcheck // the abort fails the query
	time.Sleep(3 * time.Second)
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasRunning(1).
		HasQueued(0))

	require.NoError(t, testClient(t).Warehouses.Alter(testContext(t), sdk.NewAlterWarehouseRequest(id).WithAbortAllQueries(true)))

	// Wait for the abort to be effective.
	time.Sleep(2 * time.Second)
	assertThatObject(t, objectassert.Warehouse(t, id).
		HasRunning(0).
		HasQueued(0))
}

func (c *warehousesIntTestsContext) showExperimental(t *testing.T) {
	prefix := testClientHelper().Ids.Alpha()
	newID := func() sdk.AccountObjectIdentifier {
		return testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)
	}
	warehouseTypes := map[sdk.AccountObjectIdentifier]sdk.WarehouseType{
		warehousesHelper(t).createBasic(t, newID()):            sdk.WarehouseTypeStandard,
		warehousesAdaptiveHelper(t).createBasic(t, newID()):    sdk.WarehouseTypeAdaptive,
		warehousesInteractiveHelper(t).createBasic(t, newID()): sdk.WarehouseTypeInteractive,
	}

	for id, warehouseType := range warehouseTypes {
		warehouse, err := testClient(t).Warehouses.ShowByIDExperimental(testContext(t), id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.WarehouseFromObject(t, warehouse).
			HasName(id.Name()).
			HasType(warehouseType))

		warehouse, err = testClient(t).Warehouses.ShowByIDExperimentalSafely(testContext(t), id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.WarehouseFromObject(t, warehouse).
			HasName(id.Name()).
			HasType(warehouseType))
	}
}

func (c *warehousesIntTestsContext) createInteractivePreservingSession(t *testing.T) {
	t.Run("a warehouse in use", func(t *testing.T) {
		previous := testClientHelper().Context.CurrentWarehouse(t)
		require.NotEmpty(t, previous, "expected a warehouse to already be selected in the session")

		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		warehousesInteractiveCreate(t).withSDK(t, sdk.NewCreateInteractiveWarehouseRequest(id))
		warehousesInteractiveHelper(t).dropSafelyOnCleanup(t, id)

		require.Equal(t, previous, testClientHelper().Context.CurrentWarehouse(t))
	})

	t.Run("no warehouse in use", func(t *testing.T) {
		// Dropping the warehouse in use leaves the session without one (see TestInt_DropCurrentWarehouseClearsCurrentWarehouse).
		// Its cleanup restores the warehouse of the session.
		dropped := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
		require.NoError(t, testClient(t).Warehouses.Drop(testContext(t), sdk.NewDropWarehouseRequest(dropped)))
		require.Empty(t, testClientHelper().Context.CurrentWarehouse(t))

		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		warehousesInteractiveCreate(t).withSDK(t, sdk.NewCreateInteractiveWarehouseRequest(id))
		warehousesInteractiveHelper(t).dropSafelyOnCleanup(t, id)

		require.Empty(t, testClientHelper().Context.CurrentWarehouse(t))
	})
}

func (c *warehousesIntTestsContext) alterInteractiveSize(t *testing.T) {
	id := warehousesInteractiveHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())

	require.NoError(t, testClient(t).Warehouses.AlterInteractiveWithSuspend(testContext(t), sdk.NewAlterInteractiveWarehouseRequest(id).
		WithSet(*sdk.NewWarehouseInteractiveSetRequest().
			WithWarehouseSize(sdk.WarehouseSizeSmall))))

	assertThatObject(t, objectassert.WarehouseInteractive(t, id).
		HasSize(sdk.WarehouseSizeSmall))
}

func (c *warehousesIntTestsContext) alterInteractiveTables(t *testing.T) {
	first := c.createTables(t)
	second := c.createTables(t)
	id := warehousesInteractiveHelper(t).create(t, sdk.NewCreateInteractiveWarehouseRequest(testClientHelper().Ids.RandomAccountObjectIdentifier()).
		WithTables(first))

	require.NoError(t, testClient(t).Warehouses.AlterInteractive(testContext(t), sdk.NewAlterInteractiveWarehouseRequest(id).WithAddTables(second)))
	assertThatObject(t, objectassert.WarehouseInteractive(t, id).
		HasTables(slices.Concat(first, second)...))

	require.NoError(t, testClient(t).Warehouses.AlterInteractive(testContext(t), sdk.NewAlterInteractiveWarehouseRequest(id).WithDropTables(first)))
	assertThatObject(t, objectassert.WarehouseInteractive(t, id).
		HasTables(second...))
}

// alterInteractiveType proves that Snowflake rejects a change of the type of an interactive warehouse.
func (c *warehousesIntTestsContext) alterInteractiveType(t *testing.T) {
	id := warehousesInteractiveHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())

	err := testClient(t).Warehouses.AlterWithSuspend(testContext(t), sdk.NewAlterWarehouseRequest(id).
		WithSet(*sdk.NewWarehouseSetRequest().WithWarehouseType(sdk.WarehouseTypeAdaptive)))
	require.ErrorContains(t, err, "invalid property 'WAREHOUSE_TYPE cannot be changed on interactive warehouses' for 'WAREHOUSE'")

	assertThatObject(t, objectassert.WarehouseInteractive(t, id).
		HasType(sdk.WarehouseTypeInteractive))
}

// alterInteractiveAutoSuspendZero proves that Snowflake rejects AUTO_SUSPEND 0 of an interactive warehouse on create and on alter.
func (c *warehousesIntTestsContext) alterInteractiveAutoSuspendZero(t *testing.T) {
	id := testClientHelper().Ids.RandomAccountObjectIdentifier()

	err := testClient(t).Warehouses.CreateInteractive(testContext(t), sdk.NewCreateInteractiveWarehouseRequest(id).WithAutoSuspend(0))
	require.ErrorContains(t, err, "AUTO_SUSPEND for interactive warehouses must be at least 3600 seconds.")

	warehousesInteractiveHelper(t).create(t, sdk.NewCreateInteractiveWarehouseRequest(id))

	err = testClient(t).Warehouses.AlterInteractive(testContext(t), sdk.NewAlterInteractiveWarehouseRequest(id).
		WithSet(*sdk.NewWarehouseInteractiveSetRequest().WithAutoSuspend(0)))
	require.ErrorContains(t, err, "AUTO_SUSPEND for interactive warehouses must be at least 3600 seconds.")

	assertThatObject(t, objectassert.WarehouseInteractive(t, id).
		HasAutoSuspend(3600))
}

func (c *warehousesIntTestsContext) alterWithRunningQuery(t *testing.T) {
	t.Run("suspend", func(t *testing.T) {
		id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
		c.startLongRunningQuery(t)

		require.NoError(t, testClient(t).Warehouses.Alter(testContext(t), sdk.NewAlterWarehouseRequest(id).WithSuspend(true)))

		// Snowflake suspends the warehouse although a query is running on it.
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasRunning(1).
			HasQueued(0))
		c.waitForState(t, id, sdk.WarehouseStateSuspended)
	})

	t.Run("resize", func(t *testing.T) {
		id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
		c.startLongRunningQuery(t)

		require.NoError(t, testClient(t).Warehouses.Alter(testContext(t), sdk.NewAlterWarehouseRequest(id).
			WithSet(*sdk.NewWarehouseSetRequest().WithWarehouseSize(sdk.WarehouseSizeMedium))))

		// Snowflake resizes the warehouse although a query is running on it.
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasStateOneOf(sdk.WarehouseStateResizing, sdk.WarehouseStateStarted).
			HasSize(sdk.WarehouseSizeMedium).
			HasRunning(1).
			HasQueued(0))
	})
}

func (c *warehousesIntTestsContext) suspendIfStarted(t *testing.T) {
	t.Run("a started warehouse is suspended and the returned function resumes it", func(t *testing.T) {
		id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
		c.waitForState(t, id, sdk.WarehouseStateStarted)

		resume, err := testClient(t).Warehouses.SuspendIfStarted(testContext(t), id)
		require.NoError(t, err)
		require.NotNil(t, resume)
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasState(sdk.WarehouseStateSuspended))

		require.NoError(t, resume(testContext(t)))
		c.waitForState(t, id, sdk.WarehouseStateStarted, sdk.WarehouseStateResuming)
	})

	t.Run("a suspended warehouse is left alone", func(t *testing.T) {
		id := warehousesHelper(t).createBasic(t, testClientHelper().Ids.RandomAccountObjectIdentifier())
		require.NoError(t, testClient(t).Warehouses.Alter(testContext(t), sdk.NewAlterWarehouseRequest(id).WithSuspend(true)))
		c.waitForState(t, id, sdk.WarehouseStateSuspended)

		resume, err := testClient(t).Warehouses.SuspendIfStarted(testContext(t), id)
		require.NoError(t, err)

		require.NoError(t, resume(testContext(t)))
		assertThatObject(t, objectassert.Warehouse(t, id).
			HasState(sdk.WarehouseStateSuspended))
	})
}

func (c *warehousesIntTestsContext) showLikeStartsWithLimit(t *testing.T) {
	creators := map[sdk.WarehouseType]func(*testing.T, sdk.AccountObjectIdentifier) sdk.AccountObjectIdentifier{
		sdk.WarehouseTypeStandard:    warehousesHelper(t).createBasic,
		sdk.WarehouseTypeAdaptive:    warehousesAdaptiveHelper(t).createBasic,
		sdk.WarehouseTypeInteractive: warehousesInteractiveHelper(t).createBasic,
	}

	for warehouseType, create := range creators {
		prefix := testClientHelper().Ids.Alpha()
		create(t, testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix))
		second := create(t, testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix))

		// Both warehouses start with the prefix and LIMIT 1 allows one row, so LIKE has to pick the second one.
		warehouses, err := testClient(t).Warehouses.Show(testContext(t), sdk.NewShowWarehouseRequest().
			WithLike(sdk.Like{Pattern: sdk.String(second.Name())}).
			WithStartsWith(prefix).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, warehouses, 1)
		assertThatObject(t, objectassert.WarehouseFromObject(t, &warehouses[0]).
			HasName(second.Name()).
			HasType(warehouseType))
	}
}
