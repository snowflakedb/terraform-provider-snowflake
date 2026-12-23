package testint

import (
	"testing"
)

type intTestCustomCase struct {
	intTestCaseName
	run func(t *testing.T)
}

func newIntTestCustomCase(key intTestCaseKey[*intTestCustomCase], run func(t *testing.T)) *intTestCustomCase {
	return &intTestCustomCase{intTestCaseName: intTestCaseName(key), run: run}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestCustomCase) Run(t *testing.T) {
	c.run(t)
}

type intTestSkippedCase struct {
	intTestCaseName
	reason string
}

func newIntTestSkippedCase(key intTestCaseKey[*intTestSkippedCase], reason string) *intTestSkippedCase {
	return &intTestSkippedCase{intTestCaseName: intTestCaseName(key), reason: reason}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestSkippedCase) Run(t *testing.T) {
	t.Skip(c.reason)
}
