package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (a *ApiIntegrationGitRepositoryPrivateLinkModel) WithTlsTrustedCertificates(certs []sdk.SchemaObjectIdentifier) *ApiIntegrationGitRepositoryPrivateLinkModel {
	certVars := collections.Map(certs, func(id sdk.SchemaObjectIdentifier) tfconfig.Variable {
		return tfconfig.StringVariable(id.FullyQualifiedName())
	})
	a.WithTlsTrustedCertificatesValue(tfconfig.ListVariable(certVars...))
	return a
}
