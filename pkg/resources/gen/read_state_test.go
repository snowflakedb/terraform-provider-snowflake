package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func readStateObject(hooks ...ssot.ResourceHookOption) ssot.Object {
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	autoResume := ssot.Attribute{Name: "auto_resume", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	autoSuspend := ssot.Attribute{Name: "auto_suspend", Type: ssot.AttrInt, HasSnowflakeDefault: true}
	initiallySuspended := ssot.Attribute{Name: "initially_suspended", Type: ssot.AttrBool, CreateOnly: true, NativeBool: true}
	suspendOnCreate := ssot.Attribute{Name: "suspend_on_create", Type: ssot.AttrBool, CreateOnly: true}
	methods := ssot.Attribute{
		Name: "authentication_methods",
		Type: ssot.AttrSet,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	}
	intSet := ssot.Attribute{
		Name: "allowed_ports",
		Type: ssot.AttrSet,
		Elem: &ssot.Attribute{Type: ssot.AttrInt},
	}
	boolSet := ssot.Attribute{
		Name: "flags",
		Type: ssot.AttrSet,
		Elem: &ssot.Attribute{Type: ssot.AttrBool},
	}
	backup := ssot.Attribute{
		Name: "backup_instance_families",
		Type: ssot.AttrList,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	}
	nested := ssot.Attribute{
		Name: "mfa_policy",
		Type: ssot.AttrList,
		Children: []ssot.Attribute{
			{Name: "allowed_methods", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrString}},
		},
	}
	minNodes := ssot.Attribute{Name: "min_nodes", Type: ssot.AttrInt, Required: true}
	nativeBool := ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, NativeBool: true}
	return ssot.Object{
		Name:   "Pool",
		IdType: "AccountObjectIdentifier",
		Attributes: []ssot.Attribute{
			comment,
			autoResume,
			autoSuspend,
			initiallySuspended,
			suspendOnCreate,
			methods,
			intSet,
			boolSet,
			backup,
			nested,
			minNodes,
			nativeBool,
		},
		Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&comment, &autoResume, &autoSuspend}},
		ResourceHooks: hooks,
	}
}

func Test_setStateToValueFromConfigFields(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: readStateObject()}, nil, nil)
	require.Equal(t, []string{
		"auto_resume",
		"auto_suspend",
		"authentication_methods",
		"allowed_ports",
		"flags",
	}, model.SetStateToValueFromConfigFields())
}

func Test_setStateToValuesFromConfig_template(t *testing.T) {
	t.Run("generated", func(t *testing.T) {
		model := ModelFromInputObject(ResourceObject{Object: readStateObject()}, nil, nil)
		got := renderTemplate(t, "setStateToValuesFromConfig", model)
		require.Contains(t, got, "setStateToValuesFromConfig(d, poolSchema, []string{")
		require.Contains(t, got, `"auto_resume",`)
		require.Contains(t, got, `"auto_suspend",`)
		require.Contains(t, got, "return diag.FromErr(err)")
		require.NotContains(t, got, "FieldsExt")
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, `"auto_resume",`)
		require.NotContains(t, lifecycle, "poolSetStateToValueFromConfigFields")
	})

	t.Run("generated empty", func(t *testing.T) {
		model := lifecycleModel()
		require.Empty(t, model.SetStateToValueFromConfigFields())
		require.NotContains(t, renderTemplate(t, "setStateToValuesFromConfig", model), "setStateToValuesFromConfig(")
		require.NotContains(t, renderLifecycle(t, model), "setStateToValuesFromConfig(")
	})

	t.Run("generated describe diagnostics", func(t *testing.T) {
		model := ModelFromInputObject(ResourceObject{Object: readStateObject(
			ssot.WithHandleExternalChangesInDescribe(ssot.ExtCall()),
		)}, nil, nil)
		require.Contains(t, renderTemplate(t, "setStateToValuesFromConfig", model), "return append(diags, diag.FromErr(err)...)")
	})

	t.Run("ext call", func(t *testing.T) {
		model := lifecycleModel(withHooks(ssot.WithSetStateToValuesFromConfig(ssot.ExtCall())))
		got := renderTemplate(t, "setStateToValuesFromConfig", model)
		require.Contains(t, got, "setStateToValuesFromConfig(d, poolSchema, poolSetStateToValueFromConfigFieldsExt)")
		require.Contains(t, got, "return diag.FromErr(err)")
		require.NotContains(t, got, "[]string{")
	})

	t.Run("omitted", func(t *testing.T) {
		model := lifecycleModel(withHooks(ssot.WithSetStateToValuesFromConfig(ssot.Omitted())))
		require.NotContains(t, renderTemplate(t, "setStateToValuesFromConfig", model), "setStateToValuesFromConfig(")
		require.NotContains(t, renderLifecycle(t, model), "setStateToValuesFromConfig(")
	})
}

