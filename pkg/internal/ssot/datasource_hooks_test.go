package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func describeColumnsOperation() CustomOperationSpec {
	return CustomOperationSpec{
		Kind: "DescribeColumns",
		Paired: &CustomPairedShow{
			DbRow:   "thingColumnDetailsRow",
			Plain:   "ThingColumnDetails",
			Columns: []*Attribute{{Name: "name", Readonly: true}},
		},
	}
}

func dataSourceTestObject(opts ...GeneratorOption) Object {
	return Object{
		Name:       "Thing",
		NamePlural: "Things",
		Show:       OutputSpec{Columns: []*Attribute{{Name: "name", Readonly: true}}},
		Generators: append([]GeneratorOption{WithSdk(SdkShow())}, opts...),
	}
}

func Test_EffectiveDataSourceHooks_defaults(t *testing.T) {
	t.Run("an object with only SHOW exposes show output", func(t *testing.T) {
		hooks := dataSourceTestObject().EffectiveDataSourceHooks()
		require.Equal(t, Generated(), hooks.ShowInSdk)
		require.Equal(t, Generated(), hooks.ShowOutputSchema)
		require.Equal(t, Generated(), hooks.SetId)
		require.Equal(t, Omitted(), hooks.AdditionalSchema)
		require.Equal(t, Omitted(), hooks.ItemExtra)
		require.Equal(t, Omitted(), hooks.DescribeInSdk)
		require.Equal(t, Omitted(), hooks.DescribeOutputSchema)
		require.Equal(t, Omitted(), hooks.DescribeOutputSet)
		require.Equal(t, Omitted(), hooks.ShowParametersInSdk)
		require.Equal(t, Omitted(), hooks.ParametersOutputSchema)
		require.Equal(t, Omitted(), hooks.ParametersOutputSet)
		require.Equal(t, Omitted(), hooks.SwitchesSchema, "nothing to switch")
	})
	t.Run("describe is exposed when the object has it", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkDescribe()))
		obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		hooks := obj.EffectiveDataSourceHooks()
		require.Equal(t, Generated(), hooks.DescribeInSdk)
		require.Equal(t, Generated(), hooks.DescribeOutputSchema)
		require.Equal(t, Generated(), hooks.DescribeOutputSet)
		require.Equal(t, Generated(), hooks.SwitchesSchema)
		require.Equal(t, Omitted(), hooks.ShowParametersInSdk)
	})
	t.Run("SDK DESCRIBE without columns is not exposed", func(t *testing.T) {
		hooks := dataSourceTestObject(WithSdk(SdkDescribe())).EffectiveDataSourceHooks()
		require.Equal(t, Omitted(), hooks.DescribeInSdk)
	})
	t.Run("parameters are exposed when the SDK has them", func(t *testing.T) {
		hooks := dataSourceTestObject(WithSdk(SdkShowParameters())).EffectiveDataSourceHooks()
		require.Equal(t, Generated(), hooks.ShowParametersInSdk)
		require.Equal(t, Generated(), hooks.ParametersOutputSchema)
		require.Equal(t, Generated(), hooks.ParametersOutputSet)
		require.Equal(t, Generated(), hooks.SwitchesSchema)
		require.Equal(t, Omitted(), hooks.DescribeInSdk)
	})
}

