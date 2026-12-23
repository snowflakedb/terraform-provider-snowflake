package objectassert

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (w *WarehouseInteractiveAssert) HasTables(expected ...sdk.SchemaObjectIdentifier) *WarehouseInteractiveAssert {
	w.AddAssertion(func(t *testing.T, o *sdk.WarehouseInteractive) error {
		t.Helper()
		// SHOW WAREHOUSES does not guarantee a stable order for the tables list, so compare order-insensitively.
		mapped := collections.Map(o.Tables, func(item sdk.SchemaObjectIdentifier) string { return item.FullyQualifiedName() })
		mappedExpected := collections.Map(expected, func(item sdk.SchemaObjectIdentifier) string { return item.FullyQualifiedName() })
		slices.Sort(mapped)
		slices.Sort(mappedExpected)
		if !slices.Equal(mapped, mappedExpected) {
			return fmt.Errorf("expected tables: %v; got: %v", mappedExpected, mapped)
		}
		return nil
	})
	return w
}

// HasStateOneOf asserts the state is one of expected, for a warehouse that is still starting or stopping.
func (w *WarehouseInteractiveAssert) HasStateOneOf(expected ...sdk.WarehouseState) *WarehouseInteractiveAssert {
	w.AddAssertion(func(t *testing.T, o *sdk.WarehouseInteractive) error {
		t.Helper()
		if !slices.Contains(expected, o.State) {
			return fmt.Errorf("expected state one of: %v; got: %v", expected, string(o.State))
		}
		return nil
	})
	return w
}

// HasNoResourceMonitor asserts that the warehouse has no resource monitor, which SHOW reports as an empty identifier.
func (w *WarehouseInteractiveAssert) HasNoResourceMonitor() *WarehouseInteractiveAssert {
	return w.HasResourceMonitor(sdk.NewAccountObjectIdentifier(""))
}

// HasNoTables asserts that the warehouse has no tables.
func (w *WarehouseInteractiveAssert) HasNoTables() *WarehouseInteractiveAssert {
	return w.HasTables()
}
