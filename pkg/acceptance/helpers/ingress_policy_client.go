package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// Ingress policy definitions (the YAML body of AS $$<body>$$) shared by the tests.
// They are already in the normalized form (sdk.NormalizePolicyYamlDefinition), which is what DESCRIBE returns through the SDK.
const (
	// IngressPolicyAllowCorporateDefinition allows the requests from one CIDR range.
	IngressPolicyAllowCorporateDefinition = `actions:
- type: allow request
  when_any:
  - name: from_corp
conditions:
- expression: $CLIENT_IP IN ('203.0.113.0/24')
  name: from_corp
`
	// IngressPolicyAllowOfficeDefinition allows the requests from another CIDR range.
	IngressPolicyAllowOfficeDefinition = `actions:
- type: allow request
  when_any:
  - name: from_office
conditions:
- expression: $CLIENT_IP IN ('198.51.100.0/24')
  name: from_office
`
)

type IngressPolicyClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewIngressPolicyClient(context *TestClientContext, idsGenerator *IdsGenerator) *IngressPolicyClient {
	return &IngressPolicyClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *IngressPolicyClient) client() sdk.IngressPolicies {
	return c.context.client.IngressPolicies
}

func (c *IngressPolicyClient) Create(t *testing.T) (sdk.SchemaObjectIdentifier, func()) {
	t.Helper()
	id := c.ids.RandomSchemaObjectIdentifier()
	request := sdk.NewCreateIngressPolicyRequest(id, IngressPolicyAllowCorporateDefinition)
	policy, cleanup := c.CreateWithRequest(t, request)
	return policy.ID(), cleanup
}

func (c *IngressPolicyClient) CreateWithRequest(t *testing.T, request *sdk.CreateIngressPolicyRequest) (*sdk.IngressPolicy, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	policy, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return policy, c.DropFunc(t, id)
}

func (c *IngressPolicyClient) Alter(t *testing.T, request *sdk.AlterIngressPolicyRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *IngressPolicyClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.IngressPolicy, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *IngressPolicyClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.IngressPolicyDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *IngressPolicyClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropIngressPolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
