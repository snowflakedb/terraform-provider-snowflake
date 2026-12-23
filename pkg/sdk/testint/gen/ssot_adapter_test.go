package gen

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

var thingMode = ssot.NewEnum("ThingMode", "ThingModes", "FAST", "SLOW")

// thingAttributes are the attributes of the synthetic thing, each with the SSOT value or the type that decides its test value.
type thingAttributes struct {
	name, comment, level, count, mode, enabled, monitor ssot.Attribute
	// state, owner, and createdOn are SHOW columns that are not request fields.
	state, owner, createdOn ssot.Attribute
}

func newThingAttributes() *thingAttributes {
	return &thingAttributes{
		name: ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
		// An optional attribute without a Snowflake default implies no value.
		comment: ssot.Attribute{Name: "comment", Type: ssot.AttrString, OptionalInShow: true},
		// A required int without Min is 1 on CREATE and 2 on SET, so SET changes it.
		level: ssot.Attribute{Name: "level", Type: ssot.AttrInt, Required: true},
		// An int with Min starts at Min.
		count: ssot.Attribute{Name: "count", Type: ssot.AttrInt, Min: new(3), HasSnowflakeDefault: true, Default: ssot.DefaultValue(3)},
		mode:  ssot.Attribute{Name: "mode", Type: ssot.AttrEnum, Enum: thingMode, HasSnowflakeDefault: true, TestValue: ssot.TestValue("FAST"), Default: ssot.DefaultValue("SLOW")},
		// A bool is the opposite of its default after UNSET, so the request changes it.
		enabled: ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, HasSnowflakeDefault: true, Default: ssot.DefaultValue(true)},
		// An identifier needs an existing object, so ext provides it.
		monitor:   ssot.Attribute{Name: "monitor", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"},
		state:     ssot.Attribute{Name: "state", Type: ssot.AttrString, Readonly: true},
		owner:     ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
		createdOn: ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	}
}

// thing is a synthetic object with a little of everything the generator reads.
func thing(a *thingAttributes, settings ...ssot.IntegrationTestsOption) ssot.Object {
	return ssot.Object{
		Name:             "Thing",
		NamePlural:       "Things",
		IdType:           "AccountObjectIdentifier",
		SupportsRenameTo: true,
		Attributes:       []ssot.Attribute{a.comment, a.level, a.count, a.mode, a.enabled, a.monitor},
		Create:           ssot.CreateSpec{Clauses: []*ssot.Attribute{&a.level, &a.comment, &a.count, &a.mode, &a.enabled, &a.monitor}},
		Alter: ssot.AlterSpec{Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(&a.level, &a.comment, &a.count, &a.mode, &a.enabled, &a.monitor),
			ssot.AlterUnset(&a.comment, &a.count, &a.mode, &a.enabled, &a.monitor),
		}},
		Show: ssot.OutputSpec{Columns: []*ssot.Attribute{&a.name, &a.comment, &a.level, &a.count, &a.mode, &a.enabled, &a.monitor}},
		Generators: []ssot.GeneratorOption{
			ssot.WithSdk(ssot.SdkDefineFromSsot(), ssot.SdkCreate(), ssot.SdkAlter(), ssot.SdkDrop(), ssot.SdkShow(ssot.SdkShowOptionalLike())),
			ssot.WithIntegrationTests(settings...),
		},
	}
}

// caseNames are the names of the cases of the model, in run order.
func caseNames(m Model) []string {
	return collections.Map(m.Cases, func(c Case) string { return c.Name })
}

// caseNamed is the case of the model with the name.
func caseNamed(m Model, name string) Case {
	i := slices.IndexFunc(m.Cases, func(c Case) bool { return c.Name == name })
	if i < 0 {
		panic(fmt.Sprintf("the model has no case %q", name))
	}
	return m.Cases[i]
}

// fieldNames are the names of the fields the request sets, in order.
func fieldNames(r Request) []string {
	return collections.Map(r.Fields, func(f Field) string { return f.Name })
}

