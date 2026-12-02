package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func Test_emitsObjectAssert(t *testing.T) {
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	base := ssot.Object{
		Name:       "Widget",
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&comment}},
		Describe:   ssot.OutputSpec{Columns: []*ssot.Attribute{&comment}},
		Generators: []ssot.GeneratorOption{ssot.WithObjectAssert(ssot.ObjectAssertShow())},
	}
	variant := func(fromBase bool) ssot.Object {
		return ssot.Object{
			Name:       "WidgetGlue",
			Variant:    &ssot.ObjectVariant{Of: &base, ObjectAssertShowRowFromBase: fromBase},
			Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&comment}},
			Generators: []ssot.GeneratorOption{ssot.WithObjectAssert(ssot.ObjectAssertShow())},
		}
	}

	require.True(t, emitsObjectAssert(base, ssot.ShowOutput))
	require.False(t, emitsObjectAssert(base, ssot.DescribeOutput), "the DESCRIBE option is off")
	require.True(t, emitsObjectAssert(variant(false), ssot.ShowOutput))
	require.False(t, emitsObjectAssert(variant(true), ssot.ShowOutput), "a variant reusing the base assertion is not generated")
	require.False(t, emitsObjectAssert(ssot.Object{Name: "Empty", Generators: base.Generators}, ssot.ShowOutput), "no SHOW columns")
}
