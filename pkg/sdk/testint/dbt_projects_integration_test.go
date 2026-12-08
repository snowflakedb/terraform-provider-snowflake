//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_DbtProjects(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	from := testClientHelper().DbtProjectPutSource(t, stage)

	networkRule, networkRuleCleanup := testClientHelper().NetworkRule.Create(t)
	t.Cleanup(networkRuleCleanup)
	integrationId1, integration1Cleanup := testClientHelper().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integration1Cleanup)
	integrationId2, integration2Cleanup := testClientHelper().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integration2Cleanup)

	// Snowflake quotes only the parts of the name that need it: the test database and schema are lower case, and the
	// generated project names are upper case.
	locationUri := func(id sdk.SchemaObjectIdentifier) string {
		return fmt.Sprintf("snow://dbt/%s.%s/versions/live/", id.SchemaId().FullyQualifiedName(), id.Name())
	}

	// Compiling on create runs dbt, so the projects that the test does not compile are created without it.
	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		project, cleanup := testClientHelper().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier(), from).WithAutoCompile(false))
		t.Cleanup(cleanup)
		return project.ID()
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(id, from))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DbtProject.DropFunc(t, id))

		assertThatObject(t, objectassert.DbtProject(t, id).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasCreatedOnNotEmpty().
			HasUpdatedOnNotEmpty().
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasNoComment().
			HasDbtVersionNotEmpty().
			HasDbtSnowflakeVersionNotEmpty().
			HasNoDefaultTarget().
			HasNoDefaultEnvironment().
			HasDefaultWriteback(true).
			HasAutoCompile(true).
			HasNoExternalAccessIntegrations().
			HasNoLastDeployedFrom().
			HasDefaultVersion("LIVE").
			HasNoDefaultVersionName().
			HasNoDefaultVersionAlias().
			HasDefaultVersionLocationUri(locationUri(id)).
			HasDefaultVersionSourceLocationUri(from),
		)
		assertThatObject(t, objectassert.DbtProjectDetails(t, id).
			HasName(id.Name()).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasNoComment().
			HasDbtVersionNotEmpty().
			HasDbtSnowflakeVersionNotEmpty().
			HasNoDefaultTarget().
			HasNoDefaultEnvironment().
			HasDefaultWriteback(true).
			HasAutoCompile(true).
			HasNoExternalAccessIntegrations().
			HasNoLastDeployedFrom().
			HasDefaultVersion("LIVE").
			HasNoDefaultVersionName().
			HasNoDefaultVersionAlias().
			HasDefaultVersionLocationUri(locationUri(id)).
			HasDefaultVersionSourceLocationUri(from),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(id, from).
			WithIfNotExists(true).
			WithDbtVersion("1.10.15").
			WithDefaultTarget("prod").
			WithDefaultEnvironment("dev").
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{integrationId1, integrationId2}).
			WithAutoCompile(false).
			WithDefaultWriteback(false).
			WithComment(comment))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DbtProject.DropFunc(t, id))

		assertThatObject(t, objectassert.DbtProject(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasDbtVersion("1.10.15").
			HasDbtSnowflakeVersionNotEmpty().
			HasDefaultTarget("prod").
			HasDefaultEnvironment("dev").
			HasDefaultWriteback(false).
			HasAutoCompile(false).
			HasExternalAccessIntegrations(integrationId1, integrationId2),
		)
		assertThatObject(t, objectassert.DbtProjectDetails(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasDbtVersion("1.10.15").
			HasDefaultTarget("prod").
			HasDefaultEnvironment("dev").
			HasDefaultWriteback(false).
			HasAutoCompile(false).
			HasExternalAccessIntegrations(integrationId1, integrationId2),
		)

		err = client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(id, from).
			WithIfNotExists(true).
			WithAutoCompile(false).
			WithComment("other comment"))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DbtProject(t, id).
			HasComment(comment),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(id, from).
			WithOrReplace(true).
			WithAutoCompile(false).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.DbtProject(t, id).
			HasComment(comment),
		)
	})

	t.Run("create: already exists", func(t *testing.T) {
		id := createBasic(t)

		err := client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(id, from).WithAutoCompile(false))
		require.ErrorContains(t, err, "already exists")
	})

	t.Run("show: like, in, starts with, and limit", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		prefix := random.AlphaN(6)
		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id2 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id3 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		for _, id := range []sdk.SchemaObjectIdentifier{id1, id2, id3} {
			_, cleanup := testClientHelper().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(id, from).WithAutoCompile(false))
			t.Cleanup(cleanup)
		}

		byLike, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.DbtProjectFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()),
		)

		byStartsWith, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, byStartsWith, 2)

		byLimit, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, byLimit, 1)

		// SHOW lists the projects by name, and the result starts after the name in FROM.
		first, second := min(id1.Name(), id2.Name()), max(id1.Name(), id2.Name())
		byLimitFrom, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
			WithLike(sdk.Like{Pattern: sdk.String(prefix + "%")}).
			WithIn(sdk.In{Schema: schema.ID()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(10), From: sdk.String(first)}))
		require.NoError(t, err)
		require.Len(t, byLimitFrom, 1)
		assertThatObject(t, objectassert.DbtProjectFromObject(t, &byLimitFrom[0]).
			HasName(second),
		)

		inSchema, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, inSchema, 3)

		inDatabase, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Database: id3.DatabaseId()}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 1)

		inAccount, err := client.DbtProjects.Show(ctx, sdk.NewShowDbtProjectRequest().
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
		_, cleanup1 := testClientHelper().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(id1, from).WithAutoCompile(false))
		t.Cleanup(cleanup1)
		_, cleanup2 := testClientHelper().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(id2, from).WithAutoCompile(false).WithComment("second"))
		t.Cleanup(cleanup2)

		assertThatObject(t, objectassert.DbtProject(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()).
			HasNoComment(),
		)
		assertThatObject(t, objectassert.DbtProject(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()).
			HasComment("second"),
		)
	})

	t.Run("show by id safely: existing and non-existing", func(t *testing.T) {
		id := createBasic(t)

		project, err := client.DbtProjects.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.DbtProjectFromObject(t, project).
			HasName(id.Name()),
		)

		_, err = client.DbtProjects.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		assertThatObject(t, objectassert.DbtProjectDetails(t, id).
			HasName(id.Name()).
			HasAutoCompile(false).
			HasDefaultVersionLocationUri(locationUri(id)),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.DbtProjects.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.DbtProjects.Alter(ctx, sdk.NewAlterDbtProjectRequest(id).
			WithIfExists(true).
			WithSet(*sdk.NewDbtProjectSetRequest().
				WithDbtVersion("1.10.15").
				WithDefaultTarget("prod").
				WithDefaultEnvironment("dev").
				WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{integrationId1, integrationId2}).
				WithAutoCompile(true).
				WithDefaultWriteback(false).
				WithComment(comment)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DbtProject(t, id).
			HasDbtVersion("1.10.15").
			HasDefaultTarget("prod").
			HasDefaultEnvironment("dev").
			HasExternalAccessIntegrations(integrationId1, integrationId2).
			HasAutoCompile(true).
			HasDefaultWriteback(false).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.DbtProjectDetails(t, id).
			HasDbtVersion("1.10.15").
			HasDefaultTarget("prod").
			HasDefaultEnvironment("dev").
			HasExternalAccessIntegrations(integrationId1, integrationId2).
			HasAutoCompile(true).
			HasDefaultWriteback(false).
			HasComment(comment),
		)

		// After the last integration is unset, Snowflake returns the text null, which the SDK reads as no integrations.
		err = client.DbtProjects.Alter(ctx, sdk.NewAlterDbtProjectRequest(id).
			WithIfExists(true).
			WithUnset(*sdk.NewDbtProjectUnsetRequest().
				WithDbtVersion(true).
				WithDefaultTarget(true).
				WithDefaultEnvironment(true).
				WithExternalAccessIntegrations(true).
				WithAutoCompile(true).
				WithDefaultWriteback(true).
				WithComment(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DbtProject(t, id).
			HasDbtVersionNotEmpty().
			HasNoDefaultTarget().
			HasNoDefaultEnvironment().
			HasNoExternalAccessIntegrations().
			HasAutoCompile(true).
			HasDefaultWriteback(true).
			HasNoComment(),
		)
		assertThatObject(t, objectassert.DbtProjectDetails(t, id).
			HasNoExternalAccessIntegrations().
			HasNoComment(),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.DbtProjects.Alter(ctx, sdk.NewAlterDbtProjectRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewDbtProjectSetRequest().WithComment("x")))
		require.NoError(t, err)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.DbtProjects.Alter(ctx, sdk.NewAlterDbtProjectRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DbtProject.DropFunc(t, newId))

		_, err = client.DbtProjects.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(t, objectassert.DbtProject(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("alter: rename to another schema", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())

		err := client.DbtProjects.Alter(ctx, sdk.NewAlterDbtProjectRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DbtProject.DropFunc(t, newId))

		assertThatObject(t, objectassert.DbtProject(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.DbtProjects.Drop(ctx, sdk.NewDropDbtProjectRequest(id))
		require.NoError(t, err)
		_, err = client.DbtProjects.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.DbtProjects.Drop(ctx, sdk.NewDropDbtProjectRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.DbtProjects.Drop(ctx, sdk.NewDropDbtProjectRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.DbtProjects.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.DbtProjects.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.DbtProjects.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})
}

func TestInt_DbtProjectsExecute(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// Every test works in its own schema, so the view that a run builds is dropped with it.
	type project struct {
		id      sdk.SchemaObjectIdentifier
		modelId sdk.SchemaObjectIdentifier
		stage   *sdk.Stage
	}
	setup := func(t *testing.T) project {
		t.Helper()
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		stage, stageCleanup := testClientHelper().Stage.CreateStageInSchema(t, schema.ID())
		t.Cleanup(stageCleanup)
		from := testClientHelper().DbtProjectPutSource(t, stage)

		created, cleanup := testClientHelper().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID()), from).WithAutoCompile(false))
		t.Cleanup(cleanup)
		return project{id: created.ID(), modelId: testClientHelper().DbtProject.ModelId(stage), stage: stage}
	}

	t.Run("execute: default", func(t *testing.T) {
		p := setup(t)

		result, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(p.id))
		require.NoError(t, err)
		require.Len(t, result, 1)
		require.True(t, result[0].Success)
		require.Contains(t, result[0].Stdout, "Running with dbt=")

		_, err = testClientHelper().View.Show(t, p.modelId)
		require.NoError(t, err)
	})

	t.Run("execute: complete", func(t *testing.T) {
		p := setup(t)

		result, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(p.id).
			WithArgs("run --target prod").
			WithDbtVersion("1.10.15").
			WithEnvVars([]sdk.DbtProjectEnvVarRequest{*sdk.NewDbtProjectEnvVarRequest("DBT_KEY", "value")}).
			WithImports([]sdk.DbtProjectImportRequest{*sdk.NewDbtProjectImportRequest(p.stage.Location()).WithAs("source")}).
			WithWriteback(false))
		require.NoError(t, err)
		require.Len(t, result, 1)
		require.True(t, result[0].Success)
		require.Contains(t, result[0].Stdout, "Running with dbt=1.10")

		_, err = testClientHelper().View.Show(t, p.modelId)
		require.NoError(t, err)
	})

	t.Run("execute: compile does not build the model", func(t *testing.T) {
		p := setup(t)

		result, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(p.id).WithArgs("compile"))
		require.NoError(t, err)
		require.Len(t, result, 1)
		require.True(t, result[0].Success)

		_, err = testClientHelper().View.Show(t, p.modelId)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("execute: unsupported command", func(t *testing.T) {
		p := setup(t)

		_, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(p.id).WithArgs("not_a_command"))
		require.ErrorContains(t, err, "is not supported")
	})

	t.Run("execute: env var without the DBT_ prefix", func(t *testing.T) {
		p := setup(t)

		_, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(p.id).
			WithEnvVars([]sdk.DbtProjectEnvVarRequest{*sdk.NewDbtProjectEnvVarRequest("KEY", "value")}))
		require.ErrorContains(t, err, "env var name must start with 'DBT_'")
	})

	t.Run("execute: non-existing project", func(t *testing.T) {
		_, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("deploy: from another stage", func(t *testing.T) {
		p := setup(t)
		otherStage, otherStageCleanup := testClientHelper().Stage.CreateStageInSchema(t, p.id.SchemaId())
		t.Cleanup(otherStageCleanup)
		otherFrom := testClientHelper().DbtProjectPutSource(t, otherStage)

		err := client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequest(p.id, otherFrom))
		require.NoError(t, err)

		assertThatObject(t, objectassert.DbtProject(t, p.id).
			HasDefaultVersionSourceLocationUri(otherFrom),
		)
	})

	t.Run("deploy: non-existing project", func(t *testing.T) {
		p := setup(t)

		err := client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequest(NonExistingSchemaObjectIdentifier, p.stage.Location()))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: executed project keeps the built model", func(t *testing.T) {
		p := setup(t)
		testClientHelper().DbtProject.Execute(t, sdk.NewExecuteDbtProjectRequest(p.id))

		err := client.DbtProjects.Drop(ctx, sdk.NewDropDbtProjectRequest(p.id))
		require.NoError(t, err)
		_, err = client.DbtProjects.ShowByID(ctx, p.id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		_, err = testClientHelper().View.Show(t, p.modelId)
		require.NoError(t, err)
	})
}
