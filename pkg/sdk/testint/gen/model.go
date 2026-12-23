package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// Model is the contract of the integration tests generator. Templates read only this model; the SSOT adapter fills it.
// The model holds names and plain data. Every Go expression of the generated file is built in the templates.
type Model struct {
	// Name is the object name, such as ComputePool. NamePlural is the SDK interface, such as ComputePools.
	Name       string
	NamePlural string
	// Prefix starts the generated identifiers, such as computePools.
	Prefix   string
	BuildTag string
	// IdType is the SDK identifier type, such as AccountObjectIdentifier.
	IdType string
	// DescribeAssert reports whether the basic create reads the object back with DESCRIBE, asserted by <Name>Details.
	DescribeAssert bool
	// Describe asserts every DESCRIBE column of a basic object. It has no Fields: the request is hand-written.
	Describe Request

	// Operations are the SDK operations of the object, other than the CREATE and ALTER of each variant.
	Operations Operations

	// Variants are the base variant, which is the object itself, then the variants of the object. Each has its own create
	// and ALTER requests.
	Variants []Variant
	// Fixtures are the existing objects the requests send, one per request field, shared by the cases that send the field.
	Fixtures []Fixture
	// Cases are the cases in run order, each registered with the constructor of its kind.
	Cases []Case
	// CaseTypes, StepsTypes, and OperationTypes are the aliases of the framework types, one block per variant.
	CaseTypes      []TypeBlock
	StepsTypes     []TypeBlock
	OperationTypes []TypeBlock

	*genhelpers.PreambleModel
}

// Variant is what the generated cases run for: the base variant, which is the object itself and has an empty Name, or one
// of the variants of the object, such as an adaptive warehouse.
type Variant struct {
	// Name is the variant name without the object name, such as Adaptive. It is empty for the base variant.
	Name string
	// ShowAssert names the assertions of the variant, such as WarehouseAdaptive: objectassert.WarehouseAdaptive of the SHOW
	// output, and objectparametersassert.WarehouseAdaptiveParameters of its parameters.
	ShowAssert string
	// CreateRequest and AlterRequest are SDK request types, such as CreateComputePoolRequest.
	// AlterRequest is empty when the variant has no ALTER.
	CreateRequest string
	AlterRequest  string
	// CreateMethod and AlterMethod are the SDK methods the cases call, such as Create or AlterWithSuspend.
	CreateMethod string
	AlterMethod  string

	// CreateArguments are the required CREATE fields, which the SDK constructor takes after the identifier.
	CreateArguments []Field
	// BasicCreate asserts every SHOW column after the basic request, the SDK constructor. It has no Fields.
	// CompleteCreate also sets every optional field.
	BasicCreate    Request
	CompleteCreate Request
	Alter          *Alter
}

// sendsParameters reports whether any generated request of the variant sets a parameter.
func (v Variant) sendsParameters() bool {
	return len(v.CompleteCreate.Parameters) > 0 || v.Alter != nil && len(v.Alter.Set.Parameters) > 0
}

// Request is a generated request: the fields it sets, and how each column of the step after it is asserted.
type Request struct {
	// Step is the step that sends the request, such as Create, and Only reports whether it is the only step of its case.
	// The assertions read the request of the step.
	Step string
	Only bool
	// Fields are set in order, each with its test value.
	Fields []Field
	// Assertions assert the columns of the fields the request sends, with the value it sends.
	Assertions []Assertion
	// Identity asserts the identifier columns, such as the name, with the identifier of the object.
	Identity []IdentityAssertion
	// Expected assert the other columns with their SSOT expected values, such as the Default.
	Expected []ExpectedAssertion
	// Unresolved are the columns the generator has no value for: ext asserts them, but is not forced to.
	Unresolved []string
	// Parameters assert the parameters the request sets, in SHOW PARAMETERS of the object.
	Parameters []ParameterAssertion
}

// Asserts reports whether the generator asserts something after the request, other than the identifier of the object.
func (r Request) Asserts() bool {
	return len(r.Assertions) > 0 || len(r.Expected) > 0 || len(r.Parameters) > 0
}

