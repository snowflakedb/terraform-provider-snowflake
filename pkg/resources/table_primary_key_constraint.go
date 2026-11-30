package resources

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The primary_key_constraint block of snowflake_table, in the order of the resource: CREATE TABLE, the update, and the read (in a
// later change). Its schema is generated from TableAttrs in table_def.go.

const tablePrimaryKeyConstraintKey = "primary_key_constraint"

// primaryKeyConstraintCreateRequests returns the primary keys of the configuration, for CREATE TABLE.
func primaryKeyConstraintCreateRequests(d *schema.ResourceData) ([]sdk.TableOutOfLineConstraintRequest, error) {
	return collections.MapErr(d.Get(tablePrimaryKeyConstraintKey).([]any), func(element any) (sdk.TableOutOfLineConstraintRequest, error) {
		return primaryKeyConstraintRequest(element.(map[string]any))
	})
}

// primaryKeyConstraintUpdateActions returns the changes of primary_key_constraint, before and after the column changes.
func primaryKeyConstraintUpdateActions(d *schema.ResourceData) (before, after []sdk.TableConstraintActionRequest, err error) {
	if !d.HasChange(tablePrimaryKeyConstraintKey) {
		return nil, nil, nil
	}
	oldElements, newElements := d.GetChange(tablePrimaryKeyConstraintKey)
	return primaryKeyConstraintActions(oldElements.([]any), newElements.([]any))
}

// primaryKeyConstraintActions renames and alters a named primary key whose columns stay the same. Any other changed
// primary key is dropped before the column changes and added after them, so it can use a column that the same apply
// adds.
func primaryKeyConstraintActions(oldElements, newElements []any) (before, after []sdk.TableConstraintActionRequest, err error) {
	removed, added := changedConstraintElements(oldElements, newElements)
	for _, oldElement := range removed {
		i := slices.IndexFunc(added, func(newElement map[string]any) bool {
			return canAlterConstraint(oldElement, newElement) && slices.Equal(constraintColumns(oldElement), constraintColumns(newElement))
		})
		if i < 0 {
			before = append(before, *sdk.NewTableConstraintActionRequest().WithDrop(primaryKeyConstraintDropRequest(oldElement)))
			continue
		}
		before = append(before, constraintAlterActions(oldElement, added[i])...)
		added = slices.Delete(added, i, i+1)
	}
	after, err = collections.MapErr(added, func(newElement map[string]any) (sdk.TableConstraintActionRequest, error) {
		request, err := primaryKeyConstraintRequest(newElement)
		return *sdk.NewTableConstraintActionRequest().WithAdd(request), err
	})
	return before, after, err
}

// primaryKeyConstraintRequest builds a primary_key_constraint element for CREATE TABLE and ALTER TABLE ADD.
func primaryKeyConstraintRequest(element map[string]any) (sdk.TableOutOfLineConstraintRequest, error) {
	rely, norely, err := constraintRely(element)
	if err != nil {
		return sdk.TableOutOfLineConstraintRequest{}, err
	}
	return *sdk.NewTableOutOfLineConstraintRequest().WithUniquePK(sdk.TableOutOfLineUniquePKRequest{
		PrimaryKey: new(true),
		Name:       constraintName(element),
		Columns:    toColumns(constraintColumns(element)),
		Rely:       rely,
		Norely:     norely,
		Comment:    constraintComment(element),
	}), nil
}

// primaryKeyConstraintDropRequest drops the primary key by its name, or as PRIMARY KEY when it has none.
func primaryKeyConstraintDropRequest(element map[string]any) sdk.TableConstraintDropActionRequest {
	if name := constraintName(element); name != nil {
		return *sdk.NewTableConstraintDropActionRequest().WithConstraintName(*name)
	}
	return *sdk.NewTableConstraintDropActionRequest().WithPrimaryKey(true)
}
