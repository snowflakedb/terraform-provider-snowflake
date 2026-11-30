//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_GrantAndRevokePrivilegesToAccountRole(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	assertPrivilegeGrantedOnPipe := func(pipeId sdk.SchemaObjectIdentifier, privilege sdk.SchemaObjectPrivilege) {
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypePipe,
			Name:       pipeId,
		})))
		require.NoError(t, err)
		require.Contains(t, grantsToPrivileges(grants), privilege.String())
	}

	assertPrivilegeNotGrantedOnPipe := func(pipeId sdk.SchemaObjectIdentifier, privilege sdk.SchemaObjectPrivilege) {
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypePipe,
			Name:       pipeId,
		})))
		require.NoError(t, err)
		require.NotContains(t, grantsToPrivileges(grants), privilege.String())
	}

	t.Run("on account", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithGlobalPrivileges([]sdk.GlobalPrivilege{sdk.GlobalPrivilegeMonitorUsage, sdk.GlobalPrivilegeApplyTag})
		on := *sdk.NewAccountRoleGrantOnRequest().WithAccount(true)
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on).WithWithGrantOption(true))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Len(t, grants, 2)
		// The order of the grants is not guaranteed
		for _, grant := range grants {
			switch grant.Privilege {
			case sdk.GlobalPrivilegeMonitorUsage.String():
				assert.True(t, grant.GrantOption)
			case sdk.GlobalPrivilegeApplyTag.String():
				assert.True(t, grant.GrantOption)
			default:
				t.Errorf("unexpected privilege: %s", grant.Privilege)
			}
		}

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on account object", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		resourceMonitorTest, resourceMonitorCleanup := testClientHelper().ResourceMonitor.CreateResourceMonitor(t)
		t.Cleanup(resourceMonitorCleanup)
		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithAccountObjectPrivileges([]sdk.AccountObjectPrivilege{sdk.AccountObjectPrivilegeMonitor})
		on := *sdk.NewAccountRoleGrantOnRequest().WithAccountObject(*sdk.NewGrantOnAccountObjectRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeResourceMonitor,
			Name:       resourceMonitorTest.ID(),
		}))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Len(t, grants, 1)
		assert.Equal(t, sdk.AccountObjectPrivilegeMonitor.String(), grants[0].Privilege)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on account object - connection", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		connection, connectionCleanup := testClientHelper().Connection.Create(t)
		t.Cleanup(connectionCleanup)

		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithAccountObjectPrivileges([]sdk.AccountObjectPrivilege{sdk.AccountObjectPrivilegeFailover})
		on := *sdk.NewAccountRoleGrantOnRequest().WithAccountObject(*sdk.NewGrantOnAccountObjectRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeConnection,
			Name:       connection.ID(),
		}))

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Len(t, grants, 1)
		assert.Equal(t, sdk.AccountObjectPrivilegeFailover.String(), grants[0].Privilege)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on schema", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaPrivileges([]sdk.SchemaPrivilege{sdk.SchemaPrivilegeCreateAlert})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchema(*sdk.NewGrantOnSchemaRequest().WithSchema(testClientHelper().Ids.SchemaId()))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Len(t, grants, 1)
		assert.Equal(t, sdk.SchemaPrivilegeCreateAlert.String(), grants[0].Privilege)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on schema object", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		tableTest, tableTestCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableTestCleanup)
		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeTables).WithInSchema(testClientHelper().Ids.SchemaId())))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		selectPrivilege, err := collections.FindFirst[sdk.Grant](grants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaObjectPrivilegeSelect.String() })
		require.NoError(t, err)
		assert.Equal(t, tableTest.ID().FullyQualifiedName(), selectPrivilege.Name.FullyQualifiedName())

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on schema object: cortex search service", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		table, tableTestCleanup := testClientHelper().Table.CreateWithPredefinedColumns(t)
		t.Cleanup(tableTestCleanup)
		cortex, cortexCleanup := testClientHelper().CortexSearchService.CreateCortexSearchService(t, table.ID())
		t.Cleanup(cortexCleanup)

		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeUsage})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{
			ObjectType: sdk.ObjectTypeCortexSearchService,
			Name:       cortex.ID(),
		}))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		selectPrivilege, err := collections.FindFirst[sdk.Grant](grants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaObjectPrivilegeUsage.String() })
		require.NoError(t, err)
		assert.Equal(t, cortex.ID().FullyQualifiedName(), selectPrivilege.Name.FullyQualifiedName())

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on all: cortex search service", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		table, tableTestCleanup := testClientHelper().Table.CreateWithPredefinedColumns(t)
		t.Cleanup(tableTestCleanup)
		cortex, cortexCleanup := testClientHelper().CortexSearchService.CreateCortexSearchService(t, table.ID())
		t.Cleanup(cortexCleanup)

		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeUsage})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeCortexSearchServices).WithInSchema(testClientHelper().Ids.SchemaId())))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		usagePrivilege, err := collections.FindFirst[sdk.Grant](grants, func(g sdk.Grant) bool {
			return g.Privilege == sdk.SchemaObjectPrivilegeUsage.String()
		})
		require.NoError(t, err)
		assert.Equal(t, cortex.ID().FullyQualifiedName(), usagePrivilege.Name.FullyQualifiedName())
		assert.Equal(t, sdk.ObjectTypeCortexSearchService, usagePrivilege.GrantedOn)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on schema object: interactive table", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		interactiveTable, interactiveTableCleanup := testClientHelper().Table.CreateInteractiveTable(t)
		t.Cleanup(interactiveTableCleanup)

		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{
			ObjectType: sdk.ObjectTypeInteractiveTable,
			Name:       interactiveTable.ID(),
		}))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		require.Len(t, grants, 1)
		assert.Equal(t, sdk.SchemaObjectPrivilegeSelect.String(), grants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeInteractiveTable, grants[0].GrantedOn)
		assert.Equal(t, sdk.ObjectTypeRole, grants[0].GrantedTo)
		assert.Equal(t, roleTest.ID().Name(), grants[0].GranteeName.Name())
		assert.Equal(t, interactiveTable.ID().FullyQualifiedName(), grants[0].Name.FullyQualifiedName())
		assert.False(t, grants[0].GrantOption)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on future schema object", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeExternalTables).WithInDatabase(testClientHelper().Ids.DatabaseId())))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Len(t, grants, 1)
		assert.Equal(t, sdk.SchemaObjectPrivilegeSelect.String(), grants[0].Privilege)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("on future: cortex search service", func(t *testing.T) {
		roleTest, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeUsage})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeCortexSearchServices).WithInSchema(testClientHelper().Ids.SchemaId())))
		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Len(t, grants, 1)
		assert.Equal(t, sdk.SchemaObjectPrivilegeUsage.String(), grants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeCortexSearchService, grants[0].GrantOn)

		// now revoke and verify that the grant(s) are gone
		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(roleTest.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleTest.ID())))
		require.NoError(t, err)
		assert.Empty(t, grants)
	})

	t.Run("grant and revoke on all pipes", func(t *testing.T) {
		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(pipeCleanup)

		secondPipe, secondPipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(secondPipeCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeMonitor})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.NoError(t, err)
		assertPrivilegeGrantedOnPipe(pipe.ID(), sdk.SchemaObjectPrivilegeMonitor)
		assertPrivilegeGrantedOnPipe(secondPipe.ID(), sdk.SchemaObjectPrivilegeMonitor)

		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeMonitor})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.NoError(t, err)
		assertPrivilegeNotGrantedOnPipe(pipe.ID(), sdk.SchemaObjectPrivilegeMonitor)
		assertPrivilegeNotGrantedOnPipe(secondPipe.ID(), sdk.SchemaObjectPrivilegeMonitor)
	})

	t.Run("grant and revoke on all pipes with multiple errors", func(t *testing.T) {
		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)

		_, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(pipeCleanup)

		_, secondPipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(secondPipeCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeInsert})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.Error(t, err)
		joined, ok := err.(interface{ Unwrap() []error }) //nolint:all
		require.True(t, ok)
		require.Len(t, joined.Unwrap(), 2)

		err = client.Grants.RevokePrivilegesFromAccountRole(ctx, sdk.NewRevokePrivilegesFromAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeInsert})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.Error(t, err)
		joined, ok = err.(interface{ Unwrap() []error }) //nolint:all
		require.True(t, ok)
		require.Len(t, joined.Unwrap(), 2)
	})
}

