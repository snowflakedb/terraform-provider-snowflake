package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type DataMovementPolicyClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewDataMovementPolicyClient(context *TestClientContext, idsGenerator *IdsGenerator) *DataMovementPolicyClient {
	return &DataMovementPolicyClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *DataMovementPolicyClient) client() sdk.DataMovementPolicies {
	return c.context.client.DataMovementPolicies
}

func (c *DataMovementPolicyClient) Create(t *testing.T) (*sdk.DataMovementPolicy, func()) {
	t.Helper()
	return c.CreateWithRequest(t, sdk.NewCreateDataMovementPolicyRequest(c.ids.RandomSchemaObjectIdentifier()))
}

func (c *DataMovementPolicyClient) CreateWithRequest(t *testing.T, request *sdk.CreateDataMovementPolicyRequest) (*sdk.DataMovementPolicy, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	policy, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return policy, c.DropFunc(t, id)
}

func (c *DataMovementPolicyClient) Alter(t *testing.T, request *sdk.AlterDataMovementPolicyRequest) error {
	t.Helper()
	return c.client().Alter(context.Background(), request)
}

func (c *DataMovementPolicyClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DataMovementPolicy, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *DataMovementPolicyClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DataMovementPolicyDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *DataMovementPolicyClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropDataMovementPolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

// CreateRuleInSchema creates a data movement rule for a policy. A policy accepts at most one rule of each type in each list.
// Snowflake upper-cases every part of a rule name in ENFORCE_RULES and ALERT_RULES, even a quoted one, so a policy can
// reference only a rule whose database, schema, and name are upper case. The test database name has lower-case letters,
// so the schema has to come from a database created for the test.
// The "rule names:" tests in TestInt_DataMovementPolicies prove the limitation.
// A rule referenced by a policy can't be dropped, so the policy has to be dropped before the rule cleanup runs.
func (c *DataMovementPolicyClient) CreateRuleInSchema(t *testing.T, ruleType sdk.DataMovementRuleType, schemaId sdk.DatabaseObjectIdentifier) (sdk.SchemaObjectIdentifier, func()) {
	t.Helper()

	rule, cleanup := NewDataMovementRuleClient(c.context, c.ids).CreateWithRequest(t, sdk.NewCreateDataMovementRuleRequest(c.ids.RandomSchemaObjectIdentifierInSchema(schemaId), ruleType, dataMovementRuleMaxRows))
	return rule.ID(), cleanup
}
