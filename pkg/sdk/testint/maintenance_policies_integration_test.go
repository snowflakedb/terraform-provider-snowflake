//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_MaintenancePolicies(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	const (
		defaultSchedule = helpers.MaintenancePolicySchedule
		otherSchedule   = "USING CRON 0 3 * * SUN America/Los_Angeles"
	)

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		policy, cleanup := testClientHelper().MaintenancePolicy.Create(t)
		t.Cleanup(cleanup)
		return policy.ID()
	}

	createWithId := func(t *testing.T, id sdk.SchemaObjectIdentifier) {
		t.Helper()
		_, cleanup := testClientHelper().MaintenancePolicy.CreateWithRequest(t, sdk.NewCreateMaintenancePolicyRequest(id, defaultSchedule))
		t.Cleanup(cleanup)
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.MaintenancePolicies.Create(ctx, sdk.NewCreateMaintenancePolicyRequest(id, defaultSchedule))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().MaintenancePolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.MaintenancePolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("MAINTENANCE_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasOwnerRoleType("ROLE").
			HasOptions("").
			HasNoSetOn(),
		)
		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasOwnerRoleType("ROLE").
			HasComment("").
			HasSchedule(defaultSchedule),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.MaintenancePolicies.Create(ctx, sdk.NewCreateMaintenancePolicyRequest(id, otherSchedule).
			WithIfNotExists(true).
			WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().MaintenancePolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.MaintenancePolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("MAINTENANCE_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasOwnerRoleType("ROLE").
			HasComment(comment).
			HasSchedule(otherSchedule),
		)

		err = client.MaintenancePolicies.Create(ctx, sdk.NewCreateMaintenancePolicyRequest(id, defaultSchedule).
			WithIfNotExists(true))
		require.NoError(t, err)
		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasSchedule(otherSchedule),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.MaintenancePolicies.Create(ctx, sdk.NewCreateMaintenancePolicyRequest(id, otherSchedule).
			WithOrReplace(true).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.MaintenancePolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasComment(comment).
			HasSchedule(otherSchedule),
		)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.MaintenancePolicies.Alter(ctx, sdk.NewAlterMaintenancePolicyRequest(id).
			WithSet(*sdk.NewMaintenancePolicySetRequest().
				WithSchedule(otherSchedule).
				WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.MaintenancePolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasComment(comment).
			HasSchedule(otherSchedule),
		)

		err = client.MaintenancePolicies.Alter(ctx, sdk.NewAlterMaintenancePolicyRequest(id).
			WithUnset(*sdk.NewMaintenancePolicyUnsetRequest().
				WithComment(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.MaintenancePolicy(t, id).
			HasComment(""),
		)
		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasComment("").
			HasSchedule(otherSchedule),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.MaintenancePolicies.Alter(ctx, sdk.NewAlterMaintenancePolicyRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewMaintenancePolicySetRequest().WithComment(random.Comment())))
		require.NoError(t, err)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.MaintenancePolicies.Drop(ctx, sdk.NewDropMaintenancePolicyRequest(id))
		require.NoError(t, err)
		_, err = client.MaintenancePolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.MaintenancePolicies.Drop(ctx, sdk.NewDropMaintenancePolicyRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.MaintenancePolicies.Drop(ctx, sdk.NewDropMaintenancePolicyRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.MaintenancePolicies.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.MaintenancePolicies.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.MaintenancePolicies.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})

	t.Run("show: like, in, starts with, and limit", func(t *testing.T) {
		db, dbCleanup := testClientHelper().Database.CreateDatabase(t)
		t.Cleanup(dbCleanup)
		schema, schemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, db.ID())
		t.Cleanup(schemaCleanup)
		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, db.ID())
		t.Cleanup(otherSchemaCleanup)

		prefix := random.AlphaN(6)
		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id2 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id3 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(otherSchema.ID())
		createWithId(t, id1)
		createWithId(t, id2)
		createWithId(t, id3)

		byLike, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.MaintenancePolicyFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()).
			HasKind("MAINTENANCE_POLICY"),
		)

		inSchema, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}))
		require.NoError(t, err)
		require.Len(t, inSchema, 2)

		inDatabase, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Database: db.ID()}}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 3)

		inAccount, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Account: sdk.Bool(true)}}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)

		startsWith, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Database: db.ID()}}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, startsWith, 2)

		limited, err := client.MaintenancePolicies.Show(ctx, sdk.NewShowMaintenancePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, limited, 1)
	})

	t.Run("show by id: same name in different schemas", func(t *testing.T) {
		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(otherSchemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), otherSchema.ID())
		createWithId(t, id1)
		createWithId(t, id2)

		assertThatObject(t, objectassert.MaintenancePolicy(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()),
		)
		assertThatObject(t, objectassert.MaintenancePolicy(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()),
		)
	})

	t.Run("show by id safely: existing", func(t *testing.T) {
		id := createBasic(t)

		policy, err := client.MaintenancePolicies.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.MaintenancePolicyFromObject(t, policy).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()),
		)
	})

	t.Run("show by id safely: non-existing", func(t *testing.T) {
		_, err := client.MaintenancePolicies.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		assertThatObject(t, objectassert.MaintenancePolicyDetails(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasOwnerRoleType("ROLE").
			HasComment("").
			HasSchedule(defaultSchedule),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.MaintenancePolicies.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})
}