func TestInt_GrantAndRevokePrivilegesToDatabaseRole(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	assertPrivilegeGrantedOnPipe := func(pipeId sdk.SchemaObjectIdentifier, privilege sdk.SchemaObjectPrivilege) {
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypePipe,
			Name:       pipeId,
		})))
		require.NoError(t, err)
		require.Contains(t, grantsToPrivileges(grants), privilege.String())
	}

	assertPrivilegeNotGrantedOnPipe := func(pipeId sdk.SchemaObjectIdentifier, privilege sdk.SchemaObjectPrivilege) {
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypePipe,
			Name:       pipeId,
		})))
		require.NoError(t, err)
		require.NotContains(t, grantsToPrivileges(grants), privilege.String())
	}

	t.Run("on database", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)

		privileges := *sdk.NewDatabaseRoleGrantPrivilegesRequest().WithDatabasePrivileges([]sdk.AccountObjectPrivilege{sdk.AccountObjectPrivilegeCreateSchema})
		on := *sdk.NewDatabaseRoleGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())

		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		// Expecting two grants because database role has usage on database by default
		require.Len(t, returnedGrants, 2)

		usagePrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.AccountObjectPrivilegeUsage.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, usagePrivilege.GrantedTo)

		createSchemaPrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.AccountObjectPrivilegeCreateSchema.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeDatabase, createSchemaPrivilege.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, createSchemaPrivilege.GrantedTo)

		// now revoke and verify that the new grant is gone
		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Len(t, returnedGrants, 1)
		assert.Equal(t, sdk.AccountObjectPrivilegeUsage.String(), returnedGrants[0].Privilege)
	})

	t.Run("on schema", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)

		privileges := *sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaPrivileges([]sdk.SchemaPrivilege{sdk.SchemaPrivilegeCreateAlert})
		on := *sdk.NewDatabaseRoleGrantOnRequest().WithSchema(*sdk.NewGrantOnSchemaRequest().WithSchema(testClientHelper().Ids.SchemaId()))

		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		// Expecting two grants because database role has usage on database by default
		require.Len(t, returnedGrants, 2)

		usagePrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.AccountObjectPrivilegeUsage.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, usagePrivilege.GrantedTo)

		createAlertPrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaPrivilegeCreateAlert.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeSchema, createAlertPrivilege.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, createAlertPrivilege.GrantedTo)

		// now revoke and verify that the new grant is gone
		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Len(t, returnedGrants, 1)
		assert.Equal(t, sdk.AccountObjectPrivilegeUsage.String(), returnedGrants[0].Privilege)
	})

	t.Run("on schema object", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)

		table, _ := testClientHelper().Table.Create(t)

		privileges := *sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		on := *sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeTables).WithInSchema(testClientHelper().Ids.SchemaId())))

		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		// Expecting two grants because database role has usage on database by default
		require.LessOrEqual(t, 2, len(returnedGrants))
		usagePrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.AccountObjectPrivilegeUsage.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, usagePrivilege.GrantedTo)

		selectPrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaObjectPrivilegeSelect.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeTable, selectPrivilege.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, selectPrivilege.GrantedTo)
		assert.Equal(t, table.ID().FullyQualifiedName(), selectPrivilege.Name.FullyQualifiedName())

		// now revoke and verify that the new grant is gone
		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Len(t, returnedGrants, 1)
		assert.Equal(t, sdk.AccountObjectPrivilegeUsage.String(), returnedGrants[0].Privilege)
	})

	t.Run("on schema object: cortex search service", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)
		table, tableTestCleanup := testClientHelper().Table.CreateWithPredefinedColumns(t)
		t.Cleanup(tableTestCleanup)
		cortex, cortexCleanup := testClientHelper().CortexSearchService.CreateCortexSearchService(t, table.ID())
		t.Cleanup(cortexCleanup)

		privileges := *sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeUsage})
		on := *sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{
			ObjectType: sdk.ObjectTypeCortexSearchService,
			Name:       cortex.ID(),
		}))
		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		// Expecting two grants because database role has usage on database by default
		require.LessOrEqual(t, 2, len(returnedGrants))
		usagePrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.GrantedOn == sdk.ObjectTypeDatabase })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, usagePrivilege.GrantedTo)

		selectPrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.GrantedOn == sdk.ObjectTypeCortexSearchService })
		require.NoError(t, err)
		assert.Equal(t, sdk.SchemaObjectPrivilegeUsage.String(), selectPrivilege.Privilege)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, selectPrivilege.GrantedTo)
		assert.Equal(t, cortex.ID().FullyQualifiedName(), selectPrivilege.Name.FullyQualifiedName())

		// now revoke and verify that the new grant is gone
		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		returnedGrants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Len(t, returnedGrants, 1)
		assert.Equal(t, sdk.AccountObjectPrivilegeUsage.String(), returnedGrants[0].Privilege)
	})

	t.Run("on future schema object", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)

		privileges := *sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		on := *sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeExternalTables).WithInDatabase(testClientHelper().Ids.DatabaseId())))
		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		require.Len(t, returnedGrants, 1)

		assert.Equal(t, sdk.SchemaObjectPrivilegeSelect.String(), returnedGrants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeExternalTable, returnedGrants[0].GrantOn)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, returnedGrants[0].GrantTo)

		// now revoke and verify that the new grant is gone
		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		returnedGrants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Empty(t, returnedGrants)
	})

	t.Run("on schema object: cortex search service", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)

		privileges := *sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeUsage})
		on := *sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeCortexSearchServices).WithInSchema(testClientHelper().Ids.SchemaId())))
		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Len(t, returnedGrants, 1)
		assert.Equal(t, sdk.SchemaObjectPrivilegeUsage.String(), returnedGrants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeCortexSearchService, returnedGrants[0].GrantOn)

		// now revoke and verify that the new grant is gone
		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(databaseRole.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)
		returnedGrants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRole.ID())))
		require.NoError(t, err)
		assert.Empty(t, returnedGrants)
	})

	t.Run("grant and revoke on all pipes", func(t *testing.T) {
		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(pipeCleanup)

		secondPipe, secondPipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(secondPipeCleanup)

		role, roleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(roleCleanup)

		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)).WithPrivileges(*sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeMonitor})).WithOn(*sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.NoError(t, err)
		assertPrivilegeGrantedOnPipe(pipe.ID(), sdk.SchemaObjectPrivilegeMonitor)
		assertPrivilegeGrantedOnPipe(secondPipe.ID(), sdk.SchemaObjectPrivilegeMonitor)

		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)).WithPrivileges(*sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeMonitor})).WithOn(*sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.NoError(t, err)
		assertPrivilegeNotGrantedOnPipe(pipe.ID(), sdk.SchemaObjectPrivilegeMonitor)
		assertPrivilegeNotGrantedOnPipe(secondPipe.ID(), sdk.SchemaObjectPrivilegeMonitor)
	})

	t.Run("grant and revoke on all pipes with multiple errors", func(t *testing.T) {
		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)

		_, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(pipeCleanup)

		_, secondPipeCleanup := testClientHelper().Pipe.CreatePipe(t, testClientHelper().Pipe.CopyStatement(t, table, stage))
		t.Cleanup(secondPipeCleanup)

		role, roleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(roleCleanup)

		err := client.Grants.GrantPrivilegesToDatabaseRole(ctx, sdk.NewGrantPrivilegesToDatabaseRoleRequest(testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)).WithPrivileges(*sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeInsert})).WithOn(*sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.Error(t, err)
		joined, ok := err.(interface{ Unwrap() []error }) //nolint:all
		require.True(t, ok)
		require.Len(t, joined.Unwrap(), 2)

		err = client.Grants.RevokePrivilegesFromDatabaseRole(ctx, sdk.NewRevokePrivilegesFromDatabaseRoleRequest(testClientHelper().Ids.NewDatabaseObjectIdentifier(role.Name)).WithPrivileges(*sdk.NewDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeInsert})).WithOn(*sdk.NewDatabaseRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId())))))
		require.Error(t, err)
		joined, ok = err.(interface{ Unwrap() []error }) //nolint:all
		require.True(t, ok)
		require.Len(t, joined.Unwrap(), 2)
	})
}