func Test_readFromShow(t *testing.T) {
	optional := ssot.Attribute{Name: "resource_monitor", Type: ssot.AttrString}
	withDefault := ssot.Attribute{Name: "auto_suspend", Type: ssot.AttrInt, HasSnowflakeDefault: true}
	required := ssot.Attribute{Name: "min_nodes", Type: ssot.AttrInt, Required: true}
	fixed := ssot.Attribute{Name: "type", Type: ssot.AttrString, FixedValue: "EMAIL"}
	set := ssot.Attribute{Name: "tables", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrString}}
	identifiers := ssot.Attribute{Name: "tables", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}}
	setWithDefault := ssot.Attribute{Name: "tables", Type: ssot.AttrSet, HasSnowflakeDefault: true, Elem: &ssot.Attribute{Type: ssot.AttrString}}
	setOfBlocks := ssot.Attribute{Name: "tables", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrObject}}
	list := ssot.Attribute{Name: "families", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}}
	adjusted := ssot.Attribute{Name: "allowed_accounts", Type: ssot.AttrSet, Required: true, ShowValueAdjusted: true, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountIdentifier"}}

	require.True(t, readFromShow(optional, true))
	require.False(t, readFromShow(optional, false), "an attribute without a SHOW column is not read from SHOW")
	require.False(t, readFromShow(withDefault, true), "Snowflake fills a default, so it is compared and copied from the config")
	require.False(t, readFromShow(required, true))
	require.False(t, readFromShow(fixed, true))
	require.True(t, readFromShow(set, true), "SetConfigFields converts the elements of a set")
	require.True(t, readFromShow(identifiers, true))
	require.False(t, readFromShow(setWithDefault, true))
	require.False(t, readFromShow(setOfBlocks, true))
	require.False(t, readFromShow(list, true), "a list is written through setListKeepingNull")
	require.True(t, readFromShow(adjusted, true), "the ext reads an attribute whose SHOW value is adjusted, even a required one")
	require.False(t, readFromShow(adjusted, false))
}

func Test_ImportAttributeSets(t *testing.T) {
	autoResume := ssot.Attribute{Name: "auto_resume", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	nativeBool := ssot.Attribute{Name: "change_tracking", Type: ssot.AttrBool, NativeBool: true, HasSnowflakeDefault: true}
	suspend := ssot.Attribute{Name: "auto_suspend", Type: ssot.AttrInt, Min: new(0), OptionalInShow: true, HasSnowflakeDefault: true}
	count := ssot.Attribute{Name: "max_cluster_count", Type: ssot.AttrInt, HasSnowflakeDefault: true}
	size := ssot.Attribute{Name: "warehouse_size", Type: ssot.AttrString, OptionalInShow: true, HasSnowflakeDefault: true}
	kind := ssot.Attribute{Name: "warehouse_type", Type: ssot.AttrEnum, Enum: ssot.NewEnum("WarehouseType", "WarehouseTypes", "STANDARD"), HasSnowflakeDefault: true}
	monitor := ssot.Attribute{Name: "resource_monitor", Type: ssot.AttrString}
	noColumn := ssot.Attribute{Name: "initially_suspended", Type: ssot.AttrString, HasSnowflakeDefault: true}
	attributes := []ssot.Attribute{autoResume, nativeBool, suspend, count, size, kind, monitor, noColumn}
	show := []*ssot.Attribute{&autoResume, &nativeBool, &suspend, &count, &size, &kind, &monitor}
	object := func(hook ssot.ResourceHook) ResourceModel {
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			IdType:        "AccountObjectIdentifier",
			Attributes:    attributes,
			Show:          ssot.OutputSpec{Columns: show},
			ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(hook)},
		}}, nil, nil)
	}

	generated := object(ssot.Generated())
	require.Equal(t, []string{
		`importBooleanStringAttribute(d, "auto_resume", importPermissiveMode, pool.AutoResume)`,
		`importBooleanAttribute(d, "change_tracking", importPermissiveMode, pool.ChangeTracking)`,
		`importOptionalIntWithIntDefaultAttribute(d, "auto_suspend", importPermissiveMode, pool.AutoSuspend)`,
		`importIntAttribute(d, "max_cluster_count", importPermissiveMode, pool.MaxClusterCount)`,
		`importOptionalStringAttribute(d, "warehouse_size", importPermissiveMode, pool.WarehouseSize)`,
		`importStringAttribute(d, "warehouse_type", importPermissiveMode, pool.WarehouseType)`,
	}, generated.ImportAttributeSets())
	require.False(t, generated.ImportShowRowIgnored())
	require.True(t, generated.ImportNeedsPermissiveMode())
	require.Contains(t, renderLifecycle(t, generated), "importPermissiveMode := meta.(*provider.Context).Experiments.IsEnabled(experimentalfeatures.ImportPermissiveMode)")

	require.Empty(t, object(ssot.ExtCall()).ImportAttributeSets())
	require.True(t, object(ssot.ExtCall()).ImportNeedsPermissiveMode())

	t.Run("a generated import without attributes keeps only the id", func(t *testing.T) {
		model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{monitor},
			Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&monitor}},
			ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated())},
		}}, nil, nil)
		require.True(t, model.ImportShowRowIgnored())
		require.False(t, model.ImportNeedsPermissiveMode())
		require.NotContains(t, renderLifecycle(t, model), "importPermissiveMode")
	})

	t.Run("an attribute that is not simple panics", func(t *testing.T) {
		tables := ssot.Attribute{Name: "tables", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrString}, HasSnowflakeDefault: true}
		require.Panics(t, func() {
			ModelFromInputObject(ResourceObject{Object: ssot.Object{
				Name:          "Pool",
				IdType:        "AccountObjectIdentifier",
				Attributes:    []ssot.Attribute{tables},
				Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&tables}},
				ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated())},
			}}, nil, nil)
		})
	})
}

