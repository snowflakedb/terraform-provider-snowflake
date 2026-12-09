package helpers

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testfiles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// TODO [SNOW-3825231]: change raw sqls to proper client
type WorkspaceClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewWorkspaceClient(context *TestClientContext, idsGenerator *IdsGenerator) *WorkspaceClient {
	return &WorkspaceClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *WorkspaceClient) client() *sdk.Client {
	return c.context.client
}

func (c *WorkspaceClient) Create(t *testing.T) (sdk.SchemaObjectIdentifier, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomSchemaObjectIdentifier()
	_, err := c.client().ExecForTests(ctx, fmt.Sprintf(`CREATE WORKSPACE %s`, id.FullyQualifiedName()))
	require.NoError(t, err)
	return id, c.DropFunc(t, id)
}

func (c *WorkspaceClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		_, err := c.client().ExecForTests(ctx, fmt.Sprintf(`DROP WORKSPACE IF EXISTS %s`, id.FullyQualifiedName()))
		require.NoError(t, err)
	}
}

// Location is the location of the head of the workspace: the live version when there is one, otherwise the last committed version.
func (c *WorkspaceClient) Location(id sdk.SchemaObjectIdentifier) string {
	return c.VersionLocation(id, "head")
}

// VersionLocation is the location of a version of the workspace: head, last, live, or a committed one like version$2.
func (c *WorkspaceClient) VersionLocation(id sdk.SchemaObjectIdentifier, version string) string {
	return sdk.NewDbtProjectWorkspaceSource(id, version, "").String()
}

// AddLiveVersion adds the mutable version that Put writes to. A new workspace has none, and it fails when one already exists.
func (c *WorkspaceClient) AddLiveVersion(t *testing.T, id sdk.SchemaObjectIdentifier) {
	t.Helper()
	c.alter(t, id, "ADD LIVE VERSION FROM LAST")
}

// Commit publishes the live version as the next version and removes the live version.
func (c *WorkspaceClient) Commit(t *testing.T, id sdk.SchemaObjectIdentifier) {
	t.Helper()
	c.alter(t, id, "COMMIT")
}

// Abort discards the live version.
func (c *WorkspaceClient) Abort(t *testing.T, id sdk.SchemaObjectIdentifier) {
	t.Helper()
	c.alter(t, id, "ABORT")
}

func (c *WorkspaceClient) alter(t *testing.T, id sdk.SchemaObjectIdentifier, action string) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().ExecForTests(ctx, fmt.Sprintf(`ALTER WORKSPACE %s %s`, id.FullyQualifiedName(), action))
	require.NoError(t, err)
}

// Put uploads a file to the live version. The directory is relative to the root of the workspace, without slashes at the ends.
func (c *WorkspaceClient) Put(t *testing.T, id sdk.SchemaObjectIdentifier, directory string, filename string, content string) {
	t.Helper()
	ctx := context.Background()

	location := c.Location(id)
	if directory != "" {
		location += directory + "/"
	}
	filePath := testfiles.TestFile(t, filename, []byte(content))
	_, err := c.client().ExecForTests(ctx, fmt.Sprintf(`PUT file://%s %s AUTO_COMPRESS = FALSE OVERWRITE = TRUE`, filePath, location))
	require.NoError(t, err)
}