func TestInt_GrantPrivilegeToShare(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)
	shareTest, shareCleanup := testClientHelper().Share.Create(t)
	t.Cleanup(shareCleanup)

	assertGrant := func(t *testing.T, grants []sdk.Grant, onId sdk.ObjectIdentifier, privilege sdk.ObjectPrivilege, grantedOn sdk.ObjectType, granteeName sdk.ObjectIdentifier, shareName string) {
		t.Helper()
		actualGrant, err := collections.FindFirst(grants, func(grant sdk.Grant) bool {
			return grant.GranteeName.Name() == shareName && grant.Privilege == string(privilege)
		})
		require.NoError(t, err)
		assert.Equal(t, grantedOn, actualGrant.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeShare, actualGrant.GrantedTo)
		assert.Equal(t, granteeName.FullyQualifiedName(), actualGrant.GranteeName.FullyQualifiedName())
		assert.Equal(t, onId.FullyQualifiedName(), actualGrant.Name.FullyQualifiedName())
	}

	grantShareOnDatabase := func(t *testing.T, share *sdk.Share) {
		t.Helper()
		err := client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(share.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
		require.NoError(t, err)

		t.Cleanup(func() {
			err := client.Grants.RevokePrivilegeFromShare(ctx, sdk.NewRevokePrivilegeFromShareRequest(share.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
			assert.NoError(t, err)
		})
	}

	t.Run("with options", func(t *testing.T) {
		grantShareOnDatabase(t, shareTest)
		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		err := client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeSelect}).WithOn(*sdk.NewShareGrantOnRequest().WithTable(*sdk.NewOnTableRequest().WithAllInSchema(testClientHelper().Ids.SchemaId()))))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeTable,
			Name:       table.ID(),
		})))
		require.NoError(t, err)
		assertGrant(t, grants, table.ID(), sdk.ObjectPrivilegeSelect, sdk.ObjectTypeTable, shareTest.ID(), shareTest.ID().Name())

		_, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithShare(*sdk.NewShowGrantsToShareRequest().WithName(shareTest.ID()))))
		require.NoError(t, err)

		function := testClientHelper().Function.CreateSecure(t)

		err = client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithFunction(function.ID())))
		require.NoError(t, err)

		grants, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeFunction,
			Name:       function.ID(),
		})))
		require.NoError(t, err)
		assertGrant(t, grants, function.ID(), sdk.ObjectPrivilegeUsage, sdk.ObjectTypeFunction, shareTest.ID(), shareTest.ID().Name())

		_, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithShare(*sdk.NewShowGrantsToShareRequest().WithName(shareTest.ID()))))
		require.NoError(t, err)

		applicationPackage, cleanupAppPackage := testClientHelper().ApplicationPackage.CreateApplicationPackage(t)
		t.Cleanup(cleanupAppPackage)
		// TODO [SNOW-1284382]: alter the test when the syntax starts working
		// 2024/03/29 17:04:20 [DEBUG] sql-conn-query: [query SHOW GRANTS TO SHARE "0a8DMkl3NOx7" IN APPLICATION PACKAGE "hziiAtqY" err 001003 (42000): SQL compilation error:
		// syntax error line 1 at position 39 unexpected 'APPLICATION'. duration 445.248042ms args {}] (IYA62698)
		_, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithShare(*sdk.NewShowGrantsToShareRequest().WithName(shareTest.ID()).WithInApplicationPackage(applicationPackage.ID()))))
		require.Error(t, err)

		err = client.Grants.RevokePrivilegeFromShare(ctx, sdk.NewRevokePrivilegeFromShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeSelect}).WithOn(*sdk.NewShareGrantOnRequest().WithTable(*sdk.NewOnTableRequest().WithAllInSchema(testClientHelper().Ids.SchemaId()))))
		require.NoError(t, err)
	})

	t.Run("with a name containing dots", func(t *testing.T) {
		shareTest, shareCleanup := testClientHelper().Share.CreateWithIdentifier(t, testClientHelper().Ids.RandomAccountObjectIdentifierContaining(".foo.bar"))
		t.Cleanup(shareCleanup)
		grantShareOnDatabase(t, shareTest)
		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		err := client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeSelect}).WithOn(*sdk.NewShareGrantOnRequest().WithTable(*sdk.NewOnTableRequest().WithAllInSchema(testClientHelper().Ids.SchemaId()))))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeTable,
			Name:       table.ID(),
		})))
		require.NoError(t, err)
		assertGrant(t, grants, table.ID(), sdk.ObjectPrivilegeSelect, sdk.ObjectTypeTable, shareTest.ID(), shareTest.ID().Name())

		_, err = client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithShare(*sdk.NewShowGrantsToShareRequest().WithName(shareTest.ID()))))
		require.NoError(t, err)
	})
}

func TestInt_RevokePrivilegeFromShare(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)
	shareTest, shareCleanup := testClientHelper().Share.Create(t)
	t.Cleanup(shareCleanup)
	err := client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
	require.NoError(t, err)
	t.Run("without options", func(t *testing.T) {
		err = client.Grants.RevokePrivilegeFromShare(ctx, sdk.NewRevokePrivilegeFromShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}))
		require.Error(t, err)
	})
	t.Run("with options", func(t *testing.T) {
		err = client.Grants.RevokePrivilegeFromShare(ctx, sdk.NewRevokePrivilegeFromShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
		require.NoError(t, err)
	})
}

