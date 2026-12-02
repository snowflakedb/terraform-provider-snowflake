package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Object_ShowOutputKeys_columnsAreMembershipAndOrder(t *testing.T) {
	minNodes := Attribute{Name: "min_nodes"}
	comment := Attribute{Name: "comment"}
	state := Attribute{Name: "state", Readonly: true}
	obj := Object{
		Attributes: []Attribute{minNodes, {Name: "initially_suspended"}, comment},
		Show: OutputSpec{
			Columns: []*Attribute{&state, &minNodes, &comment},
		},
	}
	require.Equal(t, []string{"state", "min_nodes", "comment"}, obj.ShowOutputKeys())
}

func Test_Object_DescribeOutputKeys_usesDescribeColumns(t *testing.T) {
	minNodes := Attribute{Name: "min_nodes"}
	state := Attribute{Name: "state", Readonly: true}
	errorCode := Attribute{Name: "error_code", Readonly: true}
	obj := Object{
		Attributes: []Attribute{minNodes},
		Show: OutputSpec{
			Columns: []*Attribute{&minNodes, &state},
		},
		Describe: OutputSpec{
			Columns: []*Attribute{&minNodes, &state, &errorCode},
		},
	}
	require.Equal(t, []string{"min_nodes", "state"}, obj.ShowOutputKeys())
	require.Equal(t, []string{"min_nodes", "state", "error_code"}, obj.DescribeOutputKeys())
}

func Test_Object_PairedShowColumns_unionOfShowVariants(t *testing.T) {
	name := Attribute{Name: "name", Readonly: true}
	running := Attribute{Name: "running", Readonly: true}
	adaptiveName := Attribute{Name: "name"}
	monitor := Attribute{Name: "monitor"}
	tables := Attribute{Name: "tables", Readonly: true}
	adaptive := Object{Name: "WidgetAdaptive", Show: OutputSpec{Columns: []*Attribute{&adaptiveName, &monitor}}}
	interactive := Object{Name: "WidgetInteractive", Show: OutputSpec{Columns: []*Attribute{&running, &tables, &monitor}}}
	base := Object{
		Name:        "Widget",
		Show:        OutputSpec{Columns: []*Attribute{&name, nil, &running}},
		BaseVariant: &BaseVariant{ShowVariants: []*Object{&adaptive, nil, &interactive}},
	}

	require.Equal(t, []*Attribute{&name, nil, &running, &monitor, &tables}, base.PairedShowColumns())

	t.Run("without ShowVariants the paired SHOW is Show.Columns", func(t *testing.T) {
		plain := base
		plain.BaseVariant = &BaseVariant{NotResource: true}
		require.Nil(t, plain.ShowGenericColumns())
		require.Equal(t, base.Show.Columns, plain.PairedShowColumns())
	})
}
