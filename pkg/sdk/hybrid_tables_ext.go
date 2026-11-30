package sdk

import (
	"context"
	"regexp"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
)

func (r hybridTableDetailsRow) additionalConvert(result *HybridTableDetails) error {
	dataTypeRaw, collation := r.splitTypeAndCollation()
	result.Type = parseDataTypeOrNil(dataTypeRaw)
	result.DataTypeRaw = dataTypeRaw
	result.Collation = collation
	return nil
}

// ShowParameters returns the parameters visible at the TABLE level for the given hybrid table.
// Mirrors pkg/sdk/functions_ext.go:155 (ParametersIn.Function) with ParametersIn.Table.
func (v *hybridTables) ShowParameters(ctx context.Context, id SchemaObjectIdentifier) ([]*Parameter, error) {
	return v.client.Parameters.ShowParameters(ctx, &ShowParametersOptions{
		In: &ParametersIn{
			Table: id,
		},
	})
}

// splitTypeAndCollation extracts the COLLATE 'X' suffix that DESCRIBE TABLE returns for
// collated columns (e.g. "VARCHAR(200) COLLATE 'en-ci'") and returns the bare type and
// the collation as separate values. Mirrors pkg/sdk/tables.go:736 — the same shape exists
// for classic tables but the generator cannot derive a Collation field from the raw Type
// column, so this lives in the _ext.go file and is invoked manually from convert().
func (r hybridTableDetailsRow) splitTypeAndCollation() (string, *string) {
	collateRegexp := regexp.MustCompile(`COLLATE +'([a-zA-Z0-9_-]*)'`)
	matches := collateRegexp.FindStringSubmatch(r.Type)
	if len(matches) == 2 {
		collation := matches[1]
		type_ := strings.TrimSpace(collateRegexp.ReplaceAllString(r.Type, ""))
		return type_, &collation
	}
	return r.Type, nil
}

// HybridTableConstraint is the merged, ordered view of one table constraint.
type HybridTableConstraint struct {
	Name    string
	Kind    ColumnConstraintType
	Columns []string // ordered by key_sequence
	Rely    bool
	Comment *string

	// FK-only; zero-value for PK/UNIQUE.
	ReferencedTable   SchemaObjectIdentifier
	ReferencedColumns []string // ordered by key_sequence
	DeleteRule        ForeignKeyAction
	UpdateRule        ForeignKeyAction
}

// ShowPrimaryKeys runs SHOW PRIMARY KEYS through Tables, because it works the same on any table.
func (v *hybridTables) ShowPrimaryKeys(ctx context.Context, request *ShowPrimaryKeysTableRequest) ([]TablePrimaryKey, error) {
	return v.client.Tables.ShowPrimaryKeys(ctx, request)
}

// ShowUniqueKeys runs SHOW UNIQUE KEYS through Tables, because it works the same on any table.
func (v *hybridTables) ShowUniqueKeys(ctx context.Context, request *ShowUniqueKeysTableRequest) ([]TableUniqueKey, error) {
	return v.client.Tables.ShowUniqueKeys(ctx, request)
}

// ShowImportedKeys runs SHOW IMPORTED KEYS through Tables, because it works the same on any table.
func (v *hybridTables) ShowImportedKeys(ctx context.Context, request *ShowImportedKeysTableRequest) ([]TableImportedKey, error) {
	return v.client.Tables.ShowImportedKeys(ctx, request)
}

// GetConstraints reads the keys through Tables.GetConstraints, because SHOW ... KEYS IN TABLE works on any table.
func (v *hybridTables) GetConstraints(ctx context.Context, id SchemaObjectIdentifier) ([]HybridTableConstraint, error) {
	constraints, err := v.client.Tables.GetConstraints(ctx, id)
	if err != nil {
		return nil, err
	}
	return collections.Map(constraints, func(c TableConstraint) HybridTableConstraint { return HybridTableConstraint(c) }), nil
}