func TestInt_GrantOwnership(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	table, tableCleanup := testClientHelper().Table.Create(t)
	t.Cleanup(tableCleanup)

	stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)

	copyStatement := testClientHelper().Pipe.CopyStatement(t, table, stage)

	checkOwnershipOnObjectToRole := func(t *testing.T, on sdk.OwnershipGrantOnRequest, role sdk.AccountObjectIdentifier) {
		t.Helper()
		if on.Object == nil {
			t.Error("only on.Object check is supported")
		}
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(*on.Object)))
		require.NoError(t, err)
		_, err = collections.FindFirst(grants, func(grant sdk.Grant) bool {
			return grant.Privilege == "OWNERSHIP" && grant.GranteeName.Name() == role.Name()
		})
		require.NoError(t, err)
	}

	grantOwnershipToRole := func(t *testing.T, roleName sdk.AccountObjectIdentifier, on sdk.OwnershipGrantOnRequest, outboundOpts *sdk.OwnershipCurrentGrantsOutboundPrivileges) {
		t.Helper()

		request := sdk.NewGrantOwnershipRequest(on, *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleName))
		if outboundOpts != nil {
			request.WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(*outboundOpts))
		}

		err := client.Grants.GrantOwnership(ctx, request)
		require.NoError(t, err)
	}

	grantDatabaseAndSchemaUsage := func(t *testing.T, roleId sdk.AccountObjectIdentifier) {
		t.Helper()

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleId).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithAccountObjectPrivileges([]sdk.AccountObjectPrivilege{sdk.AccountObjectPrivilegeUsage})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithAccountObject(*sdk.NewGrantOnAccountObjectRequest().WithObject(sdk.Object{ObjectType: sdk.ObjectTypeDatabase, Name: testClientHelper().Ids.DatabaseId()}))))
		require.NoError(t, err)

		err = client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleId).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaPrivileges([]sdk.SchemaPrivilege{sdk.SchemaPrivilegeUsage, sdk.SchemaPrivilegeCreatePipe, sdk.SchemaPrivilegeCreateTask})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchema(*sdk.NewGrantOnSchemaRequest().WithSchema(testClientHelper().Ids.SchemaId()))))
		require.NoError(t, err)
	}

	grantPipeRole := func(t *testing.T, role *sdk.Role, table *sdk.Table, stage *sdk.Stage) {
		t.Helper()

		grantDatabaseAndSchemaUsage(t, role.ID())

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect, sdk.SchemaObjectPrivilegeInsert})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypeTable, Name: table.ID()}))))
		require.NoError(t, err)

		err = client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeRead})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypeStage, Name: stage.ID()}))))
		require.NoError(t, err)
	}

	grantTaskRole := func(t *testing.T, roleId sdk.AccountObjectIdentifier) {
		t.Helper()

		grantDatabaseAndSchemaUsage(t, roleId)

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleId).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithAccountObjectPrivileges([]sdk.AccountObjectPrivilege{sdk.AccountObjectPrivilegeUsage})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithAccountObject(*sdk.NewGrantOnAccountObjectRequest().WithObject(sdk.Object{ObjectType: sdk.ObjectTypeWarehouse, Name: testClientHelper().Ids.WarehouseId()}))))
		require.NoError(t, err)

		err = client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(roleId).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithGlobalPrivileges([]sdk.GlobalPrivilege{sdk.GlobalPrivilegeExecuteTask})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithAccount(true)))
		require.NoError(t, err)
	}

	makeAccountRoleOperableOnPipe := func(t *testing.T, grantingRole sdk.AccountObjectIdentifier, pipe *sdk.Pipe) {
		t.Helper()

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(grantingRole).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeOperate, sdk.SchemaObjectPrivilegeMonitor})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypePipe, Name: pipe.ID()}))))
		require.NoError(t, err)
	}

	ownershipGrantOnObject := func(objectType sdk.ObjectType, identifier sdk.ObjectIdentifier) sdk.OwnershipGrantOnRequest {
		return *sdk.NewOwnershipGrantOnRequest().WithObject(sdk.Object{
			ObjectType: objectType,
			Name:       identifier,
		})
	}

	ownershipGrantOnPipe := func(pipe *sdk.Pipe) sdk.OwnershipGrantOnRequest {
		return ownershipGrantOnObject(sdk.ObjectTypePipe, pipe.ID())
	}

	checkPipeExecutionState := func(t *testing.T, pipeId sdk.SchemaObjectIdentifier, expectedState sdk.PipeExecutionState) {
		t.Helper()

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipeId)))
		require.NoError(t, err)
		require.Equal(t, expectedState, pipeExecutionState.ExecutionState)
	}

	// createPipeOwnedAndOperableByCurrentRole creates a running pipe owned by the current role, grants OPERATE and MONITOR
	// on it to the current role, and returns the pipe with a role that the ownership can be granted to.
	// It does not switch roles, so it also works in sessions that do not allow USE ROLE.
	createPipeOwnedAndOperableByCurrentRole := func(t *testing.T) (*sdk.Pipe, *sdk.Role) {
		t.Helper()

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(pipeCleanup)
		// The role is dropped before the pipe, which gives the ownership back to the current role, so the pipe can be dropped.
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		makeAccountRoleOperableOnPipe(t, testClientHelper().Context.CurrentRole(t), pipe)

		return pipe, role
	}

	ownershipGrantOnCortexSearchService := func(cortexSearchService *sdk.CortexSearchService) sdk.OwnershipGrantOnRequest {
		return ownershipGrantOnObject(sdk.ObjectTypeCortexSearchService, cortexSearchService.ID())
	}

	ownershipGrantOnTask := func(task *sdk.Task) sdk.OwnershipGrantOnRequest {
		return ownershipGrantOnObject(sdk.ObjectTypeTask, task.ID())
	}

	ownershipGrantOnSemanticView := func(semanticView *sdk.SemanticView) sdk.OwnershipGrantOnRequest {
		return ownershipGrantOnObject(sdk.ObjectTypeSemanticView, semanticView.ID())
	}

	t.Run("on schema object to database role", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)

		databaseRoleId := testClientHelper().Ids.NewDatabaseObjectIdentifier(databaseRole.Name)
		table, _ := testClientHelper().Table.Create(t)

		on := *sdk.NewOwnershipGrantOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeTable,
			Name:       table.ID(),
		})
		to := *sdk.NewOwnershipGrantToRequest().WithDatabaseRoleName(databaseRoleId)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, to))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRoleId)))
		require.NoError(t, err)
		// Expecting two grants because database role has usage on database by default
		require.Len(t, returnedGrants, 2)

		usagePrivilege, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.AccountObjectPrivilegeUsage.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, usagePrivilege.GrantedTo)

		ownership, err := collections.FindFirst[sdk.Grant](returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaObjectOwnership.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeTable, ownership.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, ownership.GrantedTo)
		assert.Equal(t, table.ID().FullyQualifiedName(), ownership.Name.FullyQualifiedName())
	})

	t.Run("on future schema object in database to role", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		roleId := role.ID()

		on := *sdk.NewOwnershipGrantOnRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeExternalTables).WithInDatabase(testClientHelper().Ids.DatabaseId()))
		to := *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, to))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleId)))
		require.NoError(t, err)
		require.Len(t, returnedGrants, 1)

		assert.Equal(t, sdk.SchemaObjectOwnership.String(), returnedGrants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeExternalTable, returnedGrants[0].GrantOn)
		assert.Equal(t, sdk.ObjectTypeRole, returnedGrants[0].GrantTo)
		assert.Equal(t, roleId, returnedGrants[0].GranteeName)
	})

	t.Run("on account level object to role", func(t *testing.T) {
		// role is deliberately created after warehouse, so that cleanup is done in reverse
		// because after ownership grant we lose privilege to drop object
		// with first dropping the role, we reacquire rights to do it - a little hacky trick
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		roleId := role.ID()

		on := *sdk.NewOwnershipGrantOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeWarehouse,
			Name:       testClientHelper().Ids.WarehouseId(),
		})
		to := *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)
		currentGrants := *sdk.NewOwnershipCurrentGrantsRequest(sdk.Copy)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, to).WithCurrentGrants(currentGrants))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleId)))
		require.NoError(t, err)
		require.Len(t, returnedGrants, 1)

		assert.Equal(t, sdk.SchemaObjectOwnership.String(), returnedGrants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeWarehouse, returnedGrants[0].GrantedOn)
		assert.Equal(t, sdk.ObjectTypeRole, returnedGrants[0].GrantedTo)
		assert.Equal(t, roleId, returnedGrants[0].GranteeName)
	})

	t.Run("on pipe - with ownership", func(t *testing.T) {
		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(pipeCleanup)

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())
		// OWNERSHIP is enough to pause the pipe, but not to resume it after the transfer: that needs OPERATE.
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))

		currentRole := testClientHelper().Context.CurrentRole(t)

		grantOwnershipToRole(t, currentRole, ownershipGrantOnPipe(pipe), nil)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), currentRole)

		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
	})

	t.Run("on cortex - with ownership", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		table, tableTestCleanup := testClientHelper().Table.CreateWithPredefinedColumns(t)
		t.Cleanup(tableTestCleanup)
		testClientHelper().Schema.UseDefaultSchema(t)
		cortex, cortexCleanup := testClientHelper().CortexSearchService.CreateCortexSearchService(t, table.ID())
		t.Cleanup(cortexCleanup)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnObject(sdk.ObjectTypeCortexSearchService, cortex.ID()), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnCortexSearchService(cortex), role.ID())

		currentRole := testClientHelper().Context.CurrentRole(t)

		grantOwnershipToRole(t, currentRole, ownershipGrantOnCortexSearchService(cortex), nil)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnCortexSearchService(cortex), currentRole)
	})

	t.Run("on semantic view - with ownership", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		// TODO [SNOW-2852837]: Create a better semantic view helper
		table1ID := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		alias1 := sdk.NewLogicalTableAliasRequest("table1")
		columns1 := []sdk.TableColumnRequest{
			*sdk.NewTableColumnRequest("FIRST_A", testdatatypes.DataTypeNumber),
			*sdk.NewTableColumnRequest("FIRST_B", testdatatypes.DataTypeNumber),
		}
		table1, table1Cleanup := testClientHelper().Table.CreateWithRequest(t, sdk.NewCreateTableRequest(table1ID, *sdk.NewCreateTableColumnsAndConstraintsRequest().WithColumns(columns1)))
		t.Cleanup(table1Cleanup)

		logicalTables := []sdk.LogicalTableRequest{
			*sdk.NewLogicalTableRequest(table1.ID()).WithLogicalTableAlias(*alias1),
		}

		metricSemanticExpression := sdk.NewSemanticExpressionRequest(&sdk.QualifiedExpressionNameRequest{QualifiedExpressionName: `"table1"."metric1"`}, &sdk.SemanticSqlExpressionRequest{SqlExpression: `SUM("table1"."FIRST_A")`})
		metrics := []sdk.MetricDefinitionRequest{
			*sdk.NewMetricDefinitionRequest().WithSemanticExpression(*metricSemanticExpression),
		}
		req := sdk.NewCreateSemanticViewRequest(id, logicalTables).WithSemanticViewMetrics(metrics)
		semanticView, semanticViewCleanup := testClientHelper().SemanticView.CreateWithRequest(t, req)
		t.Cleanup(semanticViewCleanup)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnObject(sdk.ObjectTypeSemanticView, semanticView.ID()), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnSemanticView(semanticView), role.ID())

		currentRole := testClientHelper().Context.CurrentRole(t)

		grantOwnershipToRole(t, currentRole, ownershipGrantOnSemanticView(semanticView), nil)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnSemanticView(semanticView), currentRole)
	})

	t.Run("on semantic view - future", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		roleId := role.ID()

		on := *sdk.NewOwnershipGrantOnRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeSemanticViews).WithInDatabase(testClientHelper().Ids.DatabaseId()))
		to := *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, to))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleId)))
		require.NoError(t, err)
		require.Len(t, returnedGrants, 1)

		assert.Equal(t, sdk.SchemaObjectOwnership.String(), returnedGrants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeSemanticView, returnedGrants[0].GrantOn)
		assert.Equal(t, sdk.ObjectTypeRole, returnedGrants[0].GrantTo)
		assert.Equal(t, roleId, returnedGrants[0].GranteeName)
	})

	t.Run("on agent - with ownership", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		agentId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		agentCleanup := testClientHelper().CortexAgent.CreateWithId(t, agentId)
		t.Cleanup(agentCleanup)

		on := ownershipGrantOnObject(sdk.ObjectTypeAgent, agentId)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(*on.Object)))
		require.NoError(t, err)

		ownership, err := collections.FindFirst(returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaObjectOwnership.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeAgent, ownership.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeRole, ownership.GrantedTo)
		assert.Equal(t, role.ID().Name(), ownership.GranteeName.Name())

		currentRole := testClientHelper().Context.CurrentRole(t)
		grantOwnershipToRole(t, currentRole, on, nil)
		checkOwnershipOnObjectToRole(t, on, currentRole)
	})

	t.Run("on interactive table - with ownership", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		interactiveTable, interactiveTableCleanup := testClientHelper().Table.CreateInteractiveTable(t)
		t.Cleanup(interactiveTableCleanup)

		on := ownershipGrantOnObject(sdk.ObjectTypeInteractiveTable, interactiveTable.ID())

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(*on.Object)))
		require.NoError(t, err)

		ownership, err := collections.FindFirst(returnedGrants, func(g sdk.Grant) bool { return g.Privilege == sdk.SchemaObjectOwnership.String() })
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeInteractiveTable, ownership.GrantedOn)
		assert.Equal(t, sdk.ObjectTypeRole, ownership.GrantedTo)
		assert.Equal(t, role.ID().Name(), ownership.GranteeName.Name())

		currentRole := testClientHelper().Context.CurrentRole(t)
		grantOwnershipToRole(t, currentRole, on, nil)
		checkOwnershipOnObjectToRole(t, on, currentRole)
	})

	t.Run("on future agents - with ownership", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		roleId := role.ID()

		on := *sdk.NewOwnershipGrantOnRequest().WithFuture(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeAgents).WithInDatabase(testClientHelper().Ids.DatabaseId()))
		to := *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(on, to))
		require.NoError(t, err)

		returnedGrants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithFuture(true).WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleId)))
		require.NoError(t, err)
		require.Len(t, returnedGrants, 1)

		assert.Equal(t, sdk.SchemaObjectOwnership.String(), returnedGrants[0].Privilege)
		assert.Equal(t, sdk.ObjectTypeAgent, returnedGrants[0].GrantOn)
		assert.Equal(t, sdk.ObjectTypeRole, returnedGrants[0].GrantTo)
		assert.Equal(t, roleId, returnedGrants[0].GranteeName)
	})

	t.Run("on pipe - with operate and monitor privileges granted", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		pipeRole, pipeRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(pipeRoleCleanup)

		// Role needs usage on the database and schema to later be able to remove pipe in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())
		// grantPipeRole grants the necessary privileges to a role to be able to create pipe
		grantPipeRole(t, pipeRole, table, stage)

		previousRole := testClientHelper().Context.CurrentRole(t)

		// Use a previously prepared role to create a pipe and grant MONITOR + OPERATE to the previously used role (ACCOUNTADMIN).
		usePreviousRole := testClientHelper().Role.UseRole(t, pipeRole.ID())

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(func() {
			usePreviousRole = testClientHelper().Role.UseRole(t, role.ID())
			defer usePreviousRole()
			pipeCleanup()
		})

		// Grant MONITOR and OPERATE privileges to the role.
		makeAccountRoleOperableOnPipe(t, previousRole, pipe)

		usePreviousRole()

		err := client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(false)))
		require.NoError(t, err)

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())).WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(sdk.Revoke)))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())

		usePreviousRole()

		// REVOKE CURRENT GRANTS removes OPERATE from the current role, so the pipe stays paused.
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
	})

	t.Run("on pipe - with operate privilege granted and copy current grants option", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		pipeRole, pipeRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(pipeRoleCleanup)

		// Role needs usage on the database and schema to later be able to remove pipe in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())
		// grantPipeRole grants the necessary privileges to a role to be able to create pipe
		grantPipeRole(t, pipeRole, table, stage)

		previousRole := testClientHelper().Context.CurrentRole(t)

		// Use a previously prepared role to create a pipe and grant MONITOR + OPERATE to the previously used role (ACCOUNTADMIN).
		usePreviousRole := testClientHelper().Role.UseRole(t, pipeRole.ID())

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(func() {
			usePreviousRole = testClientHelper().Role.UseRole(t, role.ID())
			defer usePreviousRole()
			pipeCleanup()
		})

		// Grant MONITOR and OPERATE privileges to the role.
		makeAccountRoleOperableOnPipe(t, previousRole, pipe)

		usePreviousRole()

		err := client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(false)))
		require.NoError(t, err)

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())).WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(sdk.Copy)))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())

		usePreviousRole()

		// PIPE_EXECUTION_PAUSED was set to FALSE on the pipe before the transfer, so it stays set there.
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStateRunning)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(false).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
	})

	t.Run("on pipe - with ownership, operate and monitor, and copy current grants option, inherited pipe execution paused", func(t *testing.T) {
		pipe, role := createPipeOwnedAndOperableByCurrentRole(t)
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStateRunning)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(false).HasPipeExecutionPausedLevel(sdk.ParameterTypeSnowflakeDefault))

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())).WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(sdk.Copy)))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())

		// The pause and resume would leave PIPE_EXECUTION_PAUSED set on the pipe, so it is unset to be inherited again.
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStateRunning)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(false).HasPipeExecutionPausedLevel(sdk.ParameterTypeSnowflakeDefault))
	})

	t.Run("on pipe - with ownership, operate and monitor, and copy current grants option on paused pipe", func(t *testing.T) {
		pipe, role := createPipeOwnedAndOperableByCurrentRole(t)

		err := client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(true)))
		require.NoError(t, err)
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())).WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(sdk.Copy)))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())

		// A paused pipe is not resumed after the transfer.
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
	})

	t.Run("on pipe - with neither ownership nor operate", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		pipeRole, pipeRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(pipeRoleCleanup)

		// Role needs usage on the database and schema to later be able to remove pipe in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())
		// grantPipeRole grants the necessary privileges to a role to be able to create pipe
		grantPipeRole(t, pipeRole, table, stage)

		// Use a previously prepared role to create a pipe and grant MONITOR + OPERATE to the previously used role (ACCOUNTADMIN).
		usePreviousRole := testClientHelper().Role.UseRole(t, pipeRole.ID())

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(func() {
			usePreviousRole = testClientHelper().Role.UseRole(t, pipeRole.ID())
			defer usePreviousRole()
			pipeCleanup()
		})

		err := client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(false)))
		require.NoError(t, err)

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

		usePreviousRole()

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.ErrorContains(t, err, fmt.Sprintf("Pipe %s not in paused state. To pause pipe run ALTER PIPE %s SET PIPE_EXECUTION_PAUSED=true", pipe.Name, pipe.Name))
	})

	t.Run("on pipe - with neither ownership nor operate on paused pipe", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		pipeRole, pipeRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(pipeRoleCleanup)

		// Role needs usage on the database and schema to later be able to remove pipe in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())
		// grantPipeRole grants the necessary privileges to a role to be able to create pipe
		grantPipeRole(t, pipeRole, table, stage)

		// Use a previously prepared role to create a pipe and grant MONITOR + OPERATE to the previously used role (ACCOUNTADMIN).
		usePreviousRole := testClientHelper().Role.UseRole(t, pipeRole.ID())

		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(func() {
			usePreviousRole = testClientHelper().Role.UseRole(t, role.ID())
			defer usePreviousRole()
			pipeCleanup()
		})

		err := client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(pipe.ID()).WithSet(*sdk.NewPipeSetRequest().WithPipeExecutionPaused(true)))
		require.NoError(t, err)

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStatePaused, pipeExecutionState.ExecutionState)

		usePreviousRole()

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnPipe(pipe), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
	})

	t.Run("on all pipes", func(t *testing.T) {
		pipe, pipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(pipeCleanup)

		secondPipe, secondPipeCleanup := testClientHelper().Pipe.CreatePipe(t, copyStatement)
		t.Cleanup(secondPipeCleanup)

		pipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(pipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStateRunning, pipeExecutionState.ExecutionState)

		secondPipeExecutionState, err := client.SystemFunctions.PipeStatus(ctx, sdk.NewPipeStatusRequest(*sdk.NewPipeStatusArgumentsRequest(secondPipe.ID())))
		require.NoError(t, err)
		require.Equal(t, sdk.PipeExecutionStateRunning, secondPipeExecutionState.ExecutionState)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		onAllPipesInSchema := *sdk.NewOwnershipGrantOnRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypePipes).WithInSchema(testClientHelper().Ids.SchemaId()))
		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(onAllPipesInSchema, *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)

		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), role.ID())
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(secondPipe), role.ID())

		currentRole := testClientHelper().Context.CurrentRole(t)
		grantOwnershipToRole(t, currentRole, onAllPipesInSchema, nil)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(pipe), currentRole)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnPipe(secondPipe), currentRole)

		// Ownership on all pipes is granted pipe by pipe, the same way as on a single pipe. Without OPERATE, the pipes stay paused.
		checkPipeExecutionState(t, pipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, pipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
		checkPipeExecutionState(t, secondPipe.ID(), sdk.PipeExecutionStatePaused)
		assertThatObject(t, objectparametersassert.PipeParameters(t, secondPipe.ID()).HasPipeExecutionPaused(true).HasPipeExecutionPausedLevel(sdk.ParameterTypePipe))
	})

	t.Run("on task - with ownership", func(t *testing.T) {
		task, taskCleanup := testClientHelper().Task.CreateWithSchedule(t)
		t.Cleanup(taskCleanup)

		err := client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(task.ID()).WithResume(true))
		require.NoError(t, err)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		task, err = client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, task.State)

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnTask(task), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnTask(task), role.ID())

		task, err = client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateSuspended, task.State)
	})

	t.Run("on task - without ownership and operate", func(t *testing.T) {
		taskRole, taskRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(taskRoleCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		// Role needs usage on the database and schema to later be able to remove task in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())

		// grantTaskRole grants the necessary privileges to a role to be able to create task
		grantTaskRole(t, taskRole.ID())

		// Use a previously prepared role to create a task
		usePreviousRole := testClientHelper().Role.UseRole(t, taskRole.ID())

		task, taskCleanup := testClientHelper().Task.CreateWithSchedule(t)
		t.Cleanup(func() {
			usePreviousRole := testClientHelper().Role.UseRole(t, taskRole.ID())
			defer usePreviousRole()
			taskCleanup()
		})

		err := client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(task.ID()).WithResume(true))
		require.NoError(t, err)

		usePreviousRole()

		task, err = client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, task.State)

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnTask(task), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.ErrorContains(t, err, "Unable to update graph with root task") // cannot suspend the root task without the ownership or operate privileges
	})

	t.Run("on task - with operate and execute task", func(t *testing.T) {
		taskRole, taskRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(taskRoleCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		// Role needs usage on the database and schema to later be able to remove task in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())

		// grantTaskRole grants the necessary privileges to a role to be able to create task
		grantTaskRole(t, taskRole.ID())

		currentRole := testClientHelper().Context.CurrentRole(t)
		grantTaskRole(t, currentRole)

		// Use a previously prepared role to create a task
		usePreviousRole := testClientHelper().Role.UseRole(t, taskRole.ID())

		task, taskCleanup := testClientHelper().Task.CreateWithSchedule(t)
		t.Cleanup(taskCleanup)

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(currentRole).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeOperate})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypeTask, Name: task.ID()}))))
		require.NoError(t, err)

		err = client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(task.ID()).WithResume(true))
		require.NoError(t, err)

		usePreviousRole()

		t.Cleanup(func() {
			currentRole := testClientHelper().Context.CurrentRole(t)
			grantOwnershipToRole(t, currentRole, ownershipGrantOnTask(task), sdk.Pointer(sdk.Revoke))
		})

		currentTask, err := client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, currentTask.State)

		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(ownershipGrantOnTask(task), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())).WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(sdk.Copy)))
		require.NoError(t, err)
		checkOwnershipOnObjectToRole(t, ownershipGrantOnTask(task), role.ID())

		currentTask, err = client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, currentTask.State)
	})

	t.Run("on all tasks - with ownership", func(t *testing.T) {
		task, taskCleanup := testClientHelper().Task.CreateWithSchedule(t)
		t.Cleanup(taskCleanup)

		err := client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(task.ID()).WithResume(true))
		require.NoError(t, err)

		secondTask, secondTaskCleanup := testClientHelper().Task.CreateWithSchedule(t)
		t.Cleanup(secondTaskCleanup)

		err = client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(secondTask.ID()).WithResume(true))
		require.NoError(t, err)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		currentTask, err := client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, currentTask.State)

		currentSecondTask, err := client.Tasks.ShowByID(ctx, secondTask.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, currentSecondTask.State)

		onAllTasks := *sdk.NewOwnershipGrantOnRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeTasks).WithInSchema(testClientHelper().Ids.SchemaId()))
		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(onAllTasks, *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())))
		require.NoError(t, err)

		checkOwnershipOnObjectToRole(t, ownershipGrantOnTask(task), role.ID())
		checkOwnershipOnObjectToRole(t, ownershipGrantOnTask(secondTask), role.ID())

		currentTask, err = client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateSuspended, currentTask.State)

		currentSecondTask, err = client.Tasks.ShowByID(ctx, secondTask.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateSuspended, currentSecondTask.State)
	})

	t.Run("on all tasks - with operate", func(t *testing.T) {
		currentRole := testClientHelper().Context.CurrentRole(t)

		taskRole, taskRoleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(taskRoleCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRoleGrantedToCurrentUser(t)
		t.Cleanup(roleCleanup)

		// Role needs usage on the database and schema to later be able to remove task in the cleanup
		grantDatabaseAndSchemaUsage(t, role.ID())

		// grantTaskRole grants the necessary privileges to a role to be able to create task
		grantTaskRole(t, taskRole.ID())
		grantTaskRole(t, role.ID())

		// Use a previously prepared role to create a task
		usePreviousRole := testClientHelper().Role.UseRole(t, taskRole.ID())
		t.Cleanup(usePreviousRole)

		task, taskCleanup := testClientHelper().Task.CreateWithSchedule(t)
		t.Cleanup(taskCleanup)

		secondTask, secondTaskCleanup := testClientHelper().Task.CreateWithAfter(t, task.ID())
		t.Cleanup(secondTaskCleanup)

		err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(currentRole).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeOperate})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypeTask, Name: task.ID()}))))
		require.NoError(t, err)

		err = client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(currentRole).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeOperate})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypeTask, Name: secondTask.ID()}))))
		require.NoError(t, err)

		usePreviousRole()

		err = client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(secondTask.ID()).WithResume(true))
		require.NoError(t, err)

		err = client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(task.ID()).WithResume(true))
		require.NoError(t, err)

		t.Cleanup(func() {
			grantOwnershipToRole(t, currentRole, ownershipGrantOnTask(task), sdk.Pointer(sdk.Revoke))
			grantOwnershipToRole(t, currentRole, ownershipGrantOnTask(secondTask), sdk.Pointer(sdk.Revoke))
		})

		usePreviousRole = testClientHelper().Role.UseRole(t, taskRole.ID())
		t.Cleanup(usePreviousRole)
		currentTask, err := client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, currentTask.State)

		currentSecondTask, err := client.Tasks.ShowByID(ctx, secondTask.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateStarted, currentSecondTask.State)
		usePreviousRole()

		onAllTasks := *sdk.NewOwnershipGrantOnRequest().WithAll(*sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeTasks).WithInSchema(testClientHelper().Ids.SchemaId()))
		err = client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(onAllTasks, *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(role.ID())).WithCurrentGrants(*sdk.NewOwnershipCurrentGrantsRequest(sdk.Copy)))
		require.NoError(t, err)

		checkOwnershipOnObjectToRole(t, ownershipGrantOnTask(task), role.ID())
		checkOwnershipOnObjectToRole(t, ownershipGrantOnTask(secondTask), role.ID())

		usePreviousRole = testClientHelper().Role.UseRole(t, role.ID())
		t.Cleanup(usePreviousRole)
		currentTask, err = client.Tasks.ShowByID(ctx, task.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateSuspended, currentTask.State)

		currentSecondTask, err = client.Tasks.ShowByID(ctx, secondTask.ID())
		require.NoError(t, err)
		require.Equal(t, sdk.TaskStateSuspended, currentSecondTask.State)
	})
}

