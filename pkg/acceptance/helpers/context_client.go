package helpers

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type ContextClient struct {
	context *TestClientContext
}

func NewContextClient(context *TestClientContext) *ContextClient {
	return &ContextClient{
		context: context,
	}
}

func (c *ContextClient) client() sdk.ContextFunctions {
	return c.context.client.ContextFunctions
}

func (c *ContextClient) CurrentAccount(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	currentAccount, err := c.client().CurrentAccount(ctx)
	require.NoError(t, err)

	return currentAccount.Value
}

func (c *ContextClient) CurrentAccountId(t *testing.T) sdk.AccountIdentifier {
	t.Helper()
	ctx := context.Background()

	currentSessionDetails, err := c.client().CurrentSessionDetails(ctx)
	require.NoError(t, err)

	return sdk.NewAccountIdentifier(currentSessionDetails.OrganizationName, currentSessionDetails.AccountName)
}

func (c *ContextClient) CurrentAccountName(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	currentAccount, err := c.client().CurrentAccountName(ctx)
	require.NoError(t, err)

	return currentAccount.Value
}

func (c *ContextClient) CurrentRole(t *testing.T) sdk.AccountObjectIdentifier {
	t.Helper()
	ctx := context.Background()

	currentRole, err := c.client().CurrentRole(ctx)
	require.NoError(t, err)

	return currentRole.Value
}

func (c *ContextClient) CurrentRegion(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	currentRegion, err := c.client().CurrentRegion(ctx)
	require.NoError(t, err)

	return currentRegion.Value
}

// CurrentRegionWithGroup returns the current region prefixed with its region group, PUBLIC when Snowflake omits it.
func (c *ContextClient) CurrentRegionWithGroup(t *testing.T) string {
	t.Helper()

	region := c.CurrentRegion(t)
	if !strings.Contains(region, ".") {
		region = "PUBLIC." + region
	}
	return region
}

// CurrentWarehouse is the name of the warehouse the session uses, empty when it uses none.
func (c *ContextClient) CurrentWarehouse(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	currentWarehouse, err := c.client().CurrentWarehouse(ctx)
	require.NoError(t, err)

	return currentWarehouse.Value
}

func (c *ContextClient) CurrentUser(t *testing.T) sdk.AccountObjectIdentifier {
	t.Helper()
	ctx := context.Background()

	currentUser, err := c.client().CurrentUser(ctx)
	require.NoError(t, err)

	return currentUser.Value
}

func (c *ContextClient) CurrentAccountIdentifier(t *testing.T) sdk.AccountIdentifier {
	t.Helper()

	details, err := c.client().CurrentSessionDetails(context.Background())
	require.NoError(t, err)

	return sdk.NewAccountIdentifier(details.OrganizationName, details.AccountName)
}

func (c *ContextClient) CurrentOrganizationName(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	organizationName, err := c.client().CurrentOrganizationName(ctx)
	require.NoError(t, err)

	return organizationName.Value
}

func (c *ContextClient) IsRoleInSession(t *testing.T, id sdk.AccountObjectIdentifier) bool {
	t.Helper()
	ctx := context.Background()

	isInSession, err := c.client().IsRoleInSession(ctx, sdk.NewIsRoleInSessionRequest(*sdk.NewIsRoleInSessionArgumentsRequest(id)))
	require.NoError(t, err)

	return isInSession.Value
}

// ACSURL returns Snowflake Assertion Consumer Service URL.
func (c *ContextClient) ACSURL(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("%s/fed/login", c.AccountURL(t))
}

// IssuerURL returns a URL containing the EntityID / Issuer for the Snowflake service provider.
func (c *ContextClient) IssuerURL(t *testing.T) string {
	t.Helper()
	return c.AccountURL(t)
}

// AccountURL returns the account locator URL:
// https://<locator>.snowflakecomputing.com (lowercase).
func (c *ContextClient) AccountURL(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	host, err := c.client().CurrentHost(ctx)
	require.NoError(t, err)

	return host.Value
}

func (c *ContextClient) LastQueryId(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	id, err := c.client().LastQueryId(ctx)
	require.NoError(t, err)

	return id.Value
}

func (c *ContextClient) DefaultConsumptionBillingEntity(t *testing.T) sdk.AccountObjectIdentifier {
	t.Helper()
	orgName, err := c.context.client.ContextFunctions.CurrentOrganizationName(context.Background())
	require.NoError(t, err)
	return sdk.NewAccountObjectIdentifier(fmt.Sprintf("%s_DefaultBE", orgName.Value))
}
