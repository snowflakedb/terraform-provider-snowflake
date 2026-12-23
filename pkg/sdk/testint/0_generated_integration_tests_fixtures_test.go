package testint

import (
	"testing"
)

type intTestFixture[T any] struct {
	create func(t *testing.T) T
	byCase map[intTestCaseName]func(t *testing.T) T
}

func newIntTestFixture[T any](create func(t *testing.T) T) intTestFixture[T] {
	return intTestFixture[T]{create: create}
}

func (f *intTestFixture[T]) override(create func(t *testing.T) T) {
	f.create = create
}

func (f *intTestFixture[T]) overrideIn[C intTestCase](key intTestCaseKey[C], create func(t *testing.T) T) {
	if f.byCase == nil {
		f.byCase = map[intTestCaseName]func(t *testing.T) T{}
	}
	f.byCase[intTestCaseName(key)] = create
}

func (f *intTestFixture[T]) get[C intTestCase](t *testing.T, key intTestCaseKey[C]) T {
	t.Helper()

	if create, ok := f.byCase[intTestCaseName(key)]; ok {
		return create(t)
	}
	return f.create(t)
}
