package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

const MaintenancePolicySchedule = "USING CRON 0 2 * * SAT UTC"

type MaintenancePolicyClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewMaintenancePolicyClient(context *TestClientContext, idsGenerator *IdsGenerator) *MaintenancePolicyClient {
	return &MaintenancePolicyClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *MaintenancePolicyClient) client() sdk.MaintenancePolicies {
	return c.context.client.MaintenancePolicies
}

func (c *MaintenancePolicyClient) Create(t *testing.T) (*sdk.MaintenancePolicy, func()) {
	t.Helper()
	return c.CreateWithRequest(t, sdk.NewCreateMaintenancePolicyRequest(c.ids.RandomSchemaObjectIdentifier(), MaintenancePolicySchedule))
}

func (c *MaintenancePolicyClient) CreateWithRequest(t *testing.T, request *sdk.CreateMaintenancePolicyRequest) (*sdk.MaintenancePolicy, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	policy, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return policy, c.DropFunc(t, id)
}

func (c *MaintenancePolicyClient) Alter(t *testing.T, request *sdk.AlterMaintenancePolicyRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *MaintenancePolicyClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.MaintenancePolicy, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *MaintenancePolicyClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.MaintenancePolicyDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *MaintenancePolicyClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropMaintenancePolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

// ShowOnAccount returns the policies attached to the account.
func (c *MaintenancePolicyClient) ShowOnAccount(t *testing.T) ([]sdk.MaintenancePolicy, error) {
	t.Helper()
	return c.client().Show(context.Background(), sdk.NewShowMaintenancePolicyRequest().WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}))
}