func Test_EffectiveDataSourceHooks_optOut(t *testing.T) {
	describing := func(opts ...DataSourceHookOption) Object {
		obj := dataSourceTestObject(WithSdk(SdkDescribe()), WithSdk(SdkShowParameters()))
		obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		obj.DataSourceHooks = opts
		return obj
	}

	t.Run("omitting the describe call drops its schema and set", func(t *testing.T) {
		hooks := describing(WithDataSourceDescribeInSdk(Omitted())).EffectiveDataSourceHooks()
		require.Equal(t, Omitted(), hooks.DescribeInSdk)
		require.Equal(t, Omitted(), hooks.DescribeOutputSchema)
		require.Equal(t, Omitted(), hooks.DescribeOutputSet)
		require.Equal(t, Generated(), hooks.ShowParametersInSdk)
		require.Equal(t, Generated(), hooks.SwitchesSchema, "with_parameters is left")
	})
	t.Run("omitting both calls drops the switches", func(t *testing.T) {
		hooks := describing(WithDataSourceDescribeInSdk(Omitted()), WithDataSourceShowParametersInSdk(Omitted())).EffectiveDataSourceHooks()
		require.Equal(t, Omitted(), hooks.SwitchesSchema)
		require.Equal(t, Omitted(), hooks.ParametersOutputSet)
	})
	t.Run("a hand-written describe call keeps the generated schema and set", func(t *testing.T) {
		hooks := describing(WithDataSourceDescribeInSdk(ExtCall())).EffectiveDataSourceHooks()
		require.Equal(t, ExtCall(), hooks.DescribeInSdk)
		require.Equal(t, Generated(), hooks.DescribeOutputSchema)
		require.Equal(t, Generated(), hooks.DescribeOutputSet)
	})
	t.Run("an explicit ext call stays", func(t *testing.T) {
		hooks := describing(
			WithDataSourceDescribeInSdk(Omitted()),
			WithDataSourceDescribeOutputSet(ExtCall()),
			WithDataSourceSetId(ExtCall()),
		).EffectiveDataSourceHooks()
		require.Equal(t, ExtCall(), hooks.DescribeOutputSet)
		require.Equal(t, ExtCall(), hooks.SetId)
	})
	t.Run("additions", func(t *testing.T) {
		hooks := dataSourceTestObject().EffectiveDataSourceHooks()
		require.Equal(t, Omitted(), hooks.ItemExtra)
		obj := dataSourceTestObject()
		obj.DataSourceHooks = []DataSourceHookOption{WithDataSourceItemExtra(ExtCall()), WithDataSourceAdditionalSchema(ExtCall())}
		hooks = obj.EffectiveDataSourceHooks()
		require.Equal(t, ExtCall(), hooks.ItemExtra)
		require.Equal(t, ExtCall(), hooks.AdditionalSchema)
	})
}

func Test_Object_DataSourceFilters(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		require.Equal(t, DataSourceFilters{}, dataSourceTestObject().DataSourceFilters())
	})
	t.Run("follow the SDK show options", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkShow(
			SdkShowOptionalLike(),
			SdkShowOptionalStartsWith(),
			SdkShowOptionalLimitFrom(),
			SdkShowTerse(),
			SdkShowOptionalSql("HISTORY"),
			SdkShowOptionalExtendedIn(),
		)), WithDataSource(DataSourceWithTerse(), DataSourceWithHistory()))
		require.Equal(t, DataSourceFilters{
			Like: true, StartsWith: true, Limit: true, Terse: true, History: true, In: DataSourceInExtended,
		}, obj.DataSourceFilters())
	})
	t.Run("terse is left out unless opted in", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkShow(SdkShowTerse(), SdkShowOptionalLike())))
		require.Equal(t, DataSourceFilters{Like: true}, obj.DataSourceFilters())
		obj = dataSourceTestObject(WithSdk(SdkShow(SdkShowTerse(), SdkShowOptionalLike())), WithDataSource(DataSourceWithTerse()))
		require.Equal(t, DataSourceFilters{Like: true, Terse: true}, obj.DataSourceFilters())
	})
	t.Run("history is left out unless opted in", func(t *testing.T) {
		show := SdkShow(SdkShowOptionalSql("HISTORY"), SdkShowOptionalLike())
		require.Equal(t, DataSourceFilters{Like: true}, dataSourceTestObject(WithSdk(show)).DataSourceFilters())
		require.Equal(t, DataSourceFilters{Like: true, History: true}, dataSourceTestObject(WithSdk(show), WithDataSource(DataSourceWithHistory())).DataSourceFilters())
	})
	t.Run("an IN without a schema level", func(t *testing.T) {
		filters := dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalExtendedInWithoutSchema()))).DataSourceFilters()
		require.Equal(t, DataSourceInExtendedWithoutSchema, filters.In)
	})
	t.Run("starts with and limit can be left out", func(t *testing.T) {
		show := SdkShow(SdkShowOptionalLike(), SdkShowOptionalStartsWith(), SdkShowOptionalLimitFrom())
		obj := dataSourceTestObject(WithSdk(show), WithDataSource(DataSourceWithoutFilters(DataSourceFilterStartsWith)))
		require.Equal(t, DataSourceFilters{Like: true, Limit: true}, obj.DataSourceFilters())
		obj = dataSourceTestObject(WithSdk(show), WithDataSource(DataSourceWithoutFilters(DataSourceFilterStartsWith, DataSourceFilterLimit)))
		require.Equal(t, DataSourceFilters{Like: true}, obj.DataSourceFilters())
	})
	t.Run("in flavors", func(t *testing.T) {
		require.Equal(t, DataSourceInPlain, dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalIn()))).DataSourceFilters().In)
		require.Equal(t, DataSourceInAccount, dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalInAccount()))).DataSourceFilters().In)
	})
	t.Run("on flavors", func(t *testing.T) {
		require.Equal(t, DataSourceOnNone, dataSourceTestObject(WithSdk(SdkShow())).DataSourceFilters().On)
		require.Equal(t, DataSourceOnPlain, dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalOn()))).DataSourceFilters().On)
		require.Equal(t, DataSourceOnWithApplication, dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalOnWithApplication()))).DataSourceFilters().On)
	})
	t.Run("on and the other limit option", func(t *testing.T) {
		filters := dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalOn(), SdkShowOptionalLimit()))).DataSourceFilters()
		require.Equal(t, DataSourceOnPlain, filters.On)
		require.True(t, filters.Limit)
	})
}

