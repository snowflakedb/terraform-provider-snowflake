package helpers

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// dcmProjectManifest is the smallest manifest that EXECUTE DCM PROJECT accepts.
const dcmProjectManifest = "manifest_version: 2\ntype: DCM_PROJECT\n"

type DcmProjectClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewDcmProjectClient(context *TestClientContext, idsGenerator *IdsGenerator) *DcmProjectClient {
	return &DcmProjectClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *DcmProjectClient) client() sdk.DcmProjects {
	return c.context.client.DcmProjects
}

func (c *DcmProjectClient) Create(t *testing.T) (*sdk.DcmProject, func()) {
	t.Helper()
	return c.CreateWithRequest(t, sdk.NewCreateDcmProjectRequest(c.ids.RandomSchemaObjectIdentifier()))
}

func (c *DcmProjectClient) CreateWithRequest(t *testing.T, request *sdk.CreateDcmProjectRequest) (*sdk.DcmProject, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	id := request.GetName()
	project, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)
	return project, c.DropFunc(t, id)
}

func (c *DcmProjectClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DcmProject, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *DcmProjectClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropDcmProjectRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

func (c *DcmProjectClient) Alter(t *testing.T, request *sdk.AlterDcmProjectRequest) {
	t.Helper()
	err := c.client().Alter(context.Background(), request)
	require.NoError(t, err)
}

func (c *DcmProjectClient) Describe(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.DcmProjectDetails, error) {
	t.Helper()
	return c.client().DescribeDetails(context.Background(), id)
}

func (c *DcmProjectClient) Deploy(t *testing.T, request *sdk.ExecuteDeployDcmProjectRequest) {
	t.Helper()
	_, err := c.client().ExecuteDeploy(context.Background(), request)
	require.NoError(t, err)
}

// DcmProjectPutSource uploads a project with the given definitions to the stage and returns the path to use in FROM.
func (c *TestClient) DcmProjectPutSource(t *testing.T, stageId sdk.SchemaObjectIdentifier, definitions string) string {
	t.Helper()
	location := fmt.Sprintf("@%s/project", stageId.FullyQualifiedName())
	c.Stage.PutInLocationWithContent(t, location, "manifest.yml", dcmProjectManifest)
	c.Stage.PutInLocationWithContent(t, location+"/sources/definitions", "definitions.sql", definitions)
	return location
}
