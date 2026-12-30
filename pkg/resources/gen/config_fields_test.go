package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func configFieldsObject(hooks ...ssot.ResourceHookOption) ssot.Object {
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	autoResume := ssot.Attribute{Name: "auto_resume", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	minNodes := ssot.Attribute{Name: "min_nodes", Type: ssot.AttrInt, Required: true}
	size := ssot.Attribute{Name: "warehouse_size", Type: ssot.AttrEnum, Required: true, Enum: ssot.NewEnum("WarehouseSize", "WarehouseSizes", "XSMALL")}
	backup := ssot.Attribute{
		Name: "backup_instance_families",
		Type: ssot.AttrList,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	}
	nested := ssot.Attribute{
		Name: "storage_location",
		Type: ssot.AttrList,
		Children: []ssot.Attribute{
			{Name: "url", Type: ssot.AttrString},
		},
	}
	monitor := ssot.Attribute{Name: "resource_monitor", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", Required: true}
	notShown := ssot.Attribute{Name: "catalog_namespace", Type: ssot.AttrString}
	createOnly := ssot.Attribute{Name: "initially_suspended", Type: ssot.AttrBool, CreateOnly: true, NativeBool: true}
	enabled := ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, NativeBool: true}
	return ssot.Object{
		Name:   "Pool",
		IdType: "AccountObjectIdentifier",
		Attributes: []ssot.Attribute{
			comment,
			autoResume,
			minNodes,
			size,
			backup,
			nested,
			monitor,
			notShown,
			createOnly,
			enabled,
		},
		Show: ssot.OutputSpec{Columns: []*ssot.Attribute{
			{Name: "owner", Type: ssot.AttrString},
			{Name: "enabled", Type: ssot.AttrBool, NativeBool: true},
			{Name: "initially_suspended", Type: ssot.AttrBool, CreateOnly: true, NativeBool: true},
			{Name: "resource_monitor", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", Required: true},
			{Name: "storage_location", Type: ssot.AttrList, Children: nested.Children},
			{Name: "backup_instance_families", Type: ssot.AttrList, Elem: backup.Elem},
			{Name: "warehouse_size", Type: ssot.AttrEnum, Required: true, Enum: size.Enum, ShowName: "size"},
			{Name: "min_nodes", Type: ssot.AttrInt, Required: true},
			{Name: "auto_resume", Type: ssot.AttrBool},
			{Name: "comment", Type: ssot.AttrString, OptionalInShow: true},
		}},
		ResourceHooks: hooks,
	}
}

func Test_configFieldSets(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: configFieldsObject()}, nil, nil)
	require.Equal(t, []ConfigFieldSet{
		{Name: "comment", Expr: "obj.Comment"},
		{Name: "min_nodes", Expr: "obj.MinNodes"},
		{Name: "warehouse_size", Expr: "obj.Size"},
		{Name: "backup_instance_families", Expr: "obj.BackupInstanceFamilies", List: true},
		{Name: "resource_monitor", Expr: "obj.ResourceMonitor.Name()"},
		{Name: "enabled", Expr: "obj.Enabled"},
	}, model.ConfigFieldSets)
}