func Test_Object_DataSourceDescribe(t *testing.T) {
	require.Equal(t, DataSourceDescribe{Method: "Describe"}, dataSourceTestObject(WithSdk(SdkDescribe())).DataSourceDescribe())
	require.Equal(t,
		DataSourceDescribe{Method: "Describe", Slice: true},
		dataSourceTestObject(WithSdk(SdkDescribe(SdkDescribeMapping(SdkDescriptionMappingSlice)))).DataSourceDescribe(),
	)
	require.Equal(t,
		DataSourceDescribe{Method: "DescribeDetails"},
		dataSourceTestObject(WithSdk(SdkDescribe(SdkDescribeDetailsFromIdentifier()))).DataSourceDescribe(),
		"DescribeDetails wins when the SDK emits it",
	)
	require.Equal(t,
		DataSourceDescribe{Method: "DescribeDetails"},
		dataSourceTestObject(WithSdk(SdkDescribe(SdkDescribeMapping(SdkDescriptionMappingSlice), SdkDescribeDetails(SdkDescribeDetailsMethod())))).DataSourceDescribe(),
		"details is one result even when the rows are a list",
	)

	custom := dataSourceTestObject(WithDataSource(DataSourceDescribeMethod("DescribeColumns")))
	custom.CustomOperations = []CustomOperationSpec{describeColumnsOperation()}
	require.Equal(t, DataSourceDescribe{
		Method:             "DescribeColumns",
		Slice:              true,
		RequestConstructor: "NewDescribeColumnsThingRequest",
		ResultName:         "ThingColumnDetails",
	}, custom.DataSourceDescribe())
	require.True(t, custom.HasDataSourceDescribe())
	require.Equal(t, Generated(), custom.EffectiveDataSourceHooks().DescribeInSdk)
}

