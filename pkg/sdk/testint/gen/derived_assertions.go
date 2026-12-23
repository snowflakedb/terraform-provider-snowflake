package gen

import (
	"fmt"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// column is an output column of the object: the name of its Has methods, and the attribute as the output reads it.
type column struct {
	GoName string
	Attr   ssot.Attribute
}

// columns are the columns of one output in Snowflake order, found by attribute name. A variant lists its own copies of
// the attributes of its object, so a pointer to an attribute does not find its column.
type columns []column

// get is the column of the attribute name.
func (cols columns) get(name string) (column, bool) {
	i := slices.IndexFunc(cols, func(c column) bool { return c.Attr.Name == name })
	if i < 0 {
		return column{}, false
	}
	return cols[i], true
}

// outputColumns are the columns of one output of the object, SHOW or DESCRIBE, which name the Has methods of its object
// assertion.
func outputColumns(obj ssot.Object, kind ssot.OutputKind) columns {
	return collections.Map(obj.OutputColumns(kind), func(c ssot.Column) column {
		return column{GoName: c.GoName(), Attr: *c.Attr}
	})
}

// hasNo reports whether the column has a HasNo method: it is optional in SHOW, a list, or an account object identifier,
// which SHOW reports as an empty identifier when nothing is set.
func (c column) hasNo() bool {
	accountObject := c.Attr.Type == ssot.AttrIdentifier && c.Attr.IdentifierType == "AccountObjectIdentifier"
	return c.Attr.OptionalInShow || c.Attr.Type == ssot.AttrList || c.Attr.Type == ssot.AttrSet || accountObject
}

// assertable reports whether the request value of an attribute can be passed to the Has method of the column as it is.
// A column that reads the value differently (as a string, another enum type, or a custom parser) is not.
func assertable(col column, attr ssot.Attribute) bool {
	read := col.Attr
	// A custom parser turns the SHOW string into the type of the plain field, which an identifier keeps as it is.
	customParsed := read.CustomParser != "" && attr.Type != ssot.AttrIdentifier
	if read.ShowString || read.SdkString || customParsed || attr.SdkString {
		return false
	}
	if attr.Type == ssot.AttrEnum {
		columnEnum := read.ColumnEnum()
		if columnEnum == nil || attr.Enum == nil || columnEnum.SdkTypeName() != attr.Enum.SdkTypeName() {
			return false
		}
	}
	switch attr.Type {
	case ssot.AttrInt, ssot.AttrBool, ssot.AttrString, ssot.AttrEnum, ssot.AttrIdentifier:
		return true
	case ssot.AttrList, ssot.AttrSet:
		return attr.Elem != nil && attr.Elem.Type == ssot.AttrEnum
	default:
		return false
	}
}

// step is one assertion of a case: the columns it covers, and where their assertions come from.
type step struct {
	obj ssot.Object
	// columns are the columns the step asserts.
	columns columns
	// sent are the request fields asserted with the value the request sends.
	sent []ssot.SdkRequestField
	// idType names the identifier columns the step asserts with the identifier of the object. Empty asserts none.
	idType string
	// expected is the SSOT expected value of a column the request does not send, nil when there is none.
	expected func(col column) *ssot.TestValueSpec
	// timesNotEmpty asserts the times Snowflake always fills in as not empty.
	timesNotEmpty bool
}

// coverage asserts each column of the step: with the value the request sends, the identifier of the object, or the SSOT
// expected value. The other columns are left to ext.
func (s step) coverage() Request {
	var out Request
	for _, col := range s.columns {
		if i := slices.IndexFunc(s.sent, func(f ssot.SdkRequestField) bool { return f.Attr.Name == col.Attr.Name }); i >= 0 {
			if a, ok := sentAssertion(col, s.sent[i]); ok {
				out.Assertions = append(out.Assertions, a)
			} else {
				out.Unresolved = append(out.Unresolved, col.GoName)
			}
			continue
		}
		if part, ok := identifierPart(s.idType, col.Attr.Name); ok {
			out.Identity = append(out.Identity, IdentityAssertion{Column: col.GoName, Part: part})
			continue
		}
		var spec *ssot.TestValueSpec
		if s.expected != nil {
			spec = s.expected(col)
		}
		if spec == nil && s.timesNotEmpty && col.Attr.Type == ssot.AttrTime && !col.Attr.OptionalInShow {
			spec = ssot.NotEmptyValue()
		}
		if a, ok := expectedAssertion(s.obj, col, spec); ok {
			out.Expected = append(out.Expected, a)
		} else {
			out.Unresolved = append(out.Unresolved, col.GoName)
		}
	}
	return out
}

// sentAssertion asserts the column with the value the request sends, when it can be passed to the Has method as it is.
func sentAssertion(col column, field ssot.SdkRequestField) (Assertion, bool) {
	if !assertable(col, *field.Attr) {
		return Assertion{}, false
	}
	a := Assertion{Column: col.GoName, Field: field.Name, Shape: AssertValue}
	switch {
	case field.Slice:
		a.Shape, a.ItemType = AssertEnumList, field.ItemType
	case field.Pointer():
		a.Shape = AssertPointer
	}
	return a, true
}

// identifierPart is the method of the identifier that a column reports, such as Name for the name column.
func identifierPart(idType, attrName string) (string, bool) {
	switch {
	case idType == "":
		return "", false
	case attrName == "name":
		return "Name", true
	case attrName == "database_name" && (idType == "DatabaseObjectIdentifier" || idType == "SchemaObjectIdentifier"):
		return "DatabaseName", true
	case attrName == "schema_name" && idType == "SchemaObjectIdentifier":
		return "SchemaName", true
	}
	return "", false
}

// expectedAssertion asserts a column with its SSOT expected value. It is false without one, or for a value the generator
// cannot write yet: a list, a set, or an identifier.
func expectedAssertion(obj ssot.Object, col column, spec *ssot.TestValueSpec) (ExpectedAssertion, bool) {
	switch {
	case spec == nil:
		return ExpectedAssertion{}, false
	case spec.None && col.hasNo():
		return ExpectedAssertion{Column: col.GoName}, true
	case spec.None:
		// A plain string, such as the comment of a warehouse, reports no value as an empty string.
		if col.Attr.Type != ssot.AttrString || col.Attr.CustomParser != "" {
			panic(fmt.Sprintf("object %q: attribute %q implies no value, but its column has no HasNo method and is not a plain string", obj.Name, col.Attr.Name))
		}
		empty := Value{Literal: col.Attr.SdkLiteral("")}
		return ExpectedAssertion{Column: col.GoName, Value: &empty}, true
	case spec.NotEmpty:
		return ExpectedAssertion{Column: col.GoName, NotEmpty: true}, true
	}
	if col.Attr.Type == ssot.AttrList || col.Attr.Type == ssot.AttrSet || col.Attr.Type == ssot.AttrIdentifier {
		return ExpectedAssertion{}, false
	}
	values := make([]Value, 0, len(spec.Items))
	for _, item := range spec.Items {
		values = append(values, Value{Literal: col.Attr.SdkLiteral(item)})
	}
	if spec.OneOf {
		return ExpectedAssertion{Column: col.GoName, OneOf: values}, true
	}
	return ExpectedAssertion{Column: col.GoName, Value: &values[0]}, true
}

// expectedAfterCreate is the expected value of a column after a create that does not send it. The attribute of the
// object with the name of the column decides first, so a variant owns the expected values of the columns it shares with
// its base; the column decides otherwise.
func expectedAfterCreate(obj ssot.Object) func(col column) *ssot.TestValueSpec {
	return func(col column) *ssot.TestValueSpec {
		if i := slices.IndexFunc(obj.Attributes, func(a ssot.Attribute) bool { return a.Name == col.Attr.Name }); i >= 0 {
			if expected := expectedWhenNotSet(obj.Attributes[i]); expected != nil {
				return expected
			}
		}
		return expectedWhenNotSet(col.Attr)
	}
}

// expectedWhenNotSet is the FixedValue of an attribute without a Default, such as the type of a variant, or its
// ExpectedWhenNotSet.
func expectedWhenNotSet(attr ssot.Attribute) *ssot.TestValueSpec {
	if attr.Default == nil && attr.FixedValue != "" {
		return ssot.DefaultValue(attr.FixedValue)
	}
	return attr.ExpectedWhenNotSet()
}

// fieldColumns are the columns of the fields, in field order. A field with no column has nothing to assert.
func fieldColumns(cols columns, fields []ssot.SdkRequestField) columns {
	var out columns
	for _, field := range fields {
		if col, ok := cols.get(field.Attr.Name); ok {
			out = append(out, col)
		}
	}
	return out
}
