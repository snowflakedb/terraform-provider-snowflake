//go:build non_account_level_tests

package testint

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TODO(SNOW-1813223): cleanup tests
func TestInt_Tags(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	assertTagHandle := func(t *testing.T, id sdk.SchemaObjectIdentifier, expectedComment string, expectedAllowedValues []string, expectedPropagate sdk.TagPropagation) {
		t.Helper()
		assertThatObject(
			t, objectassert.Tag(t, id).
				HasName(id.Name()).
				HasDatabaseName(id.DatabaseName()).
				HasSchemaName(id.SchemaName()).
				HasOwner(snowflakeroles.Accountadmin.Name()).
				HasComment(expectedComment).
				HasAllowedValuesUnordered(expectedAllowedValues...).
				HasOwnerRoleType("ROLE").
				HasPropagate(expectedPropagate),
		)
	}

	t.Run("create tag: comment", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		request := sdk.NewCreateTagRequest(id).WithComment(comment)
		err := client.Tags.Create(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Tag.DropTagFunc(t, id))

		assertTagHandle(t, id, comment, nil, sdk.TagPropagationNone)
	})

	t.Run("create tag: allowed values", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		values := []string{"value1", "value2"}
		request := sdk.NewCreateTagRequest(id).WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings(values))
		err := client.Tags.Create(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Tag.DropTagFunc(t, id))

		assertTagHandle(t, id, "", values, sdk.TagPropagationNone)
	})

	t.Run("create tag: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		comment := random.Comment()
		// Custom ON_CONFLICT value must be listed in ALLOWED_VALUES when set
		values := []string{"value1", "value2", "CONFLICTING"}
		request := sdk.NewCreateTagRequest(id).
			WithOrReplace(true).
			WithComment(comment).
			WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings(values)).
			WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
				WithOnConflict(sdk.TagOnConflictRequest{
					CustomValue: sdk.String("CONFLICTING"),
				}))
		err := client.Tags.Create(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Tag.DropTagFunc(t, id))

		assertTagHandle(t, id, comment, values, sdk.TagPropagationOnDependency)
	})

	t.Run("create tag: no optionals", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.Tags.Create(ctx, sdk.NewCreateTagRequest(id))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Tag.DropTagFunc(t, id))

		assertTagHandle(t, id, "", nil, sdk.TagPropagationNone)
	})

	t.Run("create tag: allowed_values_sequence without allowed_values fails", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		request := sdk.NewCreateTagRequest(id).WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
			WithOnConflict(sdk.TagOnConflictRequest{
				AllowedValuesSequence: sdk.Bool(true),
			}))
		err := client.Tags.Create(ctx, request)
		require.ErrorContains(t, err, "Invalid on_conflict strategy")
	})

	t.Run("drop tag: existing", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()
		err := client.Tags.Drop(ctx, sdk.NewDropTagRequest(id))
		require.NoError(t, err)

		_, err = client.Tags.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop tag: non-existing", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.Tags.Drop(ctx, sdk.NewDropTagRequest(id))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("undrop tag: existing", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()
		err := client.Tags.Drop(ctx, sdk.NewDropTagRequest(id))
		require.NoError(t, err)
		_, err = client.Tags.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)

		err = client.Tags.Undrop(ctx, sdk.NewUndropTagRequest(id))
		require.NoError(t, err)
		_, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
	})

	t.Run("alter tag: set and unset comment", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()

		// alter tag with set comment
		comment := random.Comment()
		set := sdk.NewTagSetRequest().WithComment(comment)
		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithIfExists(true).WithSet(*set))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, comment, tag.Comment)

		// alter tag with unset comment
		unset := sdk.NewTagUnsetRequest().WithComment(true)
		err = client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithUnset(*unset))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, "", tag.Comment)
	})

	t.Run("alter tag: set and unset masking policies", func(t *testing.T) {
		policyTest, policyCleanup := testClientHelper().MaskingPolicy.CreateMaskingPolicy(t)
		t.Cleanup(policyCleanup)

		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()

		policies := []sdk.TagMaskingPolicyRequest{*sdk.NewTagMaskingPolicyRequest(policyTest.ID())}
		set := sdk.NewTagSetRequest().WithMaskingPolicies(*sdk.NewTagSetMaskingPoliciesRequest().WithMaskingPolicies(policies))
		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithSet(*set))
		require.NoError(t, err)

		ref, err := testClientHelper().PolicyReferences.GetPolicyReference(t, tag.ID(), sdk.PolicyEntityDomainTag)
		require.NoError(t, err)
		assert.Equal(t, policyTest.ID().Name(), ref.PolicyName)
		assert.Equal(t, sdk.PolicyKindMaskingPolicy, ref.PolicyKind)

		// assert that setting masking policy does not apply the tag on the masking policy
		returnedTagValue, err := client.SystemFunctions.GetTag(ctx, sdk.NewGetTagRequest(*sdk.NewGetTagArgumentsRequest(id, policyTest.ID(), sdk.ObjectTypeMaskingPolicy)))
		require.NoError(t, err)
		assert.Nil(t, returnedTagValue.Tag)

		unset := sdk.NewTagUnsetRequest().WithMaskingPolicies(*sdk.NewTagUnsetMaskingPoliciesRequest().WithMaskingPolicies(policies))
		err = client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithUnset(*unset))
		require.NoError(t, err)
	})

	t.Run("alter tag: add and drop allowed values", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()

		values := []string{"value1", "value2"}
		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithAdd(*sdk.NewTagAddRequest().WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings(values))))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, values, tag.AllowedValues)

		err = client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithDrop(*sdk.NewTagDropRequest().WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings(values))))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Empty(t, tag.AllowedValues)
	})

	t.Run("alter tag: rename", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()

		nid := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithRenameTo(nid))
		if err != nil {
			t.Cleanup(testClientHelper().Tag.DropTagFunc(t, id))
		} else {
			t.Cleanup(testClientHelper().Tag.DropTagFunc(t, nid))
		}
		require.NoError(t, err)

		_, err = client.Tags.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertTagHandle(t, nid, "", nil, sdk.TagPropagationNone)
	})

	t.Run("alter tag: unset allowed values", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()
		t.Cleanup(testClientHelper().Tag.DropTagFunc(t, id))

		values := []string{"value1", "value2"}
		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithAdd(*sdk.NewTagAddRequest().WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings(values))))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, values, tag.AllowedValues)

		unset := sdk.NewTagUnsetRequest().WithAllowedValues(true)
		err = client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithUnset(*unset))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Empty(t, tag.AllowedValues)
	})

	t.Run("alter tag: set and unset propagate", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tagCleanup)
		id := tag.ID()

		set := sdk.NewTagSetRequest().WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency))
		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithSet(*set))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		require.NotNil(t, tag.Propagate)
		assert.Equal(t, sdk.TagPropagationOnDependency, *tag.Propagate)

		unset := sdk.NewTagUnsetRequest().WithPropagate(true)
		err = client.Tags.Alter(ctx, sdk.NewAlterTagRequest(id).WithUnset(*unset))
		require.NoError(t, err)

		tag, err = client.Tags.ShowByID(ctx, id)
		require.NoError(t, err)
		require.NotNil(t, tag.Propagate)
		assert.Equal(t, sdk.TagPropagationNone, *tag.Propagate)
	})

	t.Run("show tag: without like", func(t *testing.T) {
		tag1, tag1Cleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tag1Cleanup)
		tag2, tag2Cleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tag2Cleanup)

		tags, err := client.Tags.Show(ctx, sdk.NewShowTagRequest())
		require.NoError(t, err)

		assert.Len(t, tags, 2)
		assert.Contains(t, tags, *tag1)
		assert.Contains(t, tags, *tag2)
	})

	t.Run("show tag: with like", func(t *testing.T) {
		tag1, tag1Cleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tag1Cleanup)
		tag2, tag2Cleanup := testClientHelper().Tag.CreateTag(t)
		t.Cleanup(tag2Cleanup)

		tags, err := client.Tags.Show(ctx, sdk.NewShowTagRequest().WithLike(sdk.Like{Pattern: sdk.String(tag1.Name)}))
		require.NoError(t, err)
		assert.Len(t, tags, 1)
		assert.Contains(t, tags, *tag1)
		assert.NotContains(t, tags, *tag2)
	})

	t.Run("show tag: no matches", func(t *testing.T) {
		tags, err := client.Tags.Show(ctx, sdk.NewShowTagRequest().WithLike(sdk.Like{Pattern: sdk.String("non-existent")}))
		require.NoError(t, err)
		assert.Empty(t, tags)
	})
}

