package resources

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The foreign_key_constraint block of snowflake_table, in the order of the resource: CREATE TABLE, the update, and the read. Its schema is generated from TableAttrs in table_def.go.

const tableForeignKeyConstraintKey = "foreign_key_constraint"

// foreignKeyConstraintCreateRequests returns the foreign keys of the configuration, for CREATE TABLE.
func foreignKeyConstraintCreateRequests(d *schema.ResourceData) ([]sdk.TableOutOfLineConstraintRequest, error) {
	return collections.MapErr(d.Get(tableForeignKeyConstraintKey).([]any), func(element any) (sdk.TableOutOfLineConstraintRequest, error) {
		return foreignKeyConstraintRequest(element.(map[string]any))
	})
}

// foreignKeyConstraintUpdateActions returns the changes of foreign_key_constraint, before and after the column changes.
func foreignKeyConstraintUpdateActions(d *schema.ResourceData) (before, after []sdk.TableConstraintActionRequest, err error) {
	if !d.HasChange(tableForeignKeyConstraintKey) {
		return nil, nil, nil
	}
	oldElements, newElements := d.GetChange(tableForeignKeyConstraintKey)
	return foreignKeyConstraintActions(oldElements.([]any), newElements.([]any))
}

// foreignKeyConstraintActions renames and alters a named foreign key whose columns and references stay the same. Any other changed
// foreign key is dropped before the column changes and added after them, so it can use a column that the same apply
// adds.
func foreignKeyConstraintActions(oldElements, newElements []any) (before, after []sdk.TableConstraintActionRequest, err error) {
	removed, added := changedConstraintElements(oldElements, newElements)
	for _, oldElement := range removed {
		i := slices.IndexFunc(added, func(newElement map[string]any) bool {
			return canAlterConstraint(oldElement, newElement) && slices.Equal(foreignKeyConstraintDefinition(oldElement), foreignKeyConstraintDefinition(newElement))
		})
		if i < 0 {
			before = append(before, *sdk.NewTableConstraintActionRequest().WithDrop(foreignKeyConstraintDropRequest(oldElement)))
			continue
		}
		before = append(before, constraintAlterActions(oldElement, added[i])...)
		added = slices.Delete(added, i, i+1)
	}
	after, err = collections.MapErr(added, func(newElement map[string]any) (sdk.TableConstraintActionRequest, error) {
		request, err := foreignKeyConstraintRequest(newElement)
		return *sdk.NewTableConstraintActionRequest().WithAdd(request), err
	})
	return before, after, err
}

// setForeignKeyConstraintState sets foreign_key_constraint from the foreign keys that Snowflake reports. Outside of import, it is read only
// when the state has elements of it, so a table that does not manage foreign keys leaves them alone.
func setForeignKeyConstraintState(d *schema.ResourceData, reported []sdk.TableConstraint, all bool) error {
	state := d.Get(tableForeignKeyConstraintKey).([]any)
	if !all && len(state) == 0 {
		return nil
	}
	return d.Set(tableForeignKeyConstraintKey, foreignKeyConstraintStateElements(state, reported))
}

// foreignKeyConstraintStateElements keeps the state order: each state element is replaced by the foreign key that it
// matches, by name, or for an unnamed one by its columns and references among the foreign keys that Snowflake named. The foreign keys
// that match nothing are appended, and a state element that matches nothing was dropped outside of Terraform, so it is
// left out.
func foreignKeyConstraintStateElements(state []any, reported []sdk.TableConstraint) []any {
	remaining := collections.Map(collections.Filter(reported, func(c sdk.TableConstraint) bool { return c.Kind == sdk.ColumnConstraintTypeForeignKey }), foreignKeyConstraintState)
	elements := make([]any, 0, len(remaining))
	for _, element := range state {
		previous := element.(map[string]any)
		i := slices.IndexFunc(remaining, func(current map[string]any) bool {
			if name := constraintName(previous); name != nil {
				return current["name"] == *name
			}
			return current["name"] == "" && slices.Equal(foreignKeyConstraintDefinition(previous), foreignKeyConstraintDefinition(current))
		})
		if i < 0 {
			continue
		}
		elements = append(elements, keepFalseRely(remaining[i], previous))
		remaining = slices.Delete(remaining, i, i+1)
	}
	return append(elements, collections.Map(remaining, func(current map[string]any) any { return current })...)
}

// foreignKeyConstraintState also has the referenced table and columns.
func foreignKeyConstraintState(constraint sdk.TableConstraint) map[string]any {
	element := constraintState(constraint)
	element["table_name"] = constraint.ReferencedTable.FullyQualifiedName()
	element["ref_columns"] = collections.Map(constraint.ReferencedColumns, func(column string) any { return column })
	return element
}

// foreignKeyConstraintRequest builds a foreign_key_constraint element for CREATE TABLE and ALTER TABLE ADD.
func foreignKeyConstraintRequest(element map[string]any) (sdk.TableOutOfLineConstraintRequest, error) {
	rely, norely, err := constraintRely(element)
	if err != nil {
		return sdk.TableOutOfLineConstraintRequest{}, err
	}
	references, err := sdk.ParseSchemaObjectIdentifier(element["table_name"].(string))
	if err != nil {
		return sdk.TableOutOfLineConstraintRequest{}, err
	}
	return *sdk.NewTableOutOfLineConstraintRequest().WithFK(sdk.TableOutOfLineFKRequest{
		Name:       constraintName(element),
		Columns:    toColumns(constraintColumns(element)),
		References: references,
		RefColumns: toColumns(expandStringList(element["ref_columns"].([]any))),
		Rely:       rely,
		Norely:     norely,
		Comment:    constraintComment(element),
	}), nil
}

// foreignKeyConstraintDropRequest drops a foreign key by its name, or by its columns when it has none.
func foreignKeyConstraintDropRequest(element map[string]any) sdk.TableConstraintDropActionRequest {
	if name := constraintName(element); name != nil {
		return *sdk.NewTableConstraintDropActionRequest().WithConstraintName(*name)
	}
	return *sdk.NewTableConstraintDropActionRequest().WithForeignKey(true).WithColumns(toColumns(constraintColumns(element)))
}

// foreignKeyConstraintDefinition is the columns, the referenced table, and the referenced columns.
func foreignKeyConstraintDefinition(element map[string]any) []string {
	table := element["table_name"].(string)
	if id, err := sdk.ParseSchemaObjectIdentifier(table); err == nil {
		table = id.FullyQualifiedName()
	}
	return slices.Concat(constraintColumns(element), []string{table}, expandStringList(element["ref_columns"].([]any)))
}
