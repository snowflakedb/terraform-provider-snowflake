package helpers

import (
	"context"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type WarehouseClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewWarehouseClient(context *TestClientContext, idsGenerator *IdsGenerator) *WarehouseClient {
	return &WarehouseClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *WarehouseClient) client() sdk.Warehouses {
	return c.context.client.Warehouses
}

func (c *WarehouseClient) UseWarehouse(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()
	err := c.context.client.Sessions.UseWarehouse(ctx, sdk.NewUseWarehouseSessionRequest(id))
	require.NoError(t, err)
	return func() {
		err = c.context.client.Sessions.UseWarehouse(ctx, sdk.NewUseWarehouseSessionRequest(c.ids.WarehouseId()))
		require.NoError(t, err)
	}
}

// CreateWithRequest creates a warehouse from request and returns it with its cleanup.
func (c *WarehouseClient) CreateWithRequest(t *testing.T, request *sdk.CreateWarehouseRequest) (*sdk.Warehouse, func()) {
	t.Helper()
	return c.CreateWarehouseWithRequest(t, request)
}

// DropFunc drops the warehouse if it exists.
func (c *WarehouseClient) DropFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	return c.DropWarehouseFunc(t, id)
}

// Create creates a warehouse with the basic request and returns it with its cleanup.
func (c *WarehouseClient) Create(t *testing.T) (*sdk.Warehouse, func()) {
	t.Helper()
	return c.CreateWarehouse(t)
}

func (c *WarehouseClient) CreateWarehouse(t *testing.T) (*sdk.Warehouse, func()) {
	t.Helper()
	return c.CreateWarehouseWithRequest(t, sdk.NewCreateWarehouseRequest(c.ids.RandomAccountObjectIdentifier()))
}

// CreateTestWarehouseIfNotExists should be used to create the main warehouse used throughout the acceptance tests.
// It's created only if it does not exist already.
func (c *WarehouseClient) CreateTestWarehouseIfNotExists(t *testing.T) (*sdk.Warehouse, func()) {
	t.Helper()
	return c.CreateWarehouseWithRequest(t, sdk.NewCreateWarehouseRequest(c.ids.WarehouseId()).WithIfNotExists(true))
}

func (c *WarehouseClient) CreateWarehouseWithRequest(t *testing.T, request *sdk.CreateWarehouseRequest) (*sdk.Warehouse, func()) {
	t.Helper()
	ctx := context.Background()

	id := request.ID()
	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	warehouse, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return warehouse, c.DropWarehouseFunc(t, id)
}

func (c *WarehouseClient) DropWarehouseFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropWarehouseRequest(id).WithIfExists(true))
		require.NoError(t, err)
		err = c.context.client.Sessions.UseWarehouse(ctx, sdk.NewUseWarehouseSessionRequest(c.ids.WarehouseId()))
		require.NoError(t, err)
	}
}

