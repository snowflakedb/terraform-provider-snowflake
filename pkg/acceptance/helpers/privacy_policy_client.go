package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

const privacyPolicyBody = "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"

type PrivacyPolicyClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewPrivacyPolicyClient(context *TestClientContext, idsGenerator *IdsGenerator) *PrivacyPolicyClient {
	return &PrivacyPolicyClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *PrivacyPolicyClient) client() sdk.PrivacyPolicies {
	return c.context.client.PrivacyPolicies
}

func (c *PrivacyPolicyClient) Create(t *testing.T) (sdk.SchemaObjectIdentifier, func()) {
	t.Helper()
	id := c.ids.RandomSchemaObjectIdentifier()
	policy, cleanup := c.CreateWithRequest(t, sdk.NewCreatePrivacyPolicyRequest(id, privacyPolicyBody))
	return policy.ID(), cleanup
}

func (c *PrivacyPolicyClient) CreateWithRequest(t *testing.T, request *sdk.CreatePrivacyPolicyRequest) (*sdk.PrivacyPolicy, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	policy, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return policy, c.DropFunc(t, id)
}

func (c *PrivacyPolicyClient) Alter(t *testing.T, request *sdk.AlterPrivacyPolicyRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *PrivacyPolicyClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.PrivacyPolicy, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *PrivacyPolicyClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.PrivacyPolicyDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *PrivacyPolicyClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropPrivacyPolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
