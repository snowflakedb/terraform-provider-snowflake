package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// catalogCase is one row of the case catalog: the case, the spec of its framework kind, and whether each variant of
// the object runs it too. A row with PerField is a case for each invalid unset of a variant instead: Case starts its name,
// such as AlterInvalidUnsetAutoSuspend, and PerField returns its spec.
type catalogCase struct {
	Case       ssot.IntegrationTestCase
	Spec       spec
	PerVariant bool
	PerField   func(invalid InvalidUnset) spec
}

// catalog is the case catalog in run order, the order of ssot.IntegrationTestCases with the alter invalid unset cases
// after the alter case.
var catalog = []catalogCase{
	{Case: ssot.CaseCreateBasic, Spec: createCase(BasicCreate, true), PerVariant: true},
	{Case: ssot.CaseCreateComplete, Spec: createCase(CompleteCreate, false), PerVariant: true},
	{Case: ssot.CaseAlterSetUnsetAll, Spec: alterCase(SetAll, UnsetAll), PerVariant: true},
	{Case: ssot.CaseAlterInvalidUnset, PerField: invalidUnsetCase, PerVariant: true},
	{Case: ssot.CaseAlterRename, Spec: renameCase()},
	{Case: ssot.CaseDropExisting, Spec: dropCase("intTestDropByRequest")},
	{Case: ssot.CaseDropMissing, Spec: missingCase("Drop", "intTestDropByRequest")},
	{Case: ssot.CaseDropIfExistsMissing, Spec: missingCase("Drop", "intTestDropIfExists")},
	{Case: ssot.CaseDropSafelyExisting, Spec: dropCase("intTestDropSafely")},
	{Case: ssot.CaseDropSafelyMissing, Spec: missingCase("Drop", "intTestDropSafely")},
	{Case: ssot.CaseShowBasic, Spec: showCase("intTestShowAll", nil)},
	{Case: ssot.CaseShowLike, Spec: showCase("intTestShowLike", func(s Show) bool { return s.Like })},
	{Case: ssot.CaseShowStartsWith, Spec: showCase("intTestShowStartsWith", func(s Show) bool { return s.StartsWith })},
	// LIMIT is scoped to the objects of the case with LIKE.
	{Case: ssot.CaseShowLimit, Spec: showCase("intTestShowLimit", func(s Show) bool { return s.LimitFrom && s.Like })},
	{Case: ssot.CaseShowByIDMissing, Spec: missingCase("Show", "intTestShowByID")},
	{Case: ssot.CaseShowByIDSafelyMissing, Spec: missingCase("Show", "intTestShowByIDSafely")},
	{Case: ssot.CaseDescribeMissing, Spec: missingCase("Describe", "intTestDescribeByID")},
}

// forVariant are the rows of the cases the row has for the variant: the row itself, or one for each invalid unset of the variant.
func (row catalogCase) forVariant(variant Variant) []catalogCase {
	if row.PerField == nil {
		return []catalogCase{row}
	}
	if variant.Alter == nil {
		return nil
	}
	rows := make([]catalogCase, 0, len(variant.Alter.InvalidUnsets))
	for _, invalid := range variant.Alter.InvalidUnsets {
		rows = append(rows, catalogCase{Case: ssot.IntegrationTestCase(invalid.Case), Spec: row.PerField(invalid)})
	}
	return rows
}

// addCases lists the catalog cases the object has the operations for, in catalog order, each with the kind, the
// operations, and the argument of its constructor, and the aliases of their types. An excluded case is skipped, and a
// manual one is written in ext.
func addCases(m *Model, exclusions map[ssot.IntegrationTestCase]string, manual map[ssot.IntegrationTestCase]string) {
	generated := map[ssot.IntegrationTestCase]bool{}
	caseTypeBlocks, stepsTypeBlocks := newTypeBlocks(*m), newTypeBlocks(*m)
	for _, row := range catalog {
		variants := m.Variants[:1]
		if row.PerVariant {
			variants = m.Variants
		}
		for _, variant := range variants {
			for _, instance := range row.forVariant(variant) {
				if !instance.Spec.supported(*m, variant) {
					continue
				}
				name := instance.Case.ForVariant(variant.Name)
				generated[name] = true
				c := Case{Name: string(name), Variant: variant.Name, Skip: exclusions[name], Manual: manual[name]}
				switch {
				case c.Skip != "":
					c.Kind = KindSkipped
				case c.Manual != "":
					c.Kind = KindCustom
				default:
					c.Kind = instance.Spec.Kind
					c.Operations = instance.Spec.Operations
					c.Argument = instance.Spec.Argument
					if instance.Spec.Steps != nil {
						c.Steps = instance.Spec.Steps(*m, variant)
					}
					if len(c.Steps) == 1 {
						c.Steps[0].Request.Only = true
						if c.Steps[0].Describe != nil {
							c.Steps[0].Describe.Only = true
						}
					}
				}
				m.Cases = append(m.Cases, c)
				caseTypeBlocks, stepsTypeBlocks = caseTypes(*m, c, instance.Spec, variant, caseTypeBlocks, stepsTypeBlocks)
			}
		}
	}
	for _, names := range []map[ssot.IntegrationTestCase]string{exclusions, manual} {
		for name := range names {
			if !generated[name] {
				panic(fmt.Sprintf("integration test case %q is excluded or manual, but the object does not have it", name))
			}
		}
	}
	m.CaseTypes, m.StepsTypes = nonEmpty(caseTypeBlocks), nonEmpty(stepsTypeBlocks)
}