// ParameterAssertion asserts one parameter of a request: its value and its level.
type ParameterAssertion struct {
	Name string
	// Level is the SDK parameter type of the level, such as Warehouse for sdk.ParameterTypeWarehouse.
	Level string
	// Identifier is set when the parameter is an object identifier, which SHOW PARAMETERS reports by its name.
	Identifier bool
}

// Fixtures are the existing objects the request sends, in field order.
func (r Request) Fixtures() []Fixture {
	var fixtures []Fixture
	for _, f := range r.Fields {
		if f.Value.Fixture != nil {
			fixtures = append(fixtures, *f.Value.Fixture)
		}
	}
	return fixtures
}

// Field is one request field and its test value.
type Field struct {
	Name  string
	Value Value
}

// Value is a test value: the Go expression of the value, or a fixture, an existing object the cases create.
type Value struct {
	Literal string
	Fixture *Fixture
}

// Fixture is a value that is an existing object, which the cases create.
type Fixture struct {
	// Field is the request field, such as ForApplication.
	Field string
	// Type is the Go type, or its element type for a slice; SdkType says that it belongs to the sdk package.
	Type    string
	SdkType bool
	Slice   bool
	// Helper is the helper client whose Create(t) makes the object, such as ResourceMonitor. When it is empty, ext
	// creates the object in the create<Field> method of the context.
	Helper string
}

// AssertionShape is how a request field is read for its assertion.
type AssertionShape string

const (
	AssertValue    AssertionShape = "value"
	AssertPointer  AssertionShape = "pointer"
	AssertEnumList AssertionShape = "enumList"
)

// Assertion asserts one request field with the Has<Column> method of the object assertion.
type Assertion struct {
	Column string
	Field  string
	Shape  AssertionShape
	// ItemType is the element type of an enum list.
	ItemType string
}

// IdentityAssertion asserts an identifier column with Has<Column>(id.<Part>()), such as HasName(id.Name()).
type IdentityAssertion struct {
	Column string
	Part   string
}

// ExpectedAssertion asserts a column with its SSOT expected value: Has<Column>(Value), HasNo<Column>() when nothing is
// set, Has<Column>NotEmpty(), or Has<Column>OneOf(OneOf...).
type ExpectedAssertion struct {
	Column   string
	Value    *Value
	NotEmpty bool
	OneOf    []Value
}

// Alter is the SET and UNSET of the main alter group.
type Alter struct {
	// SetRequest and UnsetRequest are SDK request types, such as ComputePoolSetRequest.
	SetRequest   string
	UnsetRequest string
	Set          Request
	// ChangedFields are the required CREATE fields that SET also sends. SET must change them, or the assertion
	// after SET would pass without SET.
	ChangedFields []string
	// UnsetFields are the fields UNSET sends, in order.
	UnsetFields []string
	// UnsetParameters are the SDK constants of the parameters UNSET sends, such as WarehouseParameterMaxConcurrencyLevel.
	// After UNSET they have the value and the level they had when the object was created. The default is not asserted,
	// because it depends on the account and on the variant.
	UnsetParameters []string
	// AfterUnset asserts the columns of the fields UNSET sends, with their expected values. Its Unresolved columns have
	// none.
	AfterUnset Request
	// InvalidUnsets are the UNSET fields with an unset fallback, such as AUTO_SUSPEND of a warehouse. UNSET does not send
	// them, so AfterUnset does not assert them: each has its own alter invalid unset case.
	InvalidUnsets []InvalidUnset
}

// InvalidUnset is an UNSET field whose UNSET leaves another value than a CREATE that does not send it. Its alter invalid
// unset case asserts its column after the basic create, with the Default, and leaves it to ext after UNSET of the field.
type InvalidUnset struct {
	// Case is the catalog name of the case, such as AlterInvalidUnsetAutoSuspend, without the variant name.
	Case   string
	Field  string
	Create Request
	Unset  Request
}

// Operations are the SDK operations of the object that the cases call, other than the CREATE and ALTER of each variant.
type Operations struct {
	// Rename reports whether the ALTER request of the object renames it.
	Rename bool
	// DropRequest is the SDK DROP request type, such as DropComputePoolRequest. It is empty when the SDK has no DROP.
	DropRequest string
	// Show is the SHOW of the SDK, nil when it has none.
	Show *Show
	// Describe is the result of the SDK DESCRIBE, such as *sdk.ComputePoolDetails, nil when it has none.
	Describe *TypeRef
}

