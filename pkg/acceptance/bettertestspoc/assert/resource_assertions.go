package assert

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/importchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	describeOutputPath       = "describe_output.0."
	describeOutputCollection = "describe_output.#"
	showOutputPath           = "show_output.0."
	showOutputCollection     = "show_output.#"
	parametersPath           = "parameters.0."
	parametersCollection     = "parameters.#"
)

var (
	_ TestCheckFuncProvider        = (*ResourceAssert)(nil)
	_ ImportStateCheckFuncProvider = (*ResourceAssert)(nil)
)

// ResourceAssert is an embeddable struct that should be used to construct new resource assertions (for resource, show output, parameters, etc.).
// It implements both TestCheckFuncProvider and ImportStateCheckFuncProvider which makes it easy to create new resource assertions.
type ResourceAssert struct {
	name       string
	id         string
	prefix     string
	assertions []ResourceAssertion

	assertionPath string

	// emptyResults is set for a data source asserted to have no results. It has no items, so adding an item assertion is a mistake.
	emptyResults bool
	// misuse holds the mistakes made while building the assertion. They are reported when the assertion runs.
	misuse []error
}

// NewResourceAssert creates a ResourceAssert where the resource name should be used as a key for assertions.
func NewResourceAssert(name string) *ResourceAssert {
	return &ResourceAssert{
		name:       name,
		assertions: make([]ResourceAssertion, 0),
	}
}

// NewResourceShowOutputAssert creates a ResourceAssert for show output assertions with the resource name as a key.
func NewResourceShowOutputAssert(name string) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(showOutputCollection, "1"),
		},
		assertionPath: showOutputPath,
	}
}

// NewResourceDescribeOutputAssert creates a ResourceAssert for describe output assertions with the resource name as a key.
func NewResourceDescribeOutputAssert(name string) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(describeOutputCollection, "1"),
		},
		assertionPath: describeOutputPath,
	}
}

// NewResourceDescribeOutputAssertAtRow creates a ResourceAssert for describe output assertions at a specific row index.
func NewResourceDescribeOutputAssertAtRow(name string, rowIndex int) *ResourceAssert {
	return &ResourceAssert{
		name:          name,
		assertions:    make([]ResourceAssertion, 0),
		assertionPath: fmt.Sprintf("describe_output.%d.", rowIndex),
	}
}

// NewResourceShowOutputAssertAtRowWithPath creates a ResourceAssert for a custom (non-standard) multi-row
// SHOW output block, targeting the given top-level attribute name at the given 0-based row index.
func NewResourceShowOutputAssertAtRowWithPath(name string, attributePath string, rowIndex int) *ResourceAssert {
	return &ResourceAssert{
		name:          name,
		assertions:    make([]ResourceAssertion, 0),
		assertionPath: fmt.Sprintf("%s.%d.", attributePath, rowIndex),
	}
}

// NewResourceParametersAssert creates a ResourceAssert for parameters assertions with the resource name as a key.
func NewResourceParametersAssert(name string) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(parametersCollection, "1"),
		},
		assertionPath: parametersPath,
	}
}

// NewImportedResourceAssert creates a ResourceAssert where the resource id should be used as a key for assertions.
func NewImportedResourceAssert(id string) *ResourceAssert {
	return &ResourceAssert{
		id:         id,
		assertions: make([]ResourceAssertion, 0),
	}
}

// NewImportedResourceShowOutputAssert creates a ResourceAssert for show output assertions with the resource id as a key.
func NewImportedResourceShowOutputAssert(id string) *ResourceAssert {
	return &ResourceAssert{
		id: id,
		assertions: []ResourceAssertion{
			ValueSetFullPath(showOutputCollection, "1"),
		},
		assertionPath: showOutputPath,
	}
}

// NewImportedResourceDescribeOutputAssert creates a ResourceAssert for describe output assertions with the resource id as a key.
func NewImportedResourceDescribeOutputAssert(id string) *ResourceAssert {
	return &ResourceAssert{
		id: id,
		assertions: []ResourceAssertion{
			ValueSetFullPath(describeOutputCollection, "1"),
		},
		assertionPath: describeOutputPath,
	}
}

// NewImportedResourceParametersAssert creates a ResourceAssert for parameters assertions with the resource id as a key.
func NewImportedResourceParametersAssert(id string) *ResourceAssert {
	return &ResourceAssert{
		id: id,
		assertions: []ResourceAssertion{
			ValueSetFullPath(parametersCollection, "1"),
		},
		assertionPath: parametersPath,
	}
}

