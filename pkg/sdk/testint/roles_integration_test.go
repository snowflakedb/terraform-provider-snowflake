//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_Roles(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)
	tag2, tagCleanup2 := testClientHelper().Tag.CreateTag(t)
	t.Cleanup(tagCleanup2)

	t.Run("create no options", func(t *testing.T) {
		roleID := testClientHelper().Ids.RandomAccountObjectIdentifier()
		err := client.Roles.Create(ctx, sdk.NewCreateRoleRequest(roleID))
		require.NoError(t, err)
		t.Cleanup(func() {
			err := client.Roles.Drop(ctx, sdk.NewDropRoleRequest(roleID))
			require.NoError(t, err)
		})

		role, err := client.Roles.ShowByID(ctx, roleID)
		require.NoError(t, err)

		assert.Equal(t, roleID.Name(), role.Name)
		assert.Equal(t, false, role.IsFromOrganizationUserGroup)
	})

	t.Run("create if not exists", func(t *testing.T) {
		roleID := testClientHelper().Ids.RandomAccountObjectIdentifier()
		err := client.Roles.Create(ctx, sdk.NewCreateRoleRequest(roleID).WithIfNotExists(true))
		require.NoError(t, err)
		t.Cleanup(func() {
			err := client.Roles.Drop(ctx, sdk.NewDropRoleRequest(roleID))
			require.NoError(t, err)
		})

		role, err := client.Roles.ShowByID(ctx, roleID)
		require.NoError(t, err)
		assert.Equal(t, roleID.Name(), role.Name)
	})

	t.Run("create complete", func(t *testing.T) {
		roleID := testClientHelper().Ids.RandomAccountObjectIdentifier()
		comment := random.Comment()
		createReq := sdk.NewCreateRoleRequest(roleID).
			WithOrReplace(true).
			WithTag([]sdk.TagAssociation{
				{
					Name:  tag.ID(),
					Value: "v1",
				},
				{
					Name:  tag2.ID(),
					Value: "v2",
				},
			}).
			WithComment(comment)
		err := client.Roles.Create(ctx, createReq)
		require.NoError(t, err)
		t.Cleanup(func() {
			err := client.Roles.Drop(ctx, sdk.NewDropRoleRequest(roleID))
			require.NoError(t, err)
		})

		role, err := client.Roles.ShowByID(ctx, roleID)
		require.NoError(t, err)
		assert.Equal(t, roleID.Name(), role.Name)
		assert.Equal(t, comment, role.Comment)
		assert.Equal(t, false, role.IsFromOrganizationUserGroup)

		// verify tags
		tag1Value, err := client.SystemFunctions.GetTag(ctx, sdk.NewGetTagRequest(*sdk.NewGetTagArgumentsRequest(tag.ID(), role.ID(), sdk.ObjectTypeRole)))
		require.NoError(t, err)
		assert.Equal(t, sdk.Pointer("v1"), tag1Value.Tag)

		tag2Value, err := client.SystemFunctions.GetTag(ctx, sdk.NewGetTagRequest(*sdk.NewGetTagArgumentsRequest(tag2.ID(), role.ID(), sdk.ObjectTypeRole)))
		require.NoError(t, err)
		assert.Equal(t, sdk.Pointer("v2"), tag2Value.Tag)
	})

	t.Run("alter rename to", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		newName := testClientHelper().Ids.RandomAccountObjectIdentifier()

		err := client.Roles.Alter(ctx, sdk.NewAlterRoleRequest(role.ID()).WithRenameTo(newName))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Role.DropRoleFunc(t, newName))

		r, err := client.Roles.ShowByID(ctx, newName)
		require.NoError(t, err)
		assert.Equal(t, newName.Name(), r.Name)
	})

	t.Run("alter set comment", func(t *testing.T) {
		role, cleanupRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupRole)

		comment := random.Comment()
		err := client.Roles.Alter(ctx, sdk.NewAlterRoleRequest(role.ID()).WithSetComment(comment))
		require.NoError(t, err)

		r, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)
		assert.Equal(t, comment, r.Comment)
	})

	t.Run("alter unset comment", func(t *testing.T) {
		comment := random.Comment()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		role, cleanup := testClientHelper().Role.CreateRoleWithRequest(t, sdk.NewCreateRoleRequest(id).WithComment(comment))
		t.Cleanup(cleanup)

		err := client.Roles.Alter(ctx, sdk.NewAlterRoleRequest(role.ID()).WithUnsetComment(true))
		require.NoError(t, err)

		r, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)
		assert.Equal(t, "", r.Comment)
	})

	t.Run("drop no options", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		err := client.Roles.Drop(ctx, sdk.NewDropRoleRequest(role.ID()))
		require.NoError(t, err)

		r, err := client.Roles.ShowByID(ctx, role.ID())
		require.Nil(t, r)
		require.Error(t, err)
	})

	t.Run("show no options", func(t *testing.T) {
		role, cleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanup)

		role2, cleanup2 := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanup2)

		roles, err := client.Roles.Show(ctx, sdk.NewShowRoleRequest())
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(roles), 2)

		roleIDs := make([]sdk.AccountObjectIdentifier, len(roles))
		for i, r := range roles {
			roleIDs[i] = r.ID()
		}
		assert.Contains(t, roleIDs, role.ID())
		assert.Contains(t, roleIDs, role2.ID())
	})

	t.Run("show like", func(t *testing.T) {
		role, cleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanup)

		roles, err := client.Roles.Show(ctx, sdk.NewShowRoleRequest().WithLike(sdk.Like{Pattern: sdk.String(role.Name)}))
		require.NoError(t, err)
		assert.Len(t, roles, 1)
		assert.Equal(t, role.Name, roles[0].Name)
	})

	t.Run("in class", func(t *testing.T) {
		roles, err := client.Roles.Show(ctx, sdk.NewShowRoleRequest().WithInClass(*sdk.NewRolesInClassRequest().WithClass(sdk.NewSchemaObjectIdentifier("SNOWFLAKE", "ML", "ANOMALY_DETECTION"))))
		require.NoError(t, err)
		assert.Len(t, roles, 1)
		assert.Equal(t, "USER", roles[0].Name)
	})

	t.Run("show by id - same name in different schemas", func(t *testing.T) {
		role, cleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanup)

		r, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, role.Name, r.Name)
	})

	t.Run("grant and revoke role from user", func(t *testing.T) {
		role, cleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanup)

		user, cleanupUser := testClientHelper().User.CreateUser(t)
		t.Cleanup(cleanupUser)

		userID := user.ID()
		err := client.Roles.Grant(ctx, sdk.NewGrantRoleRequest(role.ID(), *sdk.NewGrantRoleToRequest().WithUser(userID)))
		require.NoError(t, err)

		roleBefore, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)
		assert.Equal(t, 1, roleBefore.AssignedToUsers)

		err = client.Roles.Revoke(ctx, sdk.NewRevokeRoleRequest(role.ID(), *sdk.NewRevokeRoleFromRequest().WithUser(userID)))
		require.NoError(t, err)

		roleAfter, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)
		assert.Equal(t, 0, roleAfter.AssignedToUsers)
	})

	t.Run("grant and revoke role from role", func(t *testing.T) {
		parentRole, cleanupParentRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupParentRole)

		role, cleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanup)

		parentRoleID := parentRole.ID()
		err := client.Roles.Grant(ctx, sdk.NewGrantRoleRequest(role.ID(), *sdk.NewGrantRoleToRequest().WithRole(parentRoleID)))
		require.NoError(t, err)

		roleBefore, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)

		parentRoleBefore, err := client.Roles.ShowByID(ctx, parentRole.ID())
		require.NoError(t, err)

		require.Equal(t, 1, roleBefore.GrantedToRoles)
		require.Equal(t, 1, parentRoleBefore.GrantedRoles)

		err = client.Roles.Revoke(ctx, sdk.NewRevokeRoleRequest(role.ID(), *sdk.NewRevokeRoleFromRequest().WithRole(parentRoleID)))
		require.NoError(t, err)

		roleAfter, err := client.Roles.ShowByID(ctx, role.ID())
		require.NoError(t, err)

		parentRoleAfter, err := client.Roles.ShowByID(ctx, parentRole.ID())
		require.NoError(t, err)

		assert.Equal(t, 0, roleAfter.GrantedToRoles)
		assert.Equal(t, 0, parentRoleAfter.GrantedRoles)
	})

	t.Run("grant public role to role - grant succeeds but show grants does not find it", func(t *testing.T) {
		parentRole, cleanupParentRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupParentRole)

		publicRoleID := sdk.NewAccountObjectIdentifier("PUBLIC")
		parentRoleID := parentRole.ID()

		// Grant PUBLIC to the parent role — Snowflake silently succeeds (it's always a no-op)
		err := client.Roles.Grant(ctx, sdk.NewGrantRoleRequest(publicRoleID, *sdk.NewGrantRoleToRequest().WithRole(parentRoleID)))
		require.NoError(t, err)

		// SHOW GRANTS OF ROLE PUBLIC does NOT contain an explicit grant to the parent role
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOf(*sdk.NewShowGrantsOfRequest().WithRole(publicRoleID)))
		require.NoError(t, err)

		_, err = collections.FindFirst(grants, func(grant sdk.Grant) bool {
			return grant.GrantedTo == sdk.ObjectTypeRole &&
				grant.GranteeName.FullyQualifiedName() == parentRoleID.FullyQualifiedName()
		})
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("grant public role to user - grant succeeds but show grants does not find it", func(t *testing.T) {
		user, cleanupUser := testClientHelper().User.CreateUser(t)
		t.Cleanup(cleanupUser)

		publicRoleID := sdk.NewAccountObjectIdentifier("PUBLIC")
		userID := user.ID()

		// Grant PUBLIC to the user — Snowflake silently succeeds (it's always a no-op)
		err := client.Roles.Grant(ctx, sdk.NewGrantRoleRequest(publicRoleID, *sdk.NewGrantRoleToRequest().WithUser(userID)))
		require.NoError(t, err)

		// SHOW GRANTS OF ROLE PUBLIC does NOT contain an explicit grant to the user
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOf(*sdk.NewShowGrantsOfRequest().WithRole(publicRoleID)))
		require.NoError(t, err)

		_, err = collections.FindFirst(grants, func(grant sdk.Grant) bool {
			return grant.GrantedTo == sdk.ObjectTypeUser &&
				grant.GranteeName.FullyQualifiedName() == userID.FullyQualifiedName()
		})
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("grant role to role with grant option", func(t *testing.T) {
		parentRole, cleanupParentRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupParentRole)
		role, cleanupRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupRole)

		err := client.Roles.Grant(ctx, sdk.NewGrantRoleRequest(role.ID(), *sdk.NewGrantRoleToRequest().WithRole(parentRole.ID())).WithWithGrantOption(true))
		require.NoError(t, err)

		rows := showRoleGrantRows(t, *sdk.NewShowGrantsToRequest().WithRole(parentRole.ID()), sdk.ObjectTypeRole, role.ID())
		require.Len(t, rows, 1)
		assert.True(t, rows[0].GrantOption)
	})

	t.Run("revoke grant option for keeps the grant", func(t *testing.T) {
		parentRole, cleanupParentRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupParentRole)
		role, cleanupRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupRole)
		testClientHelper().Role.GrantRoleToRoleWithGrantOption(t, role.ID(), parentRole.ID())

		err := client.Roles.Revoke(ctx, sdk.NewRevokeRoleRequest(role.ID(), *sdk.NewRevokeRoleFromRequest().WithRole(parentRole.ID())).WithGrantOptionFor(true))
		require.NoError(t, err)

		rows := showRoleGrantRows(t, *sdk.NewShowGrantsToRequest().WithRole(parentRole.ID()), sdk.ObjectTypeRole, role.ID())
		require.Len(t, rows, 1)
		assert.False(t, rows[0].GrantOption)
	})

	t.Run("revoke grant option for fails with dependent grant (restrict)", func(t *testing.T) {
		// The parent role must be usable by the current user so that it can re-grant the role itself.
		parentRole, cleanupParentRole := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(cleanupParentRole)
		role, cleanupRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupRole)
		grandchildRole, cleanupGrandchildRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupGrandchildRole)
		testClientHelper().Role.GrantRoleToRoleWithGrantOption(t, role.ID(), parentRole.ID())

		testClientHelper().Role.GrantRoleToRoleAsRole(t, role.ID(), grandchildRole.ID(), parentRole.ID())

		revokeGrantOption := sdk.NewRevokeRoleRequest(role.ID(), *sdk.NewRevokeRoleFromRequest().WithRole(parentRole.ID())).WithGrantOptionFor(true)
		err := client.Roles.Revoke(ctx, revokeGrantOption)
		require.Error(t, err)

		err = client.Roles.Revoke(ctx, revokeGrantOption.WithCascade(true))
		require.NoError(t, err)

		parentRows := showRoleGrantRows(t, *sdk.NewShowGrantsToRequest().WithRole(parentRole.ID()), sdk.ObjectTypeRole, role.ID())
		require.Len(t, parentRows, 1)
		assert.False(t, parentRows[0].GrantOption)
		assert.Empty(t, showRoleGrantRows(t, *sdk.NewShowGrantsToRequest().WithRole(grandchildRole.ID()), sdk.ObjectTypeRole, role.ID()))
	})
}

// showRoleGrantRows returns the USAGE rows of SHOW GRANTS TO <grantee> for the given granted role.
// SHOW GRANTS OF ROLE has no grant_option column, so the grant option can only be read from this side.
func showRoleGrantRows(t *testing.T, to sdk.ShowGrantsToRequest, grantedOn sdk.ObjectType, grantedId sdk.ObjectIdentifier) []sdk.Grant {
	t.Helper()
	grants, err := testClient(t).Grants.Show(testContext(t), sdk.NewShowGrantsRequest().WithTo(to))
	require.NoError(t, err)
	return collections.Filter(grants, func(grant sdk.Grant) bool {
		return grant.Privilege == sdk.AccountObjectPrivilegeUsage.String() &&
			grant.GrantedOn == grantedOn &&
			grant.Name.FullyQualifiedName() == grantedId.FullyQualifiedName()
	})
}
