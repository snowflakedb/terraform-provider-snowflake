package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ValidateObject_testValues(t *testing.T) {
	family := NewEnum("Family", "Families", "SMALL", "LARGE")
	tests := []struct {
		name   string
		attr   Attribute
		panics bool
	}{
		{name: "int within bounds", attr: Attribute{Name: "n", Type: AttrInt, Min: new(1), TestValue: TestValue(1)}},
		{name: "int below Min", attr: Attribute{Name: "n", Type: AttrInt, Min: new(1), TestValue: TestValue(0)}, panics: true},
		{name: "int above Max", attr: Attribute{Name: "n", Type: AttrInt, Max: new(5), Default: DefaultValue(6)}, panics: true},
		{name: "bool default", attr: Attribute{Name: "b", Type: AttrBool, Default: DefaultValue(true)}},
		{name: "bool as string", attr: Attribute{Name: "b", Type: AttrBool, Default: DefaultValue("true")}, panics: true},
		{name: "enum value", attr: Attribute{Name: "e", Type: AttrEnum, Enum: family, TestValue: TestValue("SMALL")}},
		{name: "enum unknown value", attr: Attribute{Name: "e", Type: AttrEnum, Enum: family, TestValue: TestValue("HUGE")}, panics: true},
		{name: "scalar with two items", attr: Attribute{Name: "e", Type: AttrEnum, Enum: family, TestValue: TestValue("SMALL", "LARGE")}, panics: true},
		{name: "list of enums", attr: Attribute{Name: "l", Type: AttrList, Elem: &Attribute{Type: AttrEnum, Enum: family}, TestValue: TestValue("SMALL", "LARGE")}},
		{name: "empty", attr: Attribute{Name: "s", Type: AttrString, TestValue: TestValue()}, panics: true},
		{name: "default", attr: Attribute{Name: "n", Type: AttrInt, Default: DefaultValue(600)}},
		{name: "default of another type", attr: Attribute{Name: "n", Type: AttrInt, Default: DefaultValue("600")}, panics: true},
		{name: "not empty string", attr: Attribute{Name: "s", Type: AttrString, Default: NotEmptyValue()}},
		{name: "not empty time", attr: Attribute{Name: "t", Type: AttrTime, Default: NotEmptyValue()}},
		{name: "not empty int", attr: Attribute{Name: "n", Type: AttrInt, Default: NotEmptyValue()}, panics: true},
		{name: "not empty sent", attr: Attribute{Name: "s", Type: AttrString, TestValue: NotEmptyValue()}, panics: true},
		{name: "one of enum values", attr: Attribute{Name: "e", Type: AttrEnum, Enum: family, Default: OneOfValues("SMALL", "LARGE")}},
		{name: "one of a single value", attr: Attribute{Name: "e", Type: AttrEnum, Enum: family, Default: OneOfValues("SMALL")}, panics: true},
		{name: "one of unknown values", attr: Attribute{Name: "e", Type: AttrEnum, Enum: family, Default: OneOfValues("SMALL", "HUGE")}, panics: true},
		{name: "one of list", attr: Attribute{Name: "l", Type: AttrList, Elem: &Attribute{Type: AttrEnum, Enum: family}, Default: OneOfValues("SMALL", "LARGE")}, panics: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validate := func() { ValidateObject(Object{Name: "Pool", Attributes: []Attribute{tt.attr}}) }
			if tt.panics {
				require.Panics(t, validate)
			} else {
				require.NotPanics(t, validate)
			}
		})
	}
}

