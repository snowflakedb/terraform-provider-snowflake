//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_PackagesPolicies(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		id, cleanup := testClientHelper().PackagesPolicy.Create(t)
		t.Cleanup(cleanup)
		return id
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.PackagesPolicies.Create(ctx, sdk.NewCreatePackagesPolicyRequest(id))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PackagesPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.PackagesPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("PACKAGES_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.PackagesPolicyDetails(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasLanguage("PYTHON").
			HasAllowlist("*").
			HasNoBlocklist().
			HasNoAdditionalCreationBlocklist().
			HasComment(""),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.PackagesPolicies.Create(ctx, sdk.NewCreatePackagesPolicyRequest(id).
			WithIfNotExists(true).
			WithAllowlist([]string{"NumPy", "pandas==1.2.3", "numpy>=1.0,<2.0"}).
			WithBlocklist([]string{"numpy==1.2.3", "Bad_Package"}).
			WithAdditionalCreationBlocklist([]string{"scipy"}).
			WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PackagesPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.PackagesPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("PACKAGES_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.PackagesPolicyDetails(t, id).
			HasLanguage("PYTHON").
			HasAllowlist("NumPy", "pandas==1.2.3", "numpy>=1.0,<2.0").
			HasBlocklist("numpy==1.2.3", "Bad_Package").
			HasAdditionalCreationBlocklist("scipy").
			HasComment(comment),
		)

		err = client.PackagesPolicies.Create(ctx, sdk.NewCreatePackagesPolicyRequest(id).
			WithIfNotExists(true))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PackagesPolicyDetails(t, id).
			HasAllowlist("NumPy", "pandas==1.2.3", "numpy>=1.0,<2.0").
			HasComment(comment),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.PackagesPolicies.Create(ctx, sdk.NewCreatePackagesPolicyRequest(id).
			WithOrReplace(true).
			WithBlocklist([]string{"pandas"}).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.PackagesPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.PackagesPolicyDetails(t, id).
			HasAllowlist("*").
			HasBlocklist("pandas").
			HasComment(comment),
		)
	})

	t.Run("show: like, in, starts with, and limit", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		prefix := random.AlphaN(6)
		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id2 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id3 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		for _, id := range []sdk.SchemaObjectIdentifier{id1, id2, id3} {
			_, cleanup := testClientHelper().PackagesPolicy.CreateWithRequest(t, sdk.NewCreatePackagesPolicyRequest(id))
			t.Cleanup(cleanup)
		}

		byLike, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.PackagesPolicyFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()).
			HasKind("PACKAGES_POLICY"),
		)

		byStartsWith, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, byStartsWith, 2)

		byLimit, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, byLimit, 1)

		inSchema, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, inSchema, 3)

		inDatabase, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Database: id3.DatabaseId()}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 1)

		inAccount, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)
	})

	// Snowflake applies LIMIT before LIKE and STARTS WITH, so the rows that LIMIT cut off are not matched.
	t.Run("show: limit is applied before filtering", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		first := sdk.NewSchemaObjectIdentifierInSchema(schema.ID(), "A_"+random.AlphaN(6))
		second := sdk.NewSchemaObjectIdentifierInSchema(schema.ID(), "B_"+random.AlphaN(6))
		for _, id := range []sdk.SchemaObjectIdentifier{first, second} {
			_, cleanup := testClientHelper().PackagesPolicy.CreateWithRequest(t, sdk.NewCreatePackagesPolicyRequest(id))
			t.Cleanup(cleanup)
		}

		byStartsWith, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithStartsWith("B_").
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Empty(t, byStartsWith)

		byLike, err := client.PackagesPolicies.Show(ctx, sdk.NewShowPackagesPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(second.Name())}).
			WithIn(sdk.In{Schema: schema.ID()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Empty(t, byLike)
	})

	t.Run("show by id: same name in two schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())
		_, cleanup1 := testClientHelper().PackagesPolicy.CreateWithRequest(t, sdk.NewCreatePackagesPolicyRequest(id1))
		t.Cleanup(cleanup1)
		_, cleanup2 := testClientHelper().PackagesPolicy.CreateWithRequest(t, sdk.NewCreatePackagesPolicyRequest(id2).WithComment("second"))
		t.Cleanup(cleanup2)

		assertThatObject(t, objectassert.PackagesPolicy(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()).
			HasComment(""),
		)
		assertThatObject(t, objectassert.PackagesPolicy(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()).
			HasComment("second"),
		)
	})

	t.Run("show by id safely: existing and non-existing", func(t *testing.T) {
		id := createBasic(t)

		policy, err := client.PackagesPolicies.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.PackagesPolicyFromObject(t, policy).
			HasName(id.Name()),
		)

		_, err = client.PackagesPolicies.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		policy, err := client.PackagesPolicies.DescribeDetails(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.PackagesPolicyDetailsFromObject(t, policy).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasLanguage("PYTHON").
			HasAllowlist("*").
			HasNoBlocklist().
			HasNoAdditionalCreationBlocklist().
			HasComment(""),
		)
		require.Equal(t, id, policy.ID())
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.PackagesPolicies.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.PackagesPolicies.Alter(ctx, sdk.NewAlterPackagesPolicyRequest(id).
			WithSet(*sdk.NewPackagesPolicySetRequest().
				WithAllowlist([]string{"numpy", "pandas"}).
				WithBlocklist([]string{"numpy==1.2.3"}).
				WithAdditionalCreationBlocklist([]string{"scipy"}).
				WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PackagesPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.PackagesPolicyDetails(t, id).
			HasAllowlist("numpy", "pandas").
			HasBlocklist("numpy==1.2.3").
			HasAdditionalCreationBlocklist("scipy").
			HasComment(comment),
		)

		err = client.PackagesPolicies.Alter(ctx, sdk.NewAlterPackagesPolicyRequest(id).
			WithUnset(*sdk.NewPackagesPolicyUnsetRequest().
				WithAllowlist(true).
				WithBlocklist(true).
				WithAdditionalCreationBlocklist(true).
				WithComment(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.PackagesPolicy(t, id).
			HasComment(""),
		)
		assertThatObject(t, objectassert.PackagesPolicyDetails(t, id).
			HasAllowlist("*").
			HasNoBlocklist().
			HasNoAdditionalCreationBlocklist().
			HasComment(""),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.PackagesPolicies.Alter(ctx, sdk.NewAlterPackagesPolicyRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewPackagesPolicySetRequest().WithComment(random.Comment())))
		require.NoError(t, err)
	})

	t.Run("alter: non-existing", func(t *testing.T) {
		err := client.PackagesPolicies.Alter(ctx, sdk.NewAlterPackagesPolicyRequest(NonExistingSchemaObjectIdentifier).
			WithSet(*sdk.NewPackagesPolicySetRequest().WithComment(random.Comment())))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.PackagesPolicies.Alter(ctx, sdk.NewAlterPackagesPolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PackagesPolicy.DropFunc(t, newId))

		_, err = client.PackagesPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(t, objectassert.PackagesPolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()).
			HasKind("PACKAGES_POLICY"),
		)
	})

	t.Run("alter: rename to another schema", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())

		err := client.PackagesPolicies.Alter(ctx, sdk.NewAlterPackagesPolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().PackagesPolicy.DropFunc(t, newId))

		assertThatObject(t, objectassert.PackagesPolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.PackagesPolicies.Drop(ctx, sdk.NewDropPackagesPolicyRequest(id))
		require.NoError(t, err)
		_, err = client.PackagesPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.PackagesPolicies.Drop(ctx, sdk.NewDropPackagesPolicyRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.PackagesPolicies.Drop(ctx, sdk.NewDropPackagesPolicyRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.PackagesPolicies.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.PackagesPolicies.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.PackagesPolicies.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})
}
