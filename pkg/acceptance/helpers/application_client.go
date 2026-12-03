package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type ApplicationClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewApplicationClient(context *TestClientContext, idsGenerator *IdsGenerator) *ApplicationClient {
	return &ApplicationClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *ApplicationClient) client() sdk.Applications {
	return c.context.client.Applications
}

func (c *ApplicationClient) CreateApplication(t *testing.T, packageId sdk.AccountObjectIdentifier, version string) (*sdk.Application, func()) {
	t.Helper()
	ctx := context.Background()
	id := c.ids.RandomAccountObjectIdentifier()
	err := c.client().Create(ctx, sdk.NewCreateApplicationRequest(id, packageId).WithVersion(*sdk.NewApplicationVersionRequest().WithVersionAndPatch(*sdk.NewVersionAndPatchRequest(version, nil))))
	require.NoError(t, err)

	application, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return application, c.DropApplicationFunc(t, id)
}

func (c *ApplicationClient) CreateApplicationWithIdentifier(t *testing.T, id sdk.AccountObjectIdentifier, packageId sdk.AccountObjectIdentifier, version string) (*sdk.Application, func()) {
	t.Helper()
	ctx := context.Background()
	err := c.client().Create(ctx, sdk.NewCreateApplicationRequest(id, packageId).WithVersion(*sdk.NewApplicationVersionRequest().WithVersionAndPatch(*sdk.NewVersionAndPatchRequest(version, nil))))
	require.NoError(t, err)

	application, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return application, c.DropApplicationFunc(t, id)
}

// CreateApplicationWithMinimalSetup creates an application from a new application package with a minimal manifest and setup script.
// The returned function drops the application, the application package, and the stage, in that order.
func (c *ApplicationClient) CreateApplicationWithMinimalSetup(t *testing.T) (*sdk.Application, func()) {
	t.Helper()
	stageClient := NewStageClient(c.context, c.ids)
	applicationPackageClient := NewApplicationPackageClient(c.context, c.ids)

	stage, stageCleanup := stageClient.CreateStage(t)
	stageClient.PutOnStageWithContent(t, stage.ID(), "manifest.yml", "")
	stageClient.PutOnStageWithContent(t, stage.ID(), "setup.sql", "CREATE APPLICATION ROLE IF NOT EXISTS APP_HELLO_SNOWFLAKE;")

	applicationPackage, packageCleanup := applicationPackageClient.CreateApplicationPackage(t)
	applicationPackageClient.RegisterVersion(t, applicationPackage.ID(), stage.ID(), "V1")

	application, applicationCleanup := c.CreateApplication(t, applicationPackage.ID(), "V1")

	return application, func() {
		applicationCleanup()
		packageCleanup()
		stageCleanup()
	}
}

func (c *ApplicationClient) DropApplicationFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropApplicationRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
