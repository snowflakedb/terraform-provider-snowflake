package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type DcmProjectClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewDcmProjectClient(context *TestClientContext, idsGenerator *IdsGenerator) *DcmProjectClient {
	return &DcmProjectClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *DcmProjectClient) client() sdk.DcmProjects {
	return c.context.client.DcmProjects
}

func (c *DcmProjectClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DcmProject, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *DcmProjectClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropDcmProjectRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

func (c *DcmProjectClient) Alter(t *testing.T, request *sdk.AlterDcmProjectRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *DcmProjectClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DcmProjectDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}
