package ssot

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// IntegrationTestCase names one case of the generated SDK integration tests.
type IntegrationTestCase string

// The default case catalog, in run order. A case is generated when the object has the capability it tests. A successful
// SHOW by identifier and DESCRIBE are part of the create cases, which read the object back with them.
const (
	CaseCreateBasic           IntegrationTestCase = "CreateBasic"
	CaseCreateComplete        IntegrationTestCase = "CreateComplete"
	CaseAlterSetUnsetAll      IntegrationTestCase = "AlterSetUnsetAll"
	CaseAlterRename           IntegrationTestCase = "AlterRename"
	CaseDropExisting          IntegrationTestCase = "DropExisting"
	CaseDropMissing           IntegrationTestCase = "DropMissing"
	CaseDropIfExistsMissing   IntegrationTestCase = "DropIfExistsMissing"
	CaseDropSafelyExisting    IntegrationTestCase = "DropSafelyExisting"
	CaseDropSafelyMissing     IntegrationTestCase = "DropSafelyMissing"
	CaseShowBasic             IntegrationTestCase = "ShowBasic"
	CaseShowLike              IntegrationTestCase = "ShowLike"
	CaseShowStartsWith        IntegrationTestCase = "ShowStartsWith"
	CaseShowLimit             IntegrationTestCase = "ShowLimit"
	CaseShowByIDMissing       IntegrationTestCase = "ShowByIDMissing"
	CaseShowByIDSafelyMissing IntegrationTestCase = "ShowByIDSafelyMissing"
	CaseDescribeMissing       IntegrationTestCase = "DescribeMissing"
)

// IntegrationTestCases is the default case catalog in run order.
var IntegrationTestCases = []IntegrationTestCase{
	CaseCreateBasic,
	CaseCreateComplete,
	CaseAlterSetUnsetAll,
	CaseAlterRename,
	CaseDropExisting,
	CaseDropMissing,
	CaseDropIfExistsMissing,
	CaseDropSafelyExisting,
	CaseDropSafelyMissing,
	CaseShowBasic,
	CaseShowLike,
	CaseShowStartsWith,
	CaseShowLimit,
	CaseShowByIDMissing,
	CaseShowByIDSafelyMissing,
	CaseDescribeMissing,
}

// CaseAlterInvalidUnset starts the names of the cases of the UNSET attributes with an unset fallback, which ForAttribute
// completes, such as AlterInvalidUnsetAutoSuspend. UNSET is invalid for such an attribute: it leaves another value than
// the Default. The case asserts the Default after a CREATE that does not send the attribute, then UNSETs it, and ext
// asserts the value UNSET leaves.
const CaseAlterInvalidUnset IntegrationTestCase = "AlterInvalidUnset"

// ForAttribute is the case of an attribute, such as AlterInvalidUnsetAutoSuspend.
func (c IntegrationTestCase) ForAttribute(attr *Attribute) IntegrationTestCase {
	return c + IntegrationTestCase(genhelpers.SqlToGoName(attr.Name, true))
}

// invalidUnsets are the UNSET attributes of the object with an unset fallback, each with a CaseAlterInvalidUnset case.
func invalidUnsets(obj Object) []*Attribute {
	var out []*Attribute
	for _, attr := range obj.UnsetAttributes() {
		if attr.HasUnsetFallback() {
			out = append(out, attr)
		}
	}
	return out
}

// isInvalidUnsetCase reports whether the name is the CaseAlterInvalidUnset case of an attribute of the object.
func isInvalidUnsetCase(obj Object, name IntegrationTestCase) bool {
	return slices.ContainsFunc(invalidUnsets(obj), func(attr *Attribute) bool { return CaseAlterInvalidUnset.ForAttribute(attr) == name })
}

// ForVariant is the case of a variant of the object, such as CreateBasicAdaptive. Only the create and alter set/unset
// cases exist for each variant.
func (c IntegrationTestCase) ForVariant(suffix string) IntegrationTestCase {
	return IntegrationTestCase(string(c) + suffix)
}

// variantCases are the cases that are generated for every variant of an object, besides the object itself.
var variantCases = []IntegrationTestCase{CaseCreateBasic, CaseCreateComplete, CaseAlterSetUnsetAll}

// IntegrationTestOperation is an SDK operation of the generated cases that an object can replace with a custom method.
type IntegrationTestOperation string

const (
	IntegrationTestOperationCreate IntegrationTestOperation = "Create"
	IntegrationTestOperationAlter  IntegrationTestOperation = "Alter"
)

// IntegrationTestsSkip is an attribute the generated requests leave out, with the reason.
type IntegrationTestsSkip struct {
	Attribute *Attribute
	Reason    string
}

