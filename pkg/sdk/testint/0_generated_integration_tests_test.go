package testint

import (
	"fmt"
	"regexp"
	"slices"
	"testing"
)

type intTestCaseName string

func (n intTestCaseName) Name() intTestCaseName { return n }

type intTestCaseKey[C intTestCase] intTestCaseName

var intTestCaseNamePattern = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*$`)

type intTestCase interface {
	Name() intTestCaseName
	Run(t *testing.T)
}

type intTestSuite struct {
	cases []intTestCase
}

func (s *intTestSuite) Add(c intTestCase) {
	name := c.Name()
	if !intTestCaseNamePattern.MatchString(string(name)) {
		panic(fmt.Sprintf("integration test case %q is not snake_case: t.Run would rewrite it", name))
	}
	if slices.ContainsFunc(s.cases, func(other intTestCase) bool { return other.Name() == name }) {
		panic(fmt.Sprintf("integration test case %q is already registered", name))
	}
	s.cases = append(s.cases, c)
}

func (s *intTestSuite) Get[C intTestCase](key intTestCaseKey[C]) C {
	for _, c := range s.cases {
		if c.Name() == intTestCaseName(key) {
			return c.(C)
		}
	}
	panic(fmt.Sprintf("integration test case %q is not registered", key))
}

func (s *intTestSuite) AddCustomCase(key intTestCaseKey[*intTestCustomCase], run func(t *testing.T)) {
	s.Add(newIntTestCustomCase(key, run))
}

func (s *intTestSuite) Run(t *testing.T) {
	t.Helper()

	for _, c := range s.cases {
		t.Run(string(c.Name()), c.Run)
	}
}