func (c *WarehouseClient) UpdateMaxConcurrencyLevel(t *testing.T, id sdk.AccountObjectIdentifier, level int) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{MaxConcurrencyLevel: sdk.Int(level)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateWarehouseSize(t *testing.T, id sdk.AccountObjectIdentifier, newSize sdk.WarehouseSize) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{WarehouseSize: sdk.Pointer(newSize)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateWarehouseType(t *testing.T, id sdk.AccountObjectIdentifier, newType sdk.WarehouseType) {
	t.Helper()

	ctx := context.Background()

	err := c.client().AlterWithSuspend(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{WarehouseType: sdk.Pointer(newType)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateResourceConstraint(t *testing.T, id sdk.AccountObjectIdentifier, newResourceConstraint sdk.WarehouseResourceConstraint) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{ResourceConstraint: sdk.Pointer(newResourceConstraint)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateGeneration(t *testing.T, id sdk.AccountObjectIdentifier, newGeneration sdk.WarehouseGeneration) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{Generation: sdk.Pointer(newGeneration)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateWarehouseTypeAndResourceConstraint(t *testing.T, id sdk.AccountObjectIdentifier, newType sdk.WarehouseType, newResourceConstraint sdk.WarehouseResourceConstraint) {
	t.Helper()

	ctx := context.Background()

	err := c.client().AlterWithSuspend(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{WarehouseType: sdk.Pointer(newType), ResourceConstraint: sdk.Pointer(newResourceConstraint)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateWarehouseTypeAndGeneration(t *testing.T, id sdk.AccountObjectIdentifier, newType sdk.WarehouseType, newGeneration sdk.WarehouseGeneration) {
	t.Helper()

	ctx := context.Background()

	err := c.client().AlterWithSuspend(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{WarehouseType: sdk.Pointer(newType), Generation: sdk.Pointer(newGeneration)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateStatementTimeoutInSeconds(t *testing.T, id sdk.AccountObjectIdentifier, newValue int) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{StatementTimeoutInSeconds: sdk.Int(newValue)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UnsetStatementTimeoutInSeconds(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithUnset(sdk.WarehouseUnsetRequest{StatementTimeoutInSeconds: sdk.Bool(true)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateAutoResume(t *testing.T, id sdk.AccountObjectIdentifier, newAutoResume bool) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{AutoResume: sdk.Pointer(newAutoResume)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) UpdateAutoSuspend(t *testing.T, id sdk.AccountObjectIdentifier, newAutoSuspend int) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(sdk.WarehouseSetRequest{AutoSuspend: sdk.Int(newAutoSuspend)}))
	require.NoError(t, err)
}

func (c *WarehouseClient) Suspend(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSuspend(true))
	require.NoError(t, err)
}

// WaitForState waits until SHOW reports the warehouse in the state.
func (c *WarehouseClient) WaitForState(t *testing.T, id sdk.AccountObjectIdentifier, state sdk.WarehouseState) {
	t.Helper()
	ctx := context.Background()

	require.Eventually(t, func() bool {
		warehouse, err := c.client().ShowByID(ctx, id)
		return err == nil && warehouse.State == state
	}, 10*time.Second, time.Second)
}

func (c *WarehouseClient) Show(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.Warehouse, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().ShowByID(ctx, id)
}

func (c *WarehouseClient) ShowByIDAdaptive(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.WarehouseAdaptive, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().ShowByIDAdaptive(ctx, id)
}

func (c *WarehouseClient) ShowByIDInteractive(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.WarehouseInteractive, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().ShowByIDInteractive(ctx, id)
}

func (c *WarehouseClient) Describe(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.WarehouseDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().Describe(ctx, id)
}

func (c *WarehouseClient) CreateAdaptive(t *testing.T) (*sdk.Warehouse, func()) {
	t.Helper()
	return c.CreateAdaptiveWithRequest(t, sdk.NewCreateAdaptiveWarehouseRequest(c.ids.RandomAccountObjectIdentifier()))
}

func (c *WarehouseClient) CreateAdaptiveWithRequest(t *testing.T, request *sdk.CreateAdaptiveWarehouseRequest) (*sdk.Warehouse, func()) {
	t.Helper()
	ctx := context.Background()

	id := request.ID()
	err := c.client().CreateAdaptive(ctx, request)
	require.NoError(t, err)

	warehouse, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return warehouse, c.DropWarehouseFunc(t, id)
}

func (c *WarehouseClient) CreateInteractive(t *testing.T) (*sdk.Warehouse, func()) {
	t.Helper()
	return c.CreateInteractiveWithRequest(t, sdk.NewCreateInteractiveWarehouseRequest(c.ids.RandomAccountObjectIdentifier()))
}

func (c *WarehouseClient) CreateInteractiveWithRequest(t *testing.T, request *sdk.CreateInteractiveWarehouseRequest) (*sdk.Warehouse, func()) {
	t.Helper()
	ctx := context.Background()

	id := request.ID()
	// CREATE INTERACTIVE WAREHOUSE switches the session onto the new warehouse. Preserve the previous
	// warehouse so a later drop does not leave this shared test client with no current warehouse.
	err := c.client().CreateInteractivePreservingSession(ctx, request)
	require.NoError(t, err)

	warehouse, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return warehouse, c.DropWarehouseFunc(t, id)
}

func (c *WarehouseClient) UpdateResourceMonitor(t *testing.T, id sdk.AccountObjectIdentifier, resourceMonitorId sdk.AccountObjectIdentifier) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSet(*sdk.NewWarehouseSetRequest().WithResourceMonitor(resourceMonitorId)))
	require.NoError(t, err)
}

func (c *WarehouseClient) UnsetResourceMonitor(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()

	ctx := context.Background()

	err := c.client().Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithUnset(*sdk.NewWarehouseUnsetRequest().WithResourceMonitor(true)))
	require.NoError(t, err)
}
