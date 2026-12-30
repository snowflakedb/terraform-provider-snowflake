package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// Saml2MetadataUrl and Saml2MetadataUrlUpdated are public Microsoft Entra ID federation metadata URLs of the same tenant.
// Snowflake fetches the metadata at create time, so they must be reachable. Both resolve to the same IdP issuer,
// and SAML2 integrations that share an issuer cannot coexist in one account, so tests using them must be account-level.
const (
	Saml2MetadataUrl        = "https://login.microsoftonline.com/72f988bf-86f1-41af-91ab-2d7cd011db47/federationmetadata/2007-06/federationmetadata.xml"
	Saml2MetadataUrlUpdated = "https://login.microsoftonline.com/microsoft.onmicrosoft.com/federationmetadata/2007-06/federationmetadata.xml"

	Saml2MetadataUrlIssuer   = "https://sts.windows.net/72f988bf-86f1-41af-91ab-2d7cd011db47/"
	Saml2MetadataUrlSsoUrl   = "https://login.microsoftonline.com/72f988bf-86f1-41af-91ab-2d7cd011db47/saml2"
	Saml2MetadataUrlProvider = "AZURE_AD"
)

type SecurityIntegrationClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewSecurityIntegrationClient(context *TestClientContext, idsGenerator *IdsGenerator) *SecurityIntegrationClient {
	return &SecurityIntegrationClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *SecurityIntegrationClient) client() sdk.SecurityIntegrations {
	return c.context.client.SecurityIntegrations
}

func (c *SecurityIntegrationClient) CreateApiAuthenticationWithClientCredentialsFlow(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	return c.CreateApiAuthenticationWithClientCredentialsFlowWithEnabled(t, false)
}

