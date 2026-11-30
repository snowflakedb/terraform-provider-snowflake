package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// additionalSchema contributes the foreign key only scalars of ShowTableConstraintSchema, a single constraint merged
// by Tables.GetConstraints from SHOW PRIMARY KEYS, SHOW UNIQUE KEYS, and SHOW IMPORTED KEYS.
func (tableConstraintToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"referenced_table": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"delete_rule": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"update_rule": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}
}

// additionalToSchema leaves referenced_table, delete_rule, and update_rule unset for primary and unique keys.
func (tableConstraintToSchemaMapper) additionalToSchema(src *sdk.TableConstraint, dst map[string]any) {
	if src.Kind == sdk.ColumnConstraintTypeForeignKey {
		dst["referenced_table"] = src.ReferencedTable.FullyQualifiedName()
		dst["delete_rule"] = src.DeleteRule
		dst["update_rule"] = src.UpdateRule
	}
}