// Has reports whether the object has the operation, such as Drop. Every variant has Create and Helper, and Alter when it
// has an ALTER.
func (o Operations) Has(operation string, variant Variant) bool {
	switch operation {
	case "Create", "Helper":
		return true
	case "Alter":
		return variant.Alter != nil
	case "Drop":
		return o.DropRequest != ""
	case "Show":
		return o.Show != nil
	case "Describe":
		return o.Describe != nil
	}
	panic(fmt.Sprintf("integration tests have no operation %q", operation))
}

// Show is the SDK SHOW request type, such as ShowComputePoolRequest, and the options it has.
type Show struct {
	Request    string
	Like       bool
	StartsWith bool
	LimitFrom  bool
}

// Case is one case of the object, registered with the constructor of its kind: newIntTest<Kind>Case(key, operations...,
// argument). The argument is Argument, the Skip reason, or the method of the context named after the case.
type Case struct {
	// Name is the catalog name, such as CreateBasic, with the variant name for a variant, such as CreateBasicAdaptive.
	// The templates derive the sub-test name, the case key, and the method of the context from it.
	Name string
	// Kind is the framework kind of the case, such as Create for intTestCreateCase.
	Kind string
	// Variant is the variant the case runs for, empty for the base variant, which is the object itself. The operations are
	// the ones of the variant.
	Variant string
	// Operations are the operations the constructor takes, in order, such as Create and Alter.
	Operations []string
	// Argument is the framework value the constructor takes last, such as intTestDropSafely or intTestShowLike.
	Argument string
	// Skip is the reason the case is skipped, and Manual the reason ext writes it, in the method named after it.
	Skip   string
	Manual string
	// Steps are the steps of the generated method that returns the steps of the case. A case without steps has no method.
	Steps []Step
}

// Step is one statement of a case and the assertions after it. It is a field of the steps type of the case, such as Set.
type Step struct {
	// Name is the field of the steps type, such as Set. It also names the type of the step.
	Name string
	// SdkRequest is the SDK request type, such as ComputePoolSetRequest. Identifier reports whether its constructor
	// takes the identifier of the object, and Arguments are the fields it takes after it.
	SdkRequest string
	Identifier bool
	Arguments  []Field
	// Request is the request the step sends, and how the object is asserted after it.
	Request Request
	// Asserted reports whether the step asserts the object. The CREATE before an ALTER only creates it.
	Asserted bool
	// Describe asserts DESCRIBE after the step, nil when the step does not read it.
	Describe *Request
	// Changed are the required CREATE fields the step sends. It must change them, or the assertion after it would pass
	// without it.
	Changed []string
	// RestoredParameters are the SDK constants of the parameters the step unsets, such as
	// WarehouseParameterMaxConcurrencyLevel. After the step they have the value and the level they had when the object
	// was created. The default is not asserted, because it depends on the account and on the variant.
	RestoredParameters []string
}

// TypeBlock is one declaration of type aliases, the ones of a variant. The name of an alias starts with Prefix and Variant.
type TypeBlock struct {
	Prefix  string
	Variant string
	Aliases []TypeAlias
}

// TypeAlias names a framework type for one object, such as CreateCase for intTestCreateCase[...].
type TypeAlias struct {
	Name      string
	Framework string
	Args      []TypeRef
}

// Wrapped reports whether the alias has more type arguments than fit one line, so each goes on its own.
func (a TypeAlias) Wrapped() bool {
	return len(a.Args) > 3
}

// TypeRef is a type argument, such as *sdk.CreateComputePoolRequest. A generated alias has no package: its name starts
// with Prefix and Variant, such as computePoolsCreateOperation.
type TypeRef struct {
	Package string
	Prefix  string
	Variant string
	Name    string
	Pointer bool
	Slice   bool
}

// Variant returns the variant of the name, or the base variant, which is the object itself, for an empty name.
func (m Model) Variant(name string) Variant {
	for _, r := range m.Variants {
		if r.Name == name {
			return r
		}
	}
	panic(fmt.Sprintf("object %q has no variant %q", m.Name, name))
}
