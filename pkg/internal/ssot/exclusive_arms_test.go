package ssot

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/stretchr/testify/require"
)

func Test_Object_ExclusiveArms(t *testing.T) {
	names := func(fields []ClassifiedField) []string {
		return collections.Map(fields, func(field ClassifiedField) string { return field.Name })
	}
	hours := Attribute{Name: "hours", Type: AttrInt}
	minutes := Attribute{Name: "minutes", Type: AttrInt}
	cron := Attribute{Name: "using_cron", Type: AttrString}
	schedule := Attribute{Name: "schedule", Type: AttrObject, Children: []Attribute{hours, minutes, cron}, Validations: []Validation{ExactlyOneOf(hours, minutes, cron)}}

	t.Run("an arm knows its parent and the other arms", func(t *testing.T) {
		arms := Object{Name: "Widget", Attributes: []Attribute{schedule}}.ExclusiveArms()
		require.Len(t, arms, 3)
		require.Equal(t, "minutes", arms[1].Attribute.Name)
		require.Equal(t, "minutes", arms[1].Field.Name)
		require.Equal(t, "schedule", arms[1].Parents[0].Name)
		require.Equal(t, []string{"hours", "using_cron"}, names(arms[1].Others))
	})

	t.Run("an arm in two groups is one arm with the arms of both", func(t *testing.T) {
		first := Attribute{Name: "first", Type: AttrString}
		second := Attribute{Name: "second", Type: AttrString}
		third := Attribute{Name: "third", Type: AttrBool}
		obj := Object{
			Name:        "Widget",
			Attributes:  []Attribute{first, second, third},
			Validations: []Validation{Conflicting(first, second), Conflicting(second, third)},
		}
		arms := obj.ExclusiveArms()
		require.Len(t, arms, 3)
		require.Equal(t, "second", arms[1].Attribute.Name)
		require.Equal(t, []string{"first", "third"}, names(arms[1].Others))
	})

	t.Run("a block arm has its required fields first", func(t *testing.T) {
		stage := Attribute{Name: "stage", Type: AttrObject, Children: []Attribute{
			{Name: "path", Type: AttrString},
			{Name: "id", Type: AttrString, Required: true},
			{Name: "version", Type: AttrString},
			{Name: "name", Type: AttrString, Required: true},
		}}
		other := Attribute{Name: "other", Type: AttrString}
		obj := Object{Name: "Widget", Attributes: []Attribute{stage, other}, Validations: []Validation{ExactlyOneOf(stage, other)}}
		arms := obj.ExclusiveArms()
		require.Empty(t, arms[0].Parents)
		require.Equal(t, []string{"id", "name", "path", "version"}, names(arms[0].Fields()))
		require.Equal(t, []string{"other"}, names(arms[0].Others))
	})

	t.Run("a scalar arm is its own field", func(t *testing.T) {
		arms := Object{Name: "Widget", Attributes: []Attribute{schedule}}.ExclusiveArms()
		require.Equal(t, []string{"hours"}, names(arms[0].Fields()))
	})
}

func Test_ExclusiveArmHelpers(t *testing.T) {
	param := func(arm ExclusiveArm, field ClassifiedField) string { return arm.Attribute.Name + "/" + field.Name }
	hours := Attribute{Name: "hours", Type: AttrInt}
	minutes := Attribute{Name: "minutes", Type: AttrInt}
	schedule := Attribute{Name: "schedule", Type: AttrObject, Children: []Attribute{hours, minutes}, Validations: []Validation{ExactlyOneOf(hours, minutes)}}

	t.Run("an arm in a block", func(t *testing.T) {
		helpers := ExclusiveArmHelpers(Object{Name: "Widget", Attributes: []Attribute{schedule}}, param)
		require.Len(t, helpers, 2)
		require.Equal(t, "hours", helpers[0].Name)
		require.Equal(t, "schedule", helpers[0].ParentName)
		require.Equal(t, "schedule", helpers[0].Target())
		require.False(t, helpers[0].Block)
		require.Equal(t, []string{"hours/hours"}, helpers[0].Params)
		require.Equal(t, []string{"hours"}, collections.Map(helpers[1].Arm.Others, func(field ClassifiedField) string { return field.Name }))
	})

	t.Run("a block arm of the object has its fields as params", func(t *testing.T) {
		bearer := Attribute{Name: "bearer", Type: AttrObject, Children: []Attribute{{Name: "token", Type: AttrString}, {Name: "id", Type: AttrString, Required: true}}}
		oauth := Attribute{Name: "oauth", Type: AttrObject, Children: []Attribute{{Name: "client", Type: AttrString}}}
		obj := Object{Name: "Widget", Attributes: []Attribute{bearer, oauth}, Validations: []Validation{ExactlyOneOf(bearer, oauth)}}
		helpers := ExclusiveArmHelpers(obj, param)
		require.Len(t, helpers, 2)
		require.Empty(t, helpers[0].ParentName)
		require.True(t, helpers[0].Block)
		require.Equal(t, "bearer", helpers[0].Target())
		require.Equal(t, []string{"bearer/id", "bearer/token"}, helpers[0].Params)
	})

	t.Run("a scalar arm of the object has its own helper already", func(t *testing.T) {
		share := Attribute{Name: "share", Type: AttrString}
		pkg := Attribute{Name: "application_package", Type: AttrString}
		obj := Object{Name: "Widget", Attributes: []Attribute{share, pkg}, Validations: []Validation{Conflicting(share, pkg)}}
		require.Empty(t, ExclusiveArmHelpers(obj, param))
	})

	t.Run("a group nested deeper than one block", func(t *testing.T) {
		inner := Attribute{Name: "inner", Type: AttrObject, Children: []Attribute{hours, minutes}, Validations: []Validation{ExactlyOneOf(hours, minutes)}}
		outer := Attribute{Name: "outer", Type: AttrObject, Children: []Attribute{inner}}
		require.PanicsWithValue(t, `object "Widget": exclusive group in block "inner" is nested deeper than one block`, func() {
			ExclusiveArmHelpers(Object{Name: "Widget", Attributes: []Attribute{outer}}, param)
		})
	})
}