// NewDatasourceShowOutputAssert creates a ResourceAssert for show output assertions on a datasource at the given index.
func NewDatasourceShowOutputAssert(name string, objectsPath string, idx int) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(fmt.Sprintf("%s.%d.%s", objectsPath, idx, showOutputCollection), "1"),
		},
		assertionPath: fmt.Sprintf("%s.%d.%s", objectsPath, idx, showOutputPath),
	}
}

// NewDatasourceDescribeOutputAssert creates a ResourceAssert for describe output assertions on a datasource at the given index.
func NewDatasourceDescribeOutputAssert(name string, objectsPath string, idx int) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(fmt.Sprintf("%s.%d.%s", objectsPath, idx, describeOutputCollection), "1"),
		},
		assertionPath: fmt.Sprintf("%s.%d.%s", objectsPath, idx, describeOutputPath),
	}
}

// NewResourceOutputAssert creates a ResourceAssert for the single-element output block with the given attribute name, for the objects
// whose output isn't called describe_output (e.g. get_methods_output).
func NewResourceOutputAssert(name string, attributeName string) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(attributeName+".#", "1"),
		},
		assertionPath: attributeName + ".0.",
	}
}

// NewImportedResourceOutputAssert is NewResourceOutputAssert with the resource id as a key.
func NewImportedResourceOutputAssert(id string, attributeName string) *ResourceAssert {
	return &ResourceAssert{
		id: id,
		assertions: []ResourceAssertion{
			ValueSetFullPath(attributeName+".#", "1"),
		},
		assertionPath: attributeName + ".0.",
	}
}

// NewDatasourceOutputAssert is NewResourceOutputAssert on a datasource at the given index.
func NewDatasourceOutputAssert(name string, objectsPath string, attributeName string, idx int) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(fmt.Sprintf("%s.%d.%s.#", objectsPath, idx, attributeName), "1"),
		},
		assertionPath: fmt.Sprintf("%s.%d.%s.0.", objectsPath, idx, attributeName),
	}
}

// NewDatasourceNoOutputAssert creates a ResourceAssert checking that the output block with the given attribute name is empty on a datasource at the given index.
func NewDatasourceNoOutputAssert(name string, objectsPath string, attributeName string, idx int) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(fmt.Sprintf("%s.%d.%s.#", objectsPath, idx, attributeName), "0"),
		},
		assertionPath: fmt.Sprintf("%s.%d.%s.0.", objectsPath, idx, attributeName),
	}
}

// NewDatasourceOutputAssertWithCount works as NewDatasourceOutputAssert and also asserts the number of results of the datasource.
// A count of 0 asserts that there are no results and leaves no item to assert on.
func NewDatasourceOutputAssertWithCount(name string, objectsPath string, attributeName string, idx int, count int) *ResourceAssert {
	return withResultsCount(NewDatasourceOutputAssert(name, objectsPath, attributeName, idx), objectsPath, idx, count)
}

// NewDatasourceParametersAssert creates a ResourceAssert for parameters assertions on a datasource at the given index.
func NewDatasourceParametersAssert(name string, objectsPath string, idx int) *ResourceAssert {
	return &ResourceAssert{
		name: name,
		assertions: []ResourceAssertion{
			ValueSetFullPath(fmt.Sprintf("%s.%d.%s", objectsPath, idx, parametersCollection), "1"),
		},
		assertionPath: fmt.Sprintf("%s.%d.%s", objectsPath, idx, parametersPath),
	}
}

// NewDatasourceShowOutputAssertWithCount works as NewDatasourceShowOutputAssert and also asserts the number of results of the datasource.
// A count of 0 asserts that there are no results and leaves no item to assert on.
func NewDatasourceShowOutputAssertWithCount(name string, objectsPath string, idx int, count int) *ResourceAssert {
	return withResultsCount(NewDatasourceShowOutputAssert(name, objectsPath, idx), objectsPath, idx, count)
}

// NewDatasourceDescribeOutputAssertWithCount works as NewDatasourceDescribeOutputAssert and also asserts the number of results of the datasource.
// A count of 0 asserts that there are no results and leaves no item to assert on.
func NewDatasourceDescribeOutputAssertWithCount(name string, objectsPath string, idx int, count int) *ResourceAssert {
	return withResultsCount(NewDatasourceDescribeOutputAssert(name, objectsPath, idx), objectsPath, idx, count)
}