func Test_configFieldCode(t *testing.T) {
	obj := ssot.Object{Name: "Pool"}
	code := func(attr ssot.Attribute) (string, string) {
		return configFieldCode(obj, ssot.Column{Attr: &attr, Kind: ssot.ShowOutput})
	}

	autoResume := ssot.Attribute{Name: "auto_resume", Type: ssot.AttrBool}
	expr, mapper := code(autoResume)
	require.Equal(t, "booleanStringFromBool(obj.AutoResume)", expr)
	require.Empty(t, mapper)
	autoResume.OptionalInShow = true
	expr, mapper = code(autoResume)
	require.Equal(t, "obj.AutoResume", expr)
	require.Empty(t, mapper)

	monitor := ssot.Attribute{Name: "resource_monitor", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}
	expr, mapper = code(monitor)
	require.Equal(t, "obj.ResourceMonitor.Name()", expr)
	require.Empty(t, mapper)
	monitor.OptionalInShow = true
	expr, mapper = code(monitor)
	require.Equal(t, "obj.ResourceMonitor", expr)
	require.Equal(t, "(*sdk.AccountObjectIdentifier).Name", mapper)

	target := ssot.Attribute{Name: "target", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", OptionalInShow: true}
	expr, mapper = code(target)
	require.Equal(t, "obj.Target", expr)
	require.Equal(t, "(*sdk.SchemaObjectIdentifier).FullyQualifiedName", mapper)
	target.OptionalInShow = false
	expr, _ = code(target)
	require.Equal(t, "obj.Target.FullyQualifiedName()", expr)
}

func Test_setConfigFields_template(t *testing.T) {
	t.Run("generated", func(t *testing.T) {
		model := ModelFromInputObject(ResourceObject{Object: configFieldsObject(ssot.WithSetConfigFields(ssot.Generated()))}, nil, nil)
		got := renderTemplate(t, "generatedSetConfigFields", model)
		require.Contains(t, got, "func poolSetConfigFields(d *tfschema.ResourceData, obj *sdk.Pool) error {")
		require.Contains(t, got, "return errors.Join(")
		require.Contains(t, got, `d.Set("comment", obj.Comment),`)
		require.Contains(t, got, `d.Set("warehouse_size", obj.Size),`)
		require.Contains(t, got, `d.Set("resource_monitor", obj.ResourceMonitor.Name()),`)
		require.Contains(t, got, `setListKeepingNull(d, "backup_instance_families", obj.BackupInstanceFamilies),`)
		require.NotContains(t, got, "var resourceMonitor")
		call := renderTemplate(t, "setConfigFields", model)
		require.Contains(t, call, "poolSetConfigFields(d, pool),")
		require.NotContains(t, call, "SetConfigFieldsExt")
		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, "func poolSetConfigFields(d *tfschema.ResourceData, obj *sdk.Pool) error {")
		require.NotContains(t, lifecycle, "poolSetConfigFieldsExt")
	})

	t.Run("generated variant show type", func(t *testing.T) {
		model := lifecycleModel(func(obj *ssot.Object) {
			obj.Variant = &ssot.ObjectVariant{Of: &ssot.Object{Name: "Warehouse"}}
			obj.ResourceHooks = []ssot.ResourceHookOption{ssot.WithSetConfigFields(ssot.Generated())}
		})
		require.Contains(t, renderTemplate(t, "generatedSetConfigFields", model), "obj *sdk.Warehouse")
		require.Contains(t, renderTemplate(t, "generatedSetConfigFields", model), "return nil")
	})

	t.Run("generated variant with its own SHOW struct", func(t *testing.T) {
		model := lifecycleModel(func(obj *ssot.Object) {
			base := &ssot.Object{Name: "Warehouse", BaseVariant: &ssot.BaseVariant{ShowVariants: []*ssot.Object{obj}}}
			obj.Variant = &ssot.ObjectVariant{Of: base}
			obj.ResourceHooks = []ssot.ResourceHookOption{ssot.WithSetConfigFields(ssot.Generated())}
		})
		require.Contains(t, renderTemplate(t, "generatedSetConfigFields", model), "obj *sdk.Pool)")
	})

	t.Run("generated empty", func(t *testing.T) {
		model := lifecycleModel(withHooks(ssot.WithSetConfigFields(ssot.Generated())))
		got := renderTemplate(t, "generatedSetConfigFields", model)
		require.Contains(t, got, "func poolSetConfigFields(d *tfschema.ResourceData, obj *sdk.Pool) error {")
		require.Contains(t, got, "return nil")
		require.NotContains(t, got, "errors.Join")
	})

	t.Run("ext call", func(t *testing.T) {
		model := lifecycleModel()
		require.Contains(t, renderTemplate(t, "setConfigFields", model), "poolSetConfigFieldsExt(ctx, d, meta, pool),")
		require.NotContains(t, renderLifecycle(t, model), "func poolSetConfigFields(")
	})

	t.Run("omitted", func(t *testing.T) {
		model := lifecycleModel(withHooks(ssot.WithSetConfigFields(ssot.Omitted())))
		require.NotContains(t, renderTemplate(t, "setConfigFields", model), "SetConfigFields")
		require.NotContains(t, renderLifecycle(t, model), "SetConfigFields")
	})
}