func Test_ValidateObject_dataSource(t *testing.T) {
	withHooks := func(obj Object, opts ...DataSourceHookOption) Object {
		obj.DataSourceHooks = opts
		return obj
	}

	asserted := func(opts ...GeneratorOption) Object {
		return dataSourceTestObject(append([]GeneratorOption{WithDataSource(), WithShowOutputAssert(ShowOutputShow())}, opts...)...)
	}

	t.Run("a valid data source", func(t *testing.T) {
		require.NotPanics(t, func() { ValidateObject(asserted()) })
	})
	t.Run("a data source needs the show output assertion", func(t *testing.T) {
		require.PanicsWithValue(t,
			`object "Thing": the generated data source show output needs WithShowOutputAssert(ShowOutputShow())`,
			func() { ValidateObject(dataSourceTestObject(WithDataSource())) },
		)
	})
	t.Run("a data source with describe needs the describe output assertion", func(t *testing.T) {
		withDescribe := func(opts ...GeneratorOption) Object {
			obj := asserted(append([]GeneratorOption{WithSdk(SdkDescribe())}, opts...)...)
			obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
			return obj
		}
		require.PanicsWithValue(t,
			`object "Thing": the generated data source describe output needs WithShowOutputAssert(ShowOutputDescribe())`,
			func() { ValidateObject(withDescribe()) },
		)
		require.NotPanics(t, func() { ValidateObject(withDescribe(WithShowOutputAssert(ShowOutputShow(), ShowOutputDescribe()))) })
	})
	t.Run("a data source with parameters needs the resource parameters assertion", func(t *testing.T) {
		require.PanicsWithValue(t,
			`object "Thing": the generated data source parameters need WithResourceParametersAssert()`,
			func() { ValidateObject(asserted(WithSdk(SdkShowParameters()))) },
		)
		require.NotPanics(t, func() { ValidateObject(asserted(WithSdk(SdkShowParameters()), WithResourceParametersAssert())) })
	})
	t.Run("an enabled variant is skipped, not an error", func(t *testing.T) {
		base := dataSourceTestObject()
		variant := dataSourceTestObject(WithDataSource())
		variant.Name = "ThingSecondary"
		variant.Variant = &ObjectVariant{Of: &base}
		require.NotPanics(t, func() { ValidateObject(variant) })
	})
	t.Run("hooks need WithDataSource", func(t *testing.T) {
		require.PanicsWithValue(t,
			`object "Thing": DataSourceHooks need WithDataSource()`,
			func() { ValidateObject(withHooks(dataSourceTestObject(), WithDataSourceItemExtra(ExtCall()))) },
		)
	})
	t.Run("a variant carries no hooks", func(t *testing.T) {
		base := dataSourceTestObject()
		variant := withHooks(dataSourceTestObject(WithDataSource()), WithDataSourceItemExtra(ExtCall()))
		variant.Name = "ThingSecondary"
		variant.Variant = &ObjectVariant{Of: &base}
		require.Panics(t, func() { ValidateObject(variant) })
	})
	t.Run("generated describe needs DESCRIBE", func(t *testing.T) {
		require.Panics(t, func() {
			ValidateObject(withHooks(dataSourceTestObject(WithDataSource()), WithDataSourceDescribeInSdk(Generated())))
		})
	})
	t.Run("a generated describe schema needs DESCRIBE columns", func(t *testing.T) {
		require.Panics(t, func() {
			ValidateObject(withHooks(dataSourceTestObject(WithDataSource()), WithDataSourceDescribeInSdk(ExtCall())))
		})
	})
	t.Run("generated parameters need SHOW PARAMETERS", func(t *testing.T) {
		require.Panics(t, func() {
			ValidateObject(withHooks(dataSourceTestObject(WithDataSource()), WithDataSourceShowParametersInSdk(Generated())))
		})
	})
	t.Run("a custom-operation describe does not need SdkDescribe", func(t *testing.T) {
		obj := asserted(WithDataSource(DataSourceDescribeMethod("DescribeColumns")))
		obj.CustomOperations = []CustomOperationSpec{describeColumnsOperation()}
		require.NotPanics(t, func() { ValidateObject(obj) })
	})
	t.Run("a describe method must be a custom operation with paired rows", func(t *testing.T) {
		require.Panics(t, func() {
			ValidateObject(dataSourceTestObject(WithDataSource(DataSourceDescribeMethod("DescribeColumns"))))
		})
		obj := dataSourceTestObject(WithDataSource(DataSourceDescribeMethod("DescribeColumns")))
		obj.CustomOperations = []CustomOperationSpec{{Kind: "DescribeColumns"}}
		require.Panics(t, func() { ValidateObject(obj) })
	})
	t.Run("a hand-written describe with no generated schema is allowed", func(t *testing.T) {
		obj := withHooks(
			asserted(WithSdk(SdkDescribe()), WithShowOutputAssert(ShowOutputShow(), ShowOutputDescribe())),
			WithDataSourceDescribeInSdk(ExtCall()),
			WithDataSourceDescribeOutputSchema(ExtCall()),
			WithDataSourceDescribeOutputSet(ExtCall()),
		)
		obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		require.NotPanics(t, func() { ValidateObject(obj) })
	})
	t.Run("the describe step needs the SDK DESCRIBE", func(t *testing.T) {
		withoutSdkDescribe := withHooks(asserted(), WithDataSourceDescribeInSdk(ExtCall()))
		require.Panics(t, func() { ValidateObject(withoutSdkDescribe) })
	})
	t.Run("the describe step can be omitted although the SDK has DESCRIBE", func(t *testing.T) {
		optedOut := asserted(WithSdk(SdkDescribe()))
		optedOut.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		optedOut.DataSourceHooks = []DataSourceHookOption{WithDataSourceDescribeInSdk(Omitted())}
		require.NotPanics(t, func() { ValidateObject(optedOut) })
	})
	t.Run("the parameters step needs the SDK SHOW PARAMETERS", func(t *testing.T) {
		withoutSdkParameters := withHooks(asserted(), WithDataSourceShowParametersInSdk(ExtCall()))
		require.Panics(t, func() { ValidateObject(withoutSdkParameters) })
		optedOut := withHooks(asserted(WithSdk(SdkShowParameters()), WithResourceParametersAssert()), WithDataSourceShowParametersInSdk(Omitted()))
		require.NotPanics(t, func() { ValidateObject(optedOut) })
	})

	t.Run("a property-list describe needs the details method", func(t *testing.T) {
		propertyList := func(sdk ...SdkOption) Object {
			obj := asserted(WithSdk(sdk...), WithShowOutputAssert(ShowOutputShow(), ShowOutputDescribe()))
			obj.DescribeRows = OutputSpec{Columns: []*Attribute{{Name: "property", Readonly: true}}}
			obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
			return obj
		}
		require.Panics(t, func() { ValidateObject(propertyList(SdkDescribe())) })
		require.NotPanics(t, func() {
			ValidateObject(propertyList(SdkDescribe(SdkDescribeDetails(SdkDescribeDetailsMethod()))))
		})
		hooks := propertyList(SdkDescribe())
		hooks.DataSourceHooks = []DataSourceHookOption{
			WithDataSourceDescribeInSdk(ExtCall()),
			WithDataSourceDescribeOutputSet(ExtCall()),
		}
		require.NotPanics(t, func() { ValidateObject(hooks) })
	})
}

