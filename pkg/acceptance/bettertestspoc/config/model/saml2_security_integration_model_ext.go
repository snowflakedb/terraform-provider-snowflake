package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
)

func Saml2SecurityIntegrationVar(
	resourceName string,
	name string,
	saml2Issuer string,
	saml2Provider string,
	saml2SsoUrl string,
	saml2CertVariableName string,
) *Saml2SecurityIntegrationModel {
	s := &Saml2SecurityIntegrationModel{ResourceModelMeta: config.Meta(resourceName, resources.Saml2SecurityIntegration)}
	s.WithName(name)
	s.WithSaml2Issuer(saml2Issuer)
	s.WithSaml2Provider(saml2Provider)
	s.WithSaml2SsoUrl(saml2SsoUrl)
	s.WithSaml2X509CertValue(config.VariableReference(saml2CertVariableName))
	return s
}

func Saml2SecurityIntegrationWithMetadataUrl(
	resourceName string,
	name string,
	metadataUrl string,
) *Saml2SecurityIntegrationModel {
	s := &Saml2SecurityIntegrationModel{ResourceModelMeta: config.Meta(resourceName, resources.Saml2SecurityIntegration)}
	s.WithName(name)
	s.WithMetadataUrl(metadataUrl)
	return s
}