// NewDatasourceParametersAssertWithCount works as NewDatasourceParametersAssert and also asserts the number of results of the datasource.
// A count of 0 asserts that there are no results and leaves no item to assert on.
func NewDatasourceParametersAssertWithCount(name string, objectsPath string, idx int, count int) *ResourceAssert {
	return withResultsCount(NewDatasourceParametersAssert(name, objectsPath, idx), objectsPath, idx, count)
}

func withResultsCount(r *ResourceAssert, objectsPath string, idx int, count int) *ResourceAssert {
	countAssertion := ValueSetFullPath(objectsPath+".#", strconv.Itoa(count))
	switch {
	case count < 0:
		r.misuse = append(r.misuse, fmt.Errorf("%s: the number of %s cannot be negative, got %d", r.name, objectsPath, count))
	case count == 0:
		if idx != 0 {
			r.misuse = append(r.misuse, fmt.Errorf("%s: item %d cannot be asserted when no %s are expected", r.name, idx, objectsPath))
		}
		// There is no item, so the check that the item exists is dropped.
		r.assertions = []ResourceAssertion{countAssertion}
		r.emptyResults = true
		return r
	case idx >= count:
		r.misuse = append(r.misuse, fmt.Errorf("%s: item %d cannot be asserted when %d %s are expected", r.name, idx, count, objectsPath))
	}
	r.assertions = append([]ResourceAssertion{countAssertion}, r.assertions...)
	return r
}

// IsAbsent replaces the assertions on the show output, describe output or parameters block with the single assertion that the block is
// absent (`<block>.# = 0`). The assertions on the list of results, such as the one added by the WithCount constructors, are kept.
func (r *ResourceAssert) IsAbsent() *ResourceAssert {
	if !strings.HasSuffix(r.assertionPath, ".0.") {
		r.misuse = append(r.misuse, fmt.Errorf("%s: IsAbsent is only for the show output, describe output and parameters assertions", r.name))
		return r
	}
	collection := strings.TrimSuffix(r.assertionPath, ".0.") + ".#"
	kept := make([]ResourceAssertion, 0, len(r.assertions))
	for _, a := range r.assertions {
		if a.fullPath == collection || strings.HasPrefix(a.fullPath, r.assertionPath) {
			continue
		}
		kept = append(kept, a)
	}
	kept = append(kept, ValueSetFullPath(collection, "0"))
	r.assertions = kept
	return r
}

type resourceAssertionType string

const (
	resourceAssertionTypeValuePresent   = "VALUE_PRESENT"
	resourceAssertionTypeValueSet       = "VALUE_SET"
	resourceAssertionTypeValueNotSet    = "VALUE_NOT_SET"
	resourceAssertionTypeValueEmpty     = "VALUE_NOT_SET_OR_EMPTY"
	resourceAssertionTypeSetElem        = "SET_ELEM"
	resourceAssertionTypeSetElemNested  = "SET_ELEM_NESTED"
	resourceAssertionTypeValueSatisfies = "VALUE_SATISFIES"
)

type ResourceAssertion struct {
	fieldName             string
	expectedValue         string
	checkValue            resource.CheckResourceAttrWithFunc
	nestedAttrs           map[string]string
	resourceAssertionType resourceAssertionType

	fullPath string
}

func (r *ResourceAssert) AddAssertion(assertion ResourceAssertion) {
	if r.emptyResults {
		r.misuse = append(r.misuse, fmt.Errorf("%s: the data source is asserted to have no results, so there is no item to assert %q on", r.name, assertion.fieldName))
	}
	assertion.fullPath = r.assertionPath + assertion.fieldName
	r.assertions = append(r.assertions, assertion)
}

func SetElem(fieldName string, expected string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName + ".*", expectedValue: expected, resourceAssertionType: resourceAssertionTypeSetElem}
}

func SetElemNested(fieldName string, attrs map[string]string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName + ".*", nestedAttrs: attrs, resourceAssertionType: resourceAssertionTypeSetElemNested}
}

func ValuePresent(fieldName string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName, resourceAssertionType: resourceAssertionTypeValuePresent}
}

func ValueSet(fieldName string, expected string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName, expectedValue: expected, resourceAssertionType: resourceAssertionTypeValueSet}
}

