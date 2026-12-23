package gen

import (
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

// Show is the SDK SHOW request type, such as ShowComputePoolRequest, and the options it has.
type Show struct {
	Request    string
	Like       bool
	StartsWith bool
	LimitFrom  bool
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
