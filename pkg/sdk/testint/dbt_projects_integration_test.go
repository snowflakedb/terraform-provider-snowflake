//go:build non_account_level_tests

package testint

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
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

// The source of a dbt project is an internal named stage, a Git repository, or the live version of an existing dbt project.
// SHOW and DESCRIBE return the source location of the live version as it was written in the statement.
func TestInt_DbtProjectsSources(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	createFrom := func(t *testing.T, from string) sdk.SchemaObjectIdentifier {
		t.Helper()
		project, cleanup := testClientHelper().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier(), from).WithAutoCompile(false))
		t.Cleanup(cleanup)
		return project.ID()
	}

	t.Run("internal named stage: the written location, with and without a path", func(t *testing.T) {
		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)
		root := testClientHelper().DbtProjectPutSource(t, stage)
		path := testClientHelper().DbtProjectPutSourceInPath(t, stage, "project")
		nested := testClientHelper().DbtProjectPutSourceInPath(t, stage, "nested/project")

		for _, tc := range []struct{ name, from, expected string }{
			{name: "stage root", from: root, expected: root},
			{name: "path", from: path, expected: path + "/"},
			{name: "path with a trailing slash", from: path + "/", expected: path + "/"},
			{name: "nested path", from: nested, expected: nested + "/"},
			{name: "nested path with a trailing slash", from: nested + "/", expected: nested + "/"},
		} {
			id := createFrom(t, tc.from)
			assertThatObject(t, objectassert.DbtProject(t, id).
				HasDefaultVersionSourceLocationUri(tc.expected).
				HasNoLastDeployedFrom(),
			)
			assertThatObject(t, objectassert.DbtProjectDetails(t, id).
				HasDefaultVersionSourceLocationUri(tc.expected).
				HasNoLastDeployedFrom(),
			)
		}
	})

	// Only a branch is a valid source of a dbt project: a tag and a commit are rejected, although a Git repository stage has them.
	// Snowflake does not check the content of the repository when the project is created without the compile.
	// TODO [next PRs]: cover a branch name with a slash, which has to be quoted in the location (@repo/branches/"feat/x"), and a
	// repository with a dbt_project.yml. Try our own repository with a protected branch and a dbt_project.yml in it.
	t.Run("git repository", func(t *testing.T) {
		origin := testvars.ExampleGitRepositoryOrigin
		apiIntegrationId, apiIntegrationCleanup := testClientHelper().ApiIntegration.CreateGitTokenWithAllowedOrigin(t, origin)
		t.Cleanup(apiIntegrationCleanup)
		repository, repositoryCleanup := testClientHelper().GitRepository.Create(t, testClientHelper().Ids.RandomSchemaObjectIdentifier(), origin, apiIntegrationId)
		t.Cleanup(repositoryCleanup)
		repositoryLocation := "@" + repository.ID().FullyQualifiedName()

		type lastDeployedFrom struct {
			StageUrl  string `json:"stage_url"`
			GitCommit string `json:"git_commit"`
			GitBranch string `json:"git_branch"`
			User      string `json:"user"`
			Timestamp string `json:"timestamp"`
		}
		// last_deployed_from is a JSON object; the commit and the timestamp depend on the repository and the run.
		assertSource := func(t *testing.T, from string, expectedLocation string, expectedBranch string) {
			t.Helper()
			id := createFrom(t, from)
			assertThatObject(t, objectassert.DbtProject(t, id).HasDefaultVersionSourceLocationUri(expectedLocation))
			assertThatObject(t, objectassert.DbtProjectDetails(t, id).HasDefaultVersionSourceLocationUri(expectedLocation))

			project, err := client.DbtProjects.ShowByID(ctx, id)
			require.NoError(t, err)
			require.NotNil(t, project.LastDeployedFrom)
			var deployed lastDeployedFrom
			require.NoError(t, json.Unmarshal([]byte(*project.LastDeployedFrom), &deployed))
			require.Equal(t, from, deployed.StageUrl)
			require.Equal(t, expectedBranch, deployed.GitBranch)
			require.NotEmpty(t, deployed.GitCommit)
			require.NotEmpty(t, deployed.User)
			require.NotEmpty(t, deployed.Timestamp)
		}

		t.Run("branch", func(t *testing.T) {
			from := repositoryLocation + "/branches/master"
			assertSource(t, from, from, "master")
		})

		t.Run("branch with a trailing slash", func(t *testing.T) {
			from := repositoryLocation + "/branches/master/"
			assertSource(t, from, from, "master")
		})

		t.Run("path: a trailing slash is added to the location and not to the written text", func(t *testing.T) {
			from := repositoryLocation + "/branches/master/models"
			assertSource(t, from, from+"/", "master")
		})

		t.Run("path with a trailing slash", func(t *testing.T) {
			from := repositoryLocation + "/branches/master/models/"
			assertSource(t, from, from, "master")
		})

		for _, tc := range []struct {
			name     string
			path     string
			expected string
		}{
			{name: "branch that does not exist", path: "/branches/does-not-exist", expected: "Requested branch doesnt exist"},
			{name: "tag", path: "/tags/0.0.1", expected: "Invalid git branch path"},
			{name: "commit", path: "/commits/7fd1a60b01f91b314f59955a4e4d4e80d8edf11d", expected: "Invalid git branch path"},
			{name: "short commit", path: "/commits/7fd1a60", expected: "Invalid git branch path"},
			{name: "no branch", path: "", expected: "must specify a scope"},
		} {
			t.Run("rejected: "+tc.name, func(t *testing.T) {
				err := client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier(), repositoryLocation+tc.path).WithAutoCompile(false))
				require.ErrorContains(t, err, tc.expected)
			})
		}
	})

	// A dbt project is the source as snow://dbt/<name>/versions/<version>/. Snowflake replaces head with live and last with the
	// last version, which is version$1 for a project that was deployed once.
	t.Run("existing dbt project", func(t *testing.T) {
		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)
		sourceId := createFrom(t, testClientHelper().DbtProjectPutSource(t, stage))
		location := func(version string) string {
			return fmt.Sprintf("snow://dbt/%s/versions/%s/", sourceId.FullyQualifiedName(), version)
		}

		for _, tc := range []struct {
			name     string
			from     string
			expected string
		}{
			{name: "live version", from: location("live"), expected: location("live")},
			{name: "live version without a trailing slash", from: strings.TrimSuffix(location("live"), "/"), expected: location("live")},
			{name: "live version with a path", from: location("live") + "models", expected: location("live") + "models/"},
			{name: "live version with a path and a trailing slash", from: location("live") + "models/", expected: location("live") + "models/"},
			{name: "version$1 is returned as written", from: location("version$1"), expected: location("version$1")},
			{name: "head is replaced with live", from: location("head"), expected: location("live")},
			{name: "last is replaced with version$1", from: location("last"), expected: location("version$1")},
		} {
			t.Run(tc.name, func(t *testing.T) {
				id := createFrom(t, tc.from)
				assertThatObject(t, objectassert.DbtProject(t, id).
					HasDefaultVersionSourceLocationUri(tc.expected).
					HasNoLastDeployedFrom(),
				)
				assertThatObject(t, objectassert.DbtProjectDetails(t, id).
					HasDefaultVersionSourceLocationUri(tc.expected).
					HasNoLastDeployedFrom(),
				)
			})
		}
	})

	// A new workspace has the empty version$1, and every commit adds the next version. The head of the workspace is the
	// live version when there is one and the last committed version otherwise. Snowflake replaces the head with the
	// version it resolved when it creates or deploys the project, and the project does not follow later commits.
	t.Run("workspace: the head is replaced with the version it resolved", func(t *testing.T) {
		workspaceId, workspaceCleanup := testClientHelper().Workspace.Create(t)
		t.Cleanup(workspaceCleanup)
		workspace := testClientHelper().Workspace
		version := func(v string) string { return workspace.VersionLocation(workspaceId, v) }
		assertSource := func(id sdk.SchemaObjectIdentifier, expected string) {
			assertThatObject(t, objectassert.DbtProject(t, id).HasDefaultVersionSourceLocationUri(expected).HasNoLastDeployedFrom())
			assertThatObject(t, objectassert.DbtProjectDetails(t, id).HasDefaultVersionSourceLocationUri(expected).HasNoLastDeployedFrom())
		}

		testClientHelper().DbtProjectCommitToWorkspace(t, workspaceId, "select 1 as id\n")
		id := createFrom(t, workspace.Location(workspaceId))
		assertSource(id, version("version$2"))

		testClientHelper().DbtProjectCommitToWorkspace(t, workspaceId, "select 2 as id\n")
		assertSource(id, version("version$2"))

		require.NoError(t, client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequest(id, workspace.Location(workspaceId))))
		assertSource(id, version("version$3"))

		assertSource(createFrom(t, workspace.Location(workspaceId)), version("version$3"))
		assertSource(createFrom(t, version("last")), version("version$3"))
		assertSource(createFrom(t, version("version$2")), version("version$2"))
		assertSource(createFrom(t, version("version$1")), version("version$1"))
	})

	// The live version has no number, so the deployed project keeps the location of a version that stops existing on commit and abort.
	t.Run("workspace: the live version", func(t *testing.T) {
		workspaceId, workspaceCleanup := testClientHelper().Workspace.Create(t)
		t.Cleanup(workspaceCleanup)
		workspace := testClientHelper().Workspace

		testClientHelper().DbtProjectCommitToWorkspace(t, workspaceId, "select 1 as id\n")
		workspace.AddLiveVersion(t, workspaceId)
		workspace.Put(t, workspaceId, "models", "DBT_MODEL.sql", "select 3 as id\n")

		id := createFrom(t, workspace.Location(workspaceId))
		live := workspace.VersionLocation(workspaceId, "live")
		assertThatObject(t, objectassert.DbtProject(t, id).HasDefaultVersionSourceLocationUri(live))

		workspace.Abort(t, workspaceId)
		assertThatObject(t, objectassert.DbtProject(t, id).HasDefaultVersionSourceLocationUri(live))

		_, err := client.DbtProjects.Execute(ctx, sdk.NewExecuteDbtProjectRequest(id).WithArgs("compile"))
		require.NoError(t, err)

		err = client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier(), live).WithAutoCompile(false))
		require.ErrorContains(t, err, "version live is not found")
	})

	// What the builders send is what ParseDbtProjectSource reads back from SHOW and DESCRIBE, for every kind of source.
	t.Run("source helpers: the parsed source of a created project is the built one", func(t *testing.T) {
		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)
		stageRoot := testClientHelper().DbtProjectPutSource(t, stage)
		testClientHelper().DbtProjectPutSourceInPath(t, stage, "project")
		sourceProject := createFrom(t, stageRoot)

		origin := testvars.ExampleGitRepositoryOrigin
		apiIntegrationId, apiIntegrationCleanup := testClientHelper().ApiIntegration.CreateGitTokenWithAllowedOrigin(t, origin)
		t.Cleanup(apiIntegrationCleanup)
		repository, repositoryCleanup := testClientHelper().GitRepository.Create(t, testClientHelper().Ids.RandomSchemaObjectIdentifier(), origin, apiIntegrationId)
		t.Cleanup(repositoryCleanup)

		workspaceId, workspaceCleanup := testClientHelper().Workspace.Create(t)
		t.Cleanup(workspaceCleanup)
		testClientHelper().DbtProjectCommitToWorkspace(t, workspaceId, "select 1 as id\n")

		for _, source := range []sdk.DbtProjectSource{
			sdk.NewDbtProjectStageSource(stage.ID(), ""),
			sdk.NewDbtProjectStageSource(stage.ID(), "project"),
			sdk.NewDbtProjectGitRepositorySource(repository.ID(), "branches/master"),
			sdk.NewDbtProjectGitRepositorySource(repository.ID(), "branches/master/models"),
			sdk.NewDbtProjectWorkspaceSource(workspaceId, "version$2", ""),
			sdk.NewDbtProjectWorkspaceSource(workspaceId, "version$2", "inner"),
			sdk.NewDbtProjectDbtProjectSource(sourceProject, "live", ""),
			sdk.NewDbtProjectDbtProjectSource(sourceProject, "live", "models"),
		} {
			t.Run(fmt.Sprintf("%s %s", source.Kind, source.String()), func(t *testing.T) {
				id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
				require.NoError(t, client.DbtProjects.Create(ctx, sdk.NewCreateDbtProjectRequestFromSource(id, source).WithAutoCompile(false)))
				t.Cleanup(testClientHelper().DbtProject.DropFunc(t, id))

				project, err := client.DbtProjects.ShowByID(ctx, id)
				require.NoError(t, err)
				require.NotNil(t, project.DefaultVersionSourceLocationUri)
				parsed, err := sdk.ParseDbtProjectSource(*project.DefaultVersionSourceLocationUri, project.LastDeployedFrom)
				require.NoError(t, err)
				require.Equal(t, source, parsed)

				details, err := client.DbtProjects.Describe(ctx, id)
				require.NoError(t, err)
				require.NotNil(t, details.DefaultVersionSourceLocationUri)
				parsed, err = sdk.ParseDbtProjectSource(*details.DefaultVersionSourceLocationUri, details.LastDeployedFrom)
				require.NoError(t, err)
				require.Equal(t, source, parsed)

				require.NoError(t, client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequestFromSource(id, source)))
				project, err = client.DbtProjects.ShowByID(ctx, id)
				require.NoError(t, err)
				parsed, err = sdk.ParseDbtProjectSource(*project.DefaultVersionSourceLocationUri, project.LastDeployedFrom)
				require.NoError(t, err)
				require.Equal(t, source, parsed)
			})
		}
	})

	t.Run("deploy: the source kind changes between Git and stage", func(t *testing.T) {
		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)
		stageFrom := testClientHelper().DbtProjectPutSource(t, stage)

		origin := testvars.ExampleGitRepositoryOrigin
		apiIntegrationId, apiIntegrationCleanup := testClientHelper().ApiIntegration.CreateGitTokenWithAllowedOrigin(t, origin)
		t.Cleanup(apiIntegrationCleanup)
		repository, repositoryCleanup := testClientHelper().GitRepository.Create(t, testClientHelper().Ids.RandomSchemaObjectIdentifier(), origin, apiIntegrationId)
		t.Cleanup(repositoryCleanup)
		gitFrom := sdk.NewDbtProjectGitRepositorySource(repository.ID(), "branches/master").String()

		// last_deployed_from describes the latest deployment: it is filled after a deployment from Git and NULL after one from a stage.
		assertGit := func(id sdk.SchemaObjectIdentifier) {
			assertThatObject(t, objectassert.DbtProject(t, id).HasDefaultVersionSourceLocationUri(gitFrom))
			assertThatObject(t, objectassert.DbtProjectDetails(t, id).HasDefaultVersionSourceLocationUri(gitFrom))
			project, err := client.DbtProjects.ShowByID(ctx, id)
			require.NoError(t, err)
			require.NotNil(t, project.LastDeployedFrom)
			require.Contains(t, *project.LastDeployedFrom, `"git_branch":"master"`)
		}
		assertStage := func(id sdk.SchemaObjectIdentifier) {
			assertThatObject(t, objectassert.DbtProject(t, id).HasDefaultVersionSourceLocationUri(stageFrom).HasNoLastDeployedFrom())
			assertThatObject(t, objectassert.DbtProjectDetails(t, id).HasDefaultVersionSourceLocationUri(stageFrom).HasNoLastDeployedFrom())
		}
		deploy := func(id sdk.SchemaObjectIdentifier, from string) {
			require.NoError(t, client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequest(id, from)))
		}

		gitProject := createFrom(t, gitFrom)
		assertGit(gitProject)
		deploy(gitProject, stageFrom)
		assertStage(gitProject)
		deploy(gitProject, gitFrom)
		assertGit(gitProject)

		stageProject := createFrom(t, stageFrom)
		assertStage(stageProject)
		deploy(stageProject, gitFrom)
		assertGit(stageProject)
		deploy(stageProject, stageFrom)
		assertStage(stageProject)
	})
}