func Test_ModelFromSsot_requirements(t *testing.T) {
	a := newThingAttributes()

	t.Run("the object must opt in", func(t *testing.T) {
		obj := thing(a)
		obj.Generators = obj.Generators[:1]
		require.PanicsWithValue(t, `object "Thing" is not enabled for integration tests generation`, func() { modelFromSsot(obj, nil) })
	})

	t.Run("a variant is generated with its base", func(t *testing.T) {
		base := thing(a)
		variant := thing(a)
		variant.Name = "ThingFast"
		variant.Variant = &ssot.ObjectVariant{Of: &base}
		require.PanicsWithValue(t, `object "ThingFast" is a variant; it is generated with its base`, func() { modelFromSsot(variant, nil) })
	})

	t.Run("the identifier type must be one the helpers can produce", func(t *testing.T) {
		obj := thing(a)
		obj.IdType = "SchemaObjectIdentifierWithArguments"
		require.PanicsWithValue(t, `object "Thing": identifier type "SchemaObjectIdentifierWithArguments" is not supported by the integration tests generator`, func() { modelFromSsot(obj, nil) })
	})

	t.Run("an enum whose only value is the default asks for the SSOT test value", func(t *testing.T) {
		b := newThingAttributes()
		b.mode.TestValue = nil
		b.mode.Enum = ssot.NewEnum("ThingMode", "ThingModes", "FAST")
		b.mode.Default = ssot.DefaultValue("FAST")
		require.PanicsWithValue(t, `object "Thing": attribute "mode" has no test value; add TestValue to its SSOT definition, with the documentation source`, func() { modelFromSsot(thing(b), nil) })
	})

	t.Run("a string that SET can clear is not supported yet", func(t *testing.T) {
		b := newThingAttributes()
		b.comment.CreateSql = ssot.StringParameter(ssot.AllowEmpty())
		require.PanicsWithValue(t, `object "Thing": attribute "comment" is a StringAllowEmpty, which the integration tests generator does not support yet`, func() { modelFromSsot(thing(b), nil) })
	})

	t.Run("no value needs a column that can be empty", func(t *testing.T) {
		b := newThingAttributes()
		b.count.HasSnowflakeDefault = false
		b.count.Default = nil
		require.PanicsWithValue(t, `object "Thing": attribute "count" implies no value, but its column has no HasNo method and is not a plain string`, func() { modelFromSsot(thing(b), nil) })
	})

	t.Run("no value of a plain string is an empty string", func(t *testing.T) {
		b := newThingAttributes()
		b.comment.OptionalInShow = false
		variant := modelFromSsot(thing(b), nil).Variants[0]
		require.Contains(t, variant.BasicCreate.Expected, ExpectedAssertion{Column: "Comment", Value: &Value{Literal: `""`}})
		require.Contains(t, variant.Alter.AfterUnset.Expected, ExpectedAssertion{Column: "Comment", Value: &Value{Literal: `""`}})
	})

	t.Run("no value of an account object identifier is HasNo", func(t *testing.T) {
		b := newThingAttributes()
		variant := modelFromSsot(thing(b), nil).Variants[0]
		require.Contains(t, variant.BasicCreate.Expected, ExpectedAssertion{Column: "Monitor"})
		require.Contains(t, variant.Alter.AfterUnset.Expected, ExpectedAssertion{Column: "Monitor"})
	})

	t.Run("an attribute with a Snowflake default and no Default is left to ext", func(t *testing.T) {
		b := newThingAttributes()
		b.monitor.HasSnowflakeDefault = true
		variant := modelFromSsot(thing(b), nil).Variants[0]
		require.Contains(t, variant.BasicCreate.Unresolved, "Monitor")
		require.Contains(t, variant.Alter.AfterUnset.Unresolved, "Monitor")
	})
}

