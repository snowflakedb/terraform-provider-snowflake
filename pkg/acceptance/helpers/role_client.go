package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type RoleClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewRoleClient(context *TestClientContext, idsGenerator *IdsGenerator) *RoleClient {
	return &RoleClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *RoleClient) client() sdk.Roles {
	return c.context.client.Roles
}

func (c *RoleClient) UseRole(t *testing.T, roleId sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	currentRole, err := c.context.client.ContextFunctions.CurrentRole(ctx)
	require.NoError(t, err)

	err = c.context.client.Sessions.UseRole(ctx, sdk.NewUseRoleSessionRequest(roleId))
	require.NoError(t, err)

	return func() {
		err = c.context.client.Sessions.UseRole(ctx, sdk.NewUseRoleSessionRequest(currentRole.Value))
		require.NoError(t, err)
	}
}

func (c *RoleClient) CreateRole(t *testing.T) (*sdk.Role, func()) {
	t.Helper()
	return c.CreateRoleWithRequest(t, sdk.NewCreateRoleRequest(c.ids.RandomAccountObjectIdentifier()))
}

func (c *RoleClient) CreateRoleWithIdentifier(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.Role, func()) {
	t.Helper()
	return c.CreateRoleWithRequest(t, sdk.NewCreateRoleRequest(id))
}

func (c *RoleClient) CreateRoleGrantedToCurrentUser(t *testing.T) (*sdk.Role, func()) {
	t.Helper()
	ctx := context.Background()

	role, roleCleanup := c.CreateRole(t)

	currentUser, err := c.context.client.ContextFunctions.CurrentUser(ctx)
	require.NoError(t, err)

	c.GrantRoleToUser(t, role.ID(), currentUser.Value)
	return role, roleCleanup
}

func (c *RoleClient) CreateRoleGrantedToCurrentRole(t *testing.T) (*sdk.Role, func()) {
	t.Helper()
	return c.CreateRoleWithIdentifierGrantedToCurrentRole(t, c.ids.RandomAccountObjectIdentifier())
}

func (c *RoleClient) CreateRoleWithIdentifierGrantedToCurrentRole(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.Role, func()) {
	t.Helper()
	ctx := context.Background()

	role, roleCleanup := c.CreateRoleWithIdentifier(t, id)

	currentRole, err := c.context.client.ContextFunctions.CurrentRole(ctx)
	require.NoError(t, err)

	c.GrantRoleToRole(t, role.ID(), currentRole.Value)
	return role, roleCleanup
}

func (c *RoleClient) CreateRoleWithRequest(t *testing.T, req *sdk.CreateRoleRequest) (*sdk.Role, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, req)
	require.NoError(t, err)
	role, err := c.client().ShowByID(ctx, req.GetName())
	require.NoError(t, err)
	return role, c.DropRoleFunc(t, req.GetName())
}

func (c *RoleClient) DropRoleFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropRoleRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

func (c *RoleClient) GrantRoleToUser(t *testing.T, id sdk.AccountObjectIdentifier, userId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Grant(ctx, sdk.NewGrantRoleRequest(id, *sdk.NewGrantRoleToRequest().WithUser(userId)))
	require.NoError(t, err)
}

func (c *RoleClient) GrantRoleToRole(t *testing.T, id sdk.AccountObjectIdentifier, roleId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Grant(ctx, sdk.NewGrantRoleRequest(id, *sdk.NewGrantRoleToRequest().WithRole(roleId)))
	require.NoError(t, err)
}

func (c *RoleClient) GrantRoleToRoleWithGrantOption(t *testing.T, id sdk.AccountObjectIdentifier, parentId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Grant(ctx, sdk.NewGrantRoleRequest(id, *sdk.NewGrantRoleToRequest().WithRole(parentId)).WithWithGrantOption(true))
	require.NoError(t, err)
}

func (c *RoleClient) RevokeGrantOptionForRoleFromRole(t *testing.T, id sdk.AccountObjectIdentifier, parentId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Revoke(ctx, sdk.NewRevokeRoleRequest(id, *sdk.NewRevokeRoleFromRequest().WithRole(parentId)).WithGrantOptionFor(true))
	require.NoError(t, err)
}

// GrantRoleToRoleAsRole grants the role while using asRoleId as the only active role.
// With secondary roles active, a more privileged secondary role (e.g. ACCOUNTADMIN) could become the grantor,
// and the grant would not depend on a grant option held by asRoleId.
// The session's primary role and secondary roles (ALL or NONE; the SDK has no explicit role list) are restored afterwards,
// also when a failed require stops the test.
func (c *RoleClient) GrantRoleToRoleAsRole(t *testing.T, id sdk.AccountObjectIdentifier, roleId sdk.AccountObjectIdentifier, asRoleId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	secondaryRoles, err := c.context.client.ContextFunctions.CurrentSecondaryRoles(ctx)
	require.NoError(t, err)
	restoreRole := c.UseRole(t, asRoleId)
	defer func() {
		restoreRole()
		if secondaryRoles.Value == sdk.SecondaryRoleOptionAll {
			require.NoError(t, c.context.client.Sessions.UseSecondaryRoles(ctx, sdk.NewUseSecondaryRolesSessionRequest(sdk.SecondaryRoleOptionAll)))
		}
	}()

	require.NoError(t, c.context.client.Sessions.UseSecondaryRoles(ctx, sdk.NewUseSecondaryRolesSessionRequest(sdk.SecondaryRoleOptionNone)))
	require.NoError(t, c.client().Grant(ctx, sdk.NewGrantRoleRequest(id, *sdk.NewGrantRoleToRequest().WithRole(roleId))))
}

func (c *RoleClient) RevokeRoleFromRole(t *testing.T, id sdk.AccountObjectIdentifier, roleId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Revoke(ctx, sdk.NewRevokeRoleRequest(id, *sdk.NewRevokeRoleFromRequest().WithRole(roleId)))
	require.NoError(t, err)
}

func (c *RoleClient) RevokeGrantOptionForApplicationRoleFromRole(t *testing.T, applicationRoleId sdk.DatabaseObjectIdentifier, parentId sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	req := sdk.NewRevokeApplicationRoleRequest(applicationRoleId).
		WithFrom(*sdk.NewKindOfRoleRequest().WithRoleName(parentId)).
		WithGrantOptionFor(true)
	err := c.context.client.ApplicationRoles.Revoke(ctx, req)
	require.NoError(t, err)
}

func (c *RoleClient) Alter(t *testing.T, req *sdk.AlterRoleRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Alter(ctx, req)
	require.NoError(t, err)
}

func (c *RoleClient) Show(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.Role, error) {
	t.Helper()
	ctx := context.Background()
	return c.client().ShowByID(ctx, id)
}
