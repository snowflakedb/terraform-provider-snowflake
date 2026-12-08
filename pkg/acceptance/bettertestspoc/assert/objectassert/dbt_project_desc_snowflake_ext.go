package objectassert

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasExternalAccessIntegrationsInAnyOrder is the order-insensitive variant of HasExternalAccessIntegrations;
// the order that Snowflake returns follows the order of the statement, and a Terraform set has none.
func (d *DbtProjectDetailsAssert) HasExternalAccessIntegrationsInAnyOrder(expected ...sdk.AccountObjectIdentifier) *DbtProjectDetailsAssert {
	d.AddAssertion(func(t *testing.T, o *sdk.DbtProjectDetails) error {
		t.Helper()
		if !sameDbtProjectIntegrations(o.ExternalAccessIntegrations, expected) {
			return fmt.Errorf("expected external access integrations (in any order): %v; got: %v", expected, o.ExternalAccessIntegrations)
		}
		return nil
	})
	return d
}