func Test_ModelFromSsot_values(t *testing.T) {
	m := modelFromSsot(thing(newThingAttributes(), ssot.IntegrationTestsAccountLevel()), nil)
	variant := m.Variants[0]

	t.Run("names, build tag, and SDK methods", func(t *testing.T) {
		require.Equal(t, "things", m.Prefix)
		require.Equal(t, "account_level_tests", m.BuildTag)
		require.Equal(t, "CreateThingRequest", variant.CreateRequest)
		require.Equal(t, "Create", variant.CreateMethod)
		require.Equal(t, "Alter", variant.AlterMethod)
	})

	t.Run("the complete create sends every optional field with a value from the SSOT, its type, or a fixture", func(t *testing.T) {
		require.Equal(t, []Field{
			{Name: "Comment", Value: Value{Literal: "random.Comment()"}},
			{Name: "Count", Value: Value{Literal: "4"}},
			{Name: "Mode", Value: Value{Literal: "sdk.ThingModeFast"}},
			{Name: "Enabled", Value: Value{Literal: "false"}},
			{Name: "Monitor", Value: Value{Fixture: &Fixture{Field: "Monitor", Type: "AccountObjectIdentifier", SdkType: true}}},
		}, variant.CompleteCreate.Fields)
		require.Equal(t, []Fixture{{Field: "Monitor", Type: "AccountObjectIdentifier", SdkType: true}}, m.Fixtures)
	})

	t.Run("the columns of the fields a create sends are asserted with the request, and the other columns are left to ext", func(t *testing.T) {
		require.Equal(t, []Assertion{
			{Column: "Comment", Field: "Comment", Shape: AssertPointer},
			{Column: "Level", Field: "Level", Shape: AssertValue},
			{Column: "Count", Field: "Count", Shape: AssertPointer},
			{Column: "Mode", Field: "Mode", Shape: AssertPointer},
			{Column: "Enabled", Field: "Enabled", Shape: AssertPointer},
			{Column: "Monitor", Field: "Monitor", Shape: AssertPointer},
		}, variant.CompleteCreate.Assertions)
		require.Equal(t, []Assertion{{Column: "Level", Field: "Level", Shape: AssertValue}}, variant.BasicCreate.Assertions, "the basic create sends the required fields")
		require.Equal(t, []ExpectedAssertion{
			{Column: "Comment"},
			{Column: "Count", Value: &Value{Literal: "3"}},
			{Column: "Mode", Value: &Value{Literal: "sdk.ThingModeSlow"}},
			{Column: "Enabled", Value: &Value{Literal: "true"}},
			{Column: "Monitor"},
		}, variant.BasicCreate.Expected, "a column the basic create does not send has its Default, or no value without a Snowflake default")
		require.Empty(t, variant.BasicCreate.Unresolved)
		require.Empty(t, variant.CompleteCreate.Unresolved)
	})

	t.Run("the name is asserted with the identifier", func(t *testing.T) {
		require.Equal(t, []IdentityAssertion{{Column: "Name", Part: "Name"}}, variant.BasicCreate.Identity)
		require.Equal(t, variant.BasicCreate.Identity, variant.CompleteCreate.Identity)
		require.Empty(t, variant.Alter.Set.Identity, "SET does not change the identifier")
	})

	t.Run("SET changes what CREATE sends", func(t *testing.T) {
		require.Contains(t, variant.Alter.Set.Fields, Field{Name: "Level", Value: Value{Literal: "2"}})
		require.Contains(t, variant.Alter.Set.Fields, Field{Name: "Count", Value: Value{Literal: "5"}})
		require.Equal(t, []string{"Level"}, variant.Alter.ChangedFields)
	})

	t.Run("the state after UNSET comes only from expected values", func(t *testing.T) {
		require.Equal(t, []string{"Comment", "Count", "Mode", "Enabled", "Monitor"}, variant.Alter.UnsetFields)
		require.Equal(t, []ExpectedAssertion{
			{Column: "Comment"},
			{Column: "Count", Value: &Value{Literal: "3"}},
			{Column: "Mode", Value: &Value{Literal: "sdk.ThingModeSlow"}},
			{Column: "Enabled", Value: &Value{Literal: "true"}},
			{Column: "Monitor"},
		}, variant.Alter.AfterUnset.Expected)
		require.Empty(t, variant.Alter.AfterUnset.Unresolved)
	})

	t.Run("rename is a case of an object that supports it", func(t *testing.T) {
		require.True(t, m.Operations.Rename)
		require.Contains(t, caseNames(m), "AlterRename")
		require.Contains(t, caseNames(m), "AlterSetUnsetAll")
	})
}