func (c *SecurityIntegrationClient) CreateApiAuthenticationWithClientCredentialsFlowWithEnabled(t *testing.T, enabled bool) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateApiAuthenticationWithClientCredentialsFlowSecurityIntegrationRequest(id, enabled, "foo", "foo")
	err := c.client().CreateApiAuthenticationWithClientCredentialsFlow(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateApiAuthenticationWithAuthorizationCodeGrantFlow(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateApiAuthenticationWithAuthorizationCodeGrantFlowSecurityIntegrationRequest(id, false, "foo", "foo")
	err := c.client().CreateApiAuthenticationWithAuthorizationCodeGrantFlow(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateApiAuthenticationWithJwtBearerFlow(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateApiAuthenticationWithJwtBearerFlowSecurityIntegrationRequest(id, false, "foo", "foo", random.GenerateRSAPrivateKeyForJwtBearer(t))
	err := c.client().CreateApiAuthenticationWithJwtBearerFlow(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateExternalOauth(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	id := c.ids.RandomAccountObjectIdentifier()
	issuer := random.String()
	request := sdk.NewCreateExternalOauthSecurityIntegrationRequest(
		id, false, sdk.ExternalOauthSecurityIntegrationTypeOptionCustom,
		issuer, []sdk.TokenUserMappingClaim{{Claim: "foo"}}, sdk.ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOptionLoginName,
	).WithExternalOauthJwsKeysUrl([]sdk.JwsKeysUrl{{JwsKeyUrl: "https://example.com"}})
	return c.CreateExternalOauthWithRequest(t, request)
}

func (c *SecurityIntegrationClient) CreateExternalOauthWithRequest(t *testing.T, request *sdk.CreateExternalOauthSecurityIntegrationRequest) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().CreateExternalOauth(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateOauthForPartnerApplications(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateOauthForPartnerApplicationsSecurityIntegrationRequest(id, sdk.OauthSecurityIntegrationClientOptionLooker).
		WithOauthRedirectUri("http://example.com")
	err := c.client().CreateOauthForPartnerApplications(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateOauthForCustomClients(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	id := c.ids.RandomAccountObjectIdentifier()
	request := sdk.NewCreateOauthForCustomClientsSecurityIntegrationRequest(id, sdk.OauthSecurityIntegrationClientTypeOptionPublic, "https://example.com")
	err := c.client().CreateOauthForCustomClients(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateSaml2(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	id := c.ids.RandomAccountObjectIdentifier()
	return c.CreateSaml2WithRequest(t, sdk.NewCreateSaml2SecurityIntegrationRequest(
		id,
		*sdk.NewSaml2IdpConfigRequest().WithIdpParameters(
			*sdk.NewSaml2IdpParametersRequest(
				c.ids.Alpha(),
				"https://example.com",
				"Custom",
				random.GenerateX509(t),
			),
		),
	))
}

func (c *SecurityIntegrationClient) CreateSaml2WithRequest(t *testing.T, request *sdk.CreateSaml2SecurityIntegrationRequest) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().CreateSaml2(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateScim(t *testing.T) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	return c.CreateScimWithRequest(t, sdk.NewCreateScimSecurityIntegrationRequest(c.ids.RandomAccountObjectIdentifier(), sdk.ScimSecurityIntegrationScimClientOptionGeneric, snowflakeroles.GenericScimProvisioner))
}

func (c *SecurityIntegrationClient) CreateApiAuthenticationClientCredentialsWithRequest(t *testing.T, request *sdk.CreateApiAuthenticationWithClientCredentialsFlowSecurityIntegrationRequest) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().CreateApiAuthenticationWithClientCredentialsFlow(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) CreateScimWithRequest(t *testing.T, request *sdk.CreateScimSecurityIntegrationRequest) (*sdk.SecurityIntegration, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().CreateScim(ctx, request)
	require.NoError(t, err)

	si, err := c.client().ShowByID(ctx, request.GetName())
	require.NoError(t, err)

	return si, c.DropSecurityIntegrationFunc(t, request.GetName())
}

func (c *SecurityIntegrationClient) UpdateExternalOauth(t *testing.T, request *sdk.AlterExternalOauthSecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterExternalOauth(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) UpdateSaml2(t *testing.T, request *sdk.AlterSaml2SecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterSaml2(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) UpdateSaml2ForceAuthn(t *testing.T, id sdk.AccountObjectIdentifier, forceAuthn bool) {
	t.Helper()
	c.UpdateSaml2(t, sdk.NewAlterSaml2SecurityIntegrationRequest(id).WithSet(*sdk.NewSaml2IntegrationSetRequest().WithSaml2ForceAuthn(forceAuthn)))
}

func (c *SecurityIntegrationClient) UpdateOauthForPartnerApplications(t *testing.T, request *sdk.AlterOauthForPartnerApplicationsSecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterOauthForPartnerApplications(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) UpdateOauthForClients(t *testing.T, request *sdk.AlterOauthForCustomClientsSecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterOauthForCustomClients(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) DropSecurityIntegrationFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropSecurityIntegrationRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}

func (c *SecurityIntegrationClient) AlterApiAuthenticationWithAuthorizationCodeGrantFlow(t *testing.T, request *sdk.AlterApiAuthenticationWithAuthorizationCodeGrantFlowSecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterApiAuthenticationWithAuthorizationCodeGrantFlow(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) AlterApiAuthenticationWithClientCredentialsFlow(t *testing.T, request *sdk.AlterApiAuthenticationWithClientCredentialsFlowSecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterApiAuthenticationWithClientCredentialsFlow(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) AlterApiAuthenticationWithJwtBearerFlow(t *testing.T, request *sdk.AlterApiAuthenticationWithJwtBearerFlowSecurityIntegrationRequest) {
	t.Helper()
	ctx := context.Background()

	err := c.client().AlterApiAuthenticationWithJwtBearerFlow(ctx, request)
	require.NoError(t, err)
}

func (c *SecurityIntegrationClient) Show(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.SecurityIntegration, error) {
	t.Helper()
	ctx := context.Background()
	return c.client().ShowByID(ctx, id)
}