// ValueSatisfies asserts that the value of the given field passes the check. Use it for values that are not deterministic.
func ValueSatisfies(fieldName string, check func(value string) error) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName, checkValue: check, resourceAssertionType: resourceAssertionTypeValueSatisfies}
}

func ValueSetFullPath(fieldName string, expected string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName, expectedValue: expected, resourceAssertionType: resourceAssertionTypeValueSet, fullPath: fieldName}
}

func ValueNotSet(fieldName string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName, resourceAssertionType: resourceAssertionTypeValueNotSet}
}

// ValueNotSetOrEmpty asserts that the field is absent from the state or an empty string, because a resource may keep either for an unset attribute.
func ValueNotSetOrEmpty(fieldName string) ResourceAssertion {
	return ResourceAssertion{fieldName: fieldName, resourceAssertionType: resourceAssertionTypeValueEmpty}
}

func (r *ResourceAssert) BoolValueSet(fieldName string, expected bool) {
	r.AddAssertion(ValueSet(fieldName, strconv.FormatBool(expected)))
}

func (r *ResourceAssert) OptionalBoolValueSet(fieldName string, expected *bool) {
	if expected != nil {
		r.AddAssertion(ValueSet(fieldName, strconv.FormatBool(*expected)))
	} else {
		r.AddAssertion(ValueSet(fieldName, ""))
	}
}

func (r *ResourceAssert) IntValueSet(fieldName string, expected int) {
	r.AddAssertion(ValueSet(fieldName, strconv.Itoa(expected)))
}

func (r *ResourceAssert) Int64ValueSet(fieldName string, expected int64) {
	r.AddAssertion(ValueSet(fieldName, strconv.FormatInt(expected, 10)))
}

func (r *ResourceAssert) FloatValueSet(fieldName string, expected float64) {
	r.AddAssertion(ValueSet(fieldName, strconv.FormatFloat(expected, 'f', -1, 64)))
}

func (r *ResourceAssert) StringValueSet(fieldName string, expected string) {
	r.AddAssertion(ValueSet(fieldName, expected))
}

func (r *ResourceAssert) OptionalStringValueSet(fieldName string, expected *string) {
	if expected != nil {
		r.AddAssertion(ValueSet(fieldName, *expected))
	} else {
		r.AddAssertion(ValueSet(fieldName, ""))
	}
}

func (r *ResourceAssert) ValueSet(fieldName string, expected string) {
	r.AddAssertion(ValueSet(fieldName, expected))
}

func (r *ResourceAssert) ValueNotSet(fieldName string) {
	r.AddAssertion(ValueNotSet(fieldName))
}

func (r *ResourceAssert) ValueNotSetOrEmpty(fieldName string) {
	r.AddAssertion(ValueNotSetOrEmpty(fieldName))
}

func (r *ResourceAssert) ValuePresent(fieldName string) {
	r.AddAssertion(ValuePresent(fieldName))
}

// ValueSatisfies asserts that the value of the given field passes the check. Use it for values that are not deterministic.
func (r *ResourceAssert) ValueSatisfies(fieldName string, check func(value string) error) {
	r.AddAssertion(ValueSatisfies(fieldName, check))
}

// CollectionNotEmpty asserts that the list, set or map has at least one element.
func (r *ResourceAssert) CollectionNotEmpty(fieldName string) {
	r.AddAssertion(ValueSatisfies(fieldName+".#", func(value string) error {
		length, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("expected the collection length to be a number, got %q: %w", value, err)
		}
		if length < 1 {
			return fmt.Errorf("expected the collection to have at least one element, got %d", length)
		}
		return nil
	}))
}

// TODO [SNOW-3113138]: do we want to generate assertions for the length only?
func (r *ResourceAssert) CollectionLength(fieldName string, expected int) {
	r.AddAssertion(ValueSet(fieldName+".#", strconv.Itoa(expected)))
}

func (r *ResourceAssert) SetContainsElem(fieldName string, expected string) {
	r.AddAssertion(SetElem(fieldName, expected))
}

func (r *ResourceAssert) SetContainsElemNested(fieldName string, attrs map[string]string) {
	r.AddAssertion(SetElemNested(fieldName, attrs))
}

func (r *ResourceAssert) ListContainsElem(fieldName string, index int, expected string) {
	r.AddAssertion(ValueSet(fmt.Sprintf("%s.%d", fieldName, index), expected))
}

