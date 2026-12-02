//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_DcmProjects(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	createBasic := func(t *testing.T) sdk.SchemaObjectIdentifier {
		t.Helper()
		project, cleanup := testClientHelper().DcmProject.Create(t)
		t.Cleanup(cleanup)
		return project.ID()
	}

	t.Run("create: basic", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		err := client.DcmProjects.Create(ctx, sdk.NewCreateDcmProjectRequest(id))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DcmProject.DropFunc(t, id))

		assertThatObject(t, objectassert.DcmProject(t, id).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasNoComment().
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasKind("DCM Project").
			HasLastExecutedDeploymentTime(time.Time{}),
		)
		assertThatObject(t, objectassert.DcmProjectDetails(t, id).
			HasName(id.Name()).
			HasCreatedOnNotEmpty().
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasNoComment().
			HasNoLastExecutedDeploymentName().
			HasNoLastExecutedDeploymentAlias().
			HasNoLastExecutedDeploymentPath().
			HasNoLastExecutedSourcePath().
			HasLastExecutedDeploymentTime(time.Time{}),
		)
		assertThatObject(t, objectparametersassert.DcmProjectParameters(t, id).
			HasAllDefaults(),
		)
	})

	t.Run("create: complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		comment := random.Comment()

		err := client.DcmProjects.Create(ctx, sdk.NewCreateDcmProjectRequest(id).
			WithIfNotExists(true).
			WithComment(comment).
			WithLogLevel(sdk.LogLevelDebug))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DcmProject.DropFunc(t, id))

		assertThatObject(t, objectassert.DcmProject(t, id).
			HasName(id.Name()).
			HasComment(comment),
		)
		assertThatObject(t, objectassert.DcmProjectDetails(t, id).
			HasName(id.Name()).
			HasComment(comment),
		)
		assertThatObject(t, objectparametersassert.DcmProjectParameters(t, id).
			HasLogLevel(sdk.LogLevelDebug).
			HasLogLevelLevel(sdk.ParameterTypeDcmProject),
		)

		err = client.DcmProjects.Create(ctx, sdk.NewCreateDcmProjectRequest(id).
			WithIfNotExists(true).
			WithComment("other comment"))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DcmProject(t, id).
			HasComment(comment),
		)
	})

	t.Run("create: or replace", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.DcmProjects.Create(ctx, sdk.NewCreateDcmProjectRequest(id).
			WithOrReplace(true).
			WithComment(comment))
		require.NoError(t, err)

		assertThatObject(t, objectassert.DcmProject(t, id).
			HasComment(comment),
		)
	})

	t.Run("create: already exists", func(t *testing.T) {
		id := createBasic(t)

		err := client.DcmProjects.Create(ctx, sdk.NewCreateDcmProjectRequest(id))
		require.ErrorContains(t, err, "already exists")
	})

	t.Run("show: like, in, starts with, limit, and terse", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		prefix := random.AlphaN(6)
		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id2 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
		id3 := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		for _, id := range []sdk.SchemaObjectIdentifier{id1, id2, id3} {
			_, cleanup := testClientHelper().DcmProject.CreateWithRequest(t, sdk.NewCreateDcmProjectRequest(id))
			t.Cleanup(cleanup)
		}

		byLike, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}).
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		assertThatObject(t, objectassert.DcmProjectFromObject(t, &byLike[0]).
			HasName(id1.Name()).
			HasDatabaseName(id1.DatabaseName()).
			HasSchemaName(id1.SchemaName()),
		)

		byStartsWith, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithStartsWith(prefix))
		require.NoError(t, err)
		require.Len(t, byStartsWith, 2)

		byLimit, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithIn(sdk.In{Schema: schema.ID()}).
			WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
		require.NoError(t, err)
		require.Len(t, byLimit, 1)

		inSchema, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, inSchema, 3)

		inDatabase, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Database: id3.DatabaseId()}))
		require.NoError(t, err)
		require.Len(t, inDatabase, 1)

		inAccount, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Account: sdk.Bool(true)}))
		require.NoError(t, err)
		require.Len(t, inAccount, 1)

		terse, err := client.DcmProjects.Show(ctx, sdk.NewShowDcmProjectRequest().
			WithTerse(true).
			WithLike(sdk.Like{Pattern: sdk.String(id3.Name())}).
			WithIn(sdk.In{Schema: schema.ID()}))
		require.NoError(t, err)
		require.Len(t, terse, 1)
		assertThatObject(t, objectassert.DcmProjectFromObject(t, &terse[0]).
			HasName(id3.Name()).
			HasDatabaseName(id3.DatabaseName()).
			HasSchemaName(id3.SchemaName()).
			HasKind("DCM Project"),
		)
	})

	t.Run("show by id: same name in two schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())
		_, cleanup1 := testClientHelper().DcmProject.CreateWithRequest(t, sdk.NewCreateDcmProjectRequest(id1))
		t.Cleanup(cleanup1)
		_, cleanup2 := testClientHelper().DcmProject.CreateWithRequest(t, sdk.NewCreateDcmProjectRequest(id2).WithComment("second"))
		t.Cleanup(cleanup2)

		assertThatObject(t, objectassert.DcmProject(t, id1).
			HasName(id1.Name()).
			HasSchemaName(id1.SchemaName()).
			HasNoComment(),
		)
		assertThatObject(t, objectassert.DcmProject(t, id2).
			HasName(id2.Name()).
			HasSchemaName(id2.SchemaName()).
			HasComment("second"),
		)
	})

	t.Run("show by id safely: existing and non-existing", func(t *testing.T) {
		id := createBasic(t)

		project, err := client.DcmProjects.ShowByIDSafely(ctx, id)
		require.NoError(t, err)
		assertThatObject(t, objectassert.DcmProjectFromObject(t, project).
			HasName(id.Name()),
		)

		_, err = client.DcmProjects.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("describe: existing", func(t *testing.T) {
		id := createBasic(t)

		assertThatObject(t, objectassert.DcmProjectDetails(t, id).
			HasName(id.Name()),
		)
	})

	t.Run("describe: non-existing", func(t *testing.T) {
		_, err := client.DcmProjects.Describe(ctx, NonExistingSchemaObjectIdentifier)
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		id := createBasic(t)
		comment := random.Comment()

		err := client.DcmProjects.Alter(ctx, sdk.NewAlterDcmProjectRequest(id).
			WithIfExists(true).
			WithSet(*sdk.NewDcmProjectSetRequest().
				WithComment(comment).
				WithLogLevel(sdk.LogLevelWarn)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DcmProject(t, id).
			HasComment(comment),
		)
		assertThatObject(t, objectparametersassert.DcmProjectParameters(t, id).
			HasLogLevel(sdk.LogLevelWarn).
			HasLogLevelLevel(sdk.ParameterTypeDcmProject),
		)

		err = client.DcmProjects.Alter(ctx, sdk.NewAlterDcmProjectRequest(id).
			WithUnset(*sdk.NewDcmProjectUnsetRequest().
				WithComment(true).
				WithLogLevel(true)))
		require.NoError(t, err)
		assertThatObject(t, objectassert.DcmProject(t, id).
			HasNoComment(),
		)
		assertThatObject(t, objectparametersassert.DcmProjectParameters(t, id).
			HasAllDefaults(),
		)
	})

	t.Run("alter: if exists on non-existing", func(t *testing.T) {
		err := client.DcmProjects.Alter(ctx, sdk.NewAlterDcmProjectRequest(NonExistingSchemaObjectIdentifier).
			WithIfExists(true).
			WithSet(*sdk.NewDcmProjectSetRequest().WithComment("x")))
		require.NoError(t, err)
	})

	t.Run("show parameters details", func(t *testing.T) {
		id := createBasic(t)

		err := client.DcmProjects.Alter(ctx, sdk.NewAlterDcmProjectRequest(id).
			WithSet(*sdk.NewDcmProjectSetRequest().WithLogLevel(sdk.LogLevelTrace)))
		require.NoError(t, err)

		details, err := client.DcmProjects.ShowParametersDetails(ctx, id)
		require.NoError(t, err)

		assertThatObject(t, objectparametersassert.DcmProjectParameters(t, id).
			HasLogLevel(details.LogLevel.Value).
			HasLogLevel(sdk.LogLevelTrace),
		)
	})

	t.Run("alter: rename", func(t *testing.T) {
		id := createBasic(t)
		newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

		err := client.DcmProjects.Alter(ctx, sdk.NewAlterDcmProjectRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DcmProject.DropFunc(t, newId))

		_, err = client.DcmProjects.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(t, objectassert.DcmProject(t, newId).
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

		err := client.DcmProjects.Alter(ctx, sdk.NewAlterDcmProjectRequest(id).WithRenameTo(newId))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().DcmProject.DropFunc(t, newId))

		assertThatObject(t, objectassert.DcmProject(t, newId).
			HasName(newId.Name()).
			HasDatabaseName(newId.DatabaseName()).
			HasSchemaName(newId.SchemaName()),
		)
	})

	t.Run("drop: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.DcmProjects.Drop(ctx, sdk.NewDropDcmProjectRequest(id))
		require.NoError(t, err)
		_, err = client.DcmProjects.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.DcmProjects.Drop(ctx, sdk.NewDropDcmProjectRequest(NonExistingSchemaObjectIdentifier))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.DcmProjects.Drop(ctx, sdk.NewDropDcmProjectRequest(NonExistingSchemaObjectIdentifier).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		id := createBasic(t)

		err := client.DcmProjects.DropSafely(ctx, id)
		require.NoError(t, err)
		_, err = client.DcmProjects.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.DcmProjects.DropSafely(ctx, NonExistingSchemaObjectIdentifier)
		require.NoError(t, err)
	})
}

func TestInt_DcmProjectsExecute(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// Every test works in its own schema, so the table that a deployment creates is dropped with it.
	type deployedProject struct {
		id      sdk.SchemaObjectIdentifier
		tableId sdk.SchemaObjectIdentifier
		from    string
	}
	setup := func(t *testing.T) deployedProject {
		t.Helper()
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)
		stage, stageCleanup := testClientHelper().Stage.CreateStageInSchema(t, schema.ID())
		t.Cleanup(stageCleanup)

		project, projectCleanup := testClientHelper().DcmProject.CreateWithRequest(t, sdk.NewCreateDcmProjectRequest(testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())))
		t.Cleanup(projectCleanup)

		tableId := testClientHelper().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
		from := testClientHelper().DcmProjectPutSource(t, stage.ID(), fmt.Sprintf("DEFINE TABLE %s (ID INT);\n", tableId.FullyQualifiedName()))
		return deployedProject{id: project.ID(), tableId: tableId, from: from}
	}

	t.Run("plan", func(t *testing.T) {
		p := setup(t)

		result, err := client.DcmProjects.ExecutePlan(ctx, sdk.NewExecutePlanDcmProjectRequest(p.id, p.from))
		require.NoError(t, err)
		require.Len(t, result, 1)
		require.Contains(t, result[0].Result, `"command":"PLAN"`)

		_, err = testClientHelper().Table.Show(t, p.tableId)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
		assertThatObject(t, objectassert.DcmProjectDetails(t, p.id).
			HasNoLastExecutedDeploymentName().
			HasNoLastExecutedDeploymentAlias().
			HasNoLastExecutedDeploymentPath().
			HasNoLastExecutedSourcePath(),
		)
	})

	t.Run("deploy", func(t *testing.T) {
		p := setup(t)

		result, err := client.DcmProjects.ExecuteDeploy(ctx, sdk.NewExecuteDeployDcmProjectRequest(p.id, p.from).WithAlias("my_update"))
		require.NoError(t, err)
		require.Len(t, result, 1)
		require.Contains(t, result[0].Result, `"command":"DEPLOY"`)

		_, err = testClientHelper().Table.Show(t, p.tableId)
		require.NoError(t, err)
		assertThatObject(t, objectassert.DcmProject(t, p.id).
			HasLastExecutedDeploymentTimeNotEmpty(),
		)
		assertThatObject(t, objectassert.DcmProjectDetails(t, p.id).
			HasLastExecutedDeploymentName("DEPLOYMENT$1").
			HasLastExecutedDeploymentAlias("my_update").
			HasLastExecutedSourcePath(p.from).
			HasLastExecutedDeploymentTimeNotEmpty(),
		)
	})

	t.Run("deploy: second deployment", func(t *testing.T) {
		p := setup(t)

		testClientHelper().DcmProject.Deploy(t, sdk.NewExecuteDeployDcmProjectRequest(p.id, p.from))
		testClientHelper().DcmProject.Deploy(t, sdk.NewExecuteDeployDcmProjectRequest(p.id, p.from).WithAlias("second"))

		assertThatObject(t, objectassert.DcmProjectDetails(t, p.id).
			HasLastExecutedDeploymentName("DEPLOYMENT$2").
			HasLastExecutedDeploymentAlias("second"),
		)
	})

	t.Run("deploy: invalid alias", func(t *testing.T) {
		p := setup(t)

		// The SDK does not check the alias, so Snowflake returns the error. FIRST, LAST, LIVE, and DEFAULT are reserved in
		// any case, and DEPLOYMENT$N and VERSION$N are rejected because they look like generated deployment names.
		for _, tc := range []struct {
			alias   string
			message string
		}{
			{"first", "Invalid version alias"},
			{"FIRST", "Invalid version alias"},
			{"last", "Invalid version alias"},
			{"live", "Invalid version alias"},
			{"default", "Invalid version alias"},
			{"version$1", "Invalid deployment alias"},
			{"DEPLOYMENT$2", "Invalid deployment alias"},
			{"a/b", "Invalid version alias"},
		} {
			_, err := client.DcmProjects.ExecuteDeploy(ctx, sdk.NewExecuteDeployDcmProjectRequest(p.id, p.from).WithAlias(tc.alias))
			require.ErrorContains(t, err, tc.message, "alias %q", tc.alias)
		}

		// A rejected alias fails before anything is applied.
		_, err := testClientHelper().Table.Show(t, p.tableId)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("execute: non-existing project", func(t *testing.T) {
		p := setup(t)

		_, err := client.DcmProjects.ExecutePlan(ctx, sdk.NewExecutePlanDcmProjectRequest(NonExistingSchemaObjectIdentifier, p.from))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("purge", func(t *testing.T) {
		p := setup(t)
		testClientHelper().DcmProject.Deploy(t, sdk.NewExecuteDeployDcmProjectRequest(p.id, p.from))

		result, err := client.DcmProjects.ExecutePurge(ctx, sdk.NewExecutePurgeDcmProjectRequest(p.id).WithAlias("cleanup"))
		require.NoError(t, err)
		require.Len(t, result, 1)
		require.Contains(t, result[0].Result, `"command":"PURGE"`)

		_, err = testClientHelper().Table.Show(t, p.tableId)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
		assertThatObject(t, objectassert.DcmProjectDetails(t, p.id).
			HasLastExecutedDeploymentName("DEPLOYMENT$2").
			HasLastExecutedDeploymentAlias("cleanup").
			HasNoLastExecutedSourcePath(),
		)
	})

	t.Run("drop: deployed project keeps the deployed objects", func(t *testing.T) {
		p := setup(t)
		testClientHelper().DcmProject.Deploy(t, sdk.NewExecuteDeployDcmProjectRequest(p.id, p.from))

		err := client.DcmProjects.Drop(ctx, sdk.NewDropDcmProjectRequest(p.id))
		require.NoError(t, err)
		_, err = client.DcmProjects.ShowByID(ctx, p.id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		_, err = testClientHelper().Table.Show(t, p.tableId)
		require.NoError(t, err)
	})
}
