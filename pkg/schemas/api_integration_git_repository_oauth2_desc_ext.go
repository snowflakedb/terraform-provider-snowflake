package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (apiIntegrationGitRepositoryOauth2ToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return collections.MergeMaps(
		apiIntegrationAllowedBlockedPrefixesSchema(),
		apiIntegrationOauthAllowedScopesSchema(),
		apiIntegrationTlsTrustedCertificatesSchema(),
	)
}

func (apiIntegrationGitRepositoryOauth2ToSchemaMapper) additionalToSchema(src *sdk.ApiIntegrationGitRepositoryOauth2, dst map[string]any) {
	apiIntegrationAllowedBlockedPrefixesToSchema(src.AllowedPrefixes, src.BlockedPrefixes, dst)
	dst["oauth_allowed_scopes"] = src.OauthAllowedScopes
	dst["tls_trusted_certificates"] = collections.Map(src.TlsTrustedCertificates, sdk.SchemaObjectIdentifier.FullyQualifiedName)
}
