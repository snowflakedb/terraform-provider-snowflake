package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_SdkRequestNames(t *testing.T) {
	obj := Object{Name: "Pool", SdkCreateRequestObjectName: "PoolArguments"}

	require.Equal(t, "CreatePoolRequest", obj.SdkRequestName("Create"))
	require.Equal(t, "PoolSetRequest", obj.SdkSetRequestName())
	require.Equal(t, "PoolUnsetRequest", obj.SdkUnsetRequestName())
}

func Test_SdkRequestNames_followTheSdkGenerator(t *testing.T) {
	t.Run("the query struct name override is the request", func(t *testing.T) {
		obj := Object{Name: "Pool", Generators: []GeneratorOption{WithSdk(SdkDefineFromSsot(), SdkCreate(SdkCreateQueryStructName("CreatePoolWithArgs")))}}
		require.Equal(t, "CreatePoolWithArgsRequest", obj.SdkRequestName("Create"))
		require.Equal(t, "AlterPoolRequest", obj.SdkRequestName("Alter"))
	})

	t.Run("a variant uses its request stem, and its own alter", func(t *testing.T) {
		base := Object{Name: "Warehouse", Alter: AlterSpec{Clauses: []AlterClause{{Kind: AlterClauseSet}}}}
		variant := Object{Name: "WarehouseAdaptive", Variant: &ObjectVariant{Of: &base, RequestObjectName: "AdaptiveWarehouse"}, Alter: base.Alter}
		require.Equal(t, "CreateAdaptiveWarehouseRequest", variant.SdkRequestName("Create"))
		require.Equal(t, "AlterAdaptiveWarehouseRequest", variant.SdkRequestName("Alter"))
		require.Equal(t, "WarehouseAdaptiveSetRequest", variant.SdkSetRequestName())
		require.Equal(t, "Adaptive", variant.VariantSuffix())
	})

	t.Run("a variant without an alter is altered like its base", func(t *testing.T) {
		base := Object{Name: "CatalogIntegration", Alter: AlterSpec{Clauses: []AlterClause{{Kind: AlterClauseSet}}}}
		variant := Object{Name: "CatalogIntegrationGlue", Variant: &ObjectVariant{Of: &base}}
		require.Equal(t, "AlterCatalogIntegrationRequest", variant.SdkRequestName("Alter"))
		require.Equal(t, "CatalogIntegrationSetRequest", variant.SdkSetRequestName())
		require.Equal(t, "CatalogIntegrationUnsetRequest", variant.SdkUnsetRequestName())
	})
}

func Test_SdkRequestFields_enumType(t *testing.T) {
	userSettable := NewEnum("TypeUserSettable", "", "STANDARD").WithSdkType("Type")
	shown := NewEnum("Type", "", "STANDARD", "ADAPTIVE")
	attr := Attribute{Name: "type", Type: AttrEnum, Enum: userSettable, ShowEnum: shown, CreateSql: Clause(SingleQuotes())}

	fields := SdkRequestFields([]*Attribute{&attr}, ClauseCreate)
	require.Equal(t, "Type", fields[0].ValueType, "the SDK field has the type of the column, as the SDK generator builds it")
}

func Test_SdkScalarKind(t *testing.T) {
	family := NewEnum("Family", "Families", "SMALL")
	tests := []struct {
		name   string
		attr   Attribute
		clause SqlClause
		want   string
	}{
		{name: "int", attr: Attribute{Type: AttrInt}, clause: PlainParameter(), want: "int"},
		{name: "bool", attr: Attribute{Type: AttrBool}, clause: PlainParameter(), want: "bool"},
		{name: "string", attr: Attribute{Type: AttrString}, clause: StringParameter(), want: "string"},
		{name: "string that SET can clear", attr: Attribute{Type: AttrString}, clause: StringParameter(AllowEmpty()), want: "StringAllowEmpty"},
		{name: "enum", attr: Attribute{Type: AttrEnum, Enum: family}, clause: PlainParameter(), want: "Family"},
		{name: "identifier", attr: Attribute{Type: AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}, clause: IdentifierKeyword("SchemaObjectIdentifier"), want: "SchemaObjectIdentifier"},
		{name: "identifier as a parameter is quoted text", attr: Attribute{Type: AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}, clause: StringParameter(), want: "string"},
		{name: "not a scalar", attr: Attribute{Type: AttrList}, clause: PlainParameter(), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, SdkScalarKind(tt.attr, tt.clause))
		})
	}
}