// IntegrationTestsGenerator emits the SDK integration tests. Enabled is set by WithIntegrationTests.
// A variant of an object sets it too, to be generated with its base: its SkippedFields and Methods apply to the variant.
type IntegrationTestsGenerator struct {
	Enabled bool
	// AccountLevel puts the tests under the account_level_tests build tag. The base object decides for its variants.
	AccountLevel bool
	// Exclusions are generated cases that are skipped, with the reason shown in the test output.
	Exclusions map[IntegrationTestCase]string
	// ManualCases are catalog cases that ext writes instead of the generator, with the reason. The generated suite runs
	// the ext method named after the case, such as showStartsWith, so a missing one does not compile.
	ManualCases map[IntegrationTestCase]string
	// SkippedFields are attributes the generated requests leave out, because their statements do not fit the generated
	// cases. Ext covers them.
	SkippedFields []IntegrationTestsSkip
	// Methods replace the SDK method of an operation, such as AlterWithSuspend for Alter. It is declared in CustomInterfaceMethods.
	Methods map[IntegrationTestOperation]string
}

// IntegrationTestsOption configures WithIntegrationTests.
type IntegrationTestsOption func(*IntegrationTestsGenerator)

// WithIntegrationTests turns on the SDK integration tests generator (make generate-sdk-integration-tests).
func WithIntegrationTests(opts ...IntegrationTestsOption) GeneratorOption {
	return func(g *Generators) {
		g.IntegrationTests.Enabled = true
		for _, opt := range opts {
			opt(&g.IntegrationTests)
		}
	}
}

// IntegrationTestsAccountLevel marks tests that change account settings, so they run under account_level_tests.
func IntegrationTestsAccountLevel() IntegrationTestsOption {
	return func(g *IntegrationTestsGenerator) { g.AccountLevel = true }
}

// IntegrationTestsSkipField leaves the attribute out of every generated request, for a field whose statements do not fit
// the generated cases, such as one Snowflake accepts in SET but rejects in UNSET. The reason is required. Ext covers the
// field with the statements that fit it.
func IntegrationTestsSkipField(attr *Attribute, reason string) IntegrationTestsOption {
	return func(g *IntegrationTestsGenerator) {
		g.SkippedFields = append(g.SkippedFields, IntegrationTestsSkip{Attribute: attr, Reason: reason})
	}
}

// IntegrationTestsUseMethod makes the generated cases of an operation call a custom SDK method instead of the
// generated one, such as AlterWithSuspend for a warehouse that must be suspended before its type changes.
func IntegrationTestsUseMethod(operation IntegrationTestOperation, method string) IntegrationTestsOption {
	return func(g *IntegrationTestsGenerator) {
		if g.Methods == nil {
			g.Methods = map[IntegrationTestOperation]string{}
		}
		g.Methods[operation] = method
	}
}

// IntegrationTestsExclude skips a generated case for this object. The reason is required and is shown in the test output.
func IntegrationTestsExclude(testCase IntegrationTestCase, reason string) IntegrationTestsOption {
	return func(g *IntegrationTestsGenerator) {
		if g.Exclusions == nil {
			g.Exclusions = map[IntegrationTestCase]string{}
		}
		g.Exclusions[testCase] = reason
	}
}

// IntegrationTestsManualCase makes ext write a catalog case of this object, for one whose generated body does not fit,
// such as a SHOW option that Snowflake ignores. The reason is required and is written at the registration.
func IntegrationTestsManualCase(testCase IntegrationTestCase, reason string) IntegrationTestsOption {
	return func(g *IntegrationTestsGenerator) {
		if g.ManualCases == nil {
			g.ManualCases = map[IntegrationTestCase]string{}
		}
		g.ManualCases[testCase] = reason
	}
}

// TestValueSpec is a value that integration tests send for an attribute, or that Snowflake reports after a CREATE that
// does not send it and after UNSET. It comes from the public documentation, written next to the attribute it describes.
// A scalar has one item. A list or set has one item per element. An enum item is its SQL value.
// None expects no value; an optional attribute without HasSnowflakeDefault implies it, and a definition never states it.
// NotEmpty and OneOf expect a value Snowflake fills in: any value that is not empty, or one of the Items.
type TestValueSpec struct {
	Items    []any
	None     bool
	NotEmpty bool
	OneOf    bool
}

// TestValue is the value integration tests send for an attribute. The generator chooses a bool, an int, and an enum value
// that differs from the Default, a comment, and an identifier from the type. It does not choose another string or a
// collection of values: the definition sets TestValue for them. It also overrides a chosen value that Snowflake rejects,
// or that has to go with another field of the request. Name the documentation source of the value next to it.
func TestValue(items ...any) *TestValueSpec {
	return &TestValueSpec{Items: items}
}

