//go:build account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// An account can have one maintenance policy attached, so these tests change the account and have to run on their own.
func TestInt_MaintenancePolicies_On(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	showOnAccount := func(t *testing.T) []sdk.MaintenancePolicy {
		t.Helper()
		policies, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		return policies
	}

	showOnApplication := func(t *testing.T, applicationId sdk.AccountObjectIdentifier) []sdk.MaintenancePolicy {
		t.Helper()
		policies, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().WithOn(sdk.OnWithApplication{Application: applicationId}))
		require.NoError(t, err)
		return policies
	}

	requireNoPolicyOnAccount := func(t *testing.T) {
		t.Helper()
		require.Empty(t, showOnAccount(t), "the account already has a maintenance policy attached, and only one is allowed")
	}

	t.Run("show: on account", func(t *testing.T) {
		requireNoPolicyOnAccount(t)

		policy, policyCleanup := testClientHelper().MaintenancePolicy.Create(t)
		t.Cleanup(policyCleanup)

		detach := testClientHelper().MaintenancePolicy.AttachToAccount(t, policy.ID())
		t.Cleanup(detach)

		onAccount := showOnAccount(t)
		require.Len(t, onAccount, 1)
		assertThatObject(t, objectassert.MaintenancePolicyFromObject(t, &onAccount[0]).
			HasName(policy.Name).
			HasDatabaseName(policy.DatabaseName).
			HasSchemaName(policy.SchemaName).
			HasKind("MAINTENANCE_POLICY").
			HasOptions(`{"target_scopes":["APPLICATIONS"]}`).
			HasSetOn("ACCOUNT"),
		)

		// LIKE goes before ON, and ON ... LIKE is a SQL compilation error.
		byLike, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(policy.Name)}).
			WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)

		byLikeNoMatch, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String("non_matching_pattern")}).
			WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Empty(t, byLikeNoMatch)

		byStartsWith, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}).
			WithStartsWith(policy.Name[:3]))
		require.NoError(t, err)
		require.Len(t, byStartsWith, 1)

		byStartsWithNoMatch, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}).
			WithStartsWith("non_matching_prefix"))
		require.NoError(t, err)
		require.Empty(t, byStartsWithNoMatch)

		limited, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithOn(sdk.OnWithApplication{Account: sdk.Bool(true)}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, limited, 1)

		detach()
		require.Empty(t, showOnAccount(t))
	})

	t.Run("show: on application", func(t *testing.T) {
		requireNoPolicyOnAccount(t)

		application, applicationCleanup := testClientHelper().Application.CreateApplicationWithMinimalSetup(t)
		t.Cleanup(applicationCleanup)
		applicationId := application.ID()
		require.Empty(t, showOnApplication(t, applicationId))

		policy, policyCleanup := testClientHelper().MaintenancePolicy.Create(t)
		t.Cleanup(policyCleanup)

		detach := testClientHelper().MaintenancePolicy.AttachToApplication(t, applicationId, policy.ID())
		t.Cleanup(detach)

		onApplication := showOnApplication(t, applicationId)
		require.Len(t, onApplication, 1)
		assertThatObject(t, objectassert.MaintenancePolicyFromObject(t, &onApplication[0]).
			HasName(policy.Name).
			HasDatabaseName(policy.DatabaseName).
			HasSchemaName(policy.SchemaName).
			HasKind("MAINTENANCE_POLICY").
			HasOptions("").
			HasSetOn("APPLICATION"),
		)

		// A policy attached to the application is not attached to the account.
		require.Empty(t, showOnAccount(t))

		byLike, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(policy.Name)}).
			WithOn(sdk.OnWithApplication{Application: applicationId}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)

		detach()
		require.Empty(t, showOnApplication(t, applicationId))
	})

	t.Run("show: on application with the policy attached to the account", func(t *testing.T) {
		requireNoPolicyOnAccount(t)

		application, applicationCleanup := testClientHelper().Application.CreateApplicationWithMinimalSetup(t)
		t.Cleanup(applicationCleanup)
		applicationId := application.ID()
		policy, policyCleanup := testClientHelper().MaintenancePolicy.Create(t)
		t.Cleanup(policyCleanup)

		detach := testClientHelper().MaintenancePolicy.AttachToAccount(t, policy.ID())
		t.Cleanup(detach)

		onApplication := showOnApplication(t, applicationId)
		require.Len(t, onApplication, 1)
		assertThatObject(t, objectassert.MaintenancePolicyFromObject(t, &onApplication[0]).
			HasName(policy.Name).
			HasSetOn("ACCOUNT"),
		)
	})

	t.Run("show: on a non-existing application", func(t *testing.T) {
		_, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithOn(sdk.OnWithApplication{Application: testClientHelper().Ids.RandomAccountObjectIdentifier()}))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})
}

func TestInt_MaintenancePolicies_InApplicationPackage(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	applicationPackage, packageCleanup := testClientHelper().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(packageCleanup)

	showInPackage := func(t *testing.T) []sdk.MaintenancePolicy {
		t.Helper()
		policies, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithIn(sdk.ExtendedIn{ApplicationPackage: applicationPackage.ID()}))
		require.NoError(t, err)
		return policies
	}

	t.Run("show: in application package", func(t *testing.T) {
		require.Empty(t, showInPackage(t))

		schema, schemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, applicationPackage.ID())
		t.Cleanup(schemaCleanup)
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		_, policyCleanup := testClientHelper().MaintenancePolicy.CreateWithRequest(t, sdk.NewCreateMaintenancePolicyRequest(id, helpers.MaintenancePolicySchedule))
		t.Cleanup(policyCleanup)

		inPackage := showInPackage(t)
		require.Len(t, inPackage, 1)
		assertThatObject(t, objectassert.MaintenancePolicyFromObject(t, &inPackage[0]).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("MAINTENANCE_POLICY"),
		)

		// A policy in a schema of a package is found by ShowByID in that schema as well.
		byId, err := client.MaintenancePolicies.ShowByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, id.Name(), byId.Name)
	})

	t.Run("show: in application", func(t *testing.T) {
		application, applicationCleanup := testClientHelper().Application.CreateApplicationWithMinimalSetup(t)
		t.Cleanup(applicationCleanup)

		// IN APPLICATION is accepted, and the policy attached to the application is not contained in it, so only ON APPLICATION lists it.
		policy, policyCleanup := testClientHelper().MaintenancePolicy.Create(t)
		t.Cleanup(policyCleanup)
		detach := testClientHelper().MaintenancePolicy.AttachToApplication(t, application.ID(), policy.ID())
		t.Cleanup(detach)

		inApplication, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithIn(sdk.ExtendedIn{Application: application.ID()}))
		require.NoError(t, err)
		require.Empty(t, inApplication)

		onApplication, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithOn(sdk.OnWithApplication{Application: application.ID()}))
		require.NoError(t, err)
		require.Len(t, onApplication, 1)
	})
}
