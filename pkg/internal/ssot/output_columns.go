package ssot

import "fmt"

// OutputKind is the SHOW or the DESCRIBE output of an object.
type OutputKind string

const (
	ShowOutput     OutputKind = "show"
	DescribeOutput OutputKind = "describe"
)

// Column is one SHOW or DESCRIBE column as the generators read it.
type Column struct {
	// Attr is the column as the definition writes it: the pointer that the output spec holds.
	Attr *Attribute
	Kind OutputKind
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
