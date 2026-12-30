package resourceshowoutputassert

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
)

type Saml2SecurityIntegrationDescOutputAssert struct {
	*assert.ResourceAssert
}

// TODO [next PRs]: it stays manual as describe is currently a list of properties and not the Details struct
func Saml2SecurityIntegrationDescOutput(t *testing.T, name string) *Saml2SecurityIntegrationDescOutputAssert {
	t.Helper()

	s := Saml2SecurityIntegrationDescOutputAssert{
		ResourceAssert: assert.NewResourceDescribeOutputAssert(name),
	}
	return &s
}

func (s *Saml2SecurityIntegrationDescOutputAssert) HasSaml2Issuer(expected string) *Saml2SecurityIntegrationDescOutputAssert {
	s.StringValueSet("saml2_issuer.0.value", expected)
	return s
}

func (s *Saml2SecurityIntegrationDescOutputAssert) HasSaml2SsoUrl(expected string) *Saml2SecurityIntegrationDescOutputAssert {
	s.StringValueSet("saml2_sso_url.0.value", expected)
	return s
}

func (s *Saml2SecurityIntegrationDescOutputAssert) HasSaml2Provider(expected string) *Saml2SecurityIntegrationDescOutputAssert {
	s.StringValueSet("saml2_provider.0.value", expected)
	return s
}