func Test_ValidateObject_integrationTests(t *testing.T) {
	object := func(opts ...GeneratorOption) Object {
		return Object{Name: "Pool", Generators: opts}
	}

	t.Run("needs SdkDefineFromSsot", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Pool": integration tests need SdkDefineFromSsot, because the cases are built from the SDK the SSOT defines`, func() {
			ValidateObject(object(WithIntegrationTests()))
		})
	})

	t.Run("exclusion needs a reason", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Pool": excluded integration test case "ShowLimit" needs a reason`, func() {
			ValidateObject(object(WithSdk(SdkDefineFromSsot()), WithIntegrationTests(IntegrationTestsExclude(CaseShowLimit, ""))))
		})
	})

	t.Run("exclusion must be in the catalog", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Pool": excluded integration test case "Nope" is not in the catalog`, func() {
			ValidateObject(object(WithSdk(SdkDefineFromSsot()), WithIntegrationTests(IntegrationTestsExclude("Nope", "reason"))))
		})
	})

	t.Run("manual case needs a reason, is in the catalog, and is not excluded", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Pool": manual integration test case "ShowStartsWith" needs a reason`, func() {
			ValidateObject(object(WithSdk(SdkDefineFromSsot()), WithIntegrationTests(IntegrationTestsManualCase(CaseShowStartsWith, ""))))
		})
		require.PanicsWithValue(t, `object "Pool": manual integration test case "ShowStartsWithFast" is not in the catalog`, func() {
			ValidateObject(object(WithSdk(SdkDefineFromSsot()), WithIntegrationTests(IntegrationTestsManualCase(CaseShowStartsWith.ForVariant("Fast"), "reason"))))
		})
		require.PanicsWithValue(t, `object "Pool": integration test case "ShowStartsWith" is both excluded and manual`, func() {
			ValidateObject(object(WithSdk(SdkDefineFromSsot()), WithIntegrationTests(IntegrationTestsExclude(CaseShowStartsWith, "reason"), IntegrationTestsManualCase(CaseShowStartsWith, "reason"))))
		})
	})

	t.Run("settings without the generator", func(t *testing.T) {
		require.Panics(t, func() {
			ValidateObject(object(func(g *Generators) { g.IntegrationTests.AccountLevel = true }))
		})
		require.Panics(t, func() {
			ValidateObject(object(func(g *Generators) {
				g.IntegrationTests.ManualCases = map[IntegrationTestCase]string{CaseShowStartsWith: "reason"}
			}))
		})
	})

	t.Run("valid", func(t *testing.T) {
		require.NotPanics(t, func() {
			ValidateObject(object(WithSdk(SdkDefineFromSsot()), WithIntegrationTests(
				IntegrationTestsAccountLevel(),
				IntegrationTestsExclude(CaseShowLimit, "SHOW ignores LIMIT"),
				IntegrationTestsManualCase(CaseShowStartsWith, "SHOW ignores STARTS WITH"),
			)))
		})
	})
}

