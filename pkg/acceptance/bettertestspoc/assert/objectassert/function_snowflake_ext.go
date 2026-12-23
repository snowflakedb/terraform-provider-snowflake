package objectassert

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (f *FunctionAssert) HasExternalAccessIntegrationsInAnyOrder(expected ...sdk.AccountObjectIdentifier) *FunctionAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.Function) error {
		t.Helper()
		if !assert.ElementsMatch(t, expected, o.ExternalAccessIntegrations) {
			return fmt.Errorf("expected external access integrations (in any order): %v; got: %v", expected, o.ExternalAccessIntegrations)
		}
		return nil
	})
	return f
}