func Test_Object_SelectsForDataSource(t *testing.T) {
	base := dataSourceTestObject()

	t.Run("an object with SDK SHOW and show columns", func(t *testing.T) {
		require.True(t, base.SelectsForDataSource())
	})
	t.Run("a variant is covered by its base", func(t *testing.T) {
		variant := base
		variant.Name = "ThingSecondary"
		variant.Variant = &ObjectVariant{Of: &base}
		require.False(t, variant.SelectsForDataSource())
	})
	t.Run("a base-only object", func(t *testing.T) {
		baseOnly := base
		baseOnly.BaseVariant = &BaseVariant{NotResource: true}
		require.True(t, baseOnly.SelectsForDataSource())
	})
	t.Run("the paired SHOW union counts as show columns", func(t *testing.T) {
		variant := Object{Name: "ThingSecondary", Show: base.Show}
		generic := base
		generic.BaseVariant = &BaseVariant{ShowVariants: []*Object{&variant}}
		generic.Show = OutputSpec{}
		require.True(t, generic.SelectsForDataSource())
	})
	t.Run("without show columns", func(t *testing.T) {
		noColumns := base
		noColumns.Show = OutputSpec{}
		require.False(t, noColumns.SelectsForDataSource())
	})
	t.Run("without SDK SHOW", func(t *testing.T) {
		noSdk := base
		noSdk.Generators = nil
		require.False(t, noSdk.SelectsForDataSource())
	})
}

func Test_Object_DataSourceAssertName(t *testing.T) {
	t.Run("an object with a generated data source", func(t *testing.T) {
		require.Equal(t, "Things", dataSourceTestObject(WithDataSource()).DataSourceAssertName())
	})
	t.Run("without the data source generator", func(t *testing.T) {
		require.Empty(t, dataSourceTestObject().DataSourceAssertName())
	})
	t.Run("a generated data source is turned off", func(t *testing.T) {
		require.Empty(t, dataSourceTestObject(WithDataSource(), WithoutDataSource()).DataSourceAssertName())
	})
	t.Run("a variant is covered by its base", func(t *testing.T) {
		base := dataSourceTestObject(WithDataSource())
		variant := base
		variant.Variant = &ObjectVariant{Of: &base}
		require.Empty(t, variant.DataSourceAssertName())
	})
}

func dataSourceAttributeNames(attributes []DataSourceAttribute) []string {
	names := make([]string, len(attributes))
	for i, attribute := range attributes {
		names[i] = attribute.Name
	}
	return names
}

