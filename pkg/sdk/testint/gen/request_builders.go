package gen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// sentFields are the request fields that a generated request sends: the ones the SSOT does not skip.
func sentFields(skips *skips, fields []ssot.SdkRequestField) []ssot.SdkRequestField {
	return slices.DeleteFunc(slices.Clone(fields), func(f ssot.SdkRequestField) bool { return skips.skip(f.Attr) })
}

// rejectConflicts panics when a generated request of the statement, such as SET, would send attributes the object
// declares as conflicting.
func rejectConflicts(obj ssot.Object, statement string, fields []ssot.SdkRequestField) {
	for _, validation := range obj.Validations {
		if validation.Kind != ssot.ValidationConflicting {
			continue
		}
		var sent []string
		for _, field := range fields {
			if validation.Names(field.Attr.Name) {
				sent = append(sent, field.Name)
			}
		}
		if len(sent) > 1 {
			panic(fmt.Sprintf("object %q: the generated %s request would send conflicting attributes %s; leave one out with IntegrationTestsSkipField and cover it with an additional case",
				obj.Name, statement, strings.Join(sent, ", ")))
		}
	}
}

// createFields splits the CREATE request fields into the required ones, which the SDK constructor takes, and the optional
// ones the complete create sends. A required field cannot be skipped.
func createFields(obj ssot.Object, skips *skips) (required, optional []ssot.SdkRequestField) {
	for _, field := range ssot.SdkRequestFields(obj.Create.Clauses, ssot.ClauseCreate) {
		switch skipped := skips.skip(field.Attr); {
		case field.Required && skipped:
			panic(fmt.Sprintf("object %q: the required CREATE field %s cannot be skipped", obj.Name, field.Name))
		case field.Required:
			required = append(required, field)
		case !skipped:
			optional = append(optional, field)
		}
	}
	return required, optional
}

// createArguments are the required CREATE fields with their test values, the arguments of the SDK constructor. The
// operations build the basic request without a case, so a value cannot be a fixture.
func createArguments(obj ssot.Object, required []ssot.SdkRequestField) []Field {
	arguments := requestFields(obj, required)
	for _, argument := range arguments {
		if argument.Value.Fixture != nil {
			panic(fmt.Sprintf("object %q: the required CREATE field %s is an existing object, which the integration tests generator does not support yet", obj.Name, argument.Name))
		}
	}
	return arguments
}

// createRequests builds the basic create, whose request is the SDK constructor with the identifier, and the complete
// create: the basic request plus every optional field. Both assert every SHOW column.
func createRequests(obj ssot.Object, cols columns, required, optional []ssot.SdkRequestField) (Request, Request) {
	all := append(slices.Clone(required), optional...)
	rejectConflicts(obj, "CREATE", all)
	basic := createStep(obj, cols, required).coverage()
	complete := createStep(obj, cols, all).coverage()
	parameters := parameterFields(obj, obj.Create.Clauses, ssot.ClauseCreate)
	complete.Fields = requestFields(obj, append(slices.Clone(optional), parameters...))
	complete.Parameters = parameterAssertions(obj, parameters)
	return basic, complete
}

// createStep asserts every column of an output, SHOW or DESCRIBE, after a create that sends the fields: a column it does
// not send has its expected value, such as the Default.
func createStep(obj ssot.Object, cols columns, sent []ssot.SdkRequestField) step {
	return step{
		obj:           obj,
		columns:       cols,
		sent:          sent,
		idType:        obj.IdType,
		expected:      expectedAfterCreate(obj),
		timesNotEmpty: true,
	}
}