func TestInt_RevokeOwnership(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// Snowflake only allows revoking OWNERSHIP of future grants (ownership of existing objects can only be
	// transferred with GRANT OWNERSHIP), so all cases below operate on future grants.

	findFutureOwnershipGrant := func(t *testing.T, grants []sdk.Grant, grantee sdk.ObjectIdentifier) (*sdk.Grant, error) {
		t.Helper()
		return collections.FindFirst(grants, func(g sdk.Grant) bool {
			return g.Privilege == sdk.SchemaObjectOwnership.String() && g.GranteeName.Name() == grantee.Name()
		})
	}

	t.Run("validation: revoke on non-future is rejected", func(t *testing.T) {
		err := client.Grants.RevokeOwnership(ctx, sdk.NewRevokeOwnershipRequest(*sdk.NewRevokeOwnershipGrantOnRequest(), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(testClientHelper().Ids.RandomAccountObjectIdentifier())))
		require.Error(t, err)
	})

	t.Run("on future schema object in database from role", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		roleId := role.ID()

		futureExternalTablesInDatabase := *sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeExternalTables).WithInDatabase(testClientHelper().Ids.DatabaseId())

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(*sdk.NewOwnershipGrantOnRequest().WithFuture(futureExternalTablesInDatabase), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)))
		require.NoError(t, err)

		grants, err := testClientHelper().Grant.ShowFutureGrantsInDatabase(t, testClientHelper().Ids.DatabaseId())
		require.NoError(t, err)
		ownershipGrant, err := findFutureOwnershipGrant(t, grants, roleId)
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeExternalTable, ownershipGrant.GrantOn)

		err = client.Grants.RevokeOwnership(ctx, sdk.NewRevokeOwnershipRequest(*sdk.NewRevokeOwnershipGrantOnRequest().WithFuture(futureExternalTablesInDatabase), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)))
		require.NoError(t, err)

		grants, err = testClientHelper().Grant.ShowFutureGrantsInDatabase(t, testClientHelper().Ids.DatabaseId())
		require.NoError(t, err)
		_, err = findFutureOwnershipGrant(t, grants, roleId)
		assert.Error(t, err)
	})

	t.Run("on future schema object in schema from role with cascade", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)
		roleId := role.ID()

		futureExternalTablesInSchema := *sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeExternalTables).WithInSchema(testClientHelper().Ids.SchemaId())

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(*sdk.NewOwnershipGrantOnRequest().WithFuture(futureExternalTablesInSchema), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)))
		require.NoError(t, err)

		grants, err := testClientHelper().Grant.ShowFutureGrantsInSchema(t, testClientHelper().Ids.SchemaId())
		require.NoError(t, err)
		_, err = findFutureOwnershipGrant(t, grants, roleId)
		require.NoError(t, err)

		err = client.Grants.RevokeOwnership(ctx, sdk.NewRevokeOwnershipRequest(*sdk.NewRevokeOwnershipGrantOnRequest().WithFuture(futureExternalTablesInSchema), *sdk.NewOwnershipGrantToRequest().WithAccountRoleName(roleId)).WithCascade(true))
		require.NoError(t, err)

		grants, err = testClientHelper().Grant.ShowFutureGrantsInSchema(t, testClientHelper().Ids.SchemaId())
		require.NoError(t, err)
		_, err = findFutureOwnershipGrant(t, grants, roleId)
		assert.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("on future schema object in database from database role with restrict", func(t *testing.T) {
		databaseRole, databaseRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(databaseRoleCleanup)
		databaseRoleId := testClientHelper().Ids.NewDatabaseObjectIdentifier(databaseRole.Name)

		futureExternalTablesInDatabase := *sdk.NewGrantOnSchemaObjectInRequest(sdk.PluralObjectTypeExternalTables).WithInDatabase(testClientHelper().Ids.DatabaseId())

		err := client.Grants.GrantOwnership(ctx, sdk.NewGrantOwnershipRequest(*sdk.NewOwnershipGrantOnRequest().WithFuture(futureExternalTablesInDatabase), *sdk.NewOwnershipGrantToRequest().WithDatabaseRoleName(databaseRoleId)))
		require.NoError(t, err)

		grants, err := testClientHelper().Grant.ShowFutureGrantsInDatabase(t, testClientHelper().Ids.DatabaseId())
		require.NoError(t, err)
		ownershipGrant, err := findFutureOwnershipGrant(t, grants, databaseRoleId)
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeExternalTable, ownershipGrant.GrantOn)

		err = client.Grants.RevokeOwnership(ctx, sdk.NewRevokeOwnershipRequest(*sdk.NewRevokeOwnershipGrantOnRequest().WithFuture(futureExternalTablesInDatabase), *sdk.NewOwnershipGrantToRequest().WithDatabaseRoleName(databaseRoleId)).WithRestrict(true))
		require.NoError(t, err)

		grants, err = testClientHelper().Grant.ShowFutureGrantsInDatabase(t, testClientHelper().Ids.DatabaseId())
		require.NoError(t, err)
		_, err = findFutureOwnershipGrant(t, grants, databaseRoleId)
		assert.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})
}