func (r *ResourceAssert) SetContainsExactlyBoolValues(fieldName string, expectedValues ...bool) {
	r.SetContainsExactlyStringValues(fieldName, collections.Map(expectedValues, strconv.FormatBool)...)
}

func (r *ResourceAssert) SetContainsExactlyIntValues(fieldName string, expectedValues ...int) {
	r.SetContainsExactlyStringValues(fieldName, collections.Map(expectedValues, strconv.Itoa)...)
}

// TODO [SNOW-3113138]: extract common conversions
func (r *ResourceAssert) SetContainsExactlyFloatValues(fieldName string, expectedValues ...float64) {
	r.SetContainsExactlyStringValues(fieldName, collections.Map(expectedValues, func(v float64) string {
		return strconv.FormatFloat(v, 'f', -1, 64)
	})...)
}

func (r *ResourceAssert) SetContainsExactlyStringValues(fieldName string, expectedValues ...string) {
	r.CollectionLength(fieldName, len(expectedValues))
	for _, value := range expectedValues {
		r.SetContainsElem(fieldName, value)
	}
}

func (r *ResourceAssert) ListContainsExactlyBoolValuesInOrder(fieldName string, expectedValues ...bool) {
	r.ListContainsExactlyStringValuesInOrder(fieldName, collections.Map(expectedValues, strconv.FormatBool)...)
}

func (r *ResourceAssert) ListContainsExactlyIntValuesInOrder(fieldName string, expectedValues ...int) {
	r.ListContainsExactlyStringValuesInOrder(fieldName, collections.Map(expectedValues, strconv.Itoa)...)
}

// TODO [SNOW-3113138]: extract common conversions
func (r *ResourceAssert) ListContainsExactlyFloatValuesInOrder(fieldName string, expectedValues ...float64) {
	r.ListContainsExactlyStringValuesInOrder(fieldName, collections.Map(expectedValues, func(v float64) string {
		return strconv.FormatFloat(v, 'f', -1, 64)
	})...)
}

func (r *ResourceAssert) ListContainsExactlyStringValuesInOrder(fieldName string, expectedValues ...string) {
	r.CollectionLength(fieldName, len(expectedValues))
	for idx, value := range expectedValues {
		r.ListContainsElem(fieldName, idx, value)
	}
}

const (
	parametersValueSuffix       = ".0.value"
	parametersLevelSuffix       = ".0.level"
	parametersKeySuffix         = ".0.key"
	parametersDefaultSuffix     = ".0.default"
	parametersDescriptionSuffix = ".0.description"
)

func (r *ResourceAssert) ParameterValueSet(parameterName string, expected string) {
	r.ValueSet(strings.ToLower(parameterName)+parametersValueSuffix, expected)
}

func (r *ResourceAssert) ParameterBoolValueSet(parameterName string, expected bool) {
	r.ValueSet(strings.ToLower(parameterName)+parametersValueSuffix, strconv.FormatBool(expected))
}

func (r *ResourceAssert) ParameterIntValueSet(parameterName string, expected int) {
	r.ValueSet(strings.ToLower(parameterName)+parametersValueSuffix, strconv.Itoa(expected))
}

func (r *ResourceAssert) ParameterLevelSet(parameterName string, expected sdk.ParameterType) {
	r.ValueSet(strings.ToLower(parameterName)+parametersLevelSuffix, string(expected))
}

func (r *ResourceAssert) ParameterKeySet(parameterName string, expected string) {
	r.ValueSet(strings.ToLower(parameterName)+parametersKeySuffix, expected)
}

func (r *ResourceAssert) ParameterDefaultSet(parameterName string, expected string) {
	r.ValueSet(strings.ToLower(parameterName)+parametersDefaultSuffix, expected)
}

func (r *ResourceAssert) ParameterDescriptionSet(parameterName string, expected string) {
	r.ValueSet(strings.ToLower(parameterName)+parametersDescriptionSuffix, expected)
}

func (r *ResourceAssert) ParameterDescriptionPresent(parameterName string) {
	r.ValuePresent(strings.ToLower(parameterName) + parametersDescriptionSuffix)
}

