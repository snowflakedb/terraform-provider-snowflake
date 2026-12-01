package ssot

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// OutputKind is the SHOW or the DESCRIBE output of an object.
type OutputKind string

const (
	ShowOutput     OutputKind = "show"
	DescribeOutput OutputKind = "describe"
)

// OutputKinds are the outputs in generation order: SHOW, then DESCRIBE.
var OutputKinds = []OutputKind{ShowOutput, DescribeOutput}

// Column is one SHOW or DESCRIBE column as the generators read it.
type Column struct {
	// Attr is the column as the definition writes it: the pointer that the output spec holds.
	Attr *Attribute
	Kind OutputKind
}

// View is the column as its output reads it: ForShow for SHOW, ForDescribe for DESCRIBE.
func (c Column) View() Attribute {
	if c.Kind == DescribeOutput {
		return c.Attr.ForDescribe()
	}
	return c.Attr.ForShow()
}

// Field is the field that genhelpers.ExtractStructDetails would report for the column of the SDK struct. obj names the
// struct of an object column.
func (c Column) Field(obj Object) genhelpers.Field {
	return ColumnField(obj, c.View())
}

// GoName is the Go field of the column in the SDK struct.
func (c Column) GoName() string {
	return ColumnFieldName(*c.Attr)
}

// OutputKey is the key of the column in show_output or describe_output.
func (c Column) OutputKey() string {
	return c.Attr.EffectiveOutputSchemaKey()
}

// OutputColumns are the columns of the SHOW or DESCRIBE output of the object, in Snowflake order. SHOW is the paired SHOW,
// see Object.PairedShowColumns. DESCRIBE is Describe.Columns.
func (obj Object) OutputColumns(kind OutputKind) []Column {
	var attrs []*Attribute
	switch kind {
	case ShowOutput:
		attrs = obj.PairedShowColumns()
	case DescribeOutput:
		attrs = obj.Describe.Columns
	default:
		panic(fmt.Sprintf("object %q: unknown output kind %q", obj.Name, kind))
	}
	columns := make([]Column, 0, len(attrs))
	for _, attr := range attrs {
		if attr != nil {
			columns = append(columns, Column{Attr: attr, Kind: kind})
		}
	}
	return columns
}

// OutputStruct is the SDK struct an output reads into: sdk.<Name> for SHOW, sdk.<Name>Details for DESCRIBE.
func (obj Object) OutputStruct(kind OutputKind) string {
	if kind == DescribeOutput {
		return "sdk." + obj.Name + "Details"
	}
	return "sdk." + obj.Name
}

// ColumnFieldNames are the Go fields of the columns, for a generator option that lists columns. Empty is nil.
func ColumnFieldNames(columns []*Attribute) []string {
	if len(columns) == 0 {
		return nil
	}
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = ColumnFieldName(*column)
	}
	return names
}