func TestInt_ShowGrants(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	shareTest, shareCleanup := testClientHelper().Share.Create(t)
	t.Cleanup(shareCleanup)

	err := client.Grants.GrantPrivilegeToShare(ctx, sdk.NewGrantPrivilegeToShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
	require.NoError(t, err)
	t.Cleanup(func() {
		err = client.Grants.RevokePrivilegeFromShare(ctx, sdk.NewRevokePrivilegeFromShareRequest(shareTest.ID()).WithPrivileges([]sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}).WithOn(*sdk.NewShareGrantOnRequest().WithDatabase(testClientHelper().Ids.DatabaseId())))
		require.NoError(t, err)
	})

	t.Run("without options", func(t *testing.T) {
		_, err := client.Grants.Show(ctx, nil)
		require.NoError(t, err)
	})

	t.Run("with options", func(t *testing.T) {
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOn(*sdk.NewShowGrantsOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeDatabase,
			Name:       testClientHelper().Ids.DatabaseId(),
		})))
		require.NoError(t, err)
		assert.LessOrEqual(t, 2, len(grants))
	})

	t.Run("handles unquoted granted object names", func(t *testing.T) {
		// This name is returned as unquoted from Snowflake
		name := "G6TM2"
		table, tableCleanup := testClientHelper().Table.CreateWithName(t, name)
		t.Cleanup(tableCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		on := *sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{
			ObjectType: sdk.ObjectTypeTable,
			Name:       table.ID(),
		}))
		err = client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(role.ID()).WithPrivileges(privileges).WithOn(on))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(role.ID())))
		require.NoError(t, err)
		assert.Equal(t, table.ID().FullyQualifiedName(), grants[0].Name.FullyQualifiedName())
	})

	t.Run("grants to APPLICATION are handled correctly", func(t *testing.T) {
		role, roleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(roleCleanup)

		testClientHelper().Grant.GrantDatabaseRoleToApplication(t, role.ID(), testClientHelper().Ids.SnowflakeApplicationId())

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOf(*sdk.NewShowGrantsOfRequest().WithDatabaseRole(role.ID())))
		require.NoError(t, err)
		assert.Equal(t, sdk.ObjectTypeApplication, grants[0].GrantedTo)
		assert.Equal(t, testClientHelper().Ids.SnowflakeApplicationId().Name(), grants[0].GranteeName.Name())
	})

	t.Run("grantee name of a database role granted to another database role is fully qualified", func(t *testing.T) {
		// SHOW GRANTS OF DATABASE ROLE returns the grantee database role without the database prefix.
		// The grantee identifier must stay fully qualified, otherwise the grant_database_role
		// resource cannot match the grant on read/import and is perpetually recreated.
		// A database role can only be granted to another database role in the same database, so the child
		// and parent roles are created in the same database (CreateDatabaseRole uses the same one).
		childRole, childRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(childRoleCleanup)

		parentRole, parentRoleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(parentRoleCleanup)

		err := client.DatabaseRoles.Grant(ctx, sdk.NewGrantDatabaseRoleRequest(childRole.ID(), *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(parentRole.ID())))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithOf(*sdk.NewShowGrantsOfRequest().WithDatabaseRole(childRole.ID())))
		require.NoError(t, err)
		require.Len(t, grants, 1)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, grants[0].GrantedTo)
		assert.Equal(t, parentRole.ID().FullyQualifiedName(), grants[0].GranteeName.FullyQualifiedName())
	})

	t.Run("show inherited grants in database", func(t *testing.T) {
		database, databaseCleanup := testClientHelper().Database.CreateDatabase(t)
		t.Cleanup(databaseCleanup)

		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		err := client.Grants.GrantInheritedPrivilegesToAccountRole(ctx, sdk.NewGrantInheritedPrivilegesToAccountRoleRequest(sdk.PluralObjectTypeTables, *sdk.NewInheritedAccountRoleGrantInRequest().WithDatabase(database.ID()), role.ID()).WithPrivileges(*sdk.NewInheritedAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})))
		require.NoError(t, err)

		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithInherited(true).WithIn(*sdk.NewShowGrantsInRequest().WithDatabase(database.ID())))
		require.NoError(t, err)
		require.Len(t, grants, 1)
		grant := grants[0]
		assert.Equal(t, sdk.SchemaObjectPrivilegeSelect.String(), grant.Privilege)
		assert.Equal(t, sdk.ObjectTypeTable, grant.GrantedOn)
		assert.Empty(t, grant.Name)
		assert.Equal(t, sdk.ObjectTypeRole, grant.GrantedTo)
		assert.Equal(t, role.ID().Name(), grant.GranteeName.Name())
		// The "is_inherited" column is absent for the SHOW INHERITED GRANTS IN ... syntax.
		require.Nil(t, grant.IsInherited)
		require.NotNil(t, grant.InheritedFrom)
		assert.Equal(t, sdk.GrantInheritedFromDatabase, *grant.InheritedFrom)
		require.NotNil(t, grant.InheritedFromDatabase)
		assert.Equal(t, database.ID().Name(), *grant.InheritedFromDatabase)
		assert.Nil(t, grant.InheritedFromSchema)
	})
}