func Test_ModelFromSsot_valuesAvoidDefaults(t *testing.T) {
	sent := func(fields []Field, name string) string {
		i := slices.IndexFunc(fields, func(f Field) bool { return f.Name == name })
		require.GreaterOrEqual(t, i, 0, name)
		return fields[i].Value.Literal
	}

	t.Run("an int sends one more than its Default, and SET one more again", func(t *testing.T) {
		b := newThingAttributes()
		b.count.Default = ssot.DefaultValue(8)
		variant := modelFromSsot(thing(b), nil).Variants[0]
		require.Equal(t, "9", sent(variant.CompleteCreate.Fields, "Count"))
		require.Equal(t, "10", sent(variant.Alter.Set.Fields, "Count"))
	})

	t.Run("an int whose Default is its Max goes below the Default", func(t *testing.T) {
		b := newThingAttributes()
		b.count.Min, b.count.Max = new(1), new(8)
		b.count.Default = ssot.DefaultValue(8)
		variant := modelFromSsot(thing(b), nil).Variants[0]
		require.Equal(t, "7", sent(variant.CompleteCreate.Fields, "Count"))
		require.Equal(t, "6", sent(variant.Alter.Set.Fields, "Count"))
	})

	t.Run("an enum sends its first value that is not a default", func(t *testing.T) {
		b := newThingAttributes()
		b.mode.TestValue = nil
		b.mode.Default = ssot.DefaultValue("FAST")
		variant := modelFromSsot(thing(b), nil).Variants[0]
		require.Equal(t, "sdk.ThingModeSlow", sent(variant.CompleteCreate.Fields, "Mode"))
		require.Equal(t, "sdk.ThingModeSlow", sent(variant.Alter.Set.Fields, "Mode"))
	})

	t.Run("a bool sends the opposite of its Default", func(t *testing.T) {
		b := newThingAttributes()
		b.enabled.Default = ssot.DefaultValue(false)
		require.Equal(t, "true", sent(modelFromSsot(thing(b), nil).Variants[0].CompleteCreate.Fields, "Enabled"))
	})
}

// withUnsetFallback makes count an unset fallback: 5 after a CREATE that does not send it, and another value after UNSET.
func withUnsetFallback(a *thingAttributes) *thingAttributes {
	a.count.OptionalInShow = true
	a.count.Default = ssot.DefaultValue(5)
	a.count.UpdateMapping = ssot.IntAttributeWithSpecialDefaultUnsetFallbackUpdate("5")
	return a
}

func Test_ModelFromSsot_invalidUnset(t *testing.T) {
	m := modelFromSsot(thing(withUnsetFallback(newThingAttributes())), nil)
	variant := m.Variants[0]

	t.Run("UNSET leaves out a field with an unset fallback, and SET keeps it", func(t *testing.T) {
		require.NotContains(t, variant.Alter.UnsetFields, "Count")
		require.NotContains(t, collections.Map(variant.Alter.AfterUnset.Expected, func(a ExpectedAssertion) string { return a.Column }), "Count")
		require.Contains(t, fieldNames(variant.Alter.Set), "Count")
		require.Contains(t, variant.Alter.Set.Assertions, Assertion{Column: "Count", Field: "Count", Shape: AssertPointer})
	})

	t.Run("the field has an alter invalid unset case, with its Default after CREATE and left to ext after UNSET", func(t *testing.T) {
		require.Equal(t, []InvalidUnset{{
			Case:   "AlterInvalidUnsetCount",
			Field:  "Count",
			Create: Request{Expected: []ExpectedAssertion{{Column: "Count", Value: &Value{Literal: "5"}}}},
			Unset:  Request{Unresolved: []string{"Count"}},
		}}, variant.Alter.InvalidUnsets)
		i := slices.IndexFunc(m.Cases, func(c Case) bool { return c.Name == "AlterInvalidUnsetCount" })
		require.Equal(t, "AlterSetUnsetAll", m.Cases[i-1].Name, "it follows the alter case")
		require.Equal(t, KindInvalidUnset, m.Cases[i].Kind)
		require.Equal(t, []Field{{Name: "Count", Value: Value{Literal: "true"}}}, m.Cases[i].Steps[1].Request.Fields)
	})

	t.Run("the case can be excluded", func(t *testing.T) {
		a := withUnsetFallback(newThingAttributes())
		m := modelFromSsot(thing(a, ssot.IntegrationTestsExclude(ssot.CaseAlterInvalidUnset.ForAttribute(&a.count), "reason")), nil)
		require.Equal(t, "reason", caseNamed(m, "AlterInvalidUnsetCount").Skip)
	})

	t.Run("the case needs an assertion after CREATE", func(t *testing.T) {
		a := withUnsetFallback(newThingAttributes())
		a.count.Default = nil
		require.PanicsWithValue(t, `object "Thing": attribute "count" has an unset fallback, so its alter invalid unset case asserts its SHOW column with the Default after CREATE, which the generator cannot`, func() { modelFromSsot(thing(a), nil) })
	})
}

