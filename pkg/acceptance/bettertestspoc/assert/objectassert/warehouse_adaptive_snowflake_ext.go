package objectassert

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasQueryThroughputMultiplierSet asserts the multiplier is present.
// Snowflake does not guarantee a specific default after a warehouse type change (SNOW-3687301).
func (w *WarehouseAdaptiveAssert) HasQueryThroughputMultiplierSet() *WarehouseAdaptiveAssert {
	w.AddAssertion(func(t *testing.T, o *sdk.WarehouseAdaptive) error {
		t.Helper()
		if o.QueryThroughputMultiplier == nil {
			return fmt.Errorf("expected query throughput multiplier to have value; got: nil")
		}
		return nil
	})
	return w
}

// HasStateOneOf asserts the state is one of expected, for a warehouse that is still starting or stopping.
func (w *WarehouseAdaptiveAssert) HasStateOneOf(expected ...sdk.WarehouseState) *WarehouseAdaptiveAssert {
	w.AddAssertion(func(t *testing.T, o *sdk.WarehouseAdaptive) error {
		t.Helper()
		if !slices.Contains(expected, o.State) {
			return fmt.Errorf("expected state one of: %v; got: %v", expected, string(o.State))
		}
		return nil
	})
	return w
}

// HasNoResourceMonitor asserts that the warehouse has no resource monitor, which SHOW reports as an empty identifier.
func (w *WarehouseAdaptiveAssert) HasNoResourceMonitor() *WarehouseAdaptiveAssert {
	return w.HasResourceMonitor(sdk.NewAccountObjectIdentifier(""))
}