// proves https://github.com/snowflakedb/terraform-provider-snowflake/issues/5087 is fixed
func TestInt_ShowGrants_DMFsWithTableArgument(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	role, roleCleanup := testClientHelper().Role.CreateRole(t)
	t.Cleanup(roleCleanup)

	functionId, functionCleanup := testClientHelper().DataMetricFunctionClient.CreateWithArguments(
		t,
		[]string{"ARG_T TABLE(ARG_C DATE)"},
		[]string{"TABLE(DATE)"},
	)
	t.Cleanup(functionCleanup)

	err := client.Grants.GrantPrivilegesToAccountRole(ctx, sdk.NewGrantPrivilegesToAccountRoleRequest(role.ID()).WithPrivileges(*sdk.NewAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeUsage})).WithOn(*sdk.NewAccountRoleGrantOnRequest().WithSchemaObject(*sdk.NewGrantOnSchemaObjectRequest().WithSchemaObject(sdk.Object{ObjectType: sdk.ObjectTypeFunction, Name: functionId}))))
	require.NoError(t, err)

	grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(role.ID())))
	require.NoError(t, err)

	functionGrant, err := collections.FindFirst[sdk.Grant](grants, func(g sdk.Grant) bool {
		return g.Privilege == sdk.SchemaObjectPrivilegeUsage.String() && g.GrantedOn == sdk.ObjectTypeFunction
	})
	require.NoError(t, err)
	assert.Contains(t, functionGrant.Name.FullyQualifiedName(), "TABLE(DATE)")
}