func Test_ModelFromSsot_settings(t *testing.T) {
	a := newThingAttributes()

	t.Run("a skipped field is left out of every request, and its column has the Default after a create", func(t *testing.T) {
		b := newThingAttributes()
		b.count.Default = ssot.DefaultValue(3)
		m := modelFromSsot(thing(b, ssot.IntegrationTestsSkipField(&b.count, "Snowflake rejects it in UNSET")), nil)
		variant := m.Variants[0]
		require.NotContains(t, fieldNames(variant.CompleteCreate), "Count")
		require.NotContains(t, fieldNames(variant.Alter.Set), "Count")
		require.NotContains(t, variant.Alter.UnsetFields, "Count")
		require.Contains(t, variant.CompleteCreate.Expected, ExpectedAssertion{Column: "Count", Value: &Value{Literal: "3"}})
		require.NotContains(t, collections.Map(variant.Alter.Set.Assertions, func(a Assertion) string { return a.Column }), "Count")
	})

	t.Run("a skip must leave something out", func(t *testing.T) {
		state := ssot.Attribute{Name: "state", Type: ssot.AttrString, Readonly: true}
		require.PanicsWithValue(t, `object "Thing": the field "state" is skipped, but no generated request has it`, func() {
			modelFromSsot(thing(a, ssot.IntegrationTestsSkipField(&state, "reason")), nil)
		})
	})

	t.Run("a required field cannot be skipped", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Thing": the required CREATE field Level cannot be skipped`, func() {
			modelFromSsot(thing(a, ssot.IntegrationTestsSkipField(&a.level, "reason")), nil)
		})
	})

	t.Run("a custom method replaces the generated one", func(t *testing.T) {
		m := modelFromSsot(thing(a,
			ssot.IntegrationTestsUseMethod(ssot.IntegrationTestOperationAlter, "AlterWithSuspend"),
			ssot.IntegrationTestsUseMethod(ssot.IntegrationTestOperationCreate, "CreatePreservingSession"),
		), nil)
		require.Equal(t, "CreatePreservingSession", m.Variants[0].CreateMethod)
		require.Equal(t, "AlterWithSuspend", m.Variants[0].AlterMethod)
	})

	t.Run("an excluded case keeps its reason, and the object must have it", func(t *testing.T) {
		m := modelFromSsot(thing(a, ssot.IntegrationTestsExclude(ssot.CaseShowLike, "LIKE is ignored")), nil)
		require.Equal(t, "LIKE is ignored", caseNamed(m, "ShowLike").Skip)
		require.Empty(t, caseNamed(m, "ShowBasic").Skip)
		require.PanicsWithValue(t, `integration test case "DescribeMissing" is excluded or manual, but the object does not have it`, func() {
			modelFromSsot(thing(a, ssot.IntegrationTestsExclude(ssot.CaseDescribeMissing, "reason")), nil)
		})
	})

	t.Run("a manual case keeps its reason, and the object must have it", func(t *testing.T) {
		m := modelFromSsot(thing(a, ssot.IntegrationTestsManualCase(ssot.CaseShowLike, "LIKE is ignored")), nil)
		require.Equal(t, Case{Name: "ShowLike", Kind: KindCustom, Manual: "LIKE is ignored"}, caseNamed(m, "ShowLike"))
		require.PanicsWithValue(t, `integration test case "DescribeMissing" is excluded or manual, but the object does not have it`, func() {
			modelFromSsot(thing(a, ssot.IntegrationTestsManualCase(ssot.CaseDescribeMissing, "reason")), nil)
		})
	})

	t.Run("cases follow the capabilities of the SDK", func(t *testing.T) {
		m := modelFromSsot(thing(a), nil)
		require.Equal(t, []string{
			"CreateBasic", "CreateComplete", "AlterSetUnsetAll", "AlterRename",
			"DropExisting", "DropMissing", "DropIfExistsMissing", "DropSafelyExisting", "DropSafelyMissing",
			"ShowBasic", "ShowLike", "ShowByIDMissing", "ShowByIDSafelyMissing",
		}, caseNames(m))
	})

	t.Run("a request that sends conflicting attributes is rejected", func(t *testing.T) {
		obj := thing(a)
		obj.Validations = []ssot.Validation{ssot.Conflicting(a.count, a.mode)}
		require.PanicsWithValue(t,
			`object "Thing": the generated CREATE request would send conflicting attributes Count, Mode; leave one out with IntegrationTestsSkipField and cover it with an additional case`,
			func() { modelFromSsot(obj, nil) })

		obj.Generators = append(obj.Generators, ssot.WithIntegrationTests(
			ssot.IntegrationTestsSkipField(&a.mode, "it conflicts with count"),
		))
		require.NotPanics(t, func() { modelFromSsot(obj, nil) })
	})
}