// alterModel builds SET and UNSET of the main alter group. Named groups are not supported yet. SET has to change the
// required CREATE fields it sends.
func alterModel(obj ssot.Object, skips *skips, cols columns, required []ssot.SdkRequestField) *Alter {
	setGroups, unsetGroups := obj.AlterSetGroups(), obj.AlterUnsetGroups()
	if len(setGroups) == 0 && len(unsetGroups) == 0 {
		return nil
	}
	if len(setGroups) == 0 || len(unsetGroups) == 0 {
		panic(fmt.Sprintf("object %q: integration tests need both SET and UNSET in the main alter group", obj.Name))
	}
	for _, group := range append(append([]ssot.AlterGroupSpec{}, setGroups...), unsetGroups...) {
		if group.Name != ssot.MainAlterGroup {
			panic(fmt.Sprintf("object %q: alter group %q is not supported by the integration tests generator yet", obj.Name, group.Name))
		}
	}

	setFields := sentFields(skips, ssot.SdkRequestFields(obj.SetAttributes(), ssot.ClauseSet))
	rejectConflicts(obj, "SET", setFields)
	setParameters := parameterFields(obj, obj.SetAttributes(), ssot.ClauseSet)
	set := step{obj: obj, columns: fieldColumns(cols, setFields), sent: setFields}.coverage()
	set.Fields = requestFields(obj, append(slices.Clone(setFields), setParameters...))
	set.Parameters = parameterAssertions(obj, setParameters)
	a := &Alter{
		SetRequest:   obj.SdkSetRequestName(),
		UnsetRequest: obj.SdkUnsetRequestName(),
		Set:          set,
	}
	for _, field := range setFields {
		if !field.Slice && slices.ContainsFunc(required, func(f ssot.SdkRequestField) bool { return f.Name == field.Name }) {
			a.ChangedFields = append(a.ChangedFields, field.Name)
		}
	}
	unsetFields, invalidUnsets := splitInvalidUnsets(sentFields(skips, ssot.SdkRequestFields(obj.UnsetAttributes(), ssot.ClauseUnset)))
	for _, field := range unsetFields {
		a.UnsetFields = append(a.UnsetFields, field.Name)
	}
	for _, field := range invalidUnsets {
		a.InvalidUnsets = append(a.InvalidUnsets, invalidUnsetModel(obj, cols, field))
	}
	a.AfterUnset = step{
		obj:      obj,
		columns:  fieldColumns(cols, unsetFields),
		expected: expectedAfterUnset(unsetFields),
	}.coverage()
	for _, parameter := range parameterFields(obj, obj.UnsetAttributes(), ssot.ClauseUnset) {
		a.UnsetFields = append(a.UnsetFields, parameter.Name)
		a.UnsetParameters = append(a.UnsetParameters, parameterConstant(obj, parameter))
	}
	return a
}

// splitInvalidUnsets splits the UNSET fields into the ones the alter case sends and the ones with an unset fallback, which
// have their own alter invalid unset case.
func splitInvalidUnsets(fields []ssot.SdkRequestField) (unset, invalid []ssot.SdkRequestField) {
	for _, field := range fields {
		if field.Attr.HasUnsetFallback() {
			invalid = append(invalid, field)
		} else {
			unset = append(unset, field)
		}
	}
	return unset, invalid
}

// invalidUnsetModel is the alter invalid unset case of a field with an unset fallback: its column after the basic create,
// with the Default, and after UNSET of the field, with no expected value. UNSET leaves another value than the Default, so
// ext asserts it.
func invalidUnsetModel(obj ssot.Object, cols columns, field ssot.SdkRequestField) InvalidUnset {
	fieldCols := fieldColumns(cols, []ssot.SdkRequestField{field})
	invalid := InvalidUnset{
		Case:   string(ssot.CaseAlterInvalidUnset.ForAttribute(field.Attr)),
		Field:  field.Name,
		Create: step{obj: obj, columns: fieldCols, expected: expectedAfterCreate(obj)}.coverage(),
		Unset:  step{obj: obj, columns: fieldCols, expected: expectedAfterUnset([]ssot.SdkRequestField{field})}.coverage(),
	}
	if len(invalid.Create.Expected) == 0 {
		panic(fmt.Sprintf("object %q: attribute %q has an unset fallback, so its alter invalid unset case asserts its SHOW column with the Default after CREATE, which the generator cannot", obj.Name, field.Attr.Name))
	}
	return invalid
}

// expectedAfterUnset is the expected value of the field UNSET sends for a column, see ssot.Attribute.ExpectedAfterUnset.
func expectedAfterUnset(fields []ssot.SdkRequestField) func(col column) *ssot.TestValueSpec {
	return func(col column) *ssot.TestValueSpec {
		i := slices.IndexFunc(fields, func(f ssot.SdkRequestField) bool { return f.Attr.Name == col.Attr.Name })
		if i < 0 {
			return nil
		}
		return fields[i].Attr.ExpectedAfterUnset()
	}
}

// requestFields pairs each request field with its test value.
func requestFields(obj ssot.Object, fields []ssot.SdkRequestField) []Field {
	out := make([]Field, 0, len(fields))
	for _, field := range fields {
		out = append(out, Field{Name: field.Name, Value: valueFor(obj, field)})
	}
	return out
}