func TestInt_GrantAndRevokeInheritedPrivilegesToAccountRole(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	databaseId := testClientHelper().Ids.DatabaseId()
	schemaId := testClientHelper().Ids.SchemaId()

	t.Run("on all warehouses in account", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewInheritedAccountRoleGrantPrivilegesRequest().WithAccountObjectPrivileges([]sdk.AccountObjectPrivilege{sdk.AccountObjectPrivilegeUsage})
		in := *sdk.NewInheritedAccountRoleGrantInRequest().WithAccount(true)

		err := client.Grants.GrantInheritedPrivilegesToAccountRole(ctx, sdk.NewGrantInheritedPrivilegesToAccountRoleRequest(sdk.PluralObjectTypeWarehouses, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)

		grant := findInheritedGrant(t, *sdk.NewShowGrantsToRequest().WithRole(role.ID()), sdk.AccountObjectPrivilegeUsage.String())
		assert.Equal(t, sdk.AccountObjectPrivilegeUsage.String(), grant.Privilege)
		assert.Equal(t, sdk.ObjectTypeWarehouse, grant.GrantedOn)
		assert.Empty(t, grant.Name)
		assert.Equal(t, sdk.ObjectTypeRole, grant.GrantedTo)
		assert.Equal(t, role.ID().Name(), grant.GranteeName.Name())
		require.NotNil(t, grant.IsInherited)
		assert.True(t, *grant.IsInherited)
		require.NotNil(t, grant.InheritedFrom)
		assert.Equal(t, sdk.GrantInheritedFromAccount, *grant.InheritedFrom)
		assert.Nil(t, grant.InheritedFromDatabase)
		assert.Nil(t, grant.InheritedFromSchema)

		err = client.Grants.RevokeInheritedPrivilegesFromAccountRole(ctx, sdk.NewRevokeInheritedPrivilegesFromAccountRoleRequest(sdk.PluralObjectTypeWarehouses, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)
		assertNoInheritedGrants(t, *sdk.NewShowGrantsToRequest().WithRole(role.ID()))
	})

	t.Run("on all tables in database", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewInheritedAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		in := *sdk.NewInheritedAccountRoleGrantInRequest().WithDatabase(databaseId)

		err := client.Grants.GrantInheritedPrivilegesToAccountRole(ctx, sdk.NewGrantInheritedPrivilegesToAccountRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)

		grant := findInheritedGrant(t, *sdk.NewShowGrantsToRequest().WithRole(role.ID()), sdk.SchemaObjectPrivilegeSelect.String())
		assert.Equal(t, sdk.SchemaObjectPrivilegeSelect.String(), grant.Privilege)
		assert.Equal(t, sdk.ObjectTypeTable, grant.GrantedOn)
		assert.Empty(t, grant.Name)
		assert.Equal(t, sdk.ObjectTypeRole, grant.GrantedTo)
		assert.Equal(t, role.ID().Name(), grant.GranteeName.Name())
		require.NotNil(t, grant.IsInherited)
		assert.True(t, *grant.IsInherited)
		require.NotNil(t, grant.InheritedFrom)
		assert.Equal(t, sdk.GrantInheritedFromDatabase, *grant.InheritedFrom)
		require.NotNil(t, grant.InheritedFromDatabase)
		assert.Equal(t, databaseId.Name(), *grant.InheritedFromDatabase)
		assert.Nil(t, grant.InheritedFromSchema)

		err = client.Grants.RevokeInheritedPrivilegesFromAccountRole(ctx, sdk.NewRevokeInheritedPrivilegesFromAccountRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)
		assertNoInheritedGrants(t, *sdk.NewShowGrantsToRequest().WithRole(role.ID()))
	})

	t.Run("on all tables in schema", func(t *testing.T) {
		role, roleCleanup := testClientHelper().Role.CreateRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewInheritedAccountRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeInsert})
		in := *sdk.NewInheritedAccountRoleGrantInRequest().WithSchema(schemaId)

		err := client.Grants.GrantInheritedPrivilegesToAccountRole(ctx, sdk.NewGrantInheritedPrivilegesToAccountRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)

		grant := findInheritedGrant(t, *sdk.NewShowGrantsToRequest().WithRole(role.ID()), sdk.SchemaObjectPrivilegeInsert.String())
		assert.Equal(t, sdk.SchemaObjectPrivilegeInsert.String(), grant.Privilege)
		assert.Equal(t, sdk.ObjectTypeTable, grant.GrantedOn)
		assert.Empty(t, grant.Name)
		assert.Equal(t, sdk.ObjectTypeRole, grant.GrantedTo)
		assert.Equal(t, role.ID().Name(), grant.GranteeName.Name())
		require.NotNil(t, grant.IsInherited)
		assert.True(t, *grant.IsInherited)
		require.NotNil(t, grant.InheritedFrom)
		assert.Equal(t, sdk.GrantInheritedFromSchema, *grant.InheritedFrom)
		require.NotNil(t, grant.InheritedFromDatabase)
		assert.Equal(t, databaseId.Name(), *grant.InheritedFromDatabase)
		require.NotNil(t, grant.InheritedFromSchema)
		assert.Equal(t, schemaId.Name(), *grant.InheritedFromSchema)

		err = client.Grants.RevokeInheritedPrivilegesFromAccountRole(ctx, sdk.NewRevokeInheritedPrivilegesFromAccountRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)
		assertNoInheritedGrants(t, *sdk.NewShowGrantsToRequest().WithRole(role.ID()))
	})
}

func TestInt_GrantAndRevokeInheritedPrivilegesToDatabaseRole(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	databaseId := testClientHelper().Ids.DatabaseId()
	schemaId := testClientHelper().Ids.SchemaId()

	t.Run("on all tables in database", func(t *testing.T) {
		role, roleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewInheritedDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeSelect})
		in := *sdk.NewInheritedDatabaseRoleGrantInRequest().WithDatabase(databaseId)

		err := client.Grants.GrantInheritedPrivilegesToDatabaseRole(ctx, sdk.NewGrantInheritedPrivilegesToDatabaseRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)

		grant := findInheritedGrant(t, *sdk.NewShowGrantsToRequest().WithDatabaseRole(role.ID()), sdk.SchemaObjectPrivilegeSelect.String())
		assert.Equal(t, sdk.SchemaObjectPrivilegeSelect.String(), grant.Privilege)
		assert.Equal(t, sdk.ObjectTypeTable, grant.GrantedOn)
		assert.Empty(t, grant.Name)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, grant.GrantedTo)
		assert.Equal(t, role.ID().Name(), grant.GranteeName.Name())
		require.NotNil(t, grant.IsInherited)
		assert.True(t, *grant.IsInherited)
		require.NotNil(t, grant.InheritedFrom)
		assert.Equal(t, sdk.GrantInheritedFromDatabase, *grant.InheritedFrom)
		require.NotNil(t, grant.InheritedFromDatabase)
		assert.Equal(t, databaseId.Name(), *grant.InheritedFromDatabase)
		assert.Nil(t, grant.InheritedFromSchema)

		err = client.Grants.RevokeInheritedPrivilegesFromDatabaseRole(ctx, sdk.NewRevokeInheritedPrivilegesFromDatabaseRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)
		assertNoInheritedGrants(t, *sdk.NewShowGrantsToRequest().WithDatabaseRole(role.ID()))
	})

	t.Run("on all tables in schema", func(t *testing.T) {
		role, roleCleanup := testClientHelper().DatabaseRole.CreateDatabaseRole(t)
		t.Cleanup(roleCleanup)

		privileges := *sdk.NewInheritedDatabaseRoleGrantPrivilegesRequest().WithSchemaObjectPrivileges([]sdk.SchemaObjectPrivilege{sdk.SchemaObjectPrivilegeInsert})
		in := *sdk.NewInheritedDatabaseRoleGrantInRequest().WithSchema(schemaId)

		err := client.Grants.GrantInheritedPrivilegesToDatabaseRole(ctx, sdk.NewGrantInheritedPrivilegesToDatabaseRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)

		grant := findInheritedGrant(t, *sdk.NewShowGrantsToRequest().WithDatabaseRole(role.ID()), sdk.SchemaObjectPrivilegeInsert.String())
		assert.Equal(t, sdk.SchemaObjectPrivilegeInsert.String(), grant.Privilege)
		assert.Equal(t, sdk.ObjectTypeTable, grant.GrantedOn)
		assert.Empty(t, grant.Name)
		assert.Equal(t, sdk.ObjectTypeDatabaseRole, grant.GrantedTo)
		assert.Equal(t, role.ID().Name(), grant.GranteeName.Name())
		require.NotNil(t, grant.IsInherited)
		assert.True(t, *grant.IsInherited)
		require.NotNil(t, grant.InheritedFrom)
		assert.Equal(t, sdk.GrantInheritedFromSchema, *grant.InheritedFrom)
		require.NotNil(t, grant.InheritedFromDatabase)
		assert.Equal(t, databaseId.Name(), *grant.InheritedFromDatabase)
		require.NotNil(t, grant.InheritedFromSchema)
		assert.Equal(t, schemaId.Name(), *grant.InheritedFromSchema)

		err = client.Grants.RevokeInheritedPrivilegesFromDatabaseRole(ctx, sdk.NewRevokeInheritedPrivilegesFromDatabaseRoleRequest(sdk.PluralObjectTypeTables, in, role.ID()).WithPrivileges(privileges))
		require.NoError(t, err)
		assertNoInheritedGrants(t, *sdk.NewShowGrantsToRequest().WithDatabaseRole(role.ID()))
	})
}

func findInheritedGrant(t *testing.T, to sdk.ShowGrantsToRequest, privilege string) *sdk.Grant {
	t.Helper()
	client := testClient(t)
	ctx := testContext(t)
	grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(to))
	require.NoError(t, err)
	grant, err := collections.FindFirst(grants, func(g sdk.Grant) bool {
		return g.IsInherited != nil && *g.IsInherited && g.Privilege == privilege
	})
	require.NoError(t, err)
	return grant
}

func assertNoInheritedGrants(t *testing.T, to sdk.ShowGrantsToRequest) {
	t.Helper()
	client := testClient(t)
	ctx := testContext(t)
	grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().WithTo(to))
	require.NoError(t, err)
	for _, grant := range grants {
		require.NotNil(t, grant.IsInherited)
		assert.False(t, *grant.IsInherited)
	}
}

func grantsToPrivileges(grants []sdk.Grant) []string {
	privileges := make([]string, len(grants))
	for i, grant := range grants {
		privileges[i] = grant.Privilege
	}
	return privileges
}
