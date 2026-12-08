package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type DbtProjectClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewDbtProjectClient(context *TestClientContext, idsGenerator *IdsGenerator) *DbtProjectClient {
	return &DbtProjectClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *DbtProjectClient) client() sdk.DbtProjects {
	return c.context.client.DbtProjects
}

func (c *DbtProjectClient) CreateWithRequest(t *testing.T, request *sdk.CreateDbtProjectRequest) (*sdk.DbtProject, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	project, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return project, c.DropFunc(t, id)
}

func (c *DbtProjectClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DbtProject, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *DbtProjectClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropDbtProjectRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

func (c *DbtProjectClient) Alter(t *testing.T, request *sdk.AlterDbtProjectRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *DbtProjectClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DbtProjectDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *DbtProjectClient) Execute(t *testing.T, request *sdk.ExecuteDbtProjectRequest) []sdk.DbtProjectExecution {
	t.Helper()
	executions, err := c.client().Execute(context.Background(), request)
	require.NoError(t, err)
	return executions
}

func (c *DbtProjectClient) Deploy(t *testing.T, request *sdk.AlterDeployDbtProjectRequest) {
	t.Helper()
	err := c.client().AlterDeploy(context.Background(), request)
	require.NoError(t, err)
}
