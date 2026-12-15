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

func TestInt_FeaturePolicies(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	const (
		policyDefinition      = helpers.FeaturePolicyBlockTemporaryTablesDefinition
		otherPolicyDefinition = helpers.FeaturePolicyBlockTemporaryTasksDefinition
	)

	blockedTypes := func(types ...sdk.FeaturePolicyObjectType) []sdk.FeaturePolicyObjectTypeListItem {
		items := make([]sdk.FeaturePolicyObjectTypeListItem, len(types))
		for i, objectType := range types {
			items[i] = sdk.FeaturePolicyObjectTypeListItem{Value: objectType}
		}
		return items
	}

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		id, cleanup := testClientHelper().FeaturePolicy.Create(t)
		t.Cleanup(cleanup)
		return id
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.FeaturePolicies.Create(ctx, sdk.NewCreateFeaturePolicyRequest(id).
			WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeTasks)))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().FeaturePolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.FeaturePolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("FEATURE_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasOwnerRoleType("ROLE").
			HasComment("").
			HasBlockedObjectTypesForCreation(sdk.FeaturePolicyObjectTypeTasks).
			HasPolicyDefinition(""),
		)
	})

	t.Run("create: policy definition only", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.FeaturePolicies.Create(ctx, sdk.NewCreateFeaturePolicyRequest(id).
			WithPolicyDefinition(*sdk.NewFeaturePolicyPolicyDefinitionRequest(otherPolicyDefinition)))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().FeaturePolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasName(id.Name()).
			HasNoBlockedObjectTypesForCreation().
			HasPolicyDefinition(helpers.FeaturePolicyNormalizedDefinition(t, otherPolicyDefinition)),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.FeaturePolicies.Create(ctx, sdk.NewCreateFeaturePolicyRequest(id).
			WithIfNotExists(true).
			WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeViews, sdk.FeaturePolicyObjectTypeTasks, sdk.FeaturePolicyObjectTypeAgents)).
			WithComment(comment).
			WithPolicyDefinition(*sdk.NewFeaturePolicyPolicyDefinitionRequest(policyDefinition)))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().FeaturePolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.FeaturePolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("FEATURE_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasBlockedObjectTypesForCreation(sdk.FeaturePolicyObjectTypeAgents, sdk.FeaturePolicyObjectTypeTasks, sdk.FeaturePolicyObjectTypeViews).
			HasPolicyDefinition(helpers.FeaturePolicyNormalizedDefinition(t, policyDefinition)),
		)

		err = client.FeaturePolicies.Create(ctx, sdk.NewCreateFeaturePolicyRequest(id).
			WithIfNotExists(true).
			WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeStages)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasBlockedObjectTypesForCreation(sdk.FeaturePolicyObjectTypeAgents, sdk.FeaturePolicyObjectTypeTasks, sdk.FeaturePolicyObjectTypeViews),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)

		comment := random.Comment()
		err := client.FeaturePolicies.Create(ctx, sdk.NewCreateFeaturePolicyRequest(id).
			WithOrReplace(true).
			WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeStages)).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.FeaturePolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasBlockedObjectTypesForCreation(sdk.FeaturePolicyObjectTypeStages),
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
			_, cleanup := testClientHelper().FeaturePolicy.CreateWithRequest(t, sdk.NewCreateFeaturePolicyRequest(id).
				WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeTasks)))
			t.Cleanup(cleanup)
		}

		byLike, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.FeaturePolicyFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()).
			HasKind("FEATURE_POLICY"),
		)

		byStartsWith, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, byStartsWith, 2)

		byLimit, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, byLimit, 1)

		inSchema, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: schema.ID()}}))
		require.NoError(t, err)
		require.Len(t, inSchema, 3)

		inDatabase, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Database: id3.DatabaseId()}}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 1)

		inAccount, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Account: sdk.Bool(true)}}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)

		inApplication, err := client.FeaturePolicies.Show(ctx, sdk.NewShowFeaturePolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.ExtendedIn{Application: sdk.NewAccountObjectIdentifier("SNOWFLAKE")}))
		require.NoError(t, err)
		require.Empty(t, inApplication)
	})

	t.Run("show by id: same name in two schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())
		_, cleanup1 := testClientHelper().FeaturePolicy.CreateWithRequest(t, sdk.NewCreateFeaturePolicyRequest(id1).
			WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeTasks)))
		t.Cleanup(cleanup1)
		_, cleanup2 := testClientHelper().FeaturePolicy.CreateWithRequest(t, sdk.NewCreateFeaturePolicyRequest(id2).
			WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeTasks)).
			WithComment("second"))
		t.Cleanup(cleanup2)

		assertThatObject(t, objectassert.FeaturePolicy(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()).
			HasComment(""),
		)
		assertThatObject(t, objectassert.FeaturePolicy(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()).
			HasComment("second"),
		)
	})

	t.Run("show by id safely: existing and non-existing", func(t *testing.T) {
		id := createBasic(t)

		policy, err := client.FeaturePolicies.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.FeaturePolicyFromObject(t, policy).
			HasName(id.Name()),
		)

		_, err = client.FeaturePolicies.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasOwnerRoleType("ROLE").
			HasComment("").
			HasBlockedObjectTypesForCreation(sdk.FeaturePolicyObjectTypeTasks).
			HasPolicyDefinition(""),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.FeaturePolicies.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).
			WithSet(*sdk.NewFeaturePolicySetRequest().
				WithBlockedObjectTypesForCreation(blockedTypes(sdk.FeaturePolicyObjectTypeTables, sdk.FeaturePolicyObjectTypeSchemas)).
				WithComment(comment)))
		require.NoError(t, err)
		err = client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).
			WithSetPolicyDefinition(*sdk.NewFeaturePolicyAlterPolicyDefinitionRequest(*sdk.NewFeaturePolicyPolicyDefinitionRequest(policyDefinition))))
		require.NoError(t, err)
		assertThatObject(t, objectassert.FeaturePolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasComment(comment).
			HasBlockedObjectTypesForCreation(sdk.FeaturePolicyObjectTypeSchemas, sdk.FeaturePolicyObjectTypeTables).
			HasPolicyDefinition(helpers.FeaturePolicyNormalizedDefinition(t, policyDefinition)),
		)

		err = client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).
			WithUnset(*sdk.NewFeaturePolicyUnsetRequest().
				WithBlockedObjectTypesForCreation(true).
				WithComment(true).
				WithPolicyDefinition(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.FeaturePolicy(t, id).
			HasComment(""),
		)
		assertThatObject(t, objectassert.FeaturePolicyDetails(t, id).
			HasComment("").
			HasNoBlockedObjectTypesForCreation().
			HasPolicyDefinition(""),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewFeaturePolicySetRequest().WithComment("comment")))
		require.NoError(t, err)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().FeaturePolicy.DropFunc(t, newId))

		_, err = client.FeaturePolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(t, objectassert.FeaturePolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()).
			HasKind("FEATURE_POLICY"),
		)
	})

	t.Run("alter: rename to another schema", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())

		err := client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().FeaturePolicy.DropFunc(t, newId))

		assertThatObject(t, objectassert.FeaturePolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.FeaturePolicies.Drop(ctx, sdk.NewDropFeaturePolicyRequest(id))
		require.NoError(t, err)
		_, err = client.FeaturePolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.FeaturePolicies.Drop(ctx, sdk.NewDropFeaturePolicyRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.FeaturePolicies.Drop(ctx, sdk.NewDropFeaturePolicyRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.FeaturePolicies.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.FeaturePolicies.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.FeaturePolicies.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})
}