func Test_ImportAttributeSets_describe(t *testing.T) {
	subject := ssot.Attribute{Name: "default_subject", Type: ssot.AttrString, HasSnowflakeDefault: true}
	privatelink := ssot.Attribute{Name: "use_privatelink_endpoint", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	shown := ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	object := func(show []*ssot.Attribute, hooks ...ssot.ResourceHookOption) ResourceModel {
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			NamePlural:    "Pools",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{subject, privatelink, comment, shown},
			Show:          ssot.OutputSpec{Columns: show},
			Describe:      ssot.OutputSpec{Columns: []*ssot.Attribute{&subject, &privatelink, &shown}},
			ResourceHooks: append([]ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated())}, hooks...),
		}}, nil, nil)
	}

	t.Run("an attribute that SHOW does not have is written from the details", func(t *testing.T) {
		model := object([]*ssot.Attribute{&comment})
		require.Equal(t, []string{
			`importStringAttribute(d, "default_subject", importPermissiveMode, poolDetails.DefaultSubject)`,
			`importBooleanStringAttribute(d, "use_privatelink_endpoint", importPermissiveMode, poolDetails.UsePrivatelinkEndpoint)`,
			`importBooleanStringAttribute(d, "enabled", importPermissiveMode, poolDetails.Enabled)`,
		}, model.ImportAttributeSets())
		require.True(t, model.ImportNeedsDescribe())
		require.True(t, model.ImportShowRowIgnored())
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, "poolDetails, err := meta.(*provider.Context).Client.Pools.Describe(ctx, id)")
	})

	t.Run("SHOW wins when it has the column", func(t *testing.T) {
		model := object([]*ssot.Attribute{&comment, &shown})
		require.Contains(t, model.ImportAttributeSets(), `importBooleanStringAttribute(d, "enabled", importPermissiveMode, pool.Enabled)`)
		require.False(t, model.ImportShowRowIgnored())
	})

	t.Run("no describe step when only SHOW attributes are written", func(t *testing.T) {
		model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			NamePlural:    "Pools",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{shown},
			Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&shown}},
			ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated())},
		}}, nil, nil)
		require.False(t, model.ImportNeedsDescribe())
		require.NotContains(t, renderLifecycle(t, model), "Details, err :=")
	})
}

