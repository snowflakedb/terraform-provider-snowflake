package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (a *ApiIntegrationGitRepositoryTokenModel) WithTlsTrustedCertificates(certs []sdk.SchemaObjectIdentifier) *ApiIntegrationGitRepositoryTokenModel {
	a.WithTlsTrustedCertificatesValue(config.ListVariableOf(certs, func(id sdk.SchemaObjectIdentifier) string { return id.FullyQualifiedName() }))
	return a
}
