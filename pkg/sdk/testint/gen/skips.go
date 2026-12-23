package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// skips are the fields the SSOT leaves out of the generated requests of one object or variant. They record each skip
// that left something out, so that a skip that leaves nothing out fails the generation instead of going stale.
type skips struct {
	object  string
	skips   []ssot.IntegrationTestsSkip
	applied []bool
}

// fieldSkips are the fields the generated requests of the object leave out.
func fieldSkips(obj ssot.Object, settings ssot.IntegrationTestsGenerator) *skips {
	return &skips{object: obj.Name, skips: settings.SkippedFields, applied: make([]bool, len(settings.SkippedFields))}
}

// skip reports whether the generated requests leave the attribute out.
func (s *skips) skip(attr *ssot.Attribute) bool {
	for i, skip := range s.skips {
		if skip.Attribute.Name == attr.Name {
			s.applied[i] = true
			return true
		}
	}
	return false
}

// requireApplied panics for a skipped field that no generated request has.
func (s *skips) requireApplied() {
	for i, skip := range s.skips {
		if !s.applied[i] {
			panic(fmt.Sprintf("object %q: the field %q is skipped, but no generated request has it", s.object, skip.Attribute.Name))
		}
	}
}
