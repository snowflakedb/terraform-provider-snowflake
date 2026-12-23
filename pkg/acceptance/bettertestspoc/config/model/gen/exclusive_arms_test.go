package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func exclusiveArmsObject(attributes []ssot.Attribute, validations []ssot.Validation, opts ...ssot.ModelOption) ssot.Object {
	return ssot.Object{
		Name:        "Widget",
		IdType:      "AccountObjectIdentifier",
		Generators:  []ssot.GeneratorOption{ssot.WithModel(opts...)},
		Attributes:  attributes,
		Validations: validations,
	}
}

func armByName(t *testing.T, arms []ExclusiveArmModel, parent, name string) ExclusiveArmModel {
	t.Helper()
	for _, arm := range arms {
		if arm.ParentName == parent && arm.Name == name {
			return arm
		}
	}
	t.Fatalf("arm %q of %q not found in %v", name, parent, arms)
	return ExclusiveArmModel{}
}

func paramNames(arm ExclusiveArmModel) []string {
	return collections.Map(arm.Params, func(param ResourceConfigBuilderAttributeModel) string { return param.Name })
}

func Test_ModelFromSsotObject_exclusiveArmsAreOptIn(t *testing.T) {
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	minutes := ssot.Attribute{Name: "minutes", Type: ssot.AttrInt}
	schedule := ssot.Attribute{Name: "schedule", Type: ssot.AttrObject, Children: []ssot.Attribute{hours, minutes}, Validations: []ssot.Validation{ssot.ExactlyOneOf(hours, minutes)}}
	require.Empty(t, ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil)).ExclusiveArms)
	require.Len(t, ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil, ssot.ModelExclusiveArms())).ExclusiveArms, 2)
}

func Test_ModelFromSsotObject_exclusiveArmsOfScalars(t *testing.T) {
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	cron := ssot.Attribute{Name: "using_cron", Type: ssot.AttrString}
	schedule := ssot.Attribute{Name: "schedule", Type: ssot.AttrObject, Children: []ssot.Attribute{hours, cron}, Validations: []ssot.Validation{ssot.ExactlyOneOf(hours, cron)}}
	arms := ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil, ssot.ModelExclusiveArms())).ExclusiveArms

	require.Len(t, arms, 2)
	arm := armByName(t, arms, "schedule", "hours")
	require.Equal(t, "schedule", arm.Target())
	require.False(t, arm.Block)
	require.Len(t, arm.Params, 1)
	require.Equal(t, "hours", arm.Params[0].Name)
	require.Equal(t, "int", arm.Params[0].AttributeType)
	require.Equal(t, "IntegerVariable", arm.Params[0].VariableMethod)
	require.True(t, arm.Params[0].Required, "the value of a scalar arm is always set")
	require.Equal(t, "usingCron", armByName(t, arms, "schedule", "using_cron").Params[0].ParamName())
}

func Test_ModelFromSsotObject_exclusiveArmsOfBlocks(t *testing.T) {
	stage := ssot.Attribute{Name: "stage", Type: ssot.AttrObject, Children: []ssot.Attribute{
		{Name: "path", Type: ssot.AttrString},
		{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true},
		{Name: "secret", Type: ssot.AttrString, Required: true},
		{Name: "scopes", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}},
		{Name: "kind", Type: ssot.AttrEnum, Enum: ssot.NewEnum("WidgetKind", "WidgetKinds", "A")},
	}}
	repository := ssot.Attribute{Name: "git_repository", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true}}}
	from := ssot.Attribute{Name: "from", Type: ssot.AttrObject, Children: []ssot.Attribute{stage, repository}, Validations: []ssot.Validation{ssot.ExactlyOneOf(stage, repository)}}
	arms := ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{from}, nil, ssot.ModelExclusiveArms(), ssot.ModelVariableReference(&stage.Children[2]))).ExclusiveArms

	arm := armByName(t, arms, "from", "stage")
	require.True(t, arm.Block)
	require.Equal(t, []string{"id", "secret_variable_name", "path", "scopes", "kind"}, paramNames(arm), "required params come first")
	byName := map[string]ResourceConfigBuilderAttributeModel{}
	for _, param := range arm.Params {
		byName[param.Name] = param
	}
	require.Equal(t, "sdk.SchemaObjectIdentifier", byName["id"].SdkType)
	require.True(t, byName["id"].Required)
	require.Equal(t, "secret", byName["secret_variable_name"].JsonName, "the key stays the field name, only the argument is a variable name")
	require.Equal(t, "VariableReference", byName["secret_variable_name"].VariableMethod)
	require.Equal(t, "config", byName["secret_variable_name"].MethodImport)
	require.Equal(t, "[]string", byName["scopes"].AttributeType)
	require.Equal(t, "sdk.WidgetKind", byName["kind"].SdkType)
	require.False(t, byName["path"].Required)
	require.Equal(t, []string{"id"}, paramNames(armByName(t, arms, "from", "git_repository")))
}