// DefaultValue is the value Snowflake reports for an attribute after a CREATE that does not send it, and after UNSET.
func DefaultValue(items ...any) *TestValueSpec {
	return &TestValueSpec{Items: items}
}

// noValue expects that Snowflake reports no value for an attribute after a CREATE that does not send it, and after
// UNSET: a nil pointer, an empty list, an empty plain string, or an empty account object identifier. An optional
// attribute without HasSnowflakeDefault implies it. A definition cannot state it: a read-only string that is empty has
// DefaultValue("").
func noValue() *TestValueSpec {
	return &TestValueSpec{None: true}
}

// NotEmptyValue expects that Snowflake fills in a string or a time it chooses itself, such as a uuid or created_on.
func NotEmptyValue() *TestValueSpec {
	return &TestValueSpec{NotEmpty: true}
}

// OneOfValues expects that Snowflake reports one of the values, such as the state of an object that is starting. The
// object assertion needs a Has<Column>OneOf method.
func OneOfValues(items ...any) *TestValueSpec {
	return &TestValueSpec{Items: items, OneOf: true}
}

// validateIntegrationTests checks the integration tests settings and the test and expected values of the object.
func validateIntegrationTests(obj Object, g Generators) {
	for _, attr := range obj.Attributes {
		validateTestValueSpec(obj, attr, attr.TestValue, "TestValue")
		validateTestValueSpec(obj, attr, attr.Default, "Default")
	}
	for _, kind := range []OutputKind{ShowOutput, DescribeOutput} {
		for _, c := range obj.OutputColumns(kind) {
			validateTestValueSpec(obj, *c.Attr, c.Attr.Default, "Default")
		}
	}
	settings := g.IntegrationTests
	if !settings.Enabled {
		if len(settings.Exclusions) > 0 || len(settings.ManualCases) > 0 || len(settings.SkippedFields) > 0 || len(settings.Methods) > 0 || settings.AccountLevel {
			panic(fmt.Sprintf("object %q: integration tests settings without WithIntegrationTests", obj.Name))
		}
		return
	}
	owner := obj
	if base := obj.VariantBase(); base != nil {
		if !ObjectGenerators(base.Generators...).IntegrationTests.Enabled {
			panic(fmt.Sprintf("object %q: a variant is generated with its base, which needs WithIntegrationTests", obj.Name))
		}
		if settings.AccountLevel {
			panic(fmt.Sprintf("object %q: the base object decides whether integration tests are account level", obj.Name))
		}
		owner = *base
	} else if !g.Sdk.DefineFromSsot {
		panic(fmt.Sprintf("object %q: integration tests need SdkDefineFromSsot, because the cases are built from the SDK the SSOT defines", obj.Name))
	}
	for testCase, reason := range settings.Exclusions {
		if !isIntegrationTestCase(obj, testCase) {
			panic(fmt.Sprintf("object %q: excluded integration test case %q is not in the catalog", obj.Name, testCase))
		}
		if reason == "" {
			panic(fmt.Sprintf("object %q: excluded integration test case %q needs a reason", obj.Name, testCase))
		}
	}
	for testCase, reason := range settings.ManualCases {
		if !slices.Contains(IntegrationTestCases, testCase) && !isInvalidUnsetCase(obj, testCase) {
			panic(fmt.Sprintf("object %q: manual integration test case %q is not in the catalog", obj.Name, testCase))
		}
		if reason == "" {
			panic(fmt.Sprintf("object %q: manual integration test case %q needs a reason", obj.Name, testCase))
		}
		if _, excluded := settings.Exclusions[testCase]; excluded {
			panic(fmt.Sprintf("object %q: integration test case %q is both excluded and manual", obj.Name, testCase))
		}
	}
	for _, attr := range invalidUnsets(obj) {
		if attr.ExpectedWhenNotSet() == nil {
			panic(fmt.Sprintf("object %q: attribute %q has an unset fallback, so it needs a Default, which its alter invalid unset case asserts after CREATE", obj.Name, attr.Name))
		}
	}
	for _, skip := range settings.SkippedFields {
		if skip.Attribute == nil || skip.Reason == "" {
			panic(fmt.Sprintf("object %q: a skipped integration tests field needs an attribute and a reason", obj.Name))
		}
	}
	for operation, method := range settings.Methods {
		if !slices.ContainsFunc(owner.CustomInterfaceMethods, func(m CustomInterfaceMethodSpec) bool { return m.Name == method }) {
			panic(fmt.Sprintf("object %q: integration tests %s method %q is not in CustomInterfaceMethods of %q", obj.Name, operation, method, owner.Name))
		}
	}
}