func Test_ValidateObject_integrationTestsFactsAndOptions(t *testing.T) {
	sdkGenerated := WithSdk(SdkDefineFromSsot())

	t.Run("no value cannot be stated", func(t *testing.T) {
		const message = `object "Pool": attribute "c": no value is implied for an optional attribute without HasSnowflakeDefault and cannot be stated; remove it, and use DefaultValue("") for a read-only string that is empty`
		require.PanicsWithValue(t, message, func() {
			ValidateObject(Object{Name: "Pool", Attributes: []Attribute{{Name: "c", Type: AttrString, Default: &TestValueSpec{None: true}}}})
		})
		readOnly := Attribute{Name: "c", Type: AttrString, Readonly: true, Default: &TestValueSpec{None: true}}
		require.PanicsWithValue(t, message, func() {
			ValidateObject(Object{Name: "Pool", Show: OutputSpec{Columns: []*Attribute{&readOnly}}})
		})
		require.PanicsWithValue(t, message, func() {
			ValidateObject(Object{Name: "Pool", Attributes: []Attribute{{Name: "c", Type: AttrString, TestValue: &TestValueSpec{None: true}}}})
		})
	})

	t.Run("the expected values of a column that is not an attribute are validated", func(t *testing.T) {
		state := Attribute{Name: "state", Type: AttrString, Readonly: true, Default: DefaultValue(1)}
		require.PanicsWithValue(t, `object "Pool": attribute "state" Default: 1 is not a string`, func() {
			ValidateObject(Object{Name: "Pool", Show: OutputSpec{Columns: []*Attribute{&state}}})
		})
	})

	t.Run("a skipped field needs a reason", func(t *testing.T) {
		attr := Attribute{Name: "c", Type: AttrString}
		require.PanicsWithValue(t, `object "Pool": a skipped integration tests field needs an attribute and a reason`, func() {
			ValidateObject(Object{Name: "Pool", Generators: []GeneratorOption{sdkGenerated, WithIntegrationTests(IntegrationTestsSkipField(&attr, ""))}})
		})
		require.NotPanics(t, func() {
			ValidateObject(Object{Name: "Pool", Generators: []GeneratorOption{sdkGenerated, WithIntegrationTests(IntegrationTestsSkipField(&attr, "Snowflake rejects it"))}})
		})
	})

	t.Run("a skipped field keeps its attribute and reason", func(t *testing.T) {
		attr := Attribute{Name: "c", Type: AttrString}
		g := ObjectGenerators(WithIntegrationTests(IntegrationTestsSkipField(&attr, "Snowflake rejects it in UNSET")))
		require.Equal(t, []IntegrationTestsSkip{{Attribute: &attr, Reason: "Snowflake rejects it in UNSET"}}, g.IntegrationTests.SkippedFields)
	})

	t.Run("a method must be declared as a custom interface method", func(t *testing.T) {
		withMethod := func(methods ...CustomInterfaceMethodSpec) Object {
			return Object{
				Name:                   "Pool",
				IdType:                 "AccountObjectIdentifier",
				CustomInterfaceMethods: methods,
				Generators:             []GeneratorOption{sdkGenerated, WithIntegrationTests(IntegrationTestsUseMethod(IntegrationTestOperationAlter, "AlterWithSuspend"))},
			}
		}
		require.Panics(t, func() { ValidateObject(withMethod()) })
		require.NotPanics(t, func() { ValidateObject(withMethod(CustomInterfaceMethodSpec{Name: "AlterWithSuspend"})) })
	})

	t.Run("an exclusion can name the case of a variant", func(t *testing.T) {
		exclude := IntegrationTestsExclude(CaseCreateComplete.ForVariant("Fast"), "reason")
		withVariants := Object{Name: "Pool", BaseVariant: &BaseVariant{}, Generators: []GeneratorOption{sdkGenerated, WithIntegrationTests(exclude)}}
		require.NotPanics(t, func() { ValidateObject(withVariants) })
		withoutVariants := Object{Name: "Pool", Generators: []GeneratorOption{sdkGenerated, WithIntegrationTests(exclude)}}
		require.Panics(t, func() { ValidateObject(withoutVariants) })
	})

	withUnsetFallback := func(def *TestValueSpec, options ...IntegrationTestsOption) Object {
		attr := Attribute{
			Name:                "auto_suspend",
			Type:                AttrInt,
			HasSnowflakeDefault: true,
			Default:             def,
			UpdateMapping:       IntAttributeWithSpecialDefaultUnsetFallbackUpdate("600"),
		}
		return Object{
			Name:       "Pool",
			Attributes: []Attribute{attr},
			Alter:      AlterSpec{Clauses: []AlterClause{AlterSet(&attr), AlterUnset(&attr)}},
			Generators: []GeneratorOption{sdkGenerated, WithIntegrationTests(options...)},
		}
	}

	t.Run("an unset fallback needs a Default", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Pool": attribute "auto_suspend" has an unset fallback, so it needs a Default, which its alter invalid unset case asserts after CREATE`, func() {
			ValidateObject(withUnsetFallback(nil))
		})
		require.NotPanics(t, func() { ValidateObject(withUnsetFallback(DefaultValue(600))) })
	})

	t.Run("the case of an unset fallback can be excluded or written by hand", func(t *testing.T) {
		invalidUnset := CaseAlterInvalidUnset.ForAttribute(&Attribute{Name: "auto_suspend"})
		require.NotPanics(t, func() {
			ValidateObject(withUnsetFallback(DefaultValue(600), IntegrationTestsExclude(invalidUnset, "reason")))
		})
		require.NotPanics(t, func() {
			ValidateObject(withUnsetFallback(DefaultValue(600), IntegrationTestsManualCase(invalidUnset, "reason")))
		})
		require.Panics(t, func() {
			ValidateObject(withUnsetFallback(DefaultValue(600), IntegrationTestsExclude(CaseAlterInvalidUnset.ForAttribute(&Attribute{Name: "comment"}), "reason")))
		})
	})
}