func Test_ModelFromSsotObject_exclusiveArmsOfTheObject(t *testing.T) {
	share := ssot.Attribute{Name: "share", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}
	pkg := ssot.Attribute{Name: "application_package", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}
	bearer := ssot.Attribute{Name: "bearer", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "token", Type: ssot.AttrString, Required: true}}}
	oauth := ssot.Attribute{Name: "oauth", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "client_id", Type: ssot.AttrString, Required: true}}}
	obj := exclusiveArmsObject(
		[]ssot.Attribute{share, pkg, bearer, oauth},
		[]ssot.Validation{ssot.Conflicting(share, pkg), ssot.ExactlyOneOf(bearer, oauth), ssot.Conflicting(bearer, oauth)},
		ssot.ModelExclusiveArms(),
		ssot.ModelVariableReference(&bearer.Children[0]),
	)
	arms := ModelFromSsotObject(obj).ExclusiveArms

	require.Equal(t, []string{"bearer", "oauth"}, collections.Map(arms, func(arm ExclusiveArmModel) string { return arm.Name }), "a scalar arm keeps its own setter, and an arm in two groups is emitted once")
	require.Empty(t, arms[0].ParentName)
	require.Equal(t, "bearer", arms[0].Target())
}

func Test_ModelFromSsotObject_exclusiveArmsMultiline(t *testing.T) {
	fromString := ssot.Attribute{Name: "from_string", Type: ssot.AttrString}
	fromFile := ssot.Attribute{Name: "from_file", Type: ssot.AttrString}
	manifest := ssot.Attribute{Name: "manifest", Type: ssot.AttrObject, Children: []ssot.Attribute{fromString, fromFile}, Validations: []ssot.Validation{ssot.ExactlyOneOf(fromString, fromFile)}}
	arms := ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{manifest}, nil, ssot.ModelExclusiveArms(), ssot.ModelMultiline(&fromString))).ExclusiveArms
	require.Equal(t, "MultilineWrapperVariable", armByName(t, arms, "manifest", "from_string").Params[0].VariableMethod)
	require.Equal(t, "StringVariable", armByName(t, arms, "manifest", "from_file").Params[0].VariableMethod)
}

func Test_ModelFromSsotObject_exclusiveArmsPanics(t *testing.T) {
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	minutes := ssot.Attribute{Name: "minutes", Type: ssot.AttrInt}
	optionalId := ssot.Attribute{Name: "target", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"}
	blockWithOptionalId := ssot.Attribute{Name: "block", Type: ssot.AttrObject, Children: []ssot.Attribute{optionalId}}
	other := ssot.Attribute{Name: "other", Type: ssot.AttrString}

	t.Run("a block with a field beside the arms", func(t *testing.T) {
		schedule := ssot.Attribute{Name: "schedule", Type: ssot.AttrObject, Children: []ssot.Attribute{hours, minutes, {Name: "zone", Type: ssot.AttrString, Required: true}}, Validations: []ssot.Validation{ssot.ExactlyOneOf(hours, minutes)}}
		require.PanicsWithValue(t, `object "Widget": block "schedule" has fields besides the arms of its exclusive group`, func() {
			ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{schedule}, nil, ssot.ModelExclusiveArms()))
		})
	})

	t.Run("an optional identifier", func(t *testing.T) {
		outer := ssot.Attribute{Name: "outer", Type: ssot.AttrObject, Children: []ssot.Attribute{blockWithOptionalId, other}, Validations: []ssot.Validation{ssot.ExactlyOneOf(blockWithOptionalId, other)}}
		require.PanicsWithValue(t, `object "Widget": exclusive arm "block" field "target" is not supported by the model builder`, func() {
			ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{outer}, nil, ssot.ModelExclusiveArms()))
		})
	})

	t.Run("a collection that is not of strings", func(t *testing.T) {
		numbers := ssot.Attribute{Name: "block", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "numbers", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrInt}}}}
		outer := ssot.Attribute{Name: "outer", Type: ssot.AttrObject, Children: []ssot.Attribute{numbers, other}, Validations: []ssot.Validation{ssot.ExactlyOneOf(numbers, other)}}
		require.PanicsWithValue(t, `object "Widget": exclusive arm "block" field "numbers" is not supported by the model builder`, func() {
			ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{outer}, nil, ssot.ModelExclusiveArms()))
		})
	})
}

