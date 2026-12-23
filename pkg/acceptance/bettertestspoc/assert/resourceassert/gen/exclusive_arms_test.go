package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func exclusiveArmsObject(attributes []ssot.Attribute, validations []ssot.Validation, opts ...ssot.ResourceAssertOption) ssot.Object {
	return ssot.Object{
		Name:        "Widget",
		IdType:      "AccountObjectIdentifier",
		Generators:  []ssot.GeneratorOption{ssot.WithResourceAssert(opts...)},
		Attributes:  attributes,
		Validations: validations,
	}
}

func armByName(t *testing.T, arms []ExclusiveArmAssertionModel, parent, name string) ExclusiveArmAssertionModel {
	t.Helper()
	for _, arm := range arms {
		if arm.ParentName == parent && arm.Name == name {
			return arm
		}
	}
	t.Fatalf("arm %q of %q not found in %v", name, parent, arms)
	return ExclusiveArmAssertionModel{}
}

func Test_AssertionsFromSsotObject_exclusiveArmsCanBeSkipped(t *testing.T) {
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	minutes := ssot.Attribute{Name: "minutes", Type: ssot.AttrInt}
	schedule := ssot.Attribute{Name: "schedule", Type: ssot.AttrObject, Children: []ssot.Attribute{hours, minutes}, Validations: []ssot.Validation{ssot.ExactlyOneOf(hours, minutes)}}
	require.Len(t, AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil)).ExclusiveArms, 2)
	require.Empty(t, AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil, ssot.ResourceAssertSkipExclusiveArms())).ExclusiveArms)
}

func Test_AssertionsFromSsotObject_exclusiveArmsOfScalars(t *testing.T) {
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	minutes := ssot.Attribute{Name: "minutes", Type: ssot.AttrInt}
	cron := ssot.Attribute{Name: "using_cron", Type: ssot.AttrString}
	schedule := ssot.Attribute{Name: "schedule", Type: ssot.AttrObject, Children: []ssot.Attribute{hours, minutes, cron}, Validations: []ssot.Validation{ssot.ExactlyOneOf(hours, minutes, cron)}}
	arms := AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil)).ExclusiveArms

	arm := armByName(t, arms, "schedule", "minutes")
	require.Equal(t, []ExclusiveArmCheckModel{
		{Path: "schedule.#", Value: "1"},
		{Path: "schedule.0.hours", Value: "0"},
		{Path: "schedule.0.using_cron", Value: ""},
	}, arm.Checks)
	require.Len(t, arm.Params, 1)
	require.Equal(t, "schedule.0.minutes", arm.Params[0].Path)
	require.Equal(t, "IntValueSet", arm.Params[0].AssertionCreator)
	require.Equal(t, "int", arm.Params[0].ParamType())
}

func Test_AssertionsFromSsotObject_exclusiveArmsOfBlocks(t *testing.T) {
	stage := ssot.Attribute{Name: "stage", Type: ssot.AttrObject, Children: []ssot.Attribute{
		{Name: "path", Type: ssot.AttrString},
		{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true},
		{Name: "scopes", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}},
		{Name: "kind", Type: ssot.AttrEnum, Enum: ssot.NewEnum("WidgetKind", "WidgetKinds", "A")},
	}}
	repository := ssot.Attribute{Name: "git_repository", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true}}}
	from := ssot.Attribute{Name: "from", Type: ssot.AttrObject, Children: []ssot.Attribute{stage, repository}, Validations: []ssot.Validation{ssot.ExactlyOneOf(stage, repository)}}
	arms := AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{from}, nil)).ExclusiveArms

	arm := armByName(t, arms, "from", "stage")
	require.Equal(t, []ExclusiveArmCheckModel{
		{Path: "from.#", Value: "1"},
		{Path: "from.0.stage.#", Value: "1"},
		{Path: "from.0.git_repository.#", Value: "0"},
	}, arm.Checks)
	require.Equal(t, []string{"from.0.stage.0.id", "from.0.stage.0.path", "from.0.stage.0.scopes", "from.0.stage.0.kind"}, collections.Map(arm.Params, func(p ExclusiveArmParamAssertionModel) string { return p.Path }), "required fields come first")
	require.Equal(t, "[]string", arm.Params[2].ParamType())
	require.Equal(t, "sdk.WidgetKind", arm.Params[3].ParamType())
}