func Test_IntegrationTestCase_ForVariant(t *testing.T) {
	require.Equal(t, IntegrationTestCase("CreateBasicAdaptive"), CaseCreateBasic.ForVariant("Adaptive"))
}

func Test_IntegrationTestCase_ForAttribute(t *testing.T) {
	require.Equal(t, IntegrationTestCase("AlterInvalidUnsetAutoSuspend"), CaseAlterInvalidUnset.ForAttribute(&Attribute{Name: "auto_suspend"}))
}

func Test_Enum_ConstantName_followsTheSdkType(t *testing.T) {
	userSettable := NewEnum("WarehouseTypeUserSettable", "WarehouseTypesUserSettable", "STANDARD", "SNOWPARK-OPTIMIZED").WithSdkType("WarehouseType")
	name, ok := userSettable.ConstantName("SNOWPARK-OPTIMIZED")
	require.True(t, ok)
	require.Equal(t, "WarehouseTypeSnowparkOptimized", name)
}

func Test_Attribute_ExpectedAfterUnset(t *testing.T) {
	t.Run("the Default is expected", func(t *testing.T) {
		attr := Attribute{Default: DefaultValue(600)}
		require.Equal(t, attr.Default, attr.ExpectedAfterUnset())
	})

	t.Run("a value Snowflake chooses is not expected after UNSET", func(t *testing.T) {
		require.Nil(t, Attribute{Default: NotEmptyValue()}.ExpectedAfterUnset())
		require.Nil(t, Attribute{Default: OneOfValues("A", "B")}.ExpectedAfterUnset())
	})

	t.Run("an optional attribute without a Snowflake default implies no value", func(t *testing.T) {
		require.Equal(t, noValue(), Attribute{}.ExpectedAfterUnset())
	})

	t.Run("an unset fallback leaves another value than the Default", func(t *testing.T) {
		attr := Attribute{Default: DefaultValue(600), UpdateMapping: IntAttributeWithSpecialDefaultUnsetFallbackUpdate("600")}
		require.Nil(t, attr.ExpectedAfterUnset())
	})

	t.Run("nothing expected", func(t *testing.T) {
		require.Nil(t, Attribute{HasSnowflakeDefault: true}.ExpectedAfterUnset())
	})
}

func Test_Attribute_ExpectedWhenNotSet(t *testing.T) {
	t.Run("the Default is expected", func(t *testing.T) {
		attr := Attribute{HasSnowflakeDefault: true, Default: DefaultValue(600)}
		require.Equal(t, attr.Default, attr.ExpectedWhenNotSet())
	})

	t.Run("an optional attribute without a Snowflake default implies no value", func(t *testing.T) {
		require.Equal(t, noValue(), Attribute{}.ExpectedWhenNotSet())
	})

	t.Run("a read-only column expects only the value it states", func(t *testing.T) {
		require.Nil(t, Attribute{Readonly: true}.ExpectedWhenNotSet())
	})

	t.Run("nothing expected", func(t *testing.T) {
		require.Nil(t, Attribute{HasSnowflakeDefault: true}.ExpectedWhenNotSet())
		require.Nil(t, Attribute{Required: true}.ExpectedWhenNotSet())
		require.Nil(t, Attribute{FixedValue: "X"}.ExpectedWhenNotSet())
	})
}
