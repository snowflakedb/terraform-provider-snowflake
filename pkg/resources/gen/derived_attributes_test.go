package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func derivedModel(column ssot.Attribute, hooks ...ssot.ResourceHookOption) ResourceModel {
	transient := ssot.Attribute{Name: "is_transient", Type: ssot.AttrBool, ForceNew: true, HasSnowflakeDefault: true}
	managed := ssot.Attribute{Name: "with_managed_access", Type: ssot.AttrBool, HasSnowflakeDefault: true}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	return ModelFromInputObject(ResourceObject{Object: ssot.Object{
		Name:       "Widget",
		IdType:     "AccountObjectIdentifier",
		Attributes: []ssot.Attribute{transient, managed, comment},
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&column, &comment}},
		DerivedAttributes: []ssot.DerivedAttribute{
			{Attribute: &transient, Column: &column, Mapping: "widgetIsTransientFromOptions"},
			{Attribute: &managed, Column: &column, Mapping: "widgetManagedFromOptions"},
		},
		ResourceHooks: hooks,
	}}, nil, nil)
}

func Test_DerivedAttributes_import(t *testing.T) {
	model := derivedModel(ssot.Attribute{Name: "options", Type: ssot.AttrString, OptionalInShow: true, Readonly: true}, ssot.WithSetFieldsNotSetByRead(ssot.Generated()))
	require.Equal(t, []string{
		`importBooleanStringAttribute(d, "is_transient", importPermissiveMode, widgetIsTransientFromOptions(derivedOptionalColumnValue(widget.Options)))`,
		`importBooleanStringAttribute(d, "with_managed_access", importPermissiveMode, widgetManagedFromOptions(derivedOptionalColumnValue(widget.Options)))`,
	}, model.ImportAttributeSets())
	require.False(t, model.ImportShowRowIgnored())
	require.True(t, model.SupportsImportPermissiveMode())

	enum := derivedModel(ssot.Attribute{Name: "options", Type: ssot.AttrEnum, Enum: ssot.NewEnum("WidgetOptions", "WidgetOptionsList", "A"), Readonly: true}, ssot.WithSetFieldsNotSetByRead(ssot.Generated()))
	require.Equal(t, `importBooleanStringAttribute(d, "is_transient", importPermissiveMode, widgetIsTransientFromOptions(string(widget.Options)))`, enum.ImportAttributeSets()[0])

	plain := derivedModel(ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true}, ssot.WithSetFieldsNotSetByRead(ssot.Generated()))
	require.Equal(t, `importBooleanStringAttribute(d, "is_transient", importPermissiveMode, widgetIsTransientFromOptions(widget.Options))`, plain.ImportAttributeSets()[0])
}

func Test_DerivedAttributes_externalChanges(t *testing.T) {
	model := derivedModel(ssot.Attribute{Name: "options", Type: ssot.AttrString, OptionalInShow: true, Readonly: true}, ssot.WithHandleExternalChanges(ssot.Generated()), ssot.WithShowByIdSafelyInSdk(ssot.Generated()))
	build := model.ShowExternalChanges()
	require.Equal(t, []string{
		"isTransientDerived := widgetIsTransientFromOptions(derivedOptionalColumnValue(widget.Options))",
		"withManagedAccessDerived := widgetManagedFromOptions(derivedOptionalColumnValue(widget.Options))",
	}, build.Prepare)
	require.Equal(t, []ExternalChangeMapping{
		{
			OutputKey: "options", ConfigKey: "is_transient", Compare: "isTransientDerived", Set: "booleanStringFromBool(isTransientDerived)",
			Normalize: "func(x any) any { return widgetIsTransientFromOptions(x.(string)) }",
		},
		{
			OutputKey: "options", ConfigKey: "with_managed_access", Compare: "withManagedAccessDerived", Set: "booleanStringFromBool(withManagedAccessDerived)",
			Normalize: "func(x any) any { return widgetManagedFromOptions(x.(string)) }",
		},
	}, build.Mappings)

	got := renderTemplate(t, "generatedHandleExternalChanges", model)
	require.Contains(t, got, `outputMapping{"options", "is_transient", isTransientDerived, booleanStringFromBool(isTransientDerived), func(x any) any { return widgetIsTransientFromOptions(x.(string)) }},`)
}