func Test_Object_DataSourceTopLevelAttributes(t *testing.T) {
	t.Run("only the results", func(t *testing.T) {
		require.Equal(t, []DataSourceAttribute{{Name: "things", Type: AttrList}}, dataSourceTestObject().DataSourceTopLevelAttributes())
	})
	t.Run("the switches follow what the SDK offers", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkDescribe(), SdkShowParameters()))
		obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		require.Equal(t, []string{"with_describe", "with_parameters", "things"}, dataSourceAttributeNames(obj.DataSourceTopLevelAttributes()))

		onlyParameters := dataSourceTestObject(WithSdk(SdkShowParameters()))
		require.Equal(t, []string{"with_parameters", "things"}, dataSourceAttributeNames(onlyParameters.DataSourceTopLevelAttributes()))
	})
	t.Run("an omitted step has no switch", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkDescribe(), SdkShowParameters()))
		obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		obj.DataSourceHooks = []DataSourceHookOption{WithDataSourceDescribeInSdk(Omitted())}
		require.Equal(t, []string{"with_parameters", "things"}, dataSourceAttributeNames(obj.DataSourceTopLevelAttributes()))
		obj.DataSourceHooks = []DataSourceHookOption{WithDataSourceShowParametersInSdk(Omitted())}
		require.Equal(t, []string{"with_describe", "things"}, dataSourceAttributeNames(obj.DataSourceTopLevelAttributes()))
	})
	t.Run("a hand-written step keeps its switch", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkDescribe()))
		obj.Describe = OutputSpec{Columns: []*Attribute{{Name: "created_on", Readonly: true}}}
		obj.DataSourceHooks = []DataSourceHookOption{WithDataSourceDescribeInSdk(ExtCall())}
		require.Equal(t, []string{"with_describe", "things"}, dataSourceAttributeNames(obj.DataSourceTopLevelAttributes()))
	})
	t.Run("filters in the order of the schema, then the results", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkShow(
			SdkShowOptionalLike(), SdkShowOptionalExtendedIn(), SdkShowOptionalOn(), SdkShowOptionalStartsWith(), SdkShowOptionalLimit(),
		)))
		require.Equal(t, []DataSourceAttribute{
			{Name: "like", Type: AttrString},
			{Name: "in", Type: AttrList},
			{Name: "on", Type: AttrList},
			{Name: "starts_with", Type: AttrString},
			{Name: "limit", Type: AttrList},
			{Name: "things", Type: AttrList},
		}, obj.DataSourceTopLevelAttributes())
	})
	t.Run("in account is a string", func(t *testing.T) {
		obj := dataSourceTestObject(WithSdk(SdkShow(SdkShowOptionalInAccount())))
		require.Equal(t, []DataSourceAttribute{
			{Name: "in_account", Type: AttrString},
			{Name: "things", Type: AttrList},
		}, obj.DataSourceTopLevelAttributes())
	})
	t.Run("terse and history are opt-in", func(t *testing.T) {
		show := WithSdk(SdkShow(SdkShowTerse(), SdkShowOptionalSql("HISTORY")))
		require.Equal(t, []string{"things"}, dataSourceAttributeNames(dataSourceTestObject(show).DataSourceTopLevelAttributes()))
		obj := dataSourceTestObject(show, WithDataSource(DataSourceWithTerse(), DataSourceWithHistory()))
		require.Equal(t, []string{"terse", "history", "things"}, dataSourceAttributeNames(obj.DataSourceTopLevelAttributes()))
	})
}

func Test_ValidateObject_dataSourceModel(t *testing.T) {
	withHooks := func(opts ...DataSourceHookOption) Object {
		obj := dataSourceTestObject(WithDataSource(), WithShowOutputAssert(ShowOutputShow()), WithDataSourceModel())
		obj.DataSourceHooks = opts
		return obj
	}

	t.Run("a generated data source", func(t *testing.T) {
		require.NotPanics(t, func() { ValidateObject(withHooks()) })
	})
	t.Run("needs the data source", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Thing": WithDataSourceModel() needs WithDataSource()`, func() {
			ValidateObject(dataSourceTestObject(WithDataSourceModel()))
		})
	})
	t.Run("hand-written filters", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Thing": WithDataSourceModel() needs the generated data source filters schema`, func() {
			ValidateObject(withHooks(WithDataSourceFiltersSchema(ExtCall())))
		})
	})
	t.Run("hand-written switches", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Thing": WithDataSourceModel() needs the generated data source switches schema`, func() {
			ValidateObject(withHooks(WithDataSourceSwitchesSchema(ExtCall())))
		})
	})
	t.Run("an additional schema", func(t *testing.T) {
		require.PanicsWithValue(t, `object "Thing": WithDataSourceModel() does not know the attributes of the data source additional schema`, func() {
			ValidateObject(withHooks(WithDataSourceAdditionalSchema(ExtCall())))
		})
	})
}