// parametrized is a synthetic object at the WAREHOUSE level of the catalog: the generator reads the catalog parameters of
// the level its name gives.
func parametrized(sdkOpts ...ssot.SdkOption) ssot.Object {
	a := newThingAttributes()
	return ssot.Object{
		Name:       "Warehouse",
		NamePlural: "Warehouses",
		IdType:     "AccountObjectIdentifier",
		Attributes: []ssot.Attribute{a.comment},
		Create:     ssot.CreateSpec{Clauses: []*ssot.Attribute{&a.comment, ssot.Parameters}},
		Alter: ssot.AlterSpec{Clauses: []ssot.AlterClause{
			ssot.AlterSet(&a.comment, ssot.Parameters),
			ssot.AlterUnset(&a.comment, ssot.Parameters),
		}},
		Show: ssot.OutputSpec{Columns: []*ssot.Attribute{&a.name, &a.comment}},
		Generators: []ssot.GeneratorOption{
			ssot.WithSdk(append([]ssot.SdkOption{ssot.SdkDefineFromSsot(), ssot.SdkCreate(), ssot.SdkAlter(), ssot.SdkDrop(), ssot.SdkShow()}, sdkOpts...)...),
			ssot.WithObjectParametersAssert(),
			ssot.WithIntegrationTests(),
		},
	}
}

