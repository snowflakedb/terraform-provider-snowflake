package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type FeaturePolicyClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewFeaturePolicyClient(context *TestClientContext, idsGenerator *IdsGenerator) *FeaturePolicyClient {
	return &FeaturePolicyClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *FeaturePolicyClient) client() sdk.FeaturePolicies {
	return c.context.client.FeaturePolicies
}

func (c *FeaturePolicyClient) Create(t *testing.T) (sdk.SchemaObjectIdentifier, func()) {
	t.Helper()
	id := c.ids.RandomSchemaObjectIdentifier()
	request := sdk.NewCreateFeaturePolicyRequest(id).
		WithBlockedObjectTypesForCreation([]sdk.FeaturePolicyObjectTypeListItem{{Value: sdk.FeaturePolicyObjectTypeTasks}})
	policy, cleanup := c.CreateWithRequest(t, request)
	return policy.ID(), cleanup
}

func (c *FeaturePolicyClient) CreateWithRequest(t *testing.T, request *sdk.CreateFeaturePolicyRequest) (*sdk.FeaturePolicy, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	policy, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return policy, c.DropFunc(t, id)
}

func (c *FeaturePolicyClient) Alter(t *testing.T, request *sdk.AlterFeaturePolicyRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *FeaturePolicyClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.FeaturePolicy, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *FeaturePolicyClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.FeaturePolicyDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *FeaturePolicyClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropFeaturePolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
