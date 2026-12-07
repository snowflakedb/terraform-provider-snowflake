//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_PrivacyPolicies(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	const (
		defaultBody = "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"
		otherBody   = "NO_PRIVACY_POLICY()"
		caseBody    = "CASE WHEN CURRENT_ROLE() = 'ADMIN' THEN NO_PRIVACY_POLICY() ELSE PRIVACY_BUDGET(BUDGET_NAME => 'analysts', BUDGET_LIMIT => 50, MAX_BUDGET_PER_AGGREGATE => 0.1, BUDGET_WINDOW => 'Daily') END"
	)

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		id, cleanup := testClientHelper().PrivacyPolicy.Create(t)
		t.Cleanup(cleanup)
		return id
	}

	createInSchema := func(t *testing.T, id sdk.SchemaObjectIdentifier) {
		t.Helper()
		_, cleanup := testClientHelper().PrivacyPolicy.CreateWithRequest(t, sdk.NewCreatePrivacyPolicyRequest(id, defaultBody))
		t.Cleanup(cleanup)
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.PrivacyPolicies.Create(ctx, sdk.NewCreatePrivacyPolicyRequest(id, defaultBody))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PrivacyPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.PrivacyPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("PRIVACY_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.PrivacyPolicyDetails(t, id).
			HasName(id.Name()).
			HasSignature("()").
			HasReturnType("PRIVACY_BUDGET").
			HasBody(defaultBody),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.PrivacyPolicies.Create(ctx, sdk.NewCreatePrivacyPolicyRequest(id, caseBody).
			WithIfNotExists(true).
			WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PrivacyPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.PrivacyPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("PRIVACY_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.PrivacyPolicyDetails(t, id).
			HasName(id.Name()).
			HasSignature("()").
			HasReturnType("PRIVACY_BUDGET").
			HasBody(caseBody),
		)

		err = client.PrivacyPolicies.Create(ctx, sdk.NewCreatePrivacyPolicyRequest(id, otherBody).
			WithIfNotExists(true))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PrivacyPolicyDetails(t, id).
			HasBody(caseBody),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)

		comment := random.Comment()
		err := client.PrivacyPolicies.Create(ctx, sdk.NewCreatePrivacyPolicyRequest(id, otherBody).
			WithOrReplace(true).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.PrivacyPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.PrivacyPolicyDetails(t, id).
			HasBody(otherBody),
		)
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
		createInSchema(t, id1)
		createInSchema(t, id2)
		createInSchema(t, id3)

		byLike, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.PrivacyPolicyFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()).
			HasKind("PRIVACY_POLICY"),
		)

		inSchema, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}))
		require.NoError(t, err)
		require.Len(t, inSchema, 2)

		inDatabase, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Database: db.ID()}}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 3)

		inAccount, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Account: sdk.Bool(true)}}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)

		startsWith, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Database: db.ID()}}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, startsWith, 2)

		limited, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, limited, 1)
	})

	t.Run("show: in application package", func(t *testing.T) {
		applicationPackage, packageCleanup := testClientHelper().ApplicationPackage.CreateApplicationPackage(t)
		t.Cleanup(packageCleanup)

		showInPackage := func() []sdk.PrivacyPolicy {
			policies, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
				WithIn(sdk.ExtendedIn{ApplicationPackage: applicationPackage.ID()}))
			require.NoError(t, err)
			return policies
		}
		require.Empty(t, showInPackage())

		schema, schemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, applicationPackage.ID())
		t.Cleanup(schemaCleanup)

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		_, policyCleanup := testClientHelper().PrivacyPolicy.CreateWithRequest(t, sdk.NewCreatePrivacyPolicyRequest(id, defaultBody))
		t.Cleanup(policyCleanup)

		inPackage := showInPackage()
		require.Len(t, inPackage, 1)
		assertThatObject(t, objectassert.PrivacyPolicyFromObject(t, &inPackage[0]).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("PRIVACY_POLICY"),
		)

		// A policy in a schema of a package is found by ShowByID in that schema as well.
		byId, err := client.PrivacyPolicies.ShowByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, id.Name(), byId.Name)
	})

	t.Run("show: in application", func(t *testing.T) {
		application, applicationCleanup := testClientHelper().Application.CreateApplicationWithMinimalSetup(t)
		t.Cleanup(applicationCleanup)

		// IN APPLICATION is accepted, and a policy outside the application is not contained in it.
		_, policyCleanup := testClientHelper().PrivacyPolicy.CreateWithRequest(t, sdk.NewCreatePrivacyPolicyRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier(), defaultBody))
		t.Cleanup(policyCleanup)

		inApplication, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{Application: application.ID()}))
		require.NoError(t, err)
		require.Empty(t, inApplication)
	})

	t.Run("show: in a non-existing application", func(t *testing.T) {
		_, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{Application: testClientHelper().Ids.RandomAccountObjectIdentifier()}))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("show: in a non-existing application package", func(t *testing.T) {
		_, err := client.PrivacyPolicies.Show(ctx, sdk.NewShowPrivacyPolicyRequest().
			WithIn(sdk.ExtendedIn{ApplicationPackage: testClientHelper().Ids.RandomAccountObjectIdentifier()}))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("show by id: same name in two schemas", func(t *testing.T) {
		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(otherSchemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), otherSchema.ID())
		createInSchema(t, id1)
		createInSchema(t, id2)

		assertThatObject(t, objectassert.PrivacyPolicy(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()),
		)
		assertThatObject(t, objectassert.PrivacyPolicy(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()),
		)
	})

	t.Run("show by id safely: existing", func(t *testing.T) {
		id := createBasic(t)

		policy, err := client.PrivacyPolicies.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.PrivacyPolicyFromObject(t, policy).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()),
		)
	})

	t.Run("show by id safely: non-existing", func(t *testing.T) {
		_, err := client.PrivacyPolicies.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		assertThatObject(t, objectassert.PrivacyPolicyDetails(t, id).
			HasName(id.Name()).
			HasSignature("()").
			HasReturnType("PRIVACY_BUDGET").
			HasBody(defaultBody),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.PrivacyPolicies.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set body", func(t *testing.T) {
		id := createBasic(t)

		err := client.PrivacyPolicies.Alter(ctx, sdk.NewAlterPrivacyPolicyRequest(id).
			WithSet(*sdk.NewPrivacyPolicySetRequest().WithSetBody(caseBody)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PrivacyPolicyDetails(t, id).
			HasBody(caseBody),
		)
	})

	t.Run("alter: set and unset comment", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.PrivacyPolicies.Alter(ctx, sdk.NewAlterPrivacyPolicyRequest(id).
			WithSet(*sdk.NewPrivacyPolicySetRequest().WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PrivacyPolicy(t, id).
			HasComment(comment),
		)

		err = client.PrivacyPolicies.Alter(ctx, sdk.NewAlterPrivacyPolicyRequest(id).
			WithUnset(*sdk.NewPrivacyPolicyUnsetRequest().WithComment(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PrivacyPolicy(t, id).
			HasComment(""),
		)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.PrivacyPolicies.Alter(ctx, sdk.NewAlterPrivacyPolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PrivacyPolicy.DropFunc(t, newId))

		_, err = client.PrivacyPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)

		assertThatObject(t, objectassert.PrivacyPolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()).
			HasKind("PRIVACY_POLICY"),
		)
	})

	t.Run("alter: rename to another schema", func(t *testing.T) {
		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(otherSchemaCleanup)
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(otherSchema.ID())

		err := client.PrivacyPolicies.Alter(ctx, sdk.NewAlterPrivacyPolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PrivacyPolicy.DropFunc(t, newId))

		_, err = client.PrivacyPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)

		assertThatObject(t, objectassert.PrivacyPolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.PrivacyPolicies.Alter(ctx, sdk.NewAlterPrivacyPolicyRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewPrivacyPolicySetRequest().WithComment(random.Comment())))
		require.NoError(t, err)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.PrivacyPolicies.Drop(ctx, sdk.NewDropPrivacyPolicyRequest(id))
		require.NoError(t, err)
		_, err = client.PrivacyPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.PrivacyPolicies.Drop(ctx, sdk.NewDropPrivacyPolicyRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.PrivacyPolicies.Drop(ctx, sdk.NewDropPrivacyPolicyRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.PrivacyPolicies.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.PrivacyPolicies.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.PrivacyPolicies.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})
}