func Test_ModelFromSsot_parameters(t *testing.T) {
	m := modelFromSsot(parametrized(ssot.SdkShowParameters()), nil)
	variant := m.Variants[0]

	t.Run("the catalog parameters of the level are request fields, asserted at the level of the object", func(t *testing.T) {
		require.Equal(t, []ParameterAssertion{
			{Name: "MaxConcurrencyLevel", Level: "Warehouse"},
			{Name: "StatementQueuedTimeoutInSeconds", Level: "Warehouse"},
			{Name: "StatementTimeoutInSeconds", Level: "Warehouse"},
		}, variant.CompleteCreate.Parameters)
		require.Equal(t, variant.CompleteCreate.Parameters, variant.Alter.Set.Parameters)
		require.Contains(t, fieldNames(variant.CompleteCreate), "MaxConcurrencyLevel")
		require.Contains(t, render(t, m), "Parameters: objectparametersassert.WarehouseParameters(t, id).\n")
	})

	t.Run("UNSET sends every parameter and restores the state after the basic create", func(t *testing.T) {
		require.Contains(t, variant.Alter.UnsetFields, "StatementTimeoutInSeconds")
		require.Equal(t, []string{
			"WarehouseParameterMaxConcurrencyLevel",
			"WarehouseParameterStatementQueuedTimeoutInSeconds",
			"WarehouseParameterStatementTimeoutInSeconds",
		}, variant.Alter.UnsetParameters)
	})

	t.Run("the assertions of UNSET need SHOW PARAMETERS", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Warehouse": the generated UNSET of parameters needs the SDK ShowParameters`, func() { modelFromSsot(parametrized(), nil) })
	})

	t.Run("the assertions of the parameters need the object parameters assertions", func(t *testing.T) {
		obj := parametrized(ssot.SdkShowParameters())
		obj.Generators = slices.DeleteFunc(slices.Clone(obj.Generators), func(g ssot.GeneratorOption) bool {
			return ssot.ObjectGenerators(g).ObjectParametersAssert.Enabled
		})
		require.PanicsWithValue(t, `object "Warehouse": the generated requests send parameters, so the object needs WithObjectParametersAssert`, func() { modelFromSsot(obj, nil) })
	})
}

func Test_ModelFromSsot_variants(t *testing.T) {
	a := newThingAttributes()
	base := thing(a, ssot.IntegrationTestsAccountLevel())

	// A variant lists its own copies of the attributes, such as its SHOW columns.
	fastComment := a.comment
	fastColumn := a.comment
	variant := ssot.Object{
		Name:       "ThingFast",
		NamePlural: "Things",
		IdType:     "AccountObjectIdentifier",
		Variant:    &ssot.ObjectVariant{Of: &base, RequestObjectName: "FastThing"},
		Attributes: []ssot.Attribute{fastComment},
		Create:     ssot.CreateSpec{Clauses: []*ssot.Attribute{&fastComment}},
		Alter:      ssot.AlterSpec{Clauses: []ssot.AlterClause{ssot.AlterSet(&fastComment), ssot.AlterUnset(&fastComment)}},
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&fastColumn}},
		Generators: []ssot.GeneratorOption{
			ssot.WithIntegrationTests(
				ssot.IntegrationTestsExclude(ssot.CaseCreateComplete, "a fast thing cannot be complete"),
				ssot.IntegrationTestsUseMethod(ssot.IntegrationTestOperationAlter, "AlterFastWithSuspend"),
			),
		},
	}
	m := modelFromSsot(base, []ssot.Object{variant})

	t.Run("the variant is a variant with its own requests and methods", func(t *testing.T) {
		require.Equal(t, []string{"", "Fast"}, collections.Map(m.Variants, func(r Variant) string { return r.Name }))
		fast := m.Variants[1]
		require.Equal(t, "ThingFast", fast.ShowAssert)
		require.Equal(t, "CreateFastThingRequest", fast.CreateRequest)
		require.Equal(t, "AlterFastThingRequest", fast.AlterRequest)
		require.Equal(t, "CreateFast", fast.CreateMethod)
		require.Equal(t, "AlterFastWithSuspend", fast.AlterMethod)
		require.Equal(t, "ThingFastSetRequest", fast.Alter.SetRequest)
	})

	t.Run("its columns are found by attribute name", func(t *testing.T) {
		require.Equal(t, []Assertion{{Column: "Comment", Field: "Comment", Shape: AssertPointer}}, m.Variants[1].CompleteCreate.Assertions)
	})

	t.Run("create and alter set/unset are cases of each variant, and the others are cases of the object", func(t *testing.T) {
		require.Contains(t, caseNames(m), "CreateBasicFast")
		require.Contains(t, caseNames(m), "CreateCompleteFast")
		require.Contains(t, caseNames(m), "AlterSetUnsetAllFast")
		require.NotContains(t, caseNames(m), "AlterRenameFast")
		require.NotContains(t, caseNames(m), "DropExistingFast")
	})

	t.Run("exclusions of the variant name its cases", func(t *testing.T) {
		require.Equal(t, "a fast thing cannot be complete", caseNamed(m, "CreateCompleteFast").Skip)
		require.Empty(t, caseNamed(m, "CreateComplete").Skip)
	})

	t.Run("a variant that does not opt in is left out", func(t *testing.T) {
		variant.Generators = nil
		require.Len(t, modelFromSsot(base, []ssot.Object{variant}).Variants, 1)
	})
}

