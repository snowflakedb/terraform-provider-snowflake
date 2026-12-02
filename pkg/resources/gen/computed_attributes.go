package gen

import (
	"fmt"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// showComputedAttributes returns the computed attributes that are SHOW columns, in ComputedAttributes order.
// Membership matches Name, like ConfigFieldSets: the SHOW column and the computed attribute are the same attribute reused.
// One that is not a SHOW column (for example a DESCRIBE-only field) stays hand-written in the schema ext.
func showComputedAttributes(obj ssot.Object) (attrs []ssot.Attribute, columns []ssot.Column) {
	for _, attr := range obj.ComputedAttributes {
		col, ok := findColumn(obj.OutputColumns(ssot.ShowOutput), attr.Name)
		if !ok {
			continue
		}
		attrs = append(attrs, attr)
		columns = append(columns, col)
	}
	return attrs, columns
}

// computedResourceAttribute is the schema chrome of a computed-only attribute: a read-only field with its type and
// description. It is never Required, Optional, ForceNew, or part of CREATE and ALTER.
func computedResourceAttribute(objectName string, attr ssot.Attribute) ResourceAttribute {
	if attr.Description == "" {
		panic(fmt.Sprintf("object %q: computed attribute %q needs a Description", objectName, attr.Name))
	}
	if attr.Type == ssot.AttrList || attr.Type == ssot.AttrSet || attr.Type == ssot.AttrObject || len(attr.Children) > 0 || attr.Elem != nil {
		panic(fmt.Sprintf("object %q: computed attribute %q must be a scalar", objectName, attr.Name))
	}
	return ResourceAttribute{
		Name:            attr.Name,
		TfType:          tfTypeFor(attr.Classify()),
		Classified:      attr.Classify(),
		Computed:        true,
		DescriptionExpr: strconv.Quote(attr.Description),
	}
}

// computedFieldSets is the SHOW values copied into the computed attributes. Names follow ComputedAttributes order.
func computedFieldSets(obj ssot.Object, columns []ssot.Column) []ConfigFieldSet {
	return collections.Map(columns, func(col ssot.Column) ConfigFieldSet {
		return ConfigFieldSet{Name: col.Attr.Name, Expr: configFieldCode(obj, col)}
	})
}