func Test_ImportGuards(t *testing.T) {
	source := ssot.Attribute{Name: "source", Type: ssot.AttrString, FixedValue: "GLUE"}
	kind := ssot.Attribute{Name: "kind", Type: ssot.AttrEnum, Enum: ssot.NewEnum("PoolKind", "PoolKinds", "A", "B"), FixedValue: "A"}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	object := func(show []*ssot.Attribute, describe []*ssot.Attribute, hooks ...ssot.ResourceHookOption) ResourceModel {
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			NamePlural:    "Pools",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{source, kind, comment},
			Show:          ssot.OutputSpec{Columns: show},
			Describe:      ssot.OutputSpec{Columns: describe},
			ResourceHooks: hooks,
		}}, nil, nil)
	}

	t.Run("a fixed attribute reported by DESCRIBE is compared with its value", func(t *testing.T) {
		model := object([]*ssot.Attribute{&comment}, []*ssot.Attribute{&source, &kind}, ssot.WithShowByIdInSdk(ssot.Generated()))
		require.Equal(t, []ImportGuard{
			{Attribute: "source", Value: "GLUE", Actual: "poolDetails.Source", Expected: `"GLUE"`},
			{Attribute: "kind", Value: "A", Actual: "poolDetails.Kind", Expected: "sdk.PoolKindA"},
		}, model.ImportGuards())
		require.True(t, model.ImportNeedsDescribe())
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, `if poolDetails.Source != "GLUE" {`)
		require.Contains(t, lifecycle, `fmt.Errorf("invalid source, expected GLUE, got %s", poolDetails.Source)`)
		require.Contains(t, lifecycle, `if poolDetails.Kind != sdk.PoolKindA {`)
		require.Contains(t, lifecycle, `fmt.Errorf("invalid kind, expected A, got %s", poolDetails.Kind)`)
	})

	t.Run("an enum column that does not declare the value fails the generation", func(t *testing.T) {
		other := ssot.Attribute{Name: "kind", Type: ssot.AttrEnum, Enum: ssot.NewEnum("PoolKind", "PoolKinds", "A", "B"), FixedValue: "C"}
		require.PanicsWithValue(t, `object "Pool": the fixed value "C" of "kind" is not a value of the PoolKind enum of the column "kind"`, func() {
			model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
				Name:          "Pool",
				NamePlural:    "Pools",
				IdType:        "AccountObjectIdentifier",
				Attributes:    []ssot.Attribute{other},
				Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&other}},
				ResourceHooks: []ssot.ResourceHookOption{ssot.WithShowByIdInSdk(ssot.Generated())},
			}}, nil, nil)
			model.ImportGuards()
		})
	})

	t.Run("a DESCRIBE column compares with the constant of its DESCRIBE enum", func(t *testing.T) {
		describeKind := ssot.Attribute{Name: "kind", Type: ssot.AttrEnum, Enum: ssot.NewEnum("PoolKind", "PoolKinds", "A"), DescribeEnum: ssot.NewEnum("PoolDetailsKind", "PoolDetailsKinds", "A", "B")}
		model := object([]*ssot.Attribute{&comment}, []*ssot.Attribute{&describeKind}, ssot.WithShowByIdInSdk(ssot.Generated()))
		require.Equal(t, []ImportGuard{{Attribute: "kind", Value: "A", Actual: "poolDetails.Kind", Expected: "sdk.PoolDetailsKindA"}}, model.ImportGuards())
	})

	t.Run("a fixed attribute reported by SHOW is compared with the SHOW row", func(t *testing.T) {
		model := object([]*ssot.Attribute{&source}, nil, ssot.WithShowByIdInSdk(ssot.Generated()))
		require.Equal(t, []ImportGuard{{Attribute: "source", Value: "GLUE", Actual: "pool.Source", Expected: `"GLUE"`, FromShow: true}}, model.ImportGuards())
		require.False(t, model.ImportNeedsDescribe())
		require.False(t, model.ImportSkipsShow())
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, "pool, err := meta.(*provider.Context).Client.Pools.ShowByID(ctx, id)")
		require.Contains(t, lifecycle, `if pool.Source != "GLUE" {`)
		require.NotContains(t, lifecycle, "Details, err :=")
	})

	t.Run("the guard reads the row of a SHOW by id ext", func(t *testing.T) {
		model := object([]*ssot.Attribute{&source}, nil)
		require.Equal(t, []ImportGuard{{Attribute: "source", Value: "GLUE", Actual: "pool.Source", Expected: `"GLUE"`, FromShow: true}}, model.ImportGuards())
	})

	t.Run("no guard for a fixed attribute that is converted in place", func(t *testing.T) {
		converted := ssot.Attribute{Name: "source", Type: ssot.AttrString, FixedValue: "GLUE", UpdateMapping: ssot.CustomUpdate("convert")}
		model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:       "Pool",
			NamePlural: "Pools",
			IdType:     "AccountObjectIdentifier",
			Attributes: []ssot.Attribute{converted},
			Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&source}},
		}}, nil, nil)
		require.Empty(t, model.ImportGuards())
	})

	t.Run("a fixed attribute is not copied from the config", func(t *testing.T) {
		model := object([]*ssot.Attribute{&comment}, []*ssot.Attribute{&source}, ssot.WithShowByIdInSdk(ssot.Generated()))
		require.NotContains(t, model.SetStateToValueFromConfigFields(), "source")
		require.NotContains(t, model.SetStateToValueFromConfigFields(), "kind")
	})

	t.Run("a fixed attribute reported by SHOW is written by SetConfigFields", func(t *testing.T) {
		model := object([]*ssot.Attribute{&comment, &source}, nil, ssot.WithSetConfigFields(ssot.Generated()))
		names := make([]string, 0, len(model.ConfigFieldSets))
		for _, set := range model.ConfigFieldSets {
			names = append(names, set.Name)
		}
		require.Contains(t, names, "source")
	})

	t.Run("the column is found by the SHOW key of the attribute", func(t *testing.T) {
		poolType := ssot.Attribute{Name: "pool_type", ShowName: "type", Type: ssot.AttrString, FixedValue: "A"}
		showType := ssot.Attribute{Name: "type", Type: ssot.AttrString}
		model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			NamePlural:    "Pools",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{poolType},
			Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&showType}},
			ResourceHooks: []ssot.ResourceHookOption{ssot.WithShowByIdInSdk(ssot.Generated())},
		}}, nil, nil)
		require.Equal(t, []ImportGuard{{Attribute: "pool_type", Value: "A", Actual: "pool.Type", Expected: `"A"`, FromShow: true}}, model.ImportGuards())
	})
}

