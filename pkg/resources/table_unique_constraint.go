package resources

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The unique_constraint block of snowflake_table, in the order of the resource: CREATE TABLE, the update, and the read (in a
// later change). Its schema is generated from TableAttrs in table_def.go.

const tableUniqueConstraintKey = "unique_constraint"

// uniqueConstraintCreateRequests returns the unique keys of the configuration, for CREATE TABLE.
func uniqueConstraintCreateRequests(d *schema.ResourceData) ([]sdk.TableOutOfLineConstraintRequest, error) {
	return collections.MapErr(d.Get(tableUniqueConstraintKey).([]any), func(element any) (sdk.TableOutOfLineConstraintRequest, error) {
		return uniqueConstraintRequest(element.(map[string]any))
	})
}

// uniqueConstraintUpdateActions returns the changes of unique_constraint, before and after the column changes.
func uniqueConstraintUpdateActions(d *schema.ResourceData) (before, after []sdk.TableConstraintActionRequest, err error) {
	if !d.HasChange(tableUniqueConstraintKey) {
		return nil, nil, nil
	}
	oldElements, newElements := d.GetChange(tableUniqueConstraintKey)
	return uniqueConstraintActions(oldElements.([]any), newElements.([]any))
}

// uniqueConstraintActions renames and alters a named unique key whose columns stay the same. Any other changed
// unique key is dropped before the column changes and added after them, so it can use a column that the same apply
// adds.
func uniqueConstraintActions(oldElements, newElements []any) (before, after []sdk.TableConstraintActionRequest, err error) {
	removed, added := changedConstraintElements(oldElements, newElements)
	for _, oldElement := range removed {
		i := slices.IndexFunc(added, func(newElement map[string]any) bool {
			return canAlterConstraint(oldElement, newElement) && slices.Equal(constraintColumns(oldElement), constraintColumns(newElement))
		})
		if i < 0 {
			before = append(before, *sdk.NewTableConstraintActionRequest().WithDrop(uniqueConstraintDropRequest(oldElement)))
			continue
		}
		before = append(before, constraintAlterActions(oldElement, added[i])...)
		added = slices.Delete(added, i, i+1)
	}
	after, err = collections.MapErr(added, func(newElement map[string]any) (sdk.TableConstraintActionRequest, error) {
		request, err := uniqueConstraintRequest(newElement)
		return *sdk.NewTableConstraintActionRequest().WithAdd(request), err
	})
	return before, after, err
}

// uniqueConstraintRequest builds a unique_constraint element for CREATE TABLE and ALTER TABLE ADD.
func uniqueConstraintRequest(element map[string]any) (sdk.TableOutOfLineConstraintRequest, error) {
	rely, norely, err := constraintRely(element)
	if err != nil {
		return sdk.TableOutOfLineConstraintRequest{}, err
	}
	return *sdk.NewTableOutOfLineConstraintRequest().WithUniquePK(sdk.TableOutOfLineUniquePKRequest{
		Unique:  new(true),
		Name:    constraintName(element),
		Columns: toColumns(constraintColumns(element)),
		Rely:    rely,
		Norely:  norely,
		Comment: constraintComment(element),
	}), nil
}

// uniqueConstraintDropRequest drops a unique key by its name, or by its columns when it has none.
func uniqueConstraintDropRequest(element map[string]any) sdk.TableConstraintDropActionRequest {
	if name := constraintName(element); name != nil {
		return *sdk.NewTableConstraintDropActionRequest().WithConstraintName(*name)
	}
	return *sdk.NewTableConstraintDropActionRequest().WithUnique(true).WithColumns(toColumns(constraintColumns(element)))
}