func TestInt_TagsShowByID(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	t.Run("show by id - same name in different schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())

		_, tag1Cleanup := testClientHelper().Tag.CreateTagWithIdentifier(t, id1)
		t.Cleanup(tag1Cleanup)

		_, tag2Cleanup := testClientHelper().Tag.CreateTagWithIdentifier(t, id2)
		t.Cleanup(tag2Cleanup)

		e1, err := client.Tags.ShowByID(ctx, id1)
		require.NoError(t, err)
		require.Equal(t, id1, e1.ID())

		e2, err := client.Tags.ShowByID(ctx, id2)
		require.NoError(t, err)
		require.Equal(t, id2, e2.ID())
	})
}

type IDProvider[T sdk.AccountIdentifier | sdk.AccountObjectIdentifier | sdk.DatabaseObjectIdentifier | sdk.SchemaObjectIdentifier | sdk.TableColumnIdentifier] interface {
	ID() T
}

func TestInt_TagsAssociations(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	tag, tagCleanup := testClientHelper().Tag.CreateTag(t)
	t.Cleanup(tagCleanup)

	tagValue := "abc"
	tags := []sdk.TagAssociation{
		{
			Name:  tag.ID(),
			Value: tagValue,
		},
	}
	unsetTags := []sdk.ObjectIdentifier{
		tag.ID(),
	}

	// TODO(SNOW-1813223): Inline these assertions.
	assertTagSet := func(id sdk.ObjectIdentifier, objectType sdk.ObjectType) {
		t.Helper()
		assertTagSet(t, tag.ID(), id, objectType, tagValue)
	}

	assertTagUnset := func(id sdk.ObjectIdentifier, objectType sdk.ObjectType) {
		t.Helper()
		assertTagUnset(t, tag.ID(), id, objectType)
	}

	testTagSet := func(id sdk.ObjectIdentifier, objectType sdk.ObjectType) {
		t.Helper()
		testSetAndUnsetInTagObject(t, tags[0], id, objectType)
	}

	t.Run("TestInt_TagAssociationForAccountLocator", func(t *testing.T) {
		id := testClientHelper().Ids.AccountIdentifierWithLocator()
		err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().WithSetTag(tags))
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeAccount)

		err = client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().WithUnsetTag(unsetTags))
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeAccount)

		// test tag sdk method
		err = client.Tags.SetOnCurrentAccount(ctx, tags)
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeAccount)

		err = client.Tags.UnsetOnCurrentAccount(ctx, unsetTags)
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeAccount)
	})

	t.Run("TestInt_TagAssociationForAccount", func(t *testing.T) {
		id := testClientHelper().Context.CurrentAccountIdentifier(t)
		err := client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypeAccount, id).WithSetTags(tags))
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeAccount)

		err = client.Tags.Unset(ctx, sdk.NewUnsetTagRequest(sdk.ObjectTypeAccount, id).WithUnsetTags(unsetTags))
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeAccount)
	})

	t.Run("for Organization Account with locator", func(t *testing.T) {
		testClientHelper().EnsureValidNonProdOrganizationAccountIsUsed(t)

		id := testClientHelper().Ids.AccountIdentifierWithLocator()
		err := client.OrganizationAccounts.Alter(ctx, sdk.NewAlterOrganizationAccountRequest().WithSetTags(tags))
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeAccount)

		err = client.OrganizationAccounts.Alter(ctx, sdk.NewAlterOrganizationAccountRequest().WithUnsetTags(unsetTags))
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeAccount)
	})

	// The test is the same as TestInt_TagAssociationForAccount.
	// They are separated as they intend to test different objects and could be later split to different files if needed.
	t.Run("for Organization Account with account identifier", func(t *testing.T) {
		testClientHelper().EnsureValidNonProdOrganizationAccountIsUsed(t)

		id := testClientHelper().Context.CurrentAccountIdentifier(t)
		err := client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypeAccount, id).WithSetTags(tags))
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeAccount)

		err = client.Tags.Unset(ctx, sdk.NewUnsetTagRequest(sdk.ObjectTypeAccount, id).WithUnsetTags(unsetTags))
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeAccount)
	})

	accountObjectTestCases := []struct {
		name        string
		objectType  sdk.ObjectType
		setupObject func() (IDProvider[sdk.AccountObjectIdentifier], func())
		setTags     func(sdk.AccountObjectIdentifier, []sdk.TagAssociation) error
		unsetTags   func(sdk.AccountObjectIdentifier, []sdk.ObjectIdentifier) error
	}{
		{
			name:       "ApplicationPackage",
			objectType: sdk.ObjectTypeApplicationPackage,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().ApplicationPackage.CreateApplicationPackage(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.ApplicationPackages.Alter(ctx, sdk.NewAlterApplicationPackageRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.ApplicationPackages.Alter(ctx, sdk.NewAlterApplicationPackageRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "NormalDatabase",
			objectType: sdk.ObjectTypeDatabase,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().Database.CreateDatabase(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "DatabaseFromShare",
			objectType: sdk.ObjectTypeDatabase,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return createDatabaseFromShare(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ApiIntegration",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().ApiIntegration.Create(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.ApiIntegrations.Alter(ctx, sdk.NewAlterApiIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.ApiIntegrations.Alter(ctx, sdk.NewAlterApiIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		// The outbound Azure Event Grid and Google Cloud Pub/Sub variants exist only on the Azure and Google Cloud accounts, and tags live in the default account.
		{
			name:       "NotificationIntegrationEmail",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().NotificationIntegration.Create(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "NotificationIntegrationWebhook",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().NotificationIntegration.CreateWebhook(t, "https://hooks.slack.com/services/T00000000/B00000000/AAAAAAAAAAAAAAAAAAAAAAAA")
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.NotificationIntegrations.AlterWebhook(ctx, sdk.NewAlterWebhookNotificationIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.NotificationIntegrations.AlterWebhook(ctx, sdk.NewAlterWebhookNotificationIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "NotificationIntegrationInboundAzureStorageQueue",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().NotificationIntegration.CreateInboundAzureStorageQueue(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.NotificationIntegrations.AlterInboundAzureStorageQueue(ctx, sdk.NewAlterInboundAzureStorageQueueNotificationIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.NotificationIntegrations.AlterInboundAzureStorageQueue(ctx, sdk.NewAlterInboundAzureStorageQueueNotificationIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "NotificationIntegrationInboundGcpPubsub",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().NotificationIntegration.CreateWithGcpPubSub(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.NotificationIntegrations.AlterInboundGcpPubsub(ctx, sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.NotificationIntegrations.AlterInboundGcpPubsub(ctx, sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "NotificationIntegrationInboundMultiQueue",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().NotificationIntegration.CreateInboundMultiQueue(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.NotificationIntegrations.AlterInboundMultiQueue(ctx, sdk.NewAlterInboundMultiQueueNotificationIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.NotificationIntegrations.AlterInboundMultiQueue(ctx, sdk.NewAlterInboundMultiQueueNotificationIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "NotificationIntegrationOutboundAwsSns",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().NotificationIntegration.CreateWithAmazonPush(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.NotificationIntegrations.AlterOutboundAwsSns(ctx, sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.NotificationIntegrations.AlterOutboundAwsSns(ctx, sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "StorageIntegration",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				awsBucketUrl := testenvs.GetOrSkipTest(t, testenvs.AwsExternalBucketUrl)
				awsRoleARN := testenvs.GetOrSkipTest(t, testenvs.AwsExternalRoleArn)
				return testClientHelper().StorageIntegration.CreateS3(t, awsBucketUrl, awsRoleARN)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.StorageIntegrations.Alter(ctx, sdk.NewAlterStorageIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.StorageIntegrations.Alter(ctx, sdk.NewAlterStorageIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ExternalAccessIntegration",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				networkRule, networkRuleCleanup := testClientHelper().NetworkRule.Create(t)
				eai, eaiCleanup := testClientHelper().ExternalAccessIntegration.Create(t, networkRule.ID())
				return eai, func() {
					defer networkRuleCleanup()
					eaiCleanup()
				}
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.ExternalAccessIntegrations.Alter(ctx, sdk.NewAlterExternalAccessIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.ExternalAccessIntegrations.Alter(ctx, sdk.NewAlterExternalAccessIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ApiAuthenticationWithClientCredentialsFlow",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateApiAuthenticationWithClientCredentialsFlow(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterApiAuthenticationWithClientCredentialsFlow(ctx, sdk.NewAlterApiAuthenticationWithClientCredentialsFlowSecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterApiAuthenticationWithClientCredentialsFlow(ctx, sdk.NewAlterApiAuthenticationWithClientCredentialsFlowSecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ApiAuthenticationWithAuthorizationCodeGrantFlow",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateApiAuthenticationWithAuthorizationCodeGrantFlow(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterApiAuthenticationWithAuthorizationCodeGrantFlow(ctx, sdk.NewAlterApiAuthenticationWithAuthorizationCodeGrantFlowSecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterApiAuthenticationWithAuthorizationCodeGrantFlow(ctx, sdk.NewAlterApiAuthenticationWithAuthorizationCodeGrantFlowSecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ComputePool",
			objectType: sdk.ObjectTypeComputePool,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().ComputePool.Create(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.ComputePools.Alter(ctx, sdk.NewAlterComputePoolRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.ComputePools.Alter(ctx, sdk.NewAlterComputePoolRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ApiAuthenticationWithJwtBearerFlow",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateApiAuthenticationWithJwtBearerFlow(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterApiAuthenticationWithJwtBearerFlow(ctx, sdk.NewAlterApiAuthenticationWithJwtBearerFlowSecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterApiAuthenticationWithJwtBearerFlow(ctx, sdk.NewAlterApiAuthenticationWithJwtBearerFlowSecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ExternalOauth",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateExternalOauth(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterExternalOauth(ctx, sdk.NewAlterExternalOauthSecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterExternalOauth(ctx, sdk.NewAlterExternalOauthSecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "OauthForCustomClients",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateOauthForCustomClients(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterOauthForCustomClients(ctx, sdk.NewAlterOauthForCustomClientsSecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterOauthForCustomClients(ctx, sdk.NewAlterOauthForCustomClientsSecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Saml2",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateSaml2(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterSaml2(ctx, sdk.NewAlterSaml2SecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterSaml2(ctx, sdk.NewAlterSaml2SecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Scim",
			objectType: sdk.ObjectTypeIntegration,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().SecurityIntegration.CreateScim(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SecurityIntegrations.AlterScim(ctx, sdk.NewAlterScimSecurityIntegrationRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SecurityIntegrations.AlterScim(ctx, sdk.NewAlterScimSecurityIntegrationRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Role",
			objectType: sdk.ObjectTypeRole,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().Role.CreateRole(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Roles.Alter(ctx, sdk.NewAlterRoleRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Roles.Alter(ctx, sdk.NewAlterRoleRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Share",
			objectType: sdk.ObjectTypeShare,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return createShare(t, ctx, client)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Shares.Alter(ctx, sdk.NewAlterShareRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Shares.Alter(ctx, sdk.NewAlterShareRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "User",
			objectType: sdk.ObjectTypeUser,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().User.CreateUser(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Users.Alter(ctx, sdk.NewAlterUserRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Users.Alter(ctx, sdk.NewAlterUserRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Warehouse",
			objectType: sdk.ObjectTypeWarehouse,
			setupObject: func() (IDProvider[sdk.AccountObjectIdentifier], func()) {
				return testClientHelper().Warehouse.CreateWarehouse(t)
			},
			setTags: func(id sdk.AccountObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Warehouses.Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.AccountObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Warehouses.Alter(ctx, sdk.NewAlterWarehouseRequest(id).WithUnsetTags(tags))
			},
		},
	}

	for _, tc := range accountObjectTestCases {
		t.Run(fmt.Sprintf("account object %s", tc.name), func(t *testing.T) {
			idProvider, cleanup := tc.setupObject()
			t.Cleanup(cleanup)
			id := idProvider.ID()
			err := tc.setTags(id, tags)
			require.NoError(t, err)

			assertTagSet(id, tc.objectType)

			err = tc.unsetTags(id, unsetTags)
			require.NoError(t, err)

			assertTagUnset(id, tc.objectType)

			// test object methods
			testTagSet(id, tc.objectType)
		})
	}

	t.Run("account object Application: invalid operation", func(t *testing.T) {
		applicationPackage, applicationPackageCleanup := createApplicationPackage(t)
		t.Cleanup(applicationPackageCleanup)
		application, applicationCleanup := testClientHelper().Application.CreateApplication(t, applicationPackage.ID(), "V01")
		t.Cleanup(applicationCleanup)
		id := application.ID()

		err := client.Applications.Alter(ctx, sdk.NewAlterApplicationRequest(id).WithSetTags(tags))
		require.NoError(t, err)

		// TODO(SNOW-1746420): adjust after this is fixed on Snowflake side
		_, err = client.SystemFunctions.GetTag(ctx, sdk.NewGetTagRequest(*sdk.NewGetTagArgumentsRequest(tag.ID(), id, sdk.ObjectTypeApplication)))
		require.ErrorContains(t, err, "391801 (0A000): SQL compilation error: Object tagging not supported for object type APPLICATION")

		err = client.Applications.Alter(ctx, sdk.NewAlterApplicationRequest(id).WithUnsetTags(unsetTags))
		require.NoError(t, err)
	})

	t.Run("schema object PrivacyPolicy: invalid operation", func(t *testing.T) {
		id, cleanup := testClientHelper().PrivacyPolicy.Create(t)
		t.Cleanup(cleanup)

		err := client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypePrivacyPolicy, id).WithSetTags(tags))
		require.ErrorContains(t, err, "Unsupported feature 'ALTER SET/UNSET TAG for Privacy policy'")

		err = client.Tags.Unset(ctx, sdk.NewUnsetTagRequest(sdk.ObjectTypePrivacyPolicy, id).WithUnsetTags(unsetTags))
		require.ErrorContains(t, err, "Unsupported feature 'ALTER SET/UNSET TAG for Privacy policy'")
	})

	t.Run("account object database replica: invalid operation", func(t *testing.T) {
		db, dbCleanup := createDatabaseReplica(t)
		t.Cleanup(dbCleanup)
		id := db.ID()

		err := client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithSetTags(tags))
		require.ErrorContains(t, err, "is a read-only database and cannot be modified.")
	})

	databaseObjectTestCases := []struct {
		name        string
		objectType  sdk.ObjectType
		setupObject func() (IDProvider[sdk.DatabaseObjectIdentifier], func())
		setTags     func(sdk.DatabaseObjectIdentifier, []sdk.TagAssociation) error
		unsetTags   func(sdk.DatabaseObjectIdentifier, []sdk.ObjectIdentifier) error
	}{
		{
			name:       "DatabaseRole",
			objectType: sdk.ObjectTypeDatabaseRole,
			setupObject: func() (IDProvider[sdk.DatabaseObjectIdentifier], func()) {
				return testClientHelper().DatabaseRole.CreateDatabaseRole(t)
			},
			setTags: func(id sdk.DatabaseObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.DatabaseRoles.Alter(ctx, sdk.NewAlterDatabaseRoleRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.DatabaseObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.DatabaseRoles.Alter(ctx, sdk.NewAlterDatabaseRoleRequest(id).WithUnsetTags(unsetTags))
			},
		},
		{
			name:       "Schema",
			objectType: sdk.ObjectTypeSchema,
			setupObject: func() (IDProvider[sdk.DatabaseObjectIdentifier], func()) {
				return testClientHelper().Schema.CreateSchema(t)
			},
			setTags: func(id sdk.DatabaseObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Schemas.Alter(ctx, sdk.NewAlterSchemaRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.DatabaseObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Schemas.Alter(ctx, sdk.NewAlterSchemaRequest(id).WithUnsetTags(tags))
			},
		},
	}

	for _, tc := range databaseObjectTestCases {
		t.Run(fmt.Sprintf("database object %s", tc.name), func(t *testing.T) {
			idProvider, cleanup := tc.setupObject()
			t.Cleanup(cleanup)
			id := idProvider.ID()
			err := tc.setTags(id, tags)
			require.NoError(t, err)

			assertTagSet(id, tc.objectType)

			err = tc.unsetTags(id, unsetTags)
			require.NoError(t, err)

			assertTagUnset(id, tc.objectType)

			// test object methods
			testTagSet(id, tc.objectType)
		})
	}

	schemaObjectTestCases := []struct {
		name        string
		objectType  sdk.ObjectType
		setupObject func() (IDProvider[sdk.SchemaObjectIdentifier], func())
		setTags     func(sdk.SchemaObjectIdentifier, []sdk.TagAssociation) error
		unsetTags   func(sdk.SchemaObjectIdentifier, []sdk.ObjectIdentifier) error
	}{
		{
			name:       "ExternalTable",
			objectType: sdk.ObjectTypeExternalTable,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return createExternalTable(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "GitRepository",
			objectType: sdk.ObjectTypeGitRepository,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				origin := "https://github.com/octocat/hello-world"

				gitRepositoryId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

				apiIntegrationId, apiIntegrationCleanup := testClientHelper().ApiIntegration.CreateGitTokenWithAllowedOrigin(t, origin)

				repo, repoCleanup := testClientHelper().GitRepository.Create(t, gitRepositoryId, origin, apiIntegrationId)

				cleanup := func() {
					repoCleanup()
					apiIntegrationCleanup()
				}
				return repo, cleanup
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.GitRepositories.Alter(ctx, sdk.NewAlterGitRepositoryRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.GitRepositories.Alter(ctx, sdk.NewAlterGitRepositoryRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "IcebergTable",
			objectType: sdk.ObjectTypeIcebergTable,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().IcebergTable.Create(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.IcebergTables.Alter(ctx, sdk.NewAlterIcebergTableRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.IcebergTables.Alter(ctx, sdk.NewAlterIcebergTableRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "MaterializedView",
			objectType: sdk.ObjectTypeMaterializedView,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return createMaterializedView(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Views.Alter(ctx, sdk.NewAlterViewRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Views.Alter(ctx, sdk.NewAlterViewRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Pipe",
			objectType: sdk.ObjectTypePipe,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return createPipe(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Pipes.Alter(ctx, sdk.NewAlterPipeRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "RowAccessPolicy",
			objectType: sdk.ObjectTypeRowAccessPolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().RowAccessPolicy.CreateRowAccessPolicy(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.RowAccessPolicies.Alter(ctx, sdk.NewAlterRowAccessPolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.RowAccessPolicies.Alter(ctx, sdk.NewAlterRowAccessPolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "SessionPolicy",
			objectType: sdk.ObjectTypeSessionPolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().SessionPolicy.CreateSessionPolicy(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.SessionPolicies.Alter(ctx, sdk.NewAlterSessionPolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.SessionPolicies.Alter(ctx, sdk.NewAlterSessionPolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Stage",
			objectType: sdk.ObjectTypeStage,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().Stage.CreateStage(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Stages.Alter(ctx, sdk.NewAlterStageRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Stages.Alter(ctx, sdk.NewAlterStageRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Stream",
			objectType: sdk.ObjectTypeStream,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return createStream(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Streams.Alter(ctx, sdk.NewAlterStreamRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Streams.Alter(ctx, sdk.NewAlterStreamRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "StorageLifecyclePolicy",
			objectType: sdk.ObjectTypeStorageLifecyclePolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().StorageLifecyclePolicy.Create(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.StorageLifecyclePolicies.Alter(ctx, sdk.NewAlterStorageLifecyclePolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.StorageLifecyclePolicies.Alter(ctx, sdk.NewAlterStorageLifecyclePolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "AggregationPolicy",
			objectType: sdk.ObjectTypeAggregationPolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				id, cleanup := testClientHelper().AggregationPolicy.CreateAggregationPolicy(t)
				policy, err := client.AggregationPolicies.ShowByID(ctx, id)
				require.NoError(t, err)
				return policy, cleanup
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.AggregationPolicies.Alter(ctx, sdk.NewAlterAggregationPolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.AggregationPolicies.Alter(ctx, sdk.NewAlterAggregationPolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ProjectionPolicy",
			objectType: sdk.ObjectTypeProjectionPolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				id, cleanup := testClientHelper().ProjectionPolicy.CreateProjectionPolicy(t)
				policy, err := client.ProjectionPolicies.ShowByID(ctx, id)
				require.NoError(t, err)
				return policy, cleanup
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.ProjectionPolicies.Alter(ctx, sdk.NewAlterProjectionPolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.ProjectionPolicies.Alter(ctx, sdk.NewAlterProjectionPolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "JoinPolicy",
			objectType: sdk.ObjectTypeJoinPolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				id, cleanup := testClientHelper().JoinPolicy.Create(t)
				policy, err := client.JoinPolicies.ShowByID(ctx, id)
				require.NoError(t, err)
				return policy, cleanup
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.JoinPolicies.Alter(ctx, sdk.NewAlterJoinPolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.JoinPolicies.Alter(ctx, sdk.NewAlterJoinPolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "FeaturePolicy",
			objectType: sdk.ObjectTypeFeaturePolicy,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				id, cleanup := testClientHelper().FeaturePolicy.Create(t)
				policy, err := client.FeaturePolicies.ShowByID(ctx, id)
				require.NoError(t, err)
				return policy, cleanup
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "EventTable",
			objectType: sdk.ObjectTypeEventTable,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().EventTable.Create(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.EventTables.Alter(ctx, sdk.NewAlterEventTableRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.EventTables.Alter(ctx, sdk.NewAlterEventTableRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Table",
			objectType: sdk.ObjectTypeTable,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().Table.Create(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "InteractiveTable",
			objectType: sdk.ObjectTypeInteractiveTable,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().Table.CreateInteractiveTable(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Task",
			objectType: sdk.ObjectTypeTask,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().Task.Create(t)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Tasks.Alter(ctx, sdk.NewAlterTaskRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "View",
			objectType: sdk.ObjectTypeView,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				return testClientHelper().View.CreateView(t, "SELECT ROLE_NAME, ROLE_OWNER FROM INFORMATION_SCHEMA.APPLICABLE_ROLES")
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Views.Alter(ctx, sdk.NewAlterViewRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Views.Alter(ctx, sdk.NewAlterViewRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ImageRepository",
			objectType: sdk.ObjectTypeImageRepository,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				// TODO(SNOW-2070746): We set up a separate database and schema with capitalized ids. Remove this after fix on snowflake side.
				db, dbCleanup := testClientHelper().Database.CreateDatabaseWithParametersSet(t)
				t.Cleanup(dbCleanup)

				schema, schemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, db.ID())
				t.Cleanup(schemaCleanup)
				return testClientHelper().ImageRepository.CreateInSchema(t, schema.ID())
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.ImageRepositories.Alter(ctx, sdk.NewAlterImageRepositoryRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.ImageRepositories.Alter(ctx, sdk.NewAlterImageRepositoryRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Service",
			objectType: sdk.ObjectTypeService,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				computePool, computePoolCleanup := testClientHelper().ComputePool.Create(t)
				t.Cleanup(computePoolCleanup)

				db, dbCleanup := testClientHelper().Database.CreateDatabaseWithParametersSet(t)
				t.Cleanup(dbCleanup)

				schema, schemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, db.ID())
				t.Cleanup(schemaCleanup)

				id := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
				return testClientHelper().Service.CreateWithId(t, computePool.ID(), id)
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Services.Alter(ctx, sdk.NewAlterServiceRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Services.Alter(ctx, sdk.NewAlterServiceRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Agent",
			objectType: sdk.ObjectTypeAgent,
			setupObject: func() (IDProvider[sdk.SchemaObjectIdentifier], func()) {
				id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
				cleanup := testClientHelper().CortexAgent.CreateWithId(t, id)
				agent, err := testClientHelper().CortexAgent.Show(t, id)
				require.NoError(t, err)
				return agent, cleanup
			},
			setTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.TagAssociation) error {
				return client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypeAgent, id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Tags.Unset(ctx, sdk.NewUnsetTagRequest(sdk.ObjectTypeAgent, id).WithUnsetTags(tags))
			},
		},
	}

	for _, tc := range schemaObjectTestCases {
		t.Run(fmt.Sprintf("schema object %s", tc.name), func(t *testing.T) {
			idProvider, cleanup := tc.setupObject()
			t.Cleanup(cleanup)
			id := idProvider.ID()
			err := tc.setTags(id, tags)
			require.NoError(t, err)

			assertTagSet(id, tc.objectType)

			err = tc.unsetTags(id, unsetTags)
			require.NoError(t, err)

			assertTagUnset(id, tc.objectType)

			// test object methods
			testTagSet(id, tc.objectType)
		})
	}

	t.Run("schema object MaskingPolicy", func(t *testing.T) {
		maskingPolicy, cleanup := testClientHelper().MaskingPolicy.CreateMaskingPolicy(t)
		t.Cleanup(cleanup)
		id := maskingPolicy.ID()
		err := client.MaskingPolicies.Alter(ctx, sdk.NewAlterMaskingPolicyRequest(id).WithSetTags(tags))
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeMaskingPolicy)

		// assert that setting masking policy does not apply the tag on the masking policy
		refs, err := testClientHelper().PolicyReferences.GetPolicyReferences(t, tag.ID(), sdk.PolicyEntityDomainTag)
		require.NoError(t, err)
		assert.Empty(t, refs)

		err = client.MaskingPolicies.Alter(ctx, sdk.NewAlterMaskingPolicyRequest(id).WithUnsetTags(unsetTags))
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeMaskingPolicy)

		// test object methods
		testTagSet(id, sdk.ObjectTypeMaskingPolicy)
	})

	columnTestCases := []struct {
		name        string
		setupObject func() (sdk.TableColumnIdentifier, func())
		setTags     func(sdk.TableColumnIdentifier, []sdk.TagAssociation) error
		unsetTags   func(sdk.TableColumnIdentifier, []sdk.ObjectIdentifier) error
	}{
		{
			name: "Table",
			setupObject: func() (sdk.TableColumnIdentifier, func()) {
				object, objectCleanup := testClientHelper().Table.Create(t)
				columnId := sdk.NewTableColumnIdentifier(object.ID().DatabaseName(), object.ID().SchemaName(), object.ID().Name(), "ID")
				return columnId, objectCleanup
			},
			setTags: func(id sdk.TableColumnIdentifier, tags []sdk.TagAssociation) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id.SchemaObjectId()).WithColumnAction(*sdk.NewTableColumnActionRequest().
					WithSetTags(*sdk.NewTableSetColumnTagsRequest(id.Name(), tags))))
			},
			unsetTags: func(id sdk.TableColumnIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id.SchemaObjectId()).WithColumnAction(*sdk.NewTableColumnActionRequest().
					WithUnsetTags(*sdk.NewTableUnsetColumnTagsRequest(id.Name(), tags))))
			},
		},
		{
			name: "View",
			setupObject: func() (sdk.TableColumnIdentifier, func()) {
				object, objectCleanup := testClientHelper().View.CreateView(t, "SELECT ROLE_NAME, ROLE_OWNER FROM INFORMATION_SCHEMA.APPLICABLE_ROLES")
				t.Cleanup(objectCleanup)
				columnId := sdk.NewTableColumnIdentifier(object.ID().DatabaseName(), object.ID().SchemaName(), object.ID().Name(), "ROLE_NAME")
				return columnId, objectCleanup
			},
			setTags: func(id sdk.TableColumnIdentifier, tags []sdk.TagAssociation) error {
				return client.Views.Alter(ctx, sdk.NewAlterViewRequest(id.SchemaObjectId()).WithSetTagsOnColumn(
					*sdk.NewViewSetColumnTagsRequest("ROLE_NAME", tags),
				))
			},
			unsetTags: func(id sdk.TableColumnIdentifier, tags []sdk.ObjectIdentifier) error {
				return client.Views.Alter(ctx, sdk.NewAlterViewRequest(id.SchemaObjectId()).WithUnsetTagsOnColumn(
					*sdk.NewViewUnsetColumnTagsRequest("ROLE_NAME", tags),
				))
			},
		},
	}

	for _, tc := range columnTestCases {
		t.Run(fmt.Sprintf("column in %s", tc.name), func(t *testing.T) {
			id, cleanup := tc.setupObject()
			t.Cleanup(cleanup)
			err := tc.setTags(id, tags)
			require.NoError(t, err)

			assertTagSet(id, sdk.ObjectTypeColumn)

			err = tc.unsetTags(id, unsetTags)
			require.NoError(t, err)

			assertTagUnset(id, sdk.ObjectTypeColumn)

			// test object methods
			testTagSet(id, sdk.ObjectTypeColumn)
		})
	}

	t.Run("iceberg table column", func(t *testing.T) {
		// Iceberg table columns are handled separately because they use a dedicated object type.
		object, objectCleanup := testClientHelper().IcebergTable.Create(t)
		id := sdk.NewTableColumnIdentifier(object.ID().DatabaseName(), object.ID().SchemaName(), object.ID().Name(), "ID")
		t.Cleanup(objectCleanup)
		err := client.IcebergTables.Alter(ctx, sdk.NewAlterIcebergTableRequest(id.SchemaObjectId()).WithSetTagsOnColumn(*sdk.NewTableSetColumnTagsRequest(id.Name(), tags)))
		require.NoError(t, err)

		assertTagSet(id, sdk.ObjectTypeColumn)

		err = client.IcebergTables.Alter(ctx, sdk.NewAlterIcebergTableRequest(id.SchemaObjectId()).WithUnsetTagsOnColumn(*sdk.NewTableUnsetColumnTagsRequest(id.Name(), unsetTags)))
		require.NoError(t, err)

		assertTagUnset(id, sdk.ObjectTypeColumn)

		// test object methods
		testTagSet(id, sdk.ObjectTypeIcebergTableColumn)
	})
	schemaObjectWithArgumentsTestCases := []struct {
		name        string
		objectType  sdk.ObjectType
		setupObject func() sdk.SchemaObjectIdentifierWithArguments
		setTags     func(sdk.SchemaObjectIdentifierWithArguments, []sdk.TagAssociation) error
		unsetTags   func(sdk.SchemaObjectIdentifierWithArguments, []sdk.ObjectIdentifier) error
	}{
		{
			name:       "Function",
			objectType: sdk.ObjectTypeFunction,
			setupObject: func() sdk.SchemaObjectIdentifierWithArguments {
				// cleanup is set up in the Create function
				function := testClientHelper().Function.Create(t, testdatatypes.DataTypeNumber)
				return function.ID()
			},
			setTags: func(id sdk.SchemaObjectIdentifierWithArguments, tags []sdk.TagAssociation) error {
				return client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifierWithArguments, tags []sdk.ObjectIdentifier) error {
				return client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "ExternalFunction",
			objectType: sdk.ObjectTypeExternalFunction,
			setupObject: func() sdk.SchemaObjectIdentifierWithArguments {
				integration, integrationCleanup := testClientHelper().ApiIntegration.Create(t)
				t.Cleanup(integrationCleanup)
				// cleanup is set up in the Create function
				function := testClientHelper().ExternalFunction.Create(t, integration.ID(), testdatatypes.DataTypeNumber)
				return function.ID()
			},
			setTags: func(id sdk.SchemaObjectIdentifierWithArguments, tags []sdk.TagAssociation) error {
				return client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifierWithArguments, tags []sdk.ObjectIdentifier) error {
				return client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithUnsetTags(tags))
			},
		},
		{
			name:       "Procedure",
			objectType: sdk.ObjectTypeProcedure,
			setupObject: func() sdk.SchemaObjectIdentifierWithArguments {
				// cleanup is set up in the Create procedure
				procedure, cleanupProcedure := testClientHelper().Procedure.Create(t, testdatatypes.DataTypeNumber)
				t.Cleanup(cleanupProcedure)
				return procedure.ID()
			},
			setTags: func(id sdk.SchemaObjectIdentifierWithArguments, tags []sdk.TagAssociation) error {
				return client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithSetTags(tags))
			},
			unsetTags: func(id sdk.SchemaObjectIdentifierWithArguments, tags []sdk.ObjectIdentifier) error {
				return client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithUnsetTags(tags))
			},
		},
	}

	for _, tc := range schemaObjectWithArgumentsTestCases {
		t.Run(fmt.Sprintf("schema object with arguments %s", tc.name), func(t *testing.T) {
			id := tc.setupObject()
			err := tc.setTags(id, tags)
			require.NoError(t, err)

			assertTagSet(id, tc.objectType)

			err = tc.unsetTags(id, unsetTags)
			require.NoError(t, err)

			assertTagUnset(id, tc.objectType)

			// test object methods
			testTagSet(id, tc.objectType)
		})
	}
}

func TestInt_TagsPropagation(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	t.Run("tag with propagation set on schema is visible on table via inheritance", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency)),
		)
		t.Cleanup(tagCleanup)

		schemaId := testClientHelper().Ids.RandomDatabaseObjectIdentifier()
		schema, schemaCleanup := testClientHelper().Schema.CreateSchemaWithRequest(t, schemaId, sdk.NewCreateSchemaRequest(schemaId).
			WithTag([]sdk.TagAssociation{{Name: tag.ID(), Value: "schema_value"}}))
		t.Cleanup(schemaCleanup)

		table, tableCleanup := testClientHelper().Table.CreateInSchema(t, schema.ID())
		t.Cleanup(tableCleanup)

		assertTagSetWithReference(t, tag.ID(), table.ID(), sdk.TagReferenceObjectDomainTable, "schema_value", sdk.TagReferenceObjectDomainSchema, sdk.TagReferenceApplyMethodInherited)

		view, viewCleanup := testClientHelper().View.CreateViewInSchema(t, fmt.Sprintf("SELECT * FROM %s", table.ID().FullyQualifiedName()), schema.ID())
		t.Cleanup(viewCleanup)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "schema_value", sdk.TagReferenceObjectDomainSchema, sdk.TagReferenceApplyMethodInherited)

		// explicit set overrides propagated value
		err := client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypeView, view.ID()).WithSetTags([]sdk.TagAssociation{
			{Name: tag.ID(), Value: "explicit_value"},
		}))
		require.NoError(t, err)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "explicit_value", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodManual)

		// unset reverts to propagated value
		err = client.Tags.Unset(ctx, sdk.NewUnsetTagRequest(sdk.ObjectTypeView, view.ID()).WithUnsetTags([]sdk.ObjectIdentifier{tag.ID()}))
		require.NoError(t, err)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "schema_value", sdk.TagReferenceObjectDomainSchema, sdk.TagReferenceApplyMethodInherited)
	})

	t.Run("propagate on dependency: source value update propagates to target", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency)),
		)
		t.Cleanup(tagCleanup)

		table, tableCleanup := testClientHelper().Table.CreateWithRequest(
			t,
			sdk.NewCreateTableRequest(
				testClientHelper().Ids.RandomSchemaObjectIdentifier(), *sdk.NewCreateTableColumnsAndConstraintsRequest().WithColumns([]sdk.TableColumnRequest{*sdk.NewTableColumnRequest("ID", testdatatypes.DataTypeNumber)})).
				WithTag([]sdk.TagAssociation{
					{Name: tag.ID(), Value: "v1"},
				}),
		)
		t.Cleanup(tableCleanup)

		view, viewCleanup := testClientHelper().View.CreateView(t, fmt.Sprintf("SELECT * FROM %s", table.ID().FullyQualifiedName()))
		t.Cleanup(viewCleanup)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "v1", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)

		err := client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypeTable, table.ID()).
			WithSetTags([]sdk.TagAssociation{
				{Name: tag.ID(), Value: "v2"},
			}))
		require.NoError(t, err)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "v2", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)
	})

	t.Run("propagate on dependency: removing tag from source removes from target", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency)),
		)
		t.Cleanup(tagCleanup)

		table, tableCleanup := testClientHelper().Table.CreateWithRequest(
			t,
			sdk.NewCreateTableRequest(
				testClientHelper().Ids.RandomSchemaObjectIdentifier(), *sdk.NewCreateTableColumnsAndConstraintsRequest().WithColumns([]sdk.TableColumnRequest{*sdk.NewTableColumnRequest("ID", testdatatypes.DataTypeNumber)})).WithTag([]sdk.TagAssociation{{Name: tag.ID(), Value: "will_be_removed"}}),
		)
		t.Cleanup(tableCleanup)

		view, viewCleanup := testClientHelper().View.CreateView(t, fmt.Sprintf("SELECT * FROM %s", table.ID().FullyQualifiedName()))
		t.Cleanup(viewCleanup)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "will_be_removed", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)

		err := client.Tags.Unset(ctx, sdk.NewUnsetTagRequest(sdk.ObjectTypeTable, table.ID()).WithUnsetTags([]sdk.ObjectIdentifier{tag.ID()}))
		require.NoError(t, err)

		assertTagUnset(t, tag.ID(), view.ID(), sdk.ObjectTypeView)
	})

	t.Run("propagate on data movement: tag propagates via CTAS", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDataMovement)),
		)
		t.Cleanup(tagCleanup)

		table, tableCleanup := testClientHelper().Table.Create(t)
		t.Cleanup(tableCleanup)

		err := client.Tags.Set(ctx, sdk.NewSetTagRequest(sdk.ObjectTypeTable, table.ID()).WithSetTags([]sdk.TagAssociation{
			{Name: tag.ID(), Value: "data_movement_value"},
		}))
		require.NoError(t, err)

		ctasTable, ctasTableCleanup := testClientHelper().Table.CreateAsSelectFrom(t, table.ID())
		t.Cleanup(ctasTableCleanup)

		assertTagSetWithReference(t, tag.ID(), ctasTable.ID(), sdk.TagReferenceObjectDomainTable, "data_movement_value", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)
	})

	t.Run("conflict: default resolution produces CONFLICT string", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency)),
		)
		t.Cleanup(tagCleanup)

		view := testClientHelper().Tag.SetupTagPropagationConflictOnView(t, tag.ID(), "value_from_table1", "value_from_table2")
		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "CONFLICT", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)

		err := client.Tags.Alter(ctx, sdk.NewAlterTagRequest(tag.ID()).
			WithSet(*sdk.NewTagSetRequest().WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
				WithOnConflict(sdk.TagOnConflictRequest{
					CustomValue: sdk.String("HIGHLY CONFIDENTIAL"),
				}))))
		require.NoError(t, err)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "HIGHLY CONFIDENTIAL", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)
	})

	t.Run("conflict: ALLOWED_VALUES_SEQUENCE resolves using order", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings([]string{"confidential", "internal", "public"})).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
					WithOnConflict(sdk.TagOnConflictRequest{
						AllowedValuesSequence: sdk.Bool(true),
					})),
		)
		t.Cleanup(tagCleanup)

		view := testClientHelper().Tag.SetupTagPropagationConflictOnView(t, tag.ID(), "internal", "public")
		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "internal", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)

		err := client.Tags.Alter(
			ctx, sdk.NewAlterTagRequest(tag.ID()).
				WithSet(
					*sdk.NewTagSetRequest().
						WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings([]string{"public", "internal", "confidential"})),
				),
		)
		require.NoError(t, err)

		err = client.Tags.Alter(ctx, sdk.NewAlterTagRequest(tag.ID()).WithSet(*sdk.NewTagSetRequest().WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
			WithOnConflict(sdk.TagOnConflictRequest{
				AllowedValuesSequence: sdk.Bool(true),
			}))))
		require.NoError(t, err)

		assertTagSetWithReference(t, tag.ID(), view.ID(), sdk.TagReferenceObjectDomainTable, "public", sdk.TagReferenceObjectDomainTable, sdk.TagReferenceApplyMethodPropagated)
	})
}

// TestInt_Tags_OnConflict_Bcr2291 verifies that the on_conflict field added to SHOW TAGS by BCR-2291
// (bundle 2026_03) is correctly parsed and surfaced through ShowByID when the bundle is enabled.
func TestInt_Tags_OnConflict_Bcr2291(t *testing.T) {
	t.Run("create with custom_value is returned by ShowByID", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
					WithOnConflict(sdk.TagOnConflictRequest{CustomValue: sdk.String("HIGHLY CONFIDENTIAL")})),
		)
		t.Cleanup(tagCleanup)

		assertThatObject(
			t, objectassert.Tag(t, tag.ID()).
				HasOnConflict("HIGHLY CONFIDENTIAL"),
		)
	})

	t.Run("create with allowed_values_sequence is returned by ShowByID", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings([]string{"confidential", "internal", "public"})).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
					WithOnConflict(sdk.TagOnConflictRequest{AllowedValuesSequence: sdk.Bool(true)})),
		)
		t.Cleanup(tagCleanup)

		assertThatObject(
			t, objectassert.Tag(t, tag.ID()).
				HasOnConflict(sdk.TagOnConflictAllowedValuesSequence),
		)
	})

	t.Run("alter on_conflict custom value", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency)),
		)
		t.Cleanup(tagCleanup)

		assertThatObject(t, objectassert.Tag(t, tag.ID()).HasNoOnConflict())

		testClientHelper().Tag.Alter(t, sdk.NewAlterTagRequest(tag.ID()).
			WithSet(*sdk.NewTagSetRequest().WithPropagate(*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
				WithOnConflict(sdk.TagOnConflictRequest{CustomValue: sdk.String("my_custom_value")}))))

		assertThatObject(
			t, objectassert.Tag(t, tag.ID()).
				HasOnConflict("my_custom_value"),
		)

		testClientHelper().Tag.Alter(t, sdk.NewAlterTagRequest(tag.ID()).
			WithUnset(*sdk.NewTagUnsetRequest().WithPropagate(true)))

		assertThatObject(t, objectassert.Tag(t, tag.ID()).HasNoOnConflict())
	})

	t.Run("alter on_conflict allowed values sequence", func(t *testing.T) {
		tag, tagCleanup := testClientHelper().Tag.CreateWithRequest(
			t,
			sdk.NewCreateTagRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
				WithAllowedValues(*sdk.NewAllowedValuesRequestFromStrings([]string{"confidential", "internal", "public"})).
				WithPropagate(
					*sdk.NewTagPropagateRequest().WithPropagationMethod(sdk.TagPropagationOnDependency).
						WithOnConflict(sdk.TagOnConflictRequest{AllowedValuesSequence: sdk.Bool(true)}),
				),
		)
		t.Cleanup(tagCleanup)

		assertThatObject(t, objectassert.Tag(t, tag.ID()).HasOnConflict(sdk.TagOnConflictAllowedValuesSequence))

		testClientHelper().Tag.Alter(t, sdk.NewAlterTagRequest(tag.ID()).
			WithUnset(*sdk.NewTagUnsetRequest().WithPropagate(true)))

		assertThatObject(t, objectassert.Tag(t, tag.ID()).HasNoOnConflict())
	})
}