func Test_AfterSetFieldsNotSetByRead(t *testing.T) {
	object := func(hooks ...ssot.ResourceHookOption) ResourceModel {
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			NamePlural:    "Pools",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{{Name: "comment", Type: ssot.AttrString}},
			Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{{Name: "comment", Type: ssot.AttrString}}},
			ResourceHooks: append([]ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated()), ssot.WithShowByIdInSdk(ssot.Generated())}, hooks...),
		}}, nil, nil)
	}

	t.Run("the ext is called after the generated writes with the SHOW row", func(t *testing.T) {
		model := object(ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()))
		require.False(t, model.ImportShowRowIgnored())
		require.True(t, model.ImportNeedsPermissiveMode())
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, "pool, err := meta.(*provider.Context).Client.Pools.ShowByID(ctx, id)")
		require.Contains(t, lifecycle, "poolAfterSetFieldsNotSetByReadExt(ctx, d, meta, id, pool, importPermissiveMode),")
	})

	t.Run("no call without the hook", func(t *testing.T) {
		require.NotContains(t, renderLifecycle(t, object()), "AfterSetFieldsNotSetByReadExt")
	})

	t.Run("an import that describes passes the details to the ext and skips SHOW", func(t *testing.T) {
		kind := ssot.Attribute{Name: "kind", Type: ssot.AttrString, FixedValue: "A"}
		model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:       "Pool",
			NamePlural: "Pools",
			IdType:     "AccountObjectIdentifier",
			Attributes: []ssot.Attribute{kind},
			Describe:   ssot.OutputSpec{Columns: []*ssot.Attribute{&kind}},
			ResourceHooks: []ssot.ResourceHookOption{
				ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
				ssot.WithShowByIdInSdk(ssot.Generated()),
				ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()),
			},
		}}, nil, nil)
		require.True(t, model.ImportShowRowIgnored())
		require.True(t, model.ImportSkipsShow())
		require.Equal(t, "poolDetails", model.ImportAfterArgument())
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, "poolAfterSetFieldsNotSetByReadExt(ctx, d, meta, id, poolDetails, importPermissiveMode),")
		require.NotContains(t, lifecycle, "ShowByID(ctx, id)")
	})
}

func Test_SupportsImportPermissiveMode(t *testing.T) {
	withDefault := ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	object := func(attributes []ssot.Attribute, inExt bool) ResourceModel {
		columns := make([]*ssot.Attribute, len(attributes))
		for i := range attributes {
			columns[i] = &attributes[i]
		}
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:                      "Pool",
			NamePlural:                "Pools",
			IdType:                    "AccountObjectIdentifier",
			Attributes:                attributes,
			Show:                      ssot.OutputSpec{Columns: columns},
			ImportPermissiveModeInExt: inExt,
			ResourceHooks:             []ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated())},
		}}, nil, nil)
	}

	require.True(t, object([]ssot.Attribute{withDefault}, false).SupportsImportPermissiveMode())
	require.False(t, object([]ssot.Attribute{comment}, false).SupportsImportPermissiveMode())
	require.True(t, object([]ssot.Attribute{comment}, true).SupportsImportPermissiveMode())
}
