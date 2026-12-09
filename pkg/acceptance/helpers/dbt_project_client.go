package helpers

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// dbtProjectModelName is the model of the project that DbtProjectPutSource uploads. dbt builds it as a view.
const dbtProjectModelName = "DBT_MODEL"

type DbtProjectClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewDbtProjectClient(context *TestClientContext, idsGenerator *IdsGenerator) *DbtProjectClient {
	return &DbtProjectClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *DbtProjectClient) client() sdk.DbtProjects {
	return c.context.client.DbtProjects
}

func (c *DbtProjectClient) CreateWithRequest(t *testing.T, request *sdk.CreateDbtProjectRequest) (*sdk.DbtProject, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	project, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return project, c.DropFunc(t, id)
}

func (c *DbtProjectClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DbtProject, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *DbtProjectClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropDbtProjectRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

func (c *DbtProjectClient) Alter(t *testing.T, request *sdk.AlterDbtProjectRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *DbtProjectClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DbtProjectDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *DbtProjectClient) Execute(t *testing.T, request *sdk.ExecuteDbtProjectRequest) []sdk.DbtProjectExecution {
	t.Helper()
	executions, err := c.client().Execute(context.Background(), request)
	require.NoError(t, err)
	return executions
}

func (c *DbtProjectClient) Deploy(t *testing.T, request *sdk.AlterDeployDbtProjectRequest) {
	t.Helper()
	err := c.client().AlterDeploy(context.Background(), request)
	require.NoError(t, err)
}

// ModelId is the view that running the project from DbtProjectPutSource builds in the schema of the stage.
func (c *DbtProjectClient) ModelId(stage *sdk.Stage) sdk.SchemaObjectIdentifier {
	return sdk.NewSchemaObjectIdentifier(stage.DatabaseName, stage.SchemaName, dbtProjectModelName)
}

// DbtProjectPutSource uploads the smallest dbt project that compiles and runs to the stage and returns the stage location
// to use in FROM. Its profile targets the schema of the stage with the current role and the test warehouse, because
// CREATE and EXECUTE compile the project with that profile. dbt uses the names in the profile as written, so the profile
// quotes them.
func (c *TestClient) DbtProjectPutSource(t *testing.T, stage *sdk.Stage) string {
	t.Helper()
	return c.DbtProjectPutSourceInPath(t, stage, "")
}

// DbtProjectPutSourceInPath uploads the project from DbtProjectPutSource to a path of the stage, without a trailing slash,
// and returns the stage location with that path. An empty path is the root of the stage.
func (c *TestClient) DbtProjectPutSourceInPath(t *testing.T, stage *sdk.Stage, path string) string {
	t.Helper()
	location := stage.Location()
	if path != "" {
		location += "/" + path
	}
	files := c.dbtProjectFiles(t, stage.DatabaseName, stage.SchemaName, "select 1 as id\n")
	c.Stage.PutInLocationWithContent(t, location, "dbt_project.yml", files.project)
	c.Stage.PutInLocationWithContent(t, location, "profiles.yml", files.profiles)
	c.Stage.PutInLocationWithContent(t, location+"/models", fmt.Sprintf("%s.sql", dbtProjectModelName), files.model)
	return location
}

// DbtProjectCommitToWorkspace adds a live version to the workspace, uploads the project from DbtProjectPutSource with the
// given model, and commits it as the next version of the workspace. The profile targets the schema of the workspace.
func (c *TestClient) DbtProjectCommitToWorkspace(t *testing.T, workspaceId sdk.SchemaObjectIdentifier, model string) {
	t.Helper()
	files := c.dbtProjectFiles(t, workspaceId.DatabaseName(), workspaceId.SchemaName(), model)
	c.Workspace.AddLiveVersion(t, workspaceId)
	c.Workspace.Put(t, workspaceId, "", "dbt_project.yml", files.project)
	c.Workspace.Put(t, workspaceId, "", "profiles.yml", files.profiles)
	c.Workspace.Put(t, workspaceId, "models", fmt.Sprintf("%s.sql", dbtProjectModelName), files.model)
	c.Workspace.Commit(t, workspaceId)
}

type dbtProjectFiles struct {
	project  string
	profiles string
	model    string
}

func (c *TestClient) dbtProjectFiles(t *testing.T, databaseName string, schemaName string, model string) dbtProjectFiles {
	t.Helper()
	output := fmt.Sprintf(`      type: snowflake
      account: ''
      user: ''
      role: '%s'
      warehouse: '%s'
      database: '"%s"'
      schema: '"%s"'
`, c.Context.CurrentRole(t).FullyQualifiedName(), c.Ids.WarehouseId().FullyQualifiedName(), databaseName, schemaName)
	return dbtProjectFiles{
		project:  "name: test_project\nversion: '1.0.0'\nprofile: test_project\nmodel-paths: ['models']\n",
		profiles: "test_project:\n  target: dev\n  outputs:\n    dev:\n" + output + "    prod:\n" + output,
		model:    model,
	}
}
