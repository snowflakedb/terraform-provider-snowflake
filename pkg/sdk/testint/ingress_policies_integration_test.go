//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_IngressPolicies(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		id, cleanup := testClientHelper().IngressPolicy.Create(t)
		t.Cleanup(cleanup)
		return id
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.IngressPolicies.Create(ctx, sdk.NewCreateIngressPolicyRequest(id, helpers.IngressPolicyAllowCorporateDefinition))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().IngressPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.IngressPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("INGRESS_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasPolicyDefinition(helpers.IngressPolicyAllowCorporateDefinition),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.IngressPolicies.Create(ctx, sdk.NewCreateIngressPolicyRequest(id, helpers.IngressPolicyAllowCorporateDefinition).
			WithIfNotExists(true).
			WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().IngressPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.IngressPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("INGRESS_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasPolicyDefinition(helpers.IngressPolicyAllowCorporateDefinition),
		)

		err = client.IngressPolicies.Create(ctx, sdk.NewCreateIngressPolicyRequest(id, helpers.IngressPolicyAllowOfficeDefinition).
			WithIfNotExists(true))
		require.NoError(t, err)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasComment(comment).
			HasPolicyDefinition(helpers.IngressPolicyAllowCorporateDefinition),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)

		comment := random.Comment()
		err := client.IngressPolicies.Create(ctx, sdk.NewCreateIngressPolicyRequest(id, helpers.IngressPolicyAllowOfficeDefinition).
			WithOrReplace(true).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.IngressPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasComment(comment).
			HasPolicyDefinition(helpers.IngressPolicyAllowOfficeDefinition),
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
			_, cleanup := testClientHelper().IngressPolicy.CreateWithRequest(t, sdk.NewCreateIngressPolicyRequest(id, helpers.IngressPolicyAllowCorporateDefinition))
			t.Cleanup(cleanup)
		}

		byLike, err := client.IngressPolicies.Show(ctx, sdk.NewShowIngressPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.IngressPolicyFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()).
			HasKind("INGRESS_POLICY"),
		)

		byStartsWith, err := client.IngressPolicies.Show(ctx, sdk.NewShowIngressPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, byStartsWith, 2)

		byLimit, err := client.IngressPolicies.Show(ctx, sdk.NewShowIngressPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, byLimit, 1)

		inSchema, err := client.IngressPolicies.Show(ctx, sdk.NewShowIngressPolicyRequest().
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, inSchema, 3)

		inDatabase, err := client.IngressPolicies.Show(ctx, sdk.NewShowIngressPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Database: id3.DatabaseId()}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 1)

		inAccount, err := client.IngressPolicies.Show(ctx, sdk.NewShowIngressPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)
	})

	t.Run("show by id: same name in two schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())
		_, cleanup1 := testClientHelper().IngressPolicy.CreateWithRequest(t, sdk.NewCreateIngressPolicyRequest(id1, helpers.IngressPolicyAllowCorporateDefinition))
		t.Cleanup(cleanup1)
		_, cleanup2 := testClientHelper().IngressPolicy.CreateWithRequest(t, sdk.NewCreateIngressPolicyRequest(id2, helpers.IngressPolicyAllowCorporateDefinition).
			WithComment("second"))
		t.Cleanup(cleanup2)

		assertThatObject(t, objectassert.IngressPolicy(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()).
			HasComment(""),
		)
		assertThatObject(t, objectassert.IngressPolicy(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()).
			HasComment("second"),
		)
	})

	t.Run("show by id safely: existing and non-existing", func(t *testing.T) {
		id := createBasic(t)

		policy, err := client.IngressPolicies.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.IngressPolicyFromObject(t, policy).
			HasName(id.Name()),
		)

		_, err = client.IngressPolicies.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasPolicyDefinition(helpers.IngressPolicyAllowCorporateDefinition),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.IngressPolicies.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set and unset comment", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.IngressPolicies.Alter(ctx, sdk.NewAlterIngressPolicyRequest(id).
			WithSet(*sdk.NewIngressPolicySetRequest().WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.IngressPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasComment(comment),
		)

		err = client.IngressPolicies.Alter(ctx, sdk.NewAlterIngressPolicyRequest(id).
			WithUnset(*sdk.NewIngressPolicyUnsetRequest().WithComment(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.IngressPolicy(t, id).
			HasComment(""),
		)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasComment(""),
		)
	})

	t.Run("alter: policy definition", func(t *testing.T) {
		id := createBasic(t)

		err := client.IngressPolicies.Alter(ctx, sdk.NewAlterIngressPolicyRequest(id).
			WithSetPolicyDefinition(*sdk.NewIngressPolicyAlterPolicyDefinitionRequest(helpers.IngressPolicyAllowOfficeDefinition)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.IngressPolicyDetails(t, id).
			HasPolicyDefinition(helpers.IngressPolicyAllowOfficeDefinition),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.IngressPolicies.Alter(ctx, sdk.NewAlterIngressPolicyRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewIngressPolicySetRequest().WithComment("comment")))
		require.NoError(t, err)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.IngressPolicies.Drop(ctx, sdk.NewDropIngressPolicyRequest(id))
		require.NoError(t, err)
		_, err = client.IngressPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.IngressPolicies.Drop(ctx, sdk.NewDropIngressPolicyRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.IngressPolicies.Drop(ctx, sdk.NewDropIngressPolicyRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.IngressPolicies.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.IngressPolicies.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.IngressPolicies.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})
}
