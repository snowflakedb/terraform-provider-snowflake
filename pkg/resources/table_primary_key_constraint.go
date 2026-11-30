package resources

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The primary_key_constraint block of snowflake_table, in the order of the resource: CREATE TABLE, the update, and the read. Its schema is generated from TableAttrs in table_def.go.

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

// setPrimaryKeyConstraintState sets primary_key_constraint from the primary keys that Snowflake reports. Outside of import, it is read only
// when the state has elements of it, so a table that does not manage primary keys leaves them alone.
func setPrimaryKeyConstraintState(d *schema.ResourceData, reported []sdk.TableConstraint, all bool) error {
	state := d.Get(tablePrimaryKeyConstraintKey).([]any)
	if !all && len(state) == 0 {
		return nil
	}
	return d.Set(tablePrimaryKeyConstraintKey, primaryKeyConstraintStateElements(state, reported))
}

// primaryKeyConstraintStateElements keeps the state order: each state element is replaced by the primary key that it
// matches, by name, or for an unnamed one by its columns among the primary keys that Snowflake named. The primary keys
// that match nothing are appended, and a state element that matches nothing was dropped outside of Terraform, so it is
// left out.
func primaryKeyConstraintStateElements(state []any, reported []sdk.TableConstraint) []any {
	remaining := collections.Map(collections.Filter(reported, func(c sdk.TableConstraint) bool { return c.Kind == sdk.ColumnConstraintTypePrimaryKey }), constraintState)
	elements := make([]any, 0, len(remaining))
	for _, element := range state {
		previous := element.(map[string]any)
		i := slices.IndexFunc(remaining, func(current map[string]any) bool {
			if name := constraintName(previous); name != nil {
				return current["name"] == *name
			}
			return current["name"] == "" && slices.Equal(constraintColumns(previous), constraintColumns(current))
		})
		if i < 0 {
			continue
		}
		elements = append(elements, keepFalseRely(remaining[i], previous))
		remaining = slices.Delete(remaining, i, i+1)
	}
	return append(elements, collections.Map(remaining, func(current map[string]any) any { return current })...)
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
