package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_OutputColumns(t *testing.T) {
	size := &Attribute{Name: "size", Type: AttrString}
	kind := &Attribute{Name: "warehouse_type", ShowName: "type", Type: AttrString}
	nullable := &Attribute{Name: "nullable", ShowName: "null?", OutputSchemaKey: "is_nullable", Type: AttrString}
	obj := Object{
		Name:     "Widget",
		Show:     OutputSpec{Columns: []*Attribute{size, nil, kind}},
		Describe: OutputSpec{Columns: []*Attribute{nullable}},
	}

	show := obj.OutputColumns(ShowOutput)
	require.Equal(t, []Column{{Attr: size, Kind: ShowOutput}, {Attr: kind, Kind: ShowOutput}}, show)
	require.Equal(t, "Type", show[1].GoName())
	require.Equal(t, "type", show[1].OutputKey())

	describe := obj.OutputColumns(DescribeOutput)
	require.Equal(t, "is_nullable", describe[0].OutputKey())

	require.Equal(t, AttrString, describe[0].View().Type)
	require.Equal(t, "Type", show[1].Field(obj).Name)
	require.Equal(t, "is_nullable", describe[0].Field(obj).SchemaName)
}

func Test_Column_View(t *testing.T) {
	size := &Attribute{Name: "size", Type: AttrInt, ShowString: true}
	require.Equal(t, AttrString, Column{Attr: size, Kind: ShowOutput}.View().Type)
	require.Equal(t, AttrInt, Column{Attr: size, Kind: DescribeOutput}.View().Type)
}

func Test_OutputStruct(t *testing.T) {
	obj := Object{Name: "Widget"}
	require.Equal(t, "sdk.Widget", obj.OutputStruct(ShowOutput))
	require.Equal(t, "sdk.WidgetDetails", obj.OutputStruct(DescribeOutput))
}

func Test_ColumnFieldNames(t *testing.T) {
	kind := &Attribute{Name: "warehouse_type", ShowName: "type"}
	nullable := &Attribute{Name: "nullable"}
	spaced := &Attribute{Name: "null_input_behavior", ShowName: "null handling"}
	require.Equal(t, []string{"Type", "Nullable", "NullHandling"}, ColumnFieldNames([]*Attribute{kind, nullable, spaced}))
	require.Nil(t, ColumnFieldNames(nil))
}
