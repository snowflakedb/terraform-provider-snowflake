//go:build non_account_level_tests

package testint

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TODO [SNOW-1431726]: Move to helpers
func createApp(t *testing.T) *sdk.Application {
	t.Helper()

	stage, cleanupStage := testClientHelper().Stage.CreateStage(t)
	t.Cleanup(cleanupStage)

	testClientHelper().Stage.PutOnStage(t, stage.ID(), "manifest.yml")
	testClientHelper().Stage.PutOnStage(t, stage.ID(), "setup.sql")

	applicationPackage, cleanupApplicationPackage := testClientHelper().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(cleanupApplicationPackage)

	testClientHelper().ApplicationPackage.RegisterVersion(t, applicationPackage.ID(), stage.ID(), "v1")

	application, cleanupApplication := testClientHelper().Application.CreateApplication(t, applicationPackage.ID(), "v1")
	t.Cleanup(cleanupApplication)
	return application
}

// TestInt_ApplicationRoles setup is a little bit different from usual integration test, because of how native apps work.
// I will try to explain it in a short form, but check out this article for more detailed description (https://docs.snowflake.com/en/developer-guide/native-apps/tutorials/getting-started-tutorial#introduction)
//   - create stage - it is where we will be keeping our application files
//   - put native app specific stuff onto our stage (manifest.yml and setup.sql)
//   - create an application package and a new version of our application
//   - create an application with the application package and the version we just created
//   - while creating the application, the setup.sql script will be run in our application context (and that is where application roles for our tests are created)
//   - we're ready to query application roles we have just created
func TestInt_ApplicationRoles(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	application := createApp(t)

	assertApplicationRole := func(t *testing.T, appRole *sdk.ApplicationRole, name string, comment string) {
		t.Helper()
		assert.Equal(t, name, appRole.Name)
		assert.Equal(t, application.Name, appRole.Owner)
		assert.Equal(t, comment, appRole.Comment)
		assert.Equal(t, "APPLICATION", appRole.OwnerRoleType)
	}

	assertApplicationRoles := func(t *testing.T, appRoles []sdk.ApplicationRole, name string, comment string) {
		t.Helper()
		appRole, err := collections.FindFirst(appRoles, func(role sdk.ApplicationRole) bool {
			return role.Name == name
		})
		require.NoError(t, err)
		assertApplicationRole(t, appRole, name, comment)
	}

	assertGrant := func(t *testing.T, grants []sdk.Grant, privilege sdk.ObjectPrivilege, on, to sdk.ObjectType) {
		t.Helper()
		require.NotEmpty(t, grants)
		assert.NotEmpty(t, grants[0].CreatedOn)
		assert.Equal(t, privilege.String(), grants[0].Privilege)
		assert.Equal(t, on, grants[0].GrantedOn)
		assert.Equal(t, to, grants[0].GrantedTo)
	}

	t.Run("show by id - same name in different schemas", func(t *testing.T) {
		name := testvars.ApplicationRole1
		id := sdk.NewDatabaseObjectIdentifier(application.Name, name)
		ctx := context.Background()

		appRole, err := client.ApplicationRoles.ShowByID(ctx, id)
		require.NoError(t, err)

		assertApplicationRole(t, appRole, name, "some comment")
	})

	t.Run("Show", func(t *testing.T) {
		req := sdk.NewShowApplicationRoleRequest().
			WithApplicationName(application.ID()).
			WithLimit(sdk.LimitFrom{
				Rows: sdk.Int(2),
			})
		appRoles, err := client.ApplicationRoles.Show(ctx, req)
		require.NoError(t, err)

		assertApplicationRoles(t, appRoles, testvars.ApplicationRole1, "some comment")
		assertApplicationRoles(t, appRoles, testvars.ApplicationRole2, "some comment2")
	})

	t.Run("show grants to application - grant to role", func(t *testing.T) {
		role, cleanupRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupRole)

		id := sdk.NewDatabaseObjectIdentifier(application.Name, testvars.ApplicationRole1)
		// grant the application role to the role
		kindOfRole := sdk.NewKindOfRoleRequest().WithRoleName(role.ID())
		gr := sdk.NewGrantApplicationRoleRequest(id).WithTo(*kindOfRole)
		err := client.ApplicationRoles.Grant(ctx, gr)
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(role.ID())))
		require.NoError(t, err)
		assertGrant(t, grants, sdk.ObjectPrivilegeUsage, sdk.ObjectTypeApplicationRole, sdk.ObjectTypeRole)

		// revoke the application role from the role
		rr := sdk.NewRevokeApplicationRoleRequest(id).WithFrom(*kindOfRole)
		err = client.ApplicationRoles.Revoke(ctx, rr)
		require.NoError(t, err)

		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(role.ID())))
		require.NoError(t, err)
		require.Empty(t, grants)
	})

	t.Run("grant application role to role with grant option and revoke grant option for", func(t *testing.T) {
		role, cleanupRole := testClientHelper().Role.CreateRole(t)
		t.Cleanup(cleanupRole)
		id := sdk.NewDatabaseObjectIdentifier(application.Name, testvars.ApplicationRole1)
		kindOfRole := sdk.NewKindOfRoleRequest().WithRoleName(role.ID())
		to := *sdk.NewShowGrantsToRequest().WithRole(role.ID())

		err := client.ApplicationRoles.Grant(ctx, sdk.NewGrantApplicationRoleRequest(id).WithTo(*kindOfRole).WithWithGrantOption(true))
		require.NoError(t, err)

		rows := showRoleGrantRows(t, to, sdk.ObjectTypeApplicationRole, id)
		require.Len(t, rows, 1)
		assert.True(t, rows[0].GrantOption)

		err = client.ApplicationRoles.Revoke(ctx, sdk.NewRevokeApplicationRoleRequest(id).WithFrom(*kindOfRole).WithGrantOptionFor(true))
		require.NoError(t, err)

		rows = showRoleGrantRows(t, to, sdk.ObjectTypeApplicationRole, id)
		require.Len(t, rows, 1)
		assert.False(t, rows[0].GrantOption)
	})

	t.Run("show grants to application - grant to application", func(t *testing.T) {
		application2 := createApp(t)

		id := sdk.NewDatabaseObjectIdentifier(application.Name, testvars.ApplicationRole1)
		// grant the application role to the application
		kindOfRole := sdk.NewKindOfRoleRequest().WithApplicationName(application2.ID())
		gr := sdk.NewGrantApplicationRoleRequest(id).WithTo(*kindOfRole)
		err := client.ApplicationRoles.Grant(ctx, gr)
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithApplication(application2.ID())))
		require.NoError(t, err)
		assertGrant(t, grants, sdk.ObjectPrivilegeUsage, sdk.ObjectTypeApplicationRole, sdk.ObjectTypeApplication)

		// revoke the application role from the role
		rr := sdk.NewRevokeApplicationRoleRequest(id).WithFrom(*kindOfRole)
		err = client.ApplicationRoles.Revoke(ctx, rr)
		require.NoError(t, err)

		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithApplication(application2.ID())))
		require.NoError(t, err)
		require.Empty(t, grants)
	})

	t.Run("show grants to application role", func(t *testing.T) {
		name := testvars.ApplicationRole1
		id := sdk.NewDatabaseObjectIdentifier(application.Name, name)
		ctx := context.Background()

		opts := sdk.NewShowGrantsRequest()
		opts.WithTo(*sdk.NewShowGrantsToRequest().WithApplicationRole(id))
		grants, err := client.Grants.Show(ctx, opts)
		require.NoError(t, err)
		assertGrant(t, grants, sdk.ObjectPrivilegeUsage, sdk.ObjectTypeApplication, sdk.ObjectTypeApplicationRole)
	})

	t.Run("show grants of application role", func(t *testing.T) {
		name := testvars.ApplicationRole1
		id := sdk.NewDatabaseObjectIdentifier(application.Name, name)
		ctx := context.Background()

		opts := sdk.NewShowGrantsRequest()
		opts.WithOf(*sdk.NewShowGrantsOfRequest().WithApplicationRole(id))
		grants, err := client.Grants.Show(ctx, opts)
		require.NoError(t, err)

		require.NotEmpty(t, grants)
		require.NotEmpty(t, grants[0].CreatedOn)
		require.Equal(t, sdk.ObjectTypeRole, grants[0].GrantedTo)
		require.Equal(t, application.ID(), grants[0].GrantedBy)
	})
}
