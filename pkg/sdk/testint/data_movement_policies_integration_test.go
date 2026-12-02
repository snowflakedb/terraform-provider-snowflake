//go:build non_account_level_tests

package testint

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_DataMovementPolicies(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	rulesDatabase, rulesDatabaseCleanup := testClientHelper().Database.CreateDatabase(t)
	t.Cleanup(rulesDatabaseCleanup)
	rulesSchema, rulesSchemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, rulesDatabase.ID())
	t.Cleanup(rulesSchemaCleanup)

	createRuleInSchema := func(t *testing.T, ruleType sdk.DataMovementRuleType, schemaId sdk.DatabaseObjectIdentifier) sdk.SchemaObjectIdentifier {
		t.Helper()
		id, cleanup := testClientHelper().DataMovementPolicy.CreateRuleInSchema(t, ruleType, schemaId)
		t.Cleanup(cleanup)
		return id
	}

	createRule := func(t *testing.T, ruleType sdk.DataMovementRuleType) sdk.SchemaObjectIdentifier {
		t.Helper()
		return createRuleInSchema(t, ruleType, rulesSchema.ID())
	}

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		policy, cleanup := testClientHelper().DataMovementPolicy.Create(t)
		t.Cleanup(cleanup)
		return policy.ID()
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.DataMovementPolicies.Create(ctx, sdk.NewCreateDataMovementPolicyRequest(id))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DataMovementPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.DataMovementPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("DATA_MOVEMENT_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasNoEnforceRules().
			HasNoAlertRules().
			HasComment(""),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchemaInDatabase(t, rulesDatabase.ID())
		t.Cleanup(otherSchemaCleanup)
		externalStageRule := createRule(t, sdk.DataMovementRuleTypeCopyIntoExternalStage)
		agentRule := createRule(t, sdk.DataMovementRuleTypeAgentAccess)
		otherSchemaRule := createRuleInSchema(t, sdk.DataMovementRuleTypeSnowsightUi, otherSchema.ID())
		fetchRule := createRule(t, sdk.DataMovementRuleTypeProgrammaticFetch)

		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.DataMovementPolicies.Create(ctx, sdk.NewCreateDataMovementPolicyRequest(id).
			WithIfNotExists(true).
			WithEnforceRules([]sdk.SchemaObjectIdentifier{externalStageRule, agentRule, otherSchemaRule}).
			WithAlertRules([]sdk.SchemaObjectIdentifier{fetchRule}).
			WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DataMovementPolicy.DropFunc(t, id))

		assertThatObject(t, objectassert.DataMovementPolicy(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("DATA_MOVEMENT_POLICY").
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE").
			HasOptions(""),
		)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasEnforceRules(externalStageRule.Name(), agentRule.Name(), otherSchemaRule.Name()).
			HasAlertRules(fetchRule.Name()).
			HasComment(comment),
		)

		err = client.DataMovementPolicies.Create(ctx, sdk.NewCreateDataMovementPolicyRequest(id).
			WithIfNotExists(true))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasEnforceRules(externalStageRule.Name(), agentRule.Name(), otherSchemaRule.Name()).
			HasAlertRules(fetchRule.Name()).
			HasComment(comment),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		enforceRule := createRule(t, sdk.DataMovementRuleTypeCopyIntoInternalStage)
		id := createBasic(t)
		comment := random.Comment()

		err := client.DataMovementPolicies.Create(ctx, sdk.NewCreateDataMovementPolicyRequest(id).
			WithOrReplace(true).
			WithEnforceRules([]sdk.SchemaObjectIdentifier{enforceRule}).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.DataMovementPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasEnforceRules(enforceRule.Name()).
			HasNoAlertRules().
			HasComment(comment),
		)
	})

	t.Run("show: like, in, starts with, and limit", func(t *testing.T) {
		id := createBasic(t)

		shown, err := client.DataMovementPolicies.Show(ctx, sdk.NewShowDataMovementPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id.Name())}).
			WithIn(sdk.In{Schema: id.SchemaId()}).
			WithStartsWith(id.Name()).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, shown, 1)
		assertThatObject(t, objectassert.DataMovementPolicyFromObject(t, &shown[0]).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasKind("DATA_MOVEMENT_POLICY"),
		)

		inDatabase, err := client.DataMovementPolicies.Show(ctx, sdk.NewShowDataMovementPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id.Name())}).
			WithIn(sdk.In{Database: id.DatabaseId()}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 1)

		inAccount, err := client.DataMovementPolicies.Show(ctx, sdk.NewShowDataMovementPolicyRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id.Name())}).
			WithIn(sdk.In{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.DataMovementPolicies.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		enforceRule := createRule(t, sdk.DataMovementRuleTypeUiDownload)
		alertRule := createRule(t, sdk.DataMovementRuleTypeSnowsightUi)
		id := createBasic(t)
		comment := random.Comment()

		err := client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).
			WithIfExists(true).
			WithSet(*sdk.NewDataMovementPolicySetRequest().
				WithEnforceRules([]sdk.SchemaObjectIdentifier{enforceRule}).
				WithAlertRules([]sdk.SchemaObjectIdentifier{alertRule}).
				WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DataMovementPolicy(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasEnforceRules(enforceRule.Name()).
			HasAlertRules(alertRule.Name()).
			HasComment(comment),
		)

		err = client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).
			WithUnset(*sdk.NewDataMovementPolicyUnsetRequest().
				WithEnforceRules(true).
				WithAlertRules(true).
				WithComment(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DataMovementPolicy(t, id).
			HasComment(""),
		)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasNoEnforceRules().
			HasNoAlertRules().
			HasComment(""),
		)
	})

	t.Run("alter: add and remove", func(t *testing.T) {
		enforceRule := createRule(t, sdk.DataMovementRuleTypeCopyIntoExternalStage)
		addedEnforceRule := createRule(t, sdk.DataMovementRuleTypeAgentAccess)
		alertRule := createRule(t, sdk.DataMovementRuleTypeProgrammaticFetch)
		policy, cleanup := testClientHelper().DataMovementPolicy.CreateWithRequest(t, sdk.NewCreateDataMovementPolicyRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
			WithEnforceRules([]sdk.SchemaObjectIdentifier{enforceRule}))
		t.Cleanup(cleanup)
		id := policy.ID()

		err := client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).
			WithAdd(*sdk.NewDataMovementPolicyAddRequest().
				WithEnforceRules([]sdk.SchemaObjectIdentifier{addedEnforceRule}).
				WithAlertRules([]sdk.SchemaObjectIdentifier{alertRule})))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasEnforceRules(enforceRule.Name(), addedEnforceRule.Name()).
			HasAlertRules(alertRule.Name()),
		)

		err = client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).
			WithRemove(*sdk.NewDataMovementPolicyRemoveRequest().
				WithEnforceRules([]sdk.SchemaObjectIdentifier{enforceRule}).
				WithAlertRules([]sdk.SchemaObjectIdentifier{alertRule})))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).
			HasEnforceRules(addedEnforceRule.Name()).
			HasNoAlertRules(),
		)
	})

	// Snowflake upper-cases every part of a rule name in ENFORCE_RULES and ALERT_RULES, even a quoted one. The SDK always
	// quotes identifiers, so a policy can't reference a rule whose database, schema, or name has lower-case letters, although
	// the rule exists. Snowflake looks for the upper-cased object and fails with 002003.
	createLowerCaseRule := func(t *testing.T, id sdk.SchemaObjectIdentifier) sdk.SchemaObjectIdentifier {
		t.Helper()
		rule, cleanup := testClientHelper().DataMovementRule.CreateWithRequest(t, sdk.NewCreateDataMovementRuleRequest(id, sdk.DataMovementRuleTypeCopyIntoExternalStage, "(100)"))
		t.Cleanup(cleanup)
		require.Equal(t, id.Name(), rule.Name)
		return rule.ID()
	}

	requireRuleRejected := func(t *testing.T, rule sdk.SchemaObjectIdentifier) {
		t.Helper()
		rules := []sdk.SchemaObjectIdentifier{rule}

		err := client.DataMovementPolicies.Create(ctx, sdk.NewCreateDataMovementPolicyRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).WithEnforceRules(rules))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)

		id := createBasic(t)
		err = client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).WithSet(*sdk.NewDataMovementPolicySetRequest().WithEnforceRules(rules)))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
		err = client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).WithAdd(*sdk.NewDataMovementPolicyAddRequest().WithEnforceRules(rules)))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, id).HasNoEnforceRules())
	}

	t.Run("rule names: lower-case name is rejected", func(t *testing.T) {
		rule := createLowerCaseRule(t, sdk.NewSchemaObjectIdentifierInSchema(rulesSchema.ID(), strings.ToLower(testClientHelper().Ids.Alpha())))
		requireRuleRejected(t, rule)
	})

	t.Run("rule names: lower-case database and schema are rejected", func(t *testing.T) {
		databaseId := sdk.NewAccountObjectIdentifier(strings.ToLower(testClientHelper().Ids.Alpha()))
		_, databaseCleanup := testClientHelper().Database.CreateDatabaseWithIdentifier(t, databaseId)
		t.Cleanup(databaseCleanup)
		schemaId := sdk.NewDatabaseObjectIdentifier(databaseId.Name(), strings.ToLower(testClientHelper().Ids.Alpha()))
		_, schemaCleanup := testClientHelper().Schema.CreateSchemaWithIdentifier(t, schemaId)
		t.Cleanup(schemaCleanup)

		rule := createLowerCaseRule(t, testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schemaId))
		requireRuleRejected(t, rule)
	})

	// A reference is matched case-insensitively, so a policy accepts a lower-case reference to an upper-case rule, and
	// DESCRIBE returns the upper-case name. A configuration that keeps the lower-case reference differs from DESCRIBE.
	t.Run("rule names: reference casing is not preserved", func(t *testing.T) {
		upperRule := createRule(t, sdk.DataMovementRuleTypeAgentAccess)
		lowerReference := sdk.NewSchemaObjectIdentifierInSchema(
			sdk.NewDatabaseObjectIdentifier(strings.ToLower(upperRule.DatabaseName()), strings.ToLower(upperRule.SchemaName())),
			strings.ToLower(upperRule.Name()),
		)

		policy, cleanup := testClientHelper().DataMovementPolicy.CreateWithRequest(t, sdk.NewCreateDataMovementPolicyRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).
			WithEnforceRules([]sdk.SchemaObjectIdentifier{lowerReference}))
		t.Cleanup(cleanup)

		assertThatObject(t, objectassert.DataMovementPolicyDetails(t, policy.ID()).
			HasEnforceRules(upperRule.Name()),
		)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.DataMovementPolicies.Alter(ctx, sdk.NewAlterDataMovementPolicyRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DataMovementPolicy.DropFunc(t, newId))

		_, err = client.DataMovementPolicies.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(t, objectassert.DataMovementPolicy(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()).
			HasKind("DATA_MOVEMENT_POLICY"),
		)
	})

	t.Run("drop: if exists", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.DataMovementPolicies.Drop(ctx, sdk.NewDropDataMovementPolicyRequest(id).WithIfExists(true))
		require.NoError(t, err)

		created := createBasic(t)
		err = client.DataMovementPolicies.Drop(ctx, sdk.NewDropDataMovementPolicyRequest(created))
		require.NoError(t, err)
		_, err = client.DataMovementPolicies.ShowByID(ctx, created)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})
}