// isIntegrationTestCase reports whether the name is a catalog case of the object: with a variant suffix, only the cases
// that every variant has.
func isIntegrationTestCase(obj Object, name IntegrationTestCase) bool {
	if slices.Contains(IntegrationTestCases, name) || isInvalidUnsetCase(obj, name) {
		return true
	}
	for _, variantCase := range variantCases {
		if suffix, ok := strings.CutPrefix(string(name), string(variantCase)); ok && suffix != "" {
			return obj.VariantBase() != nil || obj.BaseVariant != nil
		}
	}
	return false
}

// validateTestValueSpec checks that every item of a test or an expected value has the attribute's type.
func validateTestValueSpec(obj Object, attr Attribute, spec *TestValueSpec, field string) {
	if spec == nil {
		return
	}
	isDefault := field == "Default"
	switch {
	case spec.None:
		panic(fmt.Sprintf("object %q: attribute %q: no value is implied for an optional attribute without HasSnowflakeDefault and cannot be stated; remove it, and use DefaultValue(\"\") for a read-only string that is empty", obj.Name, attr.Name))
	case spec.NotEmpty:
		if !isDefault || len(spec.Items) > 0 {
			panic(fmt.Sprintf("object %q: attribute %q: NotEmptyValue is a Default only, and has no items", obj.Name, attr.Name))
		}
		if attr.Type != AttrString && attr.Type != AttrTime {
			panic(fmt.Sprintf("object %q: attribute %q: NotEmptyValue expects a string or a time, not %s", obj.Name, attr.Name, attr.Type))
		}
		return
	case spec.OneOf:
		if !isDefault || len(spec.Items) < 2 {
			panic(fmt.Sprintf("object %q: attribute %q: OneOfValues is a Default only, and has at least two items", obj.Name, attr.Name))
		}
		if attr.Type == AttrList || attr.Type == AttrSet {
			panic(fmt.Sprintf("object %q: attribute %q: OneOfValues expects a scalar", obj.Name, attr.Name))
		}
		for _, item := range spec.Items {
			if err := testValueItemMatches(attr, item); err != nil {
				panic(fmt.Sprintf("object %q: attribute %q %s: %v", obj.Name, attr.Name, field, err))
			}
		}
		return
	}
	if len(spec.Items) == 0 {
		panic(fmt.Sprintf("object %q: attribute %q has an empty %s", obj.Name, attr.Name, field))
	}
	itemAttr := attr
	switch attr.Type {
	case AttrList, AttrSet:
		if attr.Elem == nil {
			panic(fmt.Sprintf("object %q: attribute %q has %s but no Elem", obj.Name, attr.Name, field))
		}
		itemAttr = *attr.Elem
	default:
		if len(spec.Items) != 1 {
			panic(fmt.Sprintf("object %q: scalar attribute %q has %d %s items", obj.Name, attr.Name, len(spec.Items), field))
		}
	}
	for _, item := range spec.Items {
		if err := testValueItemMatches(itemAttr, item); err != nil {
			panic(fmt.Sprintf("object %q: attribute %q %s: %v", obj.Name, attr.Name, field, err))
		}
	}
}

// testValueItemMatches reports whether item is a valid SDK value of a scalar attribute. An enum value is a value of
// ColumnEnum, which CREATE, SET, and SHOW read.
func testValueItemMatches(attr Attribute, item any) error {
	switch attr.Type {
	case AttrInt:
		value, ok := item.(int)
		if !ok {
			return fmt.Errorf("%v is not an int", item)
		}
		if attr.Min != nil && value < *attr.Min {
			return fmt.Errorf("%d is below Min %d", value, *attr.Min)
		}
		if attr.Max != nil && value > *attr.Max {
			return fmt.Errorf("%d is above Max %d", value, *attr.Max)
		}
	case AttrBool:
		if _, ok := item.(bool); !ok {
			return fmt.Errorf("%v is not a bool", item)
		}
	case AttrString:
		if _, ok := item.(string); !ok {
			return fmt.Errorf("%v is not a string", item)
		}
	case AttrEnum:
		value, ok := item.(string)
		if !ok {
			return fmt.Errorf("%v is not an enum SQL value", item)
		}
		enum := attr.ColumnEnum()
		if enum == nil {
			return fmt.Errorf("enum attribute has no Enum")
		}
		if _, ok := enum.ConstantName(value); !ok {
			return fmt.Errorf("%q is not a value of %s", value, enum.Name)
		}
	default:
		return fmt.Errorf("test values of type %q are not supported", attr.Type)
	}
	return nil
}