func Test_DerivedAttributes_notOmittedWithoutComparedColumn(t *testing.T) {
	model := derivedModel(ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true})
	require.False(t, model.comparesNoShowColumn())
}

func Test_DerivedAttributes_diffSuppressAndComputedIf(t *testing.T) {
	model := derivedModel(ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true}, ssot.WithShowOutputSchema(ssot.Generated()))
	for _, attr := range model.Attributes {
		switch attr.Name {
		case "is_transient", "with_managed_access":
			require.Equal(t, `IgnoreChangeToCurrentSnowflakeValueInShowWithMapping("options", func(x any) any { return booleanStringFromBool(`+map[string]string{"is_transient": "widgetIsTransientFromOptions", "with_managed_access": "widgetManagedFromOptions"}[attr.Name]+`(x.(string))) })`, attr.DiffSuppressExpr)
		}
	}
	// is_transient is ForceNew, so only with_managed_access marks show_output computed.
	require.Equal(t, []string{"with_managed_access"}, model.derivedChangeKeys())
}

func Test_DerivedAttributes_withoutDefault(t *testing.T) {
	provider := ssot.Attribute{Name: "notification_provider", Type: ssot.AttrEnum, Enum: ssot.NewEnum("Provider", "Providers", "AWS_SNS"), FixedValue: "AWS_SNS"}
	enabled := ssot.Attribute{Name: "enabled", Type: ssot.AttrBool, NativeBool: true}
	comment := ssot.Attribute{Name: "comment", Type: ssot.AttrString}
	integrationType := ssot.Attribute{Name: "type", Type: ssot.AttrString, Readonly: true}
	state := ssot.Attribute{Name: "state", Type: ssot.AttrEnum, Enum: ssot.NewEnum("WidgetState", "WidgetStates", "started"), Readonly: true}
	model := ModelFromInputObject(ResourceObject{Object: ssot.Object{
		Name:       "Widget",
		IdType:     "AccountObjectIdentifier",
		Attributes: []ssot.Attribute{provider, enabled, comment},
		Show:       ssot.OutputSpec{Columns: []*ssot.Attribute{&integrationType, &state, &comment}},
		DerivedAttributes: []ssot.DerivedAttribute{
			{Attribute: &provider, Column: &integrationType, Mapping: "providerFromType"},
			{Attribute: &enabled, Column: &state, Mapping: "enabledFromState"},
		},
		ResourceHooks: []ssot.ResourceHookOption{ssot.WithSetFieldsNotSetByRead(ssot.Generated()), ssot.WithHandleExternalChanges(ssot.Generated())},
	}}, nil, nil)

	names := make([]string, 0, len(model.ConfigFieldSets))
	for _, set := range model.ConfigFieldSets {
		names = append(names, set.Name+"="+set.Expr)
	}
	require.Equal(t, []string{
		"notification_provider=providerFromType(obj.Type)",
		"enabled=enabledFromState(string(obj.State))",
		"comment=obj.Comment",
	}, names)

	// they are written on every read, so neither the import nor the drift detection touches them
	require.Empty(t, model.ImportAttributeSets())
	require.Empty(t, model.ShowExternalChanges().Mappings)
	require.NotContains(t, model.SetStateToValueFromConfigFields(), "enabled")
	for _, attr := range model.Attributes {
		require.Empty(t, attr.DiffSuppressExpr, attr.Name)
	}
	require.Equal(t, []string{"enabled"}, model.derivedChangeKeys())
}