// ToTerraformTestCheckFunc implements TestCheckFuncProvider to allow easier creation of new resource assertions.
// It goes through all the assertion accumulated earlier and gathers the results of the checks.
func (r *ResourceAssert) ToTerraformTestCheckFunc(t *testing.T, _ *helpers.TestClient) resource.TestCheckFunc {
	t.Helper()
	return func(s *terraform.State) error {
		result := slices.Clone(r.misuse)

		for i, a := range r.assertions {
			switch a.resourceAssertionType {
			case resourceAssertionTypeSetElem:
				if err := resource.TestCheckTypeSetElemAttr(r.name, a.fullPath, a.expectedValue)(s); err != nil {
					errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
					result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: failed with error: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
				}
			case resourceAssertionTypeSetElemNested:
				if err := resource.TestCheckTypeSetElemNestedAttrs(r.name, a.fullPath, a.nestedAttrs)(s); err != nil {
					errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
					result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: failed with error: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
				}
			case resourceAssertionTypeValueSet:
				if err := resource.TestCheckResourceAttr(r.name, a.fullPath, a.expectedValue)(s); err != nil {
					errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
					result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: failed with error: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
				}
			case resourceAssertionTypeValueSatisfies:
				if err := resource.TestCheckResourceAttrWith(r.name, a.fullPath, a.checkValue)(s); err != nil {
					errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
					result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: failed with error: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
				}
			case resourceAssertionTypeValueNotSet:
				if err := resource.TestCheckNoResourceAttr(r.name, a.fullPath)(s); err != nil {
					errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
					result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: failed with error: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
				}
			case resourceAssertionTypeValueEmpty:
				if resource.TestCheckNoResourceAttr(r.name, a.fullPath)(s) != nil {
					if err := resource.TestCheckResourceAttr(r.name, a.fullPath, "")(s); err != nil {
						errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
						result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: expected the value to be absent or empty: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
					}
				}
			case resourceAssertionTypeValuePresent:
				if err := resource.TestCheckResourceAttrSet(r.name, a.fullPath)(s); err != nil {
					errCut, _ := strings.CutPrefix(err.Error(), fmt.Sprintf("%s: ", r.name))
					result = append(result, fmt.Errorf("%s %s assertion [%d/%d]: failed with error: %s", r.name, a.fullPath, i+1, len(r.assertions), errCut))
				}
			}
		}

		return errors.Join(result...)
	}
}

// ToTerraformImportStateCheckFunc implements ImportStateCheckFuncProvider to allow easier creation of new resource assertions.
// It goes through all the assertion accumulated earlier and gathers the results of the checks.
func (r *ResourceAssert) ToTerraformImportStateCheckFunc(t *testing.T, _ *helpers.TestClient) resource.ImportStateCheckFunc {
	t.Helper()
	return func(s []*terraform.InstanceState) error {
		var result []error

		for i, a := range r.assertions {
			switch a.resourceAssertionType {
			case resourceAssertionTypeValueSet:
				if err := importchecks.TestCheckResourceAttrInstanceState(r.id, a.fullPath, a.expectedValue)(s); err != nil {
					result = append(result, fmt.Errorf("imported %s assertion (path: %s) [%d/%d]: failed with error: %w", r.id, a.fullPath, i+1, len(r.assertions), err))
				}
			case resourceAssertionTypeValueNotSet:
				if err := importchecks.TestCheckResourceAttrNotInInstanceState(r.id, a.fullPath)(s); err != nil {
					result = append(result, fmt.Errorf("imported %s assertion (path: %s) [%d/%d]: failed with error: %w", r.id, a.fullPath, i+1, len(r.assertions), err))
				}
			case resourceAssertionTypeValueEmpty:
				if importchecks.TestCheckResourceAttrNotInInstanceState(r.id, a.fullPath)(s) != nil {
					if err := importchecks.TestCheckResourceAttrInstanceState(r.id, a.fullPath, "")(s); err != nil {
						result = append(result, fmt.Errorf("imported %s assertion (path: %s) [%d/%d]: expected the value to be absent or empty: %w", r.id, a.fullPath, i+1, len(r.assertions), err))
					}
				}
			case resourceAssertionTypeValuePresent:
				if err := importchecks.TestCheckResourceAttrInstanceStateSet(r.id, a.fullPath)(s); err != nil {
					result = append(result, fmt.Errorf("imported %s assertion (path: %s) [%d/%d]: failed with error: %w", r.id, a.fullPath, i+1, len(r.assertions), err))
				}
			}
		}

		return errors.Join(result...)
	}
}
