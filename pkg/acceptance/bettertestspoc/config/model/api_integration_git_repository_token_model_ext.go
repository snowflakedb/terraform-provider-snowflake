package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (a *ApiIntegrationGitRepositoryTokenModel) WithApiAllowedPrefixes(apiAllowedPrefixes []string) *ApiIntegrationGitRepositoryTokenModel {
	prefixVars := collections.Map(apiAllowedPrefixes, func(p string) tfconfig.Variable { return tfconfig.StringVariable(p) })
	a.WithApiAllowedPrefixesValue(tfconfig.ListVariable(prefixVars...))
	return a
}

func (a *ApiIntegrationGitRepositoryTokenModel) WithApiBlockedPrefixes(apiBlockedPrefixes []string) *ApiIntegrationGitRepositoryTokenModel {
	prefixVars := collections.Map(apiBlockedPrefixes, func(p string) tfconfig.Variable { return tfconfig.StringVariable(p) })
	a.WithApiBlockedPrefixesValue(tfconfig.ListVariable(prefixVars...))
	return a
}

func (a *ApiIntegrationGitRepositoryTokenModel) WithAllowedAuthenticationSecrets(secrets []string) *ApiIntegrationGitRepositoryTokenModel {
	secretVars := collections.Map(secrets, func(s string) tfconfig.Variable { return tfconfig.StringVariable(s) })
	a.WithAllowedAuthenticationSecretsValue(tfconfig.SetVariable(secretVars...))
	return a
}

func (a *ApiIntegrationGitRepositoryTokenModel) WithTlsTrustedCertificates(certs []sdk.SchemaObjectIdentifier) *ApiIntegrationGitRepositoryTokenModel {
	certVars := collections.Map(certs, func(id sdk.SchemaObjectIdentifier) tfconfig.Variable {
		return tfconfig.StringVariable(id.FullyQualifiedName())
	})
	a.WithTlsTrustedCertificatesValue(tfconfig.ListVariable(certVars...))
	return a
}
