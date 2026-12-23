package ssot

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/stretchr/testify/require"
)

func Test_Object_ExclusiveGroups(t *testing.T) {
	armNames := func(group ValidationGroup) []string {
		return collections.Map(group.Arms, func(arm Attribute) string { return arm.Name })
	}
	parentNames := func(group ValidationGroup) []string {
		return collections.Map(group.Parents, func(parent Attribute) string { return parent.Name })
	}
	hours := Attribute{Name: "hours", Type: AttrInt}
	minutes := Attribute{Name: "minutes", Type: AttrInt}
	cron := Attribute{Name: "using_cron", Type: AttrString}
	fromString := Attribute{Name: "from_string", Type: AttrString}
	fromStage := Attribute{Name: "from_stage", Type: AttrObject, Children: []Attribute{{Name: "stage", Type: AttrString, Required: true}}}
	unrelated := Attribute{Name: "comment", Type: AttrString}

	t.Run("no validations", func(t *testing.T) {
		require.Empty(t, Object{Name: "Widget", Attributes: []Attribute{unrelated}}.ExclusiveGroups())
	})

	t.Run("object rules keep definition order and have no parent", func(t *testing.T) {
		obj := Object{
			Name:       "Widget",
			Attributes: []Attribute{fromStage, fromString, hours, minutes},
			Validations: []Validation{
				Conflicting(hours, minutes),
				ExactlyOneOf(fromString, fromStage),
			},
		}
		groups := obj.ExclusiveGroups()
		require.Len(t, groups, 2)
		require.Equal(t, ValidationConflicting, groups[0].Kind)
		require.Empty(t, groups[0].Parents)
		require.Equal(t, []string{"hours", "minutes"}, armNames(groups[0]))
		require.Equal(t, ValidationExactlyOne, groups[1].Kind)
		require.Equal(t, []string{"from_stage", "from_string"}, armNames(groups[1]), "arms follow the order of the attributes")
	})

	t.Run("AtLeastOneOf has no arm to choose, and is still a validation group", func(t *testing.T) {
		obj := Object{
			Name:        "Widget",
			Attributes:  []Attribute{hours, minutes},
			Validations: []Validation{AtLeastOneOf(hours, minutes)},
		}
		require.Empty(t, obj.ExclusiveGroups())
		groups := obj.ValidationGroups()
		require.Len(t, groups, 1)
		require.Equal(t, ValidationAtLeastOne, groups[0].Kind)
		require.Equal(t, []string{"hours", "minutes"}, armNames(groups[0]))
	})

	t.Run("a block rule has the block as its parent", func(t *testing.T) {
		schedule := Attribute{Name: "schedule", Type: AttrObject, Children: []Attribute{hours, minutes, cron}, Validations: []Validation{ExactlyOneOf(hours, minutes, cron)}}
		groups := Object{Name: "Widget", Attributes: []Attribute{unrelated, schedule}}.ExclusiveGroups()
		require.Len(t, groups, 1)
		require.Equal(t, ValidationExactlyOne, groups[0].Kind)
		require.Equal(t, []string{"schedule"}, parentNames(groups[0]))
		require.Equal(t, []string{"hours", "minutes", "using_cron"}, armNames(groups[0]))
	})

	t.Run("a block rule without fields covers every optional child", func(t *testing.T) {
		required := Attribute{Name: "name", Type: AttrString, Required: true}
		block := Attribute{Name: "block", Type: AttrObject, Children: []Attribute{required, hours, minutes}, Validations: []Validation{ExactlyOneOf()}}
		groups := Object{Name: "Widget", Attributes: []Attribute{block}}.ExclusiveGroups()
		require.Len(t, groups, 1)
		require.Equal(t, []string{"hours", "minutes"}, armNames(groups[0]))
	})

	t.Run("a block nested in a block adds a parent", func(t *testing.T) {
		inner := Attribute{Name: "inner", Type: AttrObject, Children: []Attribute{hours, minutes}, Validations: []Validation{ExactlyOneOf(hours, minutes)}}
		outer := Attribute{Name: "outer", Type: AttrObject, Children: []Attribute{inner, cron}, Validations: []Validation{Conflicting(inner, cron)}}
		groups := Object{Name: "Widget", Attributes: []Attribute{outer}}.ExclusiveGroups()
		require.Len(t, groups, 2)
		require.Equal(t, []string{"outer"}, parentNames(groups[0]))
		require.Equal(t, []string{"inner", "using_cron"}, armNames(groups[0]))
		require.Equal(t, []string{"outer", "inner"}, parentNames(groups[1]))
		require.Equal(t, []string{"hours", "minutes"}, armNames(groups[1]))
	})

	t.Run("a rule on a list of objects has no schema form", func(t *testing.T) {
		list := Attribute{Name: "items", Type: AttrList, Elem: &Attribute{Type: AttrObject, Children: []Attribute{hours, minutes}, Validations: []Validation{ExactlyOneOf(hours, minutes)}}}
		require.Empty(t, Object{Name: "Widget", Attributes: []Attribute{list}}.ExclusiveGroups())
	})

	t.Run("SqlOnly attributes have no schema form", func(t *testing.T) {
		sqlHours := Attribute{Name: "hours", Type: AttrInt, SqlOnly: true}
		sqlBlock := Attribute{Name: "block", Type: AttrObject, SqlOnly: true, Children: []Attribute{hours, minutes}, Validations: []Validation{ExactlyOneOf(hours, minutes)}}
		obj := Object{
			Name:        "Widget",
			Attributes:  []Attribute{sqlHours, minutes, sqlBlock},
			Validations: []Validation{ExactlyOneOf(sqlHours, minutes)},
		}
		require.Empty(t, obj.ExclusiveGroups())
	})
}