func Test_AssertionsFromSsotObject_exclusiveArmsOfTheObject(t *testing.T) {
	share := ssot.Attribute{Name: "share", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}
	pkg := ssot.Attribute{Name: "application_package", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}
	bearer := ssot.Attribute{Name: "bearer", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "token", Type: ssot.AttrString, Required: true}}}
	oauth := ssot.Attribute{Name: "oauth", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "client_id", Type: ssot.AttrString, Required: true}}}
	obj := exclusiveArmsObject(
		[]ssot.Attribute{share, pkg, bearer, oauth},
		[]ssot.Validation{ssot.Conflicting(share, pkg), ssot.ExactlyOneOf(bearer, oauth)},
	)
	arms := AssertionsFromSsotObject(obj).ExclusiveArms

	require.Len(t, arms, 4)
	require.True(t, armByName(t, arms, "", "share").Standalone())
	require.False(t, armByName(t, arms, "", "oauth").Standalone())
	arm := armByName(t, arms, "", "bearer")
	require.Equal(t, []ExclusiveArmCheckModel{{Path: "bearer.#", Value: "1"}, {Path: "oauth.#", Value: "0"}}, arm.Checks)
	require.Equal(t, "bearer.0.token", arm.Params[0].Path)
}

func Test_AssertionsFromSsotObject_exclusiveArmsPanics(t *testing.T) {
	other := ssot.Attribute{Name: "other", Type: ssot.AttrString}

	t.Run("a bool arm that is held as a string", func(t *testing.T) {
		flag := ssot.Attribute{Name: "block", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "flag", Type: ssot.AttrBool}}}
		outer := ssot.Attribute{Name: "outer", Type: ssot.AttrObject, Children: []ssot.Attribute{flag, other}, Validations: []ssot.Validation{ssot.ExactlyOneOf(flag, other)}}
		require.PanicsWithValue(t, `object "Widget": exclusive arm "block" field "flag" is not supported by the resource assertions`, func() {
			AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{outer}, nil))
		})
	})

	t.Run("another arm without a zero value", func(t *testing.T) {
		count := ssot.Attribute{Name: "count", Type: ssot.AttrInt, Min: new(0)}
		block := ssot.Attribute{Name: "block", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "name", Type: ssot.AttrString, Required: true}}}
		outer := ssot.Attribute{Name: "outer", Type: ssot.AttrObject, Children: []ssot.Attribute{block, count}, Validations: []ssot.Validation{ssot.ExactlyOneOf(block, count)}}
		require.PanicsWithValue(t, `object "Widget": exclusive arm "block" has the other arm "count", whose empty state is not a zero value`, func() {
			AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{outer}, nil))
		})
	})
}

