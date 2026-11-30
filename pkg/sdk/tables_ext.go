package sdk

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

func (v *tables) ShowParameters(ctx context.Context, id SchemaObjectIdentifier) ([]*Parameter, error) {
	return v.client.Parameters.ShowParameters(ctx, &ShowParametersOptions{
		In: &ParametersIn{
			Table: id,
		},
	})
}

func (r *CreateTableRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

// SequenceName is a SET DEFAULT value that renders as <name>.NEXTVAL.
// OptionalEnumLegacy does not emit the type, so it lives here next to String().
type SequenceName string

func (sn SequenceName) String() string {
	return fmt.Sprintf("%s.NEXTVAL", string(sn))
}

// GetClusterByKeys converts the SHOW TABLES result for ClusterBy and converts it to list of keys.
func (v *Table) GetClusterByKeys() []string {
	if v.ClusterBy == "" {
		return nil
	}

	statementWithoutLinear := strings.TrimSuffix(strings.Replace(v.ClusterBy, "LINEAR(", "", 1), ")")
	return collections.Map(splitOuter(statementWithoutLinear, '(', ')', true), strings.TrimSpace)
}

func (opts *CreateTableOptions) additionalValidations() error {
	var errs []error
	if len(opts.ColumnsAndConstraints.Columns) == 0 {
		errs = append(errs, errNotSet("CreateTableOptions", "Columns"))
	}
	if opts.RowAccessPolicy != nil {
		if !ValidObjectIdentifier(opts.RowAccessPolicy.Name) {
			errs = append(errs, errInvalidIdentifier("CreateTableOptions.RowAccessPolicy", "Name"))
		}
	}
	return JoinErrors(errs...)
}

// The ADD branch of ALTER TABLE ... ADD COLUMN for external tables is the only ExternalTableAction branch, so it is required.
// ChildrenRule needs two alternatives, so the SSOT definition cannot express this.
func (opts *AlterTableOptions) additionalValidations() error {
	if valueSet(opts.ExternalTableAction) && !valueSet(opts.ExternalTableAction.Add) {
		return errNotSet("AlterTableOptions.ExternalTableAction", "Add")
	}
	return nil
}

func (opts *ShowTableOptions) additionalValidations() error {
	if valueSet(opts.Like) && !valueSet(opts.Like.Pattern) {
		return ErrPatternRequiredForLikeKeyword
	}
	return nil
}

// additionalConvert splits COLLATE off the DESCRIBE TABLE type column.
// Type stays nil when the type cannot be parsed; TypeRaw always holds the type without COLLATE.
func (r tableColumnDetailsRow) additionalConvert(result *TableColumnDetails) error {
	typeRaw, collation := r.splitTypeAndCollation()
	result.TypeRaw = typeRaw
	result.Collation = collation
	if dataType, err := datatypes.ParseDataType(typeRaw); err == nil {
		result.Type = dataType
	}
	return nil
}

func (r tableColumnDetailsRow) splitTypeAndCollation() (string, *string) {
	collateRegexp := regexp.MustCompile(`COLLATE +'([a-zA-Z0-9_-]*)'`)
	matches := collateRegexp.FindStringSubmatch(r.Type)

	if len(matches) == 2 {
		collation := matches[1]
		return strings.TrimSpace(collateRegexp.ReplaceAllString(r.Type, "")), &collation
	}
	return r.Type, nil
}

// TableColumnIdentityDetails is an IDENTITY column default as DESCRIBE TABLE returns it, for example
// IDENTITY START 1 INCREMENT 1 ORDER. Order is nil when the value has no ORDER or NOORDER keyword.
type TableColumnIdentityDetails struct {
	Start     int
	Increment int
	Order     *bool
}

// ParseColumnIdentity parses an IDENTITY column default. It returns false for any other default.
func ParseColumnIdentity(raw string) (*TableColumnIdentityDetails, bool) {
	fields := strings.Fields(strings.ToUpper(raw))
	if len(fields) < 5 || fields[0] != "IDENTITY" || fields[1] != "START" || fields[3] != "INCREMENT" {
		return nil, false
	}
	start, err := strconv.Atoi(fields[2])
	if err != nil {
		return nil, false
	}
	increment, err := strconv.Atoi(fields[4])
	if err != nil {
		return nil, false
	}
	identity := &TableColumnIdentityDetails{Start: start, Increment: increment}
	switch {
	case len(fields) == 5:
	case len(fields) == 6 && fields[5] == "ORDER":
		identity.Order = Bool(true)
	case len(fields) == 6 && fields[5] == "NOORDER":
		identity.Order = Bool(false)
	default:
		return nil, false
	}
	return identity, true
}

// TypeString returns the SQL of the parsed type, falling back to the raw DESCRIBE value when parsing failed.
func (d TableColumnDetails) TypeString() string {
	if d.Type != nil {
		return d.Type.ToSql()
	}
	return d.TypeRaw
}

// TableConstraint is one primary, unique, or foreign key of a table, merged from its SHOW ... KEYS rows.
type TableConstraint struct {
	Name    string
	Kind    ColumnConstraintType
	Columns []string // ordered by key_sequence
	Rely    bool
	Comment *string

	// Foreign key only; zero-value for primary and unique keys.
	ReferencedTable   SchemaObjectIdentifier
	ReferencedColumns []string // ordered by key_sequence
	DeleteRule        ForeignKeyAction
	UpdateRule        ForeignKeyAction
}

// GetConstraints merges SHOW PRIMARY KEYS, SHOW UNIQUE KEYS, and SHOW IMPORTED KEYS into one entry per constraint,
// ordered by kind, then by column names.
func (v *tables) GetConstraints(ctx context.Context, id SchemaObjectIdentifier) ([]TableConstraint, error) {
	pkRows, err := v.ShowPrimaryKeys(ctx, NewShowPrimaryKeysTableRequest(id))
	if err != nil {
		return nil, fmt.Errorf("showing primary keys for %s: %w", id.FullyQualifiedName(), err)
	}
	ukRows, err := v.ShowUniqueKeys(ctx, NewShowUniqueKeysTableRequest(id))
	if err != nil {
		return nil, fmt.Errorf("showing unique keys for %s: %w", id.FullyQualifiedName(), err)
	}
	fkRows, err := v.ShowImportedKeys(ctx, NewShowImportedKeysTableRequest(id))
	if err != nil {
		return nil, fmt.Errorf("showing imported keys for %s: %w", id.FullyQualifiedName(), err)
	}
	return slices.Concat(
		mergeKeyRows(pkRows, ColumnConstraintTypePrimaryKey),
		mergeKeyRows(collections.Map(ukRows, func(r TableUniqueKey) TablePrimaryKey { return TablePrimaryKey(r) }), ColumnConstraintTypeUnique),
		mergeForeignKeyRows(fkRows),
	), nil
}

// mergeKeyRows merges primary or unique key rows into one constraint per name. Unique key rows have the same fields,
// so they are passed as TablePrimaryKey. Rely and comment are the same on every row of a constraint.
func mergeKeyRows(rows []TablePrimaryKey, kind ColumnConstraintType) []TableConstraint {
	groups := groupKeyRows(rows, func(r TablePrimaryKey) string { return r.ConstraintName }, func(r TablePrimaryKey) int { return r.KeySequence })
	return sortConstraintsByColumns(collections.Map(groups, func(group []TablePrimaryKey) TableConstraint {
		return TableConstraint{
			Name:    group[0].ConstraintName,
			Kind:    kind,
			Columns: collections.Map(group, func(r TablePrimaryKey) string { return r.ColumnName }),
			Rely:    group[0].Rely,
			Comment: group[0].Comment,
		}
	}))
}

// mergeForeignKeyRows merges imported key rows into one foreign key per fk_name. The referenced table, the rules,
// rely, and comment are the same on every row of a foreign key.
func mergeForeignKeyRows(rows []TableImportedKey) []TableConstraint {
	groups := groupKeyRows(rows, func(r TableImportedKey) string { return r.FkName }, func(r TableImportedKey) int { return r.KeySequence })
	return sortConstraintsByColumns(collections.Map(groups, func(group []TableImportedKey) TableConstraint {
		first := group[0]
		return TableConstraint{
			Name:              first.FkName,
			Kind:              ColumnConstraintTypeForeignKey,
			Columns:           collections.Map(group, func(r TableImportedKey) string { return r.FkColumnName }),
			Rely:              first.Rely,
			Comment:           first.Comment,
			ReferencedTable:   NewSchemaObjectIdentifier(first.PkDatabaseName, first.PkSchemaName, first.PkTableName),
			ReferencedColumns: collections.Map(group, func(r TableImportedKey) string { return r.PkColumnName }),
			DeleteRule:        first.DeleteRule,
			UpdateRule:        first.UpdateRule,
		}
	}))
}

// groupKeyRows groups the rows of SHOW ... KEYS by constraint name, with the rows of each group in key_sequence order.
func groupKeyRows[T any](rows []T, name func(T) string, keySequence func(T) int) [][]T {
	groups := slices.Collect(maps.Values(collections.GroupByProperty(rows, name)))
	for _, group := range groups {
		slices.SortFunc(group, func(a, b T) int { return cmp.Compare(keySequence(a), keySequence(b)) })
	}
	return groups
}

// sortConstraintsByColumns orders constraints by column names, then by name.
func sortConstraintsByColumns(constraints []TableConstraint) []TableConstraint {
	slices.SortFunc(constraints, func(a, b TableConstraint) int {
		return cmp.Or(slices.Compare(a.Columns, b.Columns), strings.Compare(a.Name, b.Name))
	})
	return constraints
}
