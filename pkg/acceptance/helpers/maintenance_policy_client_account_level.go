//go:build account_level_tests

package helpers

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// AttachToAccount runs ALTER ACCOUNT SET MAINTENANCE POLICY ... FOR ALL APPLICATIONS and returns the function that unsets it.
// An account can have only one maintenance policy attached, so the call fails when another one is already there.
func (c *MaintenancePolicyClient) AttachToAccount(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	_, err := c.context.client.ExecForTests(ctx, fmt.Sprintf("ALTER ACCOUNT SET MAINTENANCE POLICY %s FOR ALL APPLICATIONS", id.FullyQualifiedName()))
	require.NoError(t, err)

	return func() {
		_, err := c.context.client.ExecForTests(ctx, "ALTER ACCOUNT UNSET MAINTENANCE POLICY FOR ALL APPLICATIONS")
		require.NoError(t, err)
	}
}

// AttachToApplication runs ALTER APPLICATION ... SET MAINTENANCE POLICY and returns the function that unsets it.
func (c *MaintenancePolicyClient) AttachToApplication(t *testing.T, applicationId sdk.AccountObjectIdentifier, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	_, err := c.context.client.ExecForTests(ctx, fmt.Sprintf("ALTER APPLICATION %s SET MAINTENANCE POLICY %s", applicationId.FullyQualifiedName(), id.FullyQualifiedName()))
	require.NoError(t, err)

	return func() {
		_, err := c.context.client.ExecForTests(ctx, fmt.Sprintf("ALTER APPLICATION IF EXISTS %s UNSET MAINTENANCE POLICY", applicationId.FullyQualifiedName()))
		require.NoError(t, err)
	}
}