func Test_afterSetConfigFields_template(t *testing.T) {
	t.Run("ext call after the generated function", func(t *testing.T) {
		model := lifecycleModel(withHooks(ssot.WithSetConfigFields(ssot.Generated()), ssot.WithAfterSetConfigFields(ssot.ExtCall())))
		require.Equal(t, "poolAfterSetConfigFieldsExt(ctx, d, meta, pool),\n", renderTemplate(t, "afterSetConfigFields", model))

		lifecycle := renderLifecycle(t, model)
		require.Contains(t, lifecycle, "poolSetConfigFields(d, pool),")
		require.Contains(t, lifecycle, "poolAfterSetConfigFieldsExt(ctx, d, meta, pool),")
		require.Less(t, strings.Index(lifecycle, "poolSetConfigFields(d, pool),"), strings.Index(lifecycle, "poolAfterSetConfigFieldsExt("))
	})

	t.Run("omitted by default", func(t *testing.T) {
		model := lifecycleModel(withHooks(ssot.WithSetConfigFields(ssot.Generated())))
		require.Empty(t, renderTemplate(t, "afterSetConfigFields", model))
		require.NotContains(t, renderLifecycle(t, model), "AfterSetConfigFields")
	})
}

func Test_setConfigFields_optionalIdentifier(t *testing.T) {
	integration := ssot.Attribute{Name: "error_integration", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", OptionalInShow: true}
	model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
		Name:          "Pool",
		IdType:        "AccountObjectIdentifier",
		Attributes:    []ssot.Attribute{integration},
		Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&integration}},
		ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetConfigFields(ssot.Generated())},
	}}, nil, nil)

	require.Contains(t, renderTemplate(t, "generatedSetConfigFields", model), `setOptionalValueWithMapping(d, "error_integration", obj.ErrorIntegration, (*sdk.AccountObjectIdentifier).Name),`)
}

func Test_setConfigFields_optionalInt(t *testing.T) {
	days := ssot.Attribute{Name: "expire_after_days", Type: ssot.AttrInt, OptionalInShow: true}
	size := ssot.Attribute{Name: "size", Type: ssot.AttrInt}
	suspend := ssot.Attribute{Name: "auto_suspend", Type: ssot.AttrInt, OptionalInShow: true, Min: new(0)}
	model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
		Name:          "Pool",
		IdType:        "AccountObjectIdentifier",
		Attributes:    []ssot.Attribute{days, size, suspend},
		Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&days, &size, &suspend}},
		ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetConfigFields(ssot.Generated())},
	}}, nil, nil)

	got := renderTemplate(t, "generatedSetConfigFields", model)
	require.Contains(t, got, `setOptionalIntKeepingNull(d, "expire_after_days", obj.ExpireAfterDays),`)
	require.NotContains(t, got, `setOptionalIntKeepingNull(d, "size"`)
	// 0 is a valid value of auto_suspend, so an unset one is the -1 sentinel.
	require.Contains(t, got, `d.Set("auto_suspend", optionalIntOutputMappingIntDefault(obj.AutoSuspend)),`)
	require.NotContains(t, got, `setOptionalIntKeepingNull(d, "auto_suspend"`)
}

func Test_describeFieldSets(t *testing.T) {
	namespace := ssot.Attribute{Name: "catalog_namespace", Type: ssot.AttrString}
	recipients := ssot.Attribute{Name: "allowed_recipients", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrString}}
	roleArn := ssot.Attribute{Name: "role_arn", Type: ssot.AttrString, Required: true}
	subject := ssot.Attribute{Name: "default_subject", Type: ssot.AttrString, HasSnowflakeDefault: true}
	secret := ssot.Attribute{Name: "secret", Type: ssot.AttrString, OptionalInShow: true}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	object := func(hooks ...ssot.ResourceHookOption) ResourceModel {
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:          "Pool",
			NamePlural:    "Pools",
			IdType:        "AccountObjectIdentifier",
			Attributes:    []ssot.Attribute{namespace, recipients, roleArn, subject, secret, comment},
			Show:          ssot.OutputSpec{Columns: []*ssot.Attribute{&comment}},
			Describe:      ssot.OutputSpec{Columns: []*ssot.Attribute{&namespace, &recipients, &roleArn, &subject, &secret}},
			ResourceHooks: hooks,
		}}, nil, nil)
	}

	t.Run("an optional attribute that only DESCRIBE reports is written", func(t *testing.T) {
		model := object(ssot.WithHandleExternalChangesInDescribe(ssot.Generated()), ssot.WithDescribeInSdk(ssot.Generated()))
		require.Equal(t, []ConfigFieldSet{
			{Name: "catalog_namespace", Expr: "details.CatalogNamespace"},
			{Name: "allowed_recipients", Expr: "details.AllowedRecipients"},
		}, model.DescribeFieldSets)
		require.Contains(t, renderTemplate(t, "generatedHandleExternalChangesInDescribe", model), `d.Set("catalog_namespace", details.CatalogNamespace),`)
	})

	t.Run("nothing without the generated hook", func(t *testing.T) {
		require.Empty(t, object(ssot.WithDescribeInSdk(ssot.Generated())).DescribeFieldSets)
	})
}