func Test_ModelFromSsot_variantExpectedValues(t *testing.T) {
	a := newThingAttributes()
	a.count.Default = ssot.DefaultValue(3)
	a.mode.Default = ssot.DefaultValue("SLOW")
	base := thing(a)

	// The variant reads the SHOW columns of its base, and has attributes of its own with their names.
	fastComment := a.comment
	fastCount := ssot.Attribute{Name: "count", Type: ssot.AttrInt, Default: ssot.DefaultValue(5)}
	fastMode := ssot.Attribute{Name: "mode", Type: ssot.AttrString, FixedValue: "FAST"}
	variant := ssot.Object{
		Name:       "ThingFast",
		NamePlural: "Things",
		IdType:     "AccountObjectIdentifier",
		Variant:    &ssot.ObjectVariant{Of: &base, RequestObjectName: "FastThing"},
		Attributes: []ssot.Attribute{fastComment, fastCount, fastMode},
		Create:     ssot.CreateSpec{Clauses: []*ssot.Attribute{&fastComment}},
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&a.name, &a.comment, &a.count, &a.mode}},
		Generators: []ssot.GeneratorOption{ssot.WithIntegrationTests()},
	}
	m := modelFromSsot(base, []ssot.Object{variant})

	require.Equal(t, []ExpectedAssertion{
		{Column: "Comment"},
		{Column: "Count", Value: &Value{Literal: "5"}},
		{Column: "Mode", Value: &Value{Literal: "sdk.ThingModeFast"}},
	}, m.Variants[1].BasicCreate.Expected, "the attributes of the variant decide, with a Default, a FixedValue, or no value")
	require.Contains(t, m.Variants[0].BasicCreate.Expected, ExpectedAssertion{Column: "Mode", Value: &Value{Literal: "sdk.ThingModeSlow"}}, "the base keeps the expected values of its columns")
}

func Test_ModelFromSsot_variantExpectedValueOfTheShowEnum(t *testing.T) {
	a := newThingAttributes()
	// SHOW reads the SDK enum, which has a value the resource does not set.
	a.mode.ShowEnum = ssot.NewEnum("ThingMode", "ThingModes", "FAST", "SLOW", "TURBO")
	base := thing(a)

	turboComment := a.comment
	turboMode := ssot.Attribute{Name: "mode", Type: ssot.AttrString, FixedValue: "TURBO"}
	variant := ssot.Object{
		Name:       "ThingTurbo",
		NamePlural: "Things",
		IdType:     "AccountObjectIdentifier",
		Variant:    &ssot.ObjectVariant{Of: &base, RequestObjectName: "TurboThing"},
		Attributes: []ssot.Attribute{turboComment, turboMode},
		Create:     ssot.CreateSpec{Clauses: []*ssot.Attribute{&turboComment}},
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&a.name, &a.mode}},
		Generators: []ssot.GeneratorOption{ssot.WithIntegrationTests()},
	}
	m := modelFromSsot(base, []ssot.Object{variant})

	require.Contains(t, m.Variants[1].BasicCreate.Expected, ExpectedAssertion{Column: "Mode", Value: &Value{Literal: "sdk.ThingModeTurbo"}})
}

func Test_catalog(t *testing.T) {
	var cases []ssot.IntegrationTestCase
	for i, row := range catalog {
		if row.PerField != nil {
			require.Equal(t, ssot.CaseAlterInvalidUnset, row.Case)
			require.Equal(t, ssot.CaseAlterSetUnsetAll, catalog[i-1].Case, "the alter invalid unset cases follow the alter case")
			continue
		}
		cases = append(cases, row.Case)
	}
	require.Equal(t, ssot.IntegrationTestCases, cases, "the catalog has the cases of the SSOT catalog, in its order")
}