func Test_BuildersTemplate_exclusiveArms(t *testing.T) {
	stage := ssot.Attribute{Name: "stage", Type: ssot.AttrObject, Children: []ssot.Attribute{
		{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true},
		{Name: "secret", Type: ssot.AttrString, Required: true},
		{Name: "path", Type: ssot.AttrString},
		{Name: "scopes", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}},
		{Name: "kind", Type: ssot.AttrEnum, Enum: ssot.NewEnum("WidgetKind", "WidgetKinds", "A")},
		{Name: "tables", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"}},
	}}
	hours := ssot.Attribute{Name: "hours", Type: ssot.AttrInt}
	from := ssot.Attribute{Name: "from", Type: ssot.AttrObject, Children: []ssot.Attribute{stage, hours}, Validations: []ssot.Validation{ssot.ExactlyOneOf(stage, hours)}}
	bearer := ssot.Attribute{Name: "bearer", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "token", Type: ssot.AttrString, Required: true}}}
	oauth := ssot.Attribute{Name: "oauth", Type: ssot.AttrObject, Children: []ssot.Attribute{{Name: "client_id", Type: ssot.AttrString, Required: true}}}
	model := ModelFromSsotObject(exclusiveArmsObject([]ssot.Attribute{from, bearer, oauth}, []ssot.Validation{ssot.ExactlyOneOf(bearer, oauth)}, ssot.ModelExclusiveArms(), ssot.ModelVariableReference(&stage.Children[1])))

	var out strings.Builder
	require.NoError(t, BuildersTemplate.Execute(&out, model))
	generated := out.String()
	for _, expected := range []string{
		"func (w *WidgetModel) WithFromStage(id sdk.SchemaObjectIdentifier, secretVariableName string, path string, scopes []string, kind sdk.WidgetKind, tables []sdk.SchemaObjectIdentifier) *WidgetModel {",
		`"id": tfconfig.StringVariable(id.FullyQualifiedName()),`,
		`"secret": config.VariableReference(secretVariableName),`,
		`if path != "" {`,
		`armFields["path"] = tfconfig.StringVariable(path)`,
		"if len(scopes) > 0 {",
		"tfconfig.ListVariable(collections.Map(scopes, func(value string) tfconfig.Variable {",
		`if kind != "" {`,
		`armFields["kind"] = tfconfig.StringVariable(string(kind))`,
		"tfconfig.SetVariable(collections.Map(tables, func(value sdk.SchemaObjectIdentifier) tfconfig.Variable {",
		`map[string]tfconfig.Variable{"stage": armValue}`,
		"return w.WithFromValue(armValue)",
		"func (w *WidgetModel) WithFromHours(hours int) *WidgetModel {",
		"var armValue tfconfig.Variable = tfconfig.IntegerVariable(hours)",
		"func (w *WidgetModel) WithBearer(token string) *WidgetModel {",
		"return w.WithBearerValue(armValue)",
	} {
		require.Contains(t, generated, expected)
	}

	model.ExclusiveArms = nil
	out.Reset()
	require.NoError(t, BuildersTemplate.Execute(&out, model))
	require.NotContains(t, out.String(), "exclusive groups")
}