func Test_ConfigFieldSets_collections(t *testing.T) {
	accounts := ssot.Attribute{Name: "allowed_accounts", Type: ssot.AttrSet, Required: true, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountIdentifier"}}
	databases := ssot.Attribute{Name: "allowed_databases", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}}
	tables := ssot.Attribute{Name: "tables", Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"}}
	kinds := ssot.Attribute{Name: "object_types", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrEnum, Enum: ssot.NewEnum("Kind", "Kinds", "A")}}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	// the attribute accounts is the to column of another name
	recipients := ssot.Attribute{Name: "accounts", ShowName: "to", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountIdentifier"}}
	to := ssot.Attribute{Name: "to", Type: ssot.AttrList, Readonly: true, Elem: &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountIdentifier"}}

	model := func(attributes []ssot.Attribute, columns ...*ssot.Attribute) ResourceModel {
		return ModelFromInputObject(ResourceObject{Object: ssot.Object{
			Name:       "Widget",
			IdType:     "AccountObjectIdentifier",
			Attributes: attributes,
			Show:       ssot.OutputSpec{Columns: columns},
		}}, nil, nil)
	}
	expressions := func(m ResourceModel) map[string]string {
		sets := make(map[string]string, len(m.ConfigFieldSets))
		for _, set := range m.ConfigFieldSets {
			sets[set.Name] = set.Expr
		}
		return sets
	}

	t.Run("a set or a list of identifiers is mapped to their names", func(t *testing.T) {
		m := model([]ssot.Attribute{accounts, databases, tables, kinds, comment}, &accounts, &databases, &tables, &kinds, &comment)
		require.Equal(t, map[string]string{
			"allowed_accounts":  "collections.Map(obj.AllowedAccounts, sdk.AccountIdentifier.FullyQualifiedName)",
			"allowed_databases": "collections.Map(obj.AllowedDatabases, sdk.AccountObjectIdentifier.Name)",
			"tables":            "collections.Map(obj.Tables, sdk.SchemaObjectIdentifier.FullyQualifiedName)",
			"object_types":      "obj.ObjectTypes",
			"comment":           "obj.Comment",
		}, expressions(m))
		for _, set := range m.ConfigFieldSets {
			require.Equal(t, set.Name == "tables", set.List, set.Name)
		}
	})

	t.Run("an attribute whose SHOW value is adjusted is left to the ext", func(t *testing.T) {
		adjusted := accounts
		adjusted.ShowValueAdjusted = true
		m := model([]ssot.Attribute{adjusted, comment}, &adjusted, &comment)
		require.Equal(t, map[string]string{"comment": "obj.Comment"}, expressions(m))
		require.NotContains(t, m.SetStateToValueFromConfigFields(), "allowed_accounts")
	})

	t.Run("an attribute is read from the column named like its SHOW name", func(t *testing.T) {
		m := model([]ssot.Attribute{recipients}, &to)
		require.Equal(t, map[string]string{"accounts": "collections.Map(obj.To, sdk.AccountIdentifier.FullyQualifiedName)"}, expressions(m))
		require.NotContains(t, m.SetStateToValueFromConfigFields(), "accounts", "SHOW is the source, so the configuration is not copied over it")
	})

	t.Run("a set without a Snowflake default is read from SHOW, not copied from the config", func(t *testing.T) {
		m := model([]ssot.Attribute{databases}, &databases)
		require.NotContains(t, m.SetStateToValueFromConfigFields(), "allowed_databases")
	})

	t.Run("an optional list of identifiers is not generated", func(t *testing.T) {
		optional := databases
		optional.OptionalInShow = true
		require.Panics(t, func() { model([]ssot.Attribute{optional}, &optional) })
	})
}
