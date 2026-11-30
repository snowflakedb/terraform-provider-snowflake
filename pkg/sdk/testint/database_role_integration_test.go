//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_DatabaseRoles(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	cleanupDatabaseRoleProvider := func(id sdk.DatabaseObjectIdentifier) func() {
		return func() {
			err := client.DatabaseRoles.Drop(ctx, sdk.NewDropDatabaseRoleRequest(id))
			require.NoError(t, err)
		}
	}

	createDatabaseRole := func(t *testing.T) *sdk.DatabaseRole {
		t.Helper()
		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()

		err := client.DatabaseRoles.Create(ctx, sdk.NewCreateDatabaseRoleRequest(id))
		require.NoError(t, err)
		t.Cleanup(cleanupDatabaseRoleProvider(id))

		databaseRole, err := client.DatabaseRoles.ShowByID(ctx, id)
		require.NoError(t, err)

		return databaseRole
	}

	t.Run("create database_role: complete case", func(t *testing.T) {
		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()
		comment := random.Comment()

		request := sdk.NewCreateDatabaseRoleRequest(id).WithComment(comment).WithIfNotExists(true)
		err := client.DatabaseRoles.Create(ctx, request)
		require.NoError(t, err)
		t.Cleanup(cleanupDatabaseRoleProvider(id))

		assertThatObject(t, objectassert.DatabaseRole(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner("ACCOUNTADMIN").
			HasComment(comment).
			HasGrantedToRoles(0).
			HasGrantedToDatabaseRoles(0).
			HasGrantedDatabaseRoles(0))
	})

	t.Run("create database_role: no optionals", func(t *testing.T) {
		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()

		err := client.DatabaseRoles.Create(ctx, sdk.NewCreateDatabaseRoleRequest(id))
		require.NoError(t, err)
		t.Cleanup(cleanupDatabaseRoleProvider(id))

		assertThatObject(t, objectassert.DatabaseRole(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner("ACCOUNTADMIN").
			HasComment("").
			HasGrantedToRoles(0).
			HasGrantedToDatabaseRoles(0).
			HasGrantedDatabaseRoles(0))
	})

	t.Run("drop database_role: existing", func(t *testing.T) {
		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()

		err := client.DatabaseRoles.Create(ctx, sdk.NewCreateDatabaseRoleRequest(id))
		require.NoError(t, err)

		err = client.DatabaseRoles.Drop(ctx, sdk.NewDropDatabaseRoleRequest(id))
		require.NoError(t, err)

		_, err = client.DatabaseRoles.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop database_role: non-existing", func(t *testing.T) {
		id := NonExistingDatabaseObjectIdentifier

		err := client.DatabaseRoles.Drop(ctx, sdk.NewDropDatabaseRoleRequest(id))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter database_role: set value and unset value", func(t *testing.T) {
		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()

		err := client.DatabaseRoles.Create(ctx, sdk.NewCreateDatabaseRoleRequest(id))
		require.NoError(t, err)
		t.Cleanup(cleanupDatabaseRoleProvider(id))

		alterRequest := sdk.NewAlterDatabaseRoleRequest(id).WithSet(*sdk.NewDatabaseRoleSetRequest().WithComment("new comment"))
		err = client.DatabaseRoles.Alter(ctx, alterRequest)
		require.NoError(t, err)

		assertThatObject(t, objectassert.DatabaseRole(t, id).
			HasComment("new comment"))

		alterRequest = sdk.NewAlterDatabaseRoleRequest(id).WithUnset(*sdk.NewDatabaseRoleUnsetRequest().WithComment(true))
		err = client.DatabaseRoles.Alter(ctx, alterRequest)
		require.NoError(t, err)

		assertThatObject(t, objectassert.DatabaseRole(t, id).
			HasComment(""))
	})

	t.Run("alter database_role: rename", func(t *testing.T) {
		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()

		err := client.DatabaseRoles.Create(ctx, sdk.NewCreateDatabaseRoleRequest(id))
		require.NoError(t, err)

		newId := testClientHelper().Ids.RandomDatabaseObjectIdentifier()
		alterRequest := sdk.NewAlterDatabaseRoleRequest(id).WithRenameTo(newId)

		err = client.DatabaseRoles.Alter(ctx, alterRequest)
		if err != nil {
			t.Cleanup(cleanupDatabaseRoleProvider(id))
		} else {
			t.Cleanup(cleanupDatabaseRoleProvider(newId))
		}
		require.NoError(t, err)

		_, err = client.DatabaseRoles.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(t, objectassert.DatabaseRole(t, newId).
			HasCreatedOnNotEmpty().
			HasName(newId.Name()).
			HasOwner("ACCOUNTADMIN").
			HasComment("").
			HasGrantedToRoles(0).
			HasGrantedToDatabaseRoles(0).
			HasGrantedDatabaseRoles(0))
	})

	t.Run("alter database_role: rename to other database", func(t *testing.T) {
		secondDatabase, secondDatabaseCleanup := testClientHelper().Database.CreateDatabase(t)
		t.Cleanup(secondDatabaseCleanup)

		id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()

		err := client.DatabaseRoles.Create(ctx, sdk.NewCreateDatabaseRoleRequest(id))
		require.NoError(t, err)
		t.Cleanup(cleanupDatabaseRoleProvider(id))

		newId := testClientHelper().Ids.RandomDatabaseObjectIdentifierInDatabase(secondDatabase.ID())
		alterRequest := sdk.NewAlterDatabaseRoleRequest(id).WithRenameTo(newId)

		err = client.DatabaseRoles.Alter(ctx, alterRequest)
		assert.ErrorContains(t, err, sdk.ErrDifferentDatabase.Error())
	})

	t.Run("show database_role: without like", func(t *testing.T) {
		role1 := createDatabaseRole(t)
		role2 := createDatabaseRole(t)

		// TODO [next PR]: introduce a hook after convert for cases like this one (database name is not one of the returned columns, so we need to fill it out based on the request)
		role1.DatabaseName = ""
		role2.DatabaseName = ""

		showRequest := sdk.NewShowDatabaseRoleRequest().WithIn(sdk.ExtendedInWithoutSchema{Database: testClientHelper().Ids.DatabaseId()})
		returnedDatabaseRoles, err := client.DatabaseRoles.Show(ctx, showRequest)
		require.NoError(t, err)

		assert.Len(t, returnedDatabaseRoles, 2)
		assert.Contains(t, returnedDatabaseRoles, *role1)
		assert.Contains(t, returnedDatabaseRoles, *role2)
	})

	t.Run("show database_role: with like", func(t *testing.T) {
		role1 := createDatabaseRole(t)
		role2 := createDatabaseRole(t)

		// TODO [next PR]: introduce a hook after convert for cases like this one (database name is not one of the returned columns, so we need to fill it out based on the request)
		role1.DatabaseName = ""
		role2.DatabaseName = ""

		showRequest := sdk.NewShowDatabaseRoleRequest().WithIn(sdk.ExtendedInWithoutSchema{Database: testClientHelper().Ids.DatabaseId()}).WithLike(sdk.Like{Pattern: &role1.Name})
		returnedDatabaseRoles, err := client.DatabaseRoles.Show(ctx, showRequest)

		require.NoError(t, err)
		assert.Len(t, returnedDatabaseRoles, 1)
		assert.Contains(t, returnedDatabaseRoles, *role1)
		assert.NotContains(t, returnedDatabaseRoles, *role2)
	})

	t.Run("show database_role: with like and limit", func(t *testing.T) {
		prefix := "SHOW_TEST_ROLE_"
		roleId1 := testClientHelper().Ids.AlphaWithPrefix(prefix + "1")
		roleId2 := testClientHelper().Ids.AlphaWithPrefix(prefix + "2")

		role1, cleanupRole1 := testClientHelper().DatabaseRole.CreateDatabaseRoleWithName(t, roleId1)
		t.Cleanup(cleanupRole1)

		role2, cleanupRole2 := testClientHelper().DatabaseRole.CreateDatabaseRoleWithName(t, roleId2)
		t.Cleanup(cleanupRole2)

		// TODO [next PR]: introduce a hook after convert for cases like this one (database name is not one of the returned columns, so we need to fill it out based on the request)
		role1.DatabaseName = ""
		role2.DatabaseName = ""

		showRequest := sdk.NewShowDatabaseRoleRequest().WithIn(sdk.ExtendedInWithoutSchema{Database: testClientHelper().Ids.DatabaseId()}).
			WithLike(sdk.Like{
				Pattern: sdk.Pointer(prefix + "%"),
			}).
			WithLimit(sdk.LimitFrom{
				Rows: sdk.Pointer(1),
				From: sdk.Pointer(roleId1),
			})
		returnedDatabaseRoles, err := client.DatabaseRoles.Show(ctx, showRequest)

		require.NoError(t, err)
		assert.Len(t, returnedDatabaseRoles, 1)
		assert.NotContains(t, returnedDatabaseRoles, *role1)
		assert.Contains(t, returnedDatabaseRoles, *role2)
	})

	t.Run("show database_role: no matches", func(t *testing.T) {
		showRequest := sdk.NewShowDatabaseRoleRequest().WithIn(sdk.ExtendedInWithoutSchema{Database: testClientHelper().Ids.DatabaseId()}).WithLike(sdk.Like{Pattern: sdk.Pointer("non-existent")})
		returnedDatabaseRoles, err := client.DatabaseRoles.Show(ctx, showRequest)

		require.NoError(t, err)
		assert.Empty(t, returnedDatabaseRoles)
	})

	t.Run("grant and revoke database_role: to database role", func(t *testing.T) {
		role1 := createDatabaseRole(t)
		id1 := testClientHelper().Ids.NewDatabaseObjectIdentifier(role1.Name)
		role2 := createDatabaseRole(t)
		id2 := testClientHelper().Ids.NewDatabaseObjectIdentifier(role2.Name)

		grantRequest := sdk.NewGrantDatabaseRoleRequest(id1, *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(id2))
		err := client.DatabaseRoles.Grant(ctx, grantRequest)
		require.NoError(t, err)

		assertThatObject(t, objectassert.DatabaseRole(t, id1).
			HasGrantedToRoles(0).
			HasGrantedToDatabaseRoles(1).
			HasGrantedDatabaseRoles(0))

		assertThatObject(t, objectassert.DatabaseRole(t, id2).
			HasGrantedToRoles(0).
			HasGrantedToDatabaseRoles(0).
			HasGrantedDatabaseRoles(1))

		revokeRequest := sdk.NewRevokeDatabaseRoleRequest(id1, *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(id2))
		err = client.DatabaseRoles.Revoke(ctx, revokeRequest)
		require.NoError(t, err)
	})

	t.Run("grant and revoke database_role: to account role", func(t *testing.T) {
		role := createDatabaseRole(t)
		roleId := testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)

		accountRole, accountRoleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(accountRoleCleanup)

		grantRequest := sdk.NewGrantDatabaseRoleRequest(roleId, *sdk.NewDatabaseRoleKindOfRoleRequest().WithAccountRoleName(accountRole.ID()))
		err := client.DatabaseRoles.Grant(ctx, grantRequest)
		require.NoError(t, err)

		assertThatObject(t, objectassert.DatabaseRole(t, roleId).
			HasGrantedToRoles(1).
			HasGrantedToDatabaseRoles(0).
			HasGrantedDatabaseRoles(0))

		revokeRequest := sdk.NewRevokeDatabaseRoleRequest(roleId, *sdk.NewDatabaseRoleKindOfRoleRequest().WithAccountRoleName(accountRole.ID()))
		err = client.DatabaseRoles.Revoke(ctx, revokeRequest)
		require.NoError(t, err)
	})

	t.Run("grant database_role with grant option and revoke grant option for: to database role", func(t *testing.T) {
		role := createDatabaseRole(t)
		roleId := testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)
		parent := createDatabaseRole(t)
		parentId := testClientHelper().Ids.NewDatabaseObjectIdentifier(parent.Name)
		to := *sdk.NewShowGrantsToRequest().WithDatabaseRole(parentId)

		err := client.DatabaseRoles.Grant(ctx, sdk.NewGrantDatabaseRoleRequest(roleId, *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(parentId)).WithWithGrantOption(true))
		require.NoError(t, err)

		rows := showRoleGrantRows(t, to, sdk.ObjectTypeDatabaseRole, roleId)
		require.Len(t, rows, 1)
		assert.True(t, rows[0].GrantOption)

		err = client.DatabaseRoles.Revoke(ctx, sdk.NewRevokeDatabaseRoleRequest(roleId, *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(parentId)).WithGrantOptionFor(true))
		require.NoError(t, err)

		rows = showRoleGrantRows(t, to, sdk.ObjectTypeDatabaseRole, roleId)
		require.Len(t, rows, 1)
		assert.False(t, rows[0].GrantOption)
	})

	t.Run("grant database_role with grant option and revoke grant option for: to account role", func(t *testing.T) {
		role := createDatabaseRole(t)
		roleId := testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)
		accountRole, accountRoleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(accountRoleCleanup)
		to := *sdk.NewShowGrantsToRequest().WithRole(accountRole.ID())

		err := client.DatabaseRoles.Grant(ctx, sdk.NewGrantDatabaseRoleRequest(roleId, *sdk.NewDatabaseRoleKindOfRoleRequest().WithAccountRoleName(accountRole.ID())).WithWithGrantOption(true))
		require.NoError(t, err)

		rows := showRoleGrantRows(t, to, sdk.ObjectTypeDatabaseRole, roleId)
		require.Len(t, rows, 1)
		assert.True(t, rows[0].GrantOption)

		err = client.DatabaseRoles.Revoke(ctx, sdk.NewRevokeDatabaseRoleRequest(roleId, *sdk.NewDatabaseRoleKindOfRoleRequest().WithAccountRoleName(accountRole.ID())).WithGrantOptionFor(true))
		require.NoError(t, err)

		rows = showRoleGrantRows(t, to, sdk.ObjectTypeDatabaseRole, roleId)
		require.Len(t, rows, 1)
		assert.False(t, rows[0].GrantOption)
	})

	t.Run("grant and revoke database_role: to share", func(t *testing.T) {
		role := createDatabaseRole(t)
		roleId := testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)

		share, shareCleanup := testClientHelper().Share.Create(t)
		t.Cleanup(shareCleanup)

		err := client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(share.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
		require.NoError(t, err)

		grantRequest := sdk.NewGrantToShareDatabaseRoleRequest(roleId, share.ID())
		err = client.DatabaseRoles.GrantToShare(ctx, grantRequest)
		require.NoError(t, err)

		revokeRequest := sdk.NewRevokeFromShareDatabaseRoleRequest(roleId, share.ID())
		err = client.DatabaseRoles.RevokeFromShare(ctx, revokeRequest)
		require.NoError(t, err)
	})
}
