package assert

import (
	"fmt"
	"testing"
)

// SubStructAssertionsProvider is implemented by every generated sub-struct assert (they embed SubStructAssert).
type SubStructAssertionsProvider[T any] interface {
	GetAssertions() []func(*testing.T, *T) error
}

// MatchInAnyOrder checks that the items match the sub-struct asserts one to one, regardless of the order of the items.
// It is meant for collections Snowflake returns in no guaranteed order, which the generated, position-based
// Has<Field>With assertions can't handle. The matching backtracks, because an item can satisfy more than one
// sub-assert and a greedy match could pair them wrongly. The name is only used in error messages.
func MatchInAnyOrder[T any, A SubStructAssertionsProvider[T]](t *testing.T, name string, items []T, subAsserts []A) error {
	t.Helper()
	if len(items) != len(subAsserts) {
		return fmt.Errorf("expected %d %s; got: %d", len(subAsserts), name, len(items))
	}
	matches := func(item *T, subAssert A) bool {
		for _, assertion := range subAssert.GetAssertions() {
			if assertion(t, item) != nil {
				return false
			}
		}
		return true
	}
	used := make([]bool, len(items))
	var match func(idx int) bool
	match = func(idx int) bool {
		if idx == len(subAsserts) {
			return true
		}
		for i := range items {
			if used[i] || !matches(&items[i], subAsserts[idx]) {
				continue
			}
			used[i] = true
			if match(idx + 1) {
				return true
			}
			used[i] = false
		}
		return false
	}
	if !match(0) {
		return fmt.Errorf("%s do not match the expected ones in any order; got: %v", name, items)
	}
	return nil
}
