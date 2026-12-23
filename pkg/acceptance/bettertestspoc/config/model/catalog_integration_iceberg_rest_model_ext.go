package model

import (
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/util"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (c *CatalogIntegrationIcebergRestModel) WithRestConfig(restConfig []sdk.CatalogIntegrationIcebergRestRestConfigRequest) *CatalogIntegrationIcebergRestModel {
	if len(restConfig) == 0 {
		return c
	}
	rc := restConfig[0]
	m := map[string]tfconfig.Variable{
		"catalog_uri": tfconfig.StringVariable(rc.CatalogUri),
	}
	if rc.Prefix != nil {
		m["prefix"] = tfconfig.StringVariable(*rc.Prefix)
	}
	if rc.CatalogName != nil {
		m["catalog_name"] = tfconfig.StringVariable(*rc.CatalogName)
	}
	if rc.CatalogApiType != nil {
		m["catalog_api_type"] = tfconfig.StringVariable(string(*rc.CatalogApiType))
	}
	if rc.AccessDelegationMode != nil {
		m["access_delegation_mode"] = tfconfig.StringVariable(string(*rc.AccessDelegationMode))
	}
	c.RestConfig = tfconfig.ListVariable(tfconfig.ObjectVariable(m))
	return c
}

func CatalogIntegrationIcebergRestOAuth(
	resourceName string,
	name string,
	enabled bool,
	restConfig sdk.CatalogIntegrationIcebergRestRestConfigRequest,
	oAuthRestAuthentication sdk.CatalogIntegrationIcebergRestOauthRestAuthenticationRequest,
	oauthClientSecretVariableName string,
) *CatalogIntegrationIcebergRestModel {
	return CatalogIntegrationIcebergRest(resourceName, name, enabled, []sdk.CatalogIntegrationIcebergRestRestConfigRequest{restConfig}).
		WithOauthRestAuthentication(
			oAuthRestAuthentication.OauthClientId,
			oauthClientSecretVariableName,
			oAuthRestAuthentication.OauthAllowedScopes,
			util.DerefOrZero(oAuthRestAuthentication.OauthTokenUri),
		)
}

func CatalogIntegrationIcebergRestBearer(
	resourceName string,
	name string,
	enabled bool,
	restConfig sdk.CatalogIntegrationIcebergRestRestConfigRequest,
	bearerTokenVariableName string,
) *CatalogIntegrationIcebergRestModel {
	return CatalogIntegrationIcebergRest(resourceName, name, enabled, []sdk.CatalogIntegrationIcebergRestRestConfigRequest{restConfig}).
		WithBearerRestAuthentication(bearerTokenVariableName)
}

func CatalogIntegrationIcebergRestSigV4(
	resourceName string,
	name string,
	enabled bool,
	restConfig sdk.CatalogIntegrationIcebergRestRestConfigRequest,
	sigV4RestAuthentication sdk.CatalogIntegrationIcebergRestSigv4RestAuthenticationRequest,
) *CatalogIntegrationIcebergRestModel {
	return CatalogIntegrationIcebergRest(resourceName, name, enabled, []sdk.CatalogIntegrationIcebergRestRestConfigRequest{restConfig}).
		WithSigv4RestAuthentication(
			sigV4RestAuthentication.Sigv4IamRole,
			util.DerefOrZero(sigV4RestAuthentication.Sigv4SigningRegion),
			util.DerefOrZero(sigV4RestAuthentication.Sigv4ExternalId),
		)
}