func Test_AssertionsFromSsotObject_standaloneArms(t *testing.T) {
	target := ssot.Attribute{Name: "for_table", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"}
	schema := ssot.Attribute{Name: "for_schema", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"}
	kinds := ssot.Attribute{Name: "kinds", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrString}}
	obj := exclusiveArmsObject(
		[]ssot.Attribute{target, schema, kinds},
		[]ssot.Validation{ssot.ExactlyOneOf(target, schema, kinds)},
	)
	arms := AssertionsFromSsotObject(obj).ExclusiveArms

	require.Len(t, arms, 3)
	arm := armByName(t, arms, "", "for_table")
	require.True(t, arm.Standalone())
	require.Equal(t, []ExclusiveArmCheckModel{
		{Path: "for_schema", Empty: true},
		{Path: "kinds.#", Value: "0"},
	}, arm.Checks, "a scalar of the object is absent or empty, and a collection has no elements")
	require.Equal(t, "for_table", arm.Params[0].Path)
	require.Equal(t, "sdk.SchemaObjectIdentifier", arm.Params[0].ParamType())

	var out strings.Builder
	require.NoError(t, AssertionsTemplate.Execute(&out, AssertionsFromSsotObject(obj)))
	for _, expected := range []string{
		"func (w *WidgetResourceAssert) HasForTableOnly(forTable sdk.SchemaObjectIdentifier) *WidgetResourceAssert {",
		`w.ValueNotSetOrEmpty("for_schema")`,
		`w.ValueSet("kinds.#", "0")`,
		`w.StringValueSet("for_table", forTable.FullyQualifiedName())`,
	} {
		require.Contains(t, out.String(), expected)
	}
}

func Test_AssertionsTemplate_exclusiveArms(t *testing.T) {
	stage := ssot.Attribute{Name: "stage", Type: ssot.AttrObject, Children: []ssot.Attribute{
		{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true},
		{Name: "path", Type: ssot.AttrString},
		{Name: "scopes", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}},
		{Name: "tables", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"}},
	}}
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	from := ssot.Attribute{Name: "from", Type: ssot.AttrObject, Children: []ssot.Attribute{stage, hours}, Validations: []ssot.Validation{ssot.ExactlyOneOf(stage, hours)}}
	model := AssertionsFromSsotObject(exclusiveArmsObject([]ssot.Attribute{from}, nil))

	var out strings.Builder
	require.NoError(t, AssertionsTemplate.Execute(&out, model))
	generated := out.String()
	for _, expected := range []string{
		"func (w *WidgetResourceAssert) HasFromStage(id sdk.SchemaObjectIdentifier, path string, scopes []string, tables []sdk.SchemaObjectIdentifier) *WidgetResourceAssert {",
		`w.ValueSet("from.#", "1")`,
		`w.ValueSet("from.0.stage.#", "1")`,
		`w.ValueSet("from.0.hours", "0")`,
		`w.StringValueSet("from.0.stage.0.id", id.FullyQualifiedName())`,
		`w.StringValueSet("from.0.stage.0.path", path)`,
		`w.ListContainsExactlyStringValuesInOrder("from.0.stage.0.scopes", scopes...)`,
		`w.SetContainsExactlyStringValues("from.0.stage.0.tables", collections.Map(tables, func(value sdk.SchemaObjectIdentifier) string {`,
		"func (w *WidgetResourceAssert) HasFromHours(hours int) *WidgetResourceAssert {",
		`w.ValueSet("from.0.stage.#", "0")`,
		`w.IntValueSet("from.0.hours", hours)`,
	} {
		require.Contains(t, generated, expected)
	}

	model.ExclusiveArms = nil
	out.Reset()
	require.NoError(t, AssertionsTemplate.Execute(&out, model))
	require.NotContains(t, out.String(), "exclusive groups")
}

func Test_AssertionsFromSsotObject_standaloneArmsWithoutAnEmptyValue(t *testing.T) {
	schedule := ssot.Attribute{Name: "schedule", Type: ssot.AttrString}
	enabled := ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, NativeBool: true}
	flag := ssot.Attribute{Name: "flag", Type: ssot.AttrBool}
	other := ssot.Attribute{Name: "other", Type: ssot.AttrString}

	t.Run("an arm beside a number or a bool has no strict assertion", func(t *testing.T) {
		obj := exclusiveArmsObject([]ssot.Attribute{schedule, enabled}, []ssot.Validation{ssot.Conflicting(schedule, enabled)})
		arms := AssertionsFromSsotObject(obj).ExclusiveArms
		require.Len(t, arms, 1, "the bool is asserted beside a string, which is empty when unset")
		require.Equal(t, "enabled", arms[0].Name)
	})

	t.Run("an arm that cannot be asserted by value has none, and the others keep theirs", func(t *testing.T) {
		obj := exclusiveArmsObject([]ssot.Attribute{flag, other}, []ssot.Validation{ssot.Conflicting(flag, other)})
		arms := AssertionsFromSsotObject(obj).ExclusiveArms
		require.Len(t, arms, 1)
		require.Equal(t, "other", arms[0].Name)
		require.Equal(t, []ExclusiveArmCheckModel{{Path: "flag", Empty: true}}, arms[0].Checks)
	})
}
