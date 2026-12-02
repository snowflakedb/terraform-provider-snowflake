package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func Test_emitsShowOutputAssert(t *testing.T) {
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	obj := ssot.Object{
		Name:       "Widget",
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&comment}},
		Describe:   ssot.OutputSpec{Columns: []*ssot.Attribute{&comment}},
		Generators: []ssot.GeneratorOption{ssot.WithShowOutputAssert(ssot.ShowOutputShow())},
	}

	require.True(t, emitsShowOutputAssert(obj, ssot.ShowOutput))
	require.False(t, emitsShowOutputAssert(obj, ssot.DescribeOutput), "the DESCRIBE option is off")
	require.False(t, emitsShowOutputAssert(ssot.Object{Name: "Empty", Generators: obj.Generators}, ssot.ShowOutput), "no SHOW columns")
	require.False(t, emitsShowOutputAssert(ssot.Object{Name: "Off", Show: obj.Show}, ssot.ShowOutput), "the generator is off")
}
