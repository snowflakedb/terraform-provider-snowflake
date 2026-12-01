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
}