func Test_SdkRequestFields(t *testing.T) {
	family := NewEnum("Family", "Families", "SMALL")
	minNodes := Attribute{Name: "min_nodes", Type: AttrInt, Required: true}
	app := Attribute{Name: "for_application", Type: AttrIdentifier, IdentifierType: "AccountObjectIdentifier"}
	families := Attribute{Name: "backup_families", Type: AttrList, Elem: &Attribute{Type: AttrEnum, Enum: family}}
	renamed := Attribute{Name: "comment", Type: AttrString, SetSql: Clause(FieldName("NewComment"))}
	attrs := []*Attribute{&minNodes, Tags, &app, &families, &renamed}

	t.Run("create", func(t *testing.T) {
		fields := SdkRequestFields(attrs, ClauseCreate)
		require.Equal(t, []SdkRequestField{
			{Attr: &minNodes, Name: "MinNodes", Required: true, ValueType: "int"},
			{Attr: &app, Name: "ForApplication", ValueType: "AccountObjectIdentifier"},
			{Attr: &families, Name: "BackupFamilies", Slice: true, ItemType: "Family"},
			{Attr: &renamed, Name: "Comment", ValueType: "string"},
		}, fields)
		require.False(t, fields[0].Pointer())
		require.True(t, fields[1].Pointer())
		require.False(t, fields[2].Pointer())
	})

	t.Run("set is optional and keeps the clause field name", func(t *testing.T) {
		fields := SdkRequestFields([]*Attribute{&minNodes, &renamed}, ClauseSet)
		require.False(t, fields[0].Required)
		require.Equal(t, ClauseSet, fields[0].Use)
		require.Equal(t, "NewComment", fields[1].Name)
	})

	t.Run("unset is a bool", func(t *testing.T) {
		fields := SdkRequestFields([]*Attribute{&families}, ClauseUnset)
		require.Equal(t, []SdkRequestField{{Attr: &families, Use: ClauseUnset, Name: "BackupFamilies", ValueType: "bool"}}, fields)
	})
}

func Test_SdkLiteral(t *testing.T) {
	family := NewEnum("Family", "Families", "SMALL")
	userSettable := NewEnum("TypeUserSettable", "", "STANDARD").WithSdkType("Type")
	count := Attribute{Name: "count", Type: AttrInt, Min: new(1)}
	families := Attribute{Name: "families", Type: AttrList, Elem: &Attribute{Type: AttrEnum, Enum: family}}
	family2 := Attribute{Name: "family", Type: AttrEnum, Enum: userSettable}

	require.Equal(t, "3", count.SdkLiteral(3))
	require.Equal(t, "true", Attribute{Name: "b", Type: AttrBool}.SdkLiteral(true))
	require.Equal(t, `"a"`, Attribute{Name: "s", Type: AttrString}.SdkLiteral("a"))
	require.Equal(t, "sdk.TypeStandard", family2.SdkLiteral("STANDARD"), "an enum with an SDK type has the constants of that type")
	require.Panics(t, func() { count.SdkLiteral(0) }, "below Min")
	require.Panics(t, func() { count.SdkLiteral("3") }, "not an int")

	fields := SdkRequestFields([]*Attribute{&families, &count}, ClauseCreate)
	require.Equal(t, "[]sdk.Family{sdk.FamilySmall}", fields[0].SdkLiteral("SMALL"))
	require.Equal(t, "5", fields[1].SdkLiteral(5))
	require.False(t, fields[1].ValueIsSdkType())
	require.True(t, SdkRequestField{ValueType: "AccountObjectIdentifier"}.ValueIsSdkType())
}

func Test_ParameterDef_SdkRequestField(t *testing.T) {
	t.Run("an int, a bool, and a string are builtin pointers", func(t *testing.T) {
		field := ParameterDef{SqlName: "MAX_CONCURRENCY_LEVEL", Kind: "int", DefaultValue: "8"}.SdkRequestField(ClauseSet)
		require.Equal(t, "MaxConcurrencyLevel", field.Name)
		require.Equal(t, "int", field.ValueType)
		require.True(t, field.Pointer())
		require.False(t, field.ValueIsSdkType())
	})

	t.Run("a bool has the default of the parameter as its Default, and an int has none", func(t *testing.T) {
		field := ParameterDef{SqlName: "ENABLE_X", Kind: "bool", DefaultValue: "false"}.SdkRequestField(ClauseCreate)
		require.Equal(t, false, field.Attr.Default.Items[0])

		field = ParameterDef{SqlName: "MAX_CONCURRENCY_LEVEL", Kind: "int", DefaultValue: "8"}.SdkRequestField(ClauseSet)
		require.Nil(t, field.Attr.Default)
	})

	t.Run("an identifier is an sdk type", func(t *testing.T) {
		field := ParameterDef{SqlName: "FALLBACK_WAREHOUSE", Kind: "AccountObjectIdentifier"}.SdkRequestField(ClauseCreate)
		require.Equal(t, AttrIdentifier, field.Attr.Type)
		require.Equal(t, "AccountObjectIdentifier", field.ValueType)
		require.True(t, field.ValueIsSdkType())
	})

	t.Run("UNSET is a bool", func(t *testing.T) {
		field := ParameterDef{SqlName: "FALLBACK_WAREHOUSE", Kind: "AccountObjectIdentifier"}.SdkRequestField(ClauseUnset)
		require.Equal(t, "bool", field.ValueType)
	})

	t.Run("another kind has no request field", func(t *testing.T) {
		require.Panics(t, func() { ParameterDef{SqlName: "LOG_LEVEL", Kind: "LogLevel"}.SdkRequestField(ClauseSet) })
	})
}
