package objectassert

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasExternalAccessIntegrationsInAnyOrder is the order-insensitive variant of HasExternalAccessIntegrations;
// the order that Snowflake returns follows the order of the statement, and a Terraform set has none.
func (d *DbtProjectAssert) HasExternalAccessIntegrationsInAnyOrder(expected ...sdk.AccountObjectIdentifier) *DbtProjectAssert {
	d.AddAssertion(func(t *testing.T, o *sdk.DbtProject) error {
		t.Helper()
		if !sameDbtProjectIntegrations(o.ExternalAccessIntegrations, expected) {
			return fmt.Errorf("expected external access integrations (in any order): %v; got: %v", expected, o.ExternalAccessIntegrations)
		}
		return nil
	})
	return d
}

func sameDbtProjectIntegrations(got, expected []sdk.AccountObjectIdentifier) bool {
	toSorted := func(ids []sdk.AccountObjectIdentifier) []string {
		names := collections.Map(ids, func(id sdk.AccountObjectIdentifier) string { return id.FullyQualifiedName() })
		slices.Sort(names)
		return names
	}
	return slices.Equal(toSorted(got), toSorted(expected))
}
