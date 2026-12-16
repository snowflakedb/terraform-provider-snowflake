package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func PackageSpecs(specs ...string) []sdk.StringListItemWrapper {
	return collections.Map(specs, func(spec string) sdk.StringListItemWrapper {
		return sdk.StringListItemWrapper{Value: spec}
	})
}

type PackagesPolicyClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewPackagesPolicyClient(context *TestClientContext, idsGenerator *IdsGenerator) *PackagesPolicyClient {
	return &PackagesPolicyClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *PackagesPolicyClient) client() sdk.PackagesPolicies {
	return c.context.client.PackagesPolicies
}

func (c *PackagesPolicyClient) Create(t *testing.T) (sdk.SchemaObjectIdentifier, func()) {
	t.Helper()
	id := c.ids.RandomSchemaObjectIdentifier()
	policy, cleanup := c.CreateWithRequest(t, sdk.NewCreatePackagesPolicyRequest(id))
	return policy.ID(), cleanup
}

func (c *PackagesPolicyClient) CreateWithRequest(t *testing.T, request *sdk.CreatePackagesPolicyRequest) (*sdk.PackagesPolicy, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	policy, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return policy, c.DropFunc(t, id)
}

func (c *PackagesPolicyClient) Alter(t *testing.T, request *sdk.AlterPackagesPolicyRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *PackagesPolicyClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.PackagesPolicy, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *PackagesPolicyClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.PackagesPolicyDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *PackagesPolicyClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropPackagesPolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
