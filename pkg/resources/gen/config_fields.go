package gen

import (
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ConfigFieldSet is one d.Set inside the generated SetConfigFields function.
// A list uses setListKeepingNull instead, so an unset list stays null in state.
type ConfigFieldSet struct {
	Name string
	Expr string
	List bool
}

// ConfigFieldSets is the SHOW values copied into state.
// A field is included when it is a resource attribute in ShowColumns, not in the
// set-state list, not CreateOnly, and not a nested block. Names follow Attributes order.
func (m ResourceModel) ConfigFieldSets() []ConfigFieldSet {
	excluded := map[string]struct{}{}
	for _, name := range m.SetStateToValueFromConfigFields() {
		excluded[name] = struct{}{}
	}
	sets := make([]ConfigFieldSet, 0)
	for _, attr := range m.Attributes {
		col, ok := findColumn(m.ShowColumns, attr.Name)
		if !ok || col.Attr.CreateOnly || len(attr.Children) > 0 || len(col.Attr.Children) > 0 || strings.Contains(attr.DiffSuppressExpr, "IgnoreAfterCreation") {
			continue
		}
		if _, skip := excluded[attr.Name]; skip {
			continue
		}
		sets = append(sets, ConfigFieldSet{Name: attr.Name, Expr: configFieldCode(ssot.Object{Name: m.Name, IdType: m.IdType}, col), List: attr.TfType == SchemaTypeList})
	}
	if len(sets) == 0 {
		return nil
	}
	return sets
}

func configFieldCode(obj ssot.Object, col ssot.Column) string {
	field := "obj." + col.GoName()
	if col.Attr.OptionalInShow {
		return field
	}
	return valueConversionFromClassified(ssot.ClassifyAttribute(obj, *col.Attr)).StateExpression(field)
}
