package assert

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type matchInAnyOrderItem struct {
	Name  string
	Value int
}

type matchInAnyOrderAssert struct {
	*SubStructAssert[matchInAnyOrderItem]
}

func newMatchInAnyOrderAssert() *matchInAnyOrderAssert {
	return &matchInAnyOrderAssert{NewSubStructAssert[matchInAnyOrderItem]()}
}

func (a *matchInAnyOrderAssert) hasName(expected string) *matchInAnyOrderAssert {
	a.AddAssertion(func(_ *testing.T, o *matchInAnyOrderItem) error {
		if o.Name != expected {
			return fmt.Errorf("expected name: %v; got: %v", expected, o.Name)
		}
		return nil
	})
	return a
}

func (a *matchInAnyOrderAssert) hasValue(expected int) *matchInAnyOrderAssert {
	a.AddAssertion(func(_ *testing.T, o *matchInAnyOrderItem) error {
		if o.Value != expected {
			return fmt.Errorf("expected value: %v; got: %v", expected, o.Value)
		}
		return nil
	})
	return a
}

func Test_MatchInAnyOrder(t *testing.T) {
	items := []matchInAnyOrderItem{{Name: "a", Value: 1}, {Name: "a", Value: 2}, {Name: "b", Value: 1}}

	t.Run("matches regardless of the order", func(t *testing.T) {
		err := MatchInAnyOrder(t, "items", items, []*matchInAnyOrderAssert{
			newMatchInAnyOrderAssert().hasName("b"),
			newMatchInAnyOrderAssert().hasName("a").hasValue(2),
			newMatchInAnyOrderAssert().hasName("a").hasValue(1),
		})
		require.NoError(t, err)
	})

	t.Run("backtracks when an earlier sub-assert could take the item a later one needs", func(t *testing.T) {
		// the loose sub-assert comes first and fits every item, so a greedy match would give it items[0] and leave "a/1" unmatched
		err := MatchInAnyOrder(t, "items", items, []*matchInAnyOrderAssert{
			newMatchInAnyOrderAssert(),
			newMatchInAnyOrderAssert().hasName("a").hasValue(1),
			newMatchInAnyOrderAssert().hasName("a").hasValue(2),
		})
		require.NoError(t, err)
	})

	t.Run("one sub-assert can't match two items", func(t *testing.T) {
		err := MatchInAnyOrder(t, "items", items, []*matchInAnyOrderAssert{
			newMatchInAnyOrderAssert().hasName("a").hasValue(1),
			newMatchInAnyOrderAssert().hasName("a").hasValue(1),
			newMatchInAnyOrderAssert().hasName("b"),
		})
		require.ErrorContains(t, err, "items do not match the expected ones in any order")
	})

	t.Run("different number of items", func(t *testing.T) {
		err := MatchInAnyOrder(t, "items", items, []*matchInAnyOrderAssert{newMatchInAnyOrderAssert()})
		require.ErrorContains(t, err, "expected 1 items; got: 3")
	})

	t.Run("no items and no sub-asserts", func(t *testing.T) {
		require.NoError(t, MatchInAnyOrder(t, "items", []matchInAnyOrderItem{}, []*matchInAnyOrderAssert{}))
	})
}
