package ssot

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/stretchr/testify/require"
)

func Test_IdentityFields(t *testing.T) {
	account := Object{Name: "Pool", IdType: "AccountObjectIdentifier"}
	require.Equal(t, []string{"name"}, classifiedNames(IdentityFields(account)))

	database := Object{Name: "Child", IdType: "DatabaseObjectIdentifier"}
	require.Equal(t, []string{"database", "name"}, classifiedNames(IdentityFields(database)))

	nested := Object{Name: "Nested", IdType: "SchemaObjectIdentifier"}
	fields := IdentityFields(nested)
	require.Equal(t, []string{"database", "schema", "name"}, classifiedNames(fields))
	for _, field := range fields {
		require.True(t, field.ForceNew)
	}

	renameable := Object{Name: "Policy", IdType: "SchemaObjectIdentifier", SupportsRenameTo: true}
	for _, field := range IdentityFields(renameable) {
		require.False(t, field.ForceNew)
	}
}

func Test_ClassifyAttribute_storageAndSdkType(t *testing.T) {
	family := NewEnum("PoolFamily", "PoolFamilies", "SMALL")
	obj := Object{Name: "Pool", IdType: "AccountObjectIdentifier"}

	optionalBool := ClassifyAttribute(obj, Attribute{Name: "auto_resume", Type: AttrBool})
	require.Equal(t, AttrString, optionalBool.Storage)
	require.Equal(t, "bool", optionalBool.SdkType)
	require.Equal(t, "bool", optionalBool.SdkKind)

	nativeBool := ClassifyAttribute(obj, Attribute{Name: "initially_suspended", Type: AttrBool, NativeBool: true})
	require.Equal(t, AttrBool, nativeBool.Storage)
	require.Empty(t, nativeBool.SdkType)
	require.False(t, nativeBool.Required)

	requiredBool := ClassifyAttribute(obj, Attribute{Name: "enabled", Type: AttrBool, Required: true})
	require.Equal(t, AttrBool, requiredBool.Storage)
	require.Empty(t, requiredBool.SdkType)

	enumField := ClassifyAttribute(obj, Attribute{Name: "instance_family", Type: AttrEnum, Enum: family, Required: true})
	require.Equal(t, AttrString, enumField.Storage)
	require.Equal(t, "sdk.PoolFamily", enumField.SdkType)
	require.Equal(t, "enum", enumField.SdkKind)

	narrow := NewEnum("WarehouseTypeUserSettable", "", "STANDARD").WithSdkType("WarehouseType")
	narrowField := ClassifyAttribute(obj, Attribute{Name: "warehouse_type", Type: AttrEnum, Enum: narrow})
	require.Equal(t, "sdk.WarehouseType", narrowField.SdkType)

	identifier := ClassifyAttribute(obj, Attribute{Name: "for_application", Type: AttrIdentifier, IdentifierType: "AccountObjectIdentifier"})
	require.Equal(t, "sdk.AccountObjectIdentifier", identifier.SdkType)
	require.Equal(t, "identifier", identifier.SdkKind)

	number := ClassifyAttribute(obj, Attribute{Name: "min_nodes", Type: AttrInt, Required: true})
	require.Equal(t, AttrInt, number.Storage)
	require.Empty(t, number.SdkType)
}

func Test_ClassifyParameter_primitiveStaysOnStorageType(t *testing.T) {
	boolParameter := ClassifyParameter("enable_console_output", "bool")
	require.Equal(t, AttrBool, boolParameter.Storage)
	require.Empty(t, boolParameter.SdkType)

	intParameter := ClassifyParameter("data_retention_time_in_days", "int")
	require.Equal(t, AttrInt, intParameter.Storage)
	require.Empty(t, intParameter.SdkType)

	enumParameter := ClassifyParameter("log_level", "LogLevel")
	require.Equal(t, AttrString, enumParameter.Storage)
	require.Equal(t, "sdk.LogLevel", enumParameter.SdkType)
	require.Equal(t, "enum", enumParameter.SdkKind)

	identifierParameter := ClassifyParameter("external_volume", "AccountObjectIdentifier")
	require.Equal(t, "sdk.AccountObjectIdentifier", identifierParameter.SdkType)
	require.Equal(t, "identifier", identifierParameter.SdkKind)
}

func classifiedNames(fields []ClassifiedField) []string {
	return collections.Map(fields, func(field ClassifiedField) string { return field.Name })
}

func Test_ClassifyAttribute_collectionOfEnums(t *testing.T) {
	obj := Object{Name: "Pool", IdType: "AccountObjectIdentifier"}
	family := NewEnum("PoolFamily", "PoolFamilies", "SMALL")
	narrow := NewEnum("PoolSizeUserSettable", "", "SMALL").WithSdkType("PoolSize")

	list := ClassifyAttribute(obj, Attribute{Name: "families", Type: AttrList, Elem: &Attribute{Type: AttrEnum, Enum: family}})
	require.Equal(t, AttrList, list.Storage)
	require.Equal(t, AttrString, list.Elem)
	require.Equal(t, "sdk.PoolFamily", list.SdkType)
	require.Equal(t, "enum", list.SdkKind)

	set := ClassifyAttribute(obj, Attribute{Name: "sizes", Type: AttrSet, Elem: &Attribute{Type: AttrEnum, Enum: narrow}})
	require.Equal(t, AttrSet, set.Storage)
	require.Equal(t, "sdk.PoolSize", set.SdkType)
	require.Equal(t, "enum", set.SdkKind)

	strings := ClassifyAttribute(obj, Attribute{Name: "names", Type: AttrList, Elem: &Attribute{Type: AttrString}})
	require.Empty(t, strings.SdkType)
	require.Empty(t, strings.SdkKind)
}

func Test_ClassifyAttribute_objectList(t *testing.T) {
	list := Attribute{Name: "location", Type: AttrList, Required: true, Elem: ObjectElem([]Attribute{{Name: "url", Type: AttrString}})}
	require.Equal(t, ClassifiedField{Name: "location", Storage: AttrList, Required: true}, ClassifyAttribute(Object{Name: "Widget"}, list))
}

func Test_ClassifyAttribute_singleBlock(t *testing.T) {
	got := ClassifyAttribute(Object{Name: "Widget"}, Attribute{Name: "block", Type: AttrObject, Required: true, Children: []Attribute{{Name: "leaf", Type: AttrString}}})
	require.Equal(t, ClassifiedField{Name: "block", Storage: AttrList, Required: true, Children: []ClassifiedField{{Name: "leaf", Storage: AttrString}}}, got)
}

func Test_ClassifyAttribute_singleBlockChildren(t *testing.T) {
	inner := Attribute{Name: "inner", Type: AttrObject, Children: []Attribute{{Name: "count", Type: AttrInt, Required: true}}}
	block := Attribute{
		Name: "block",
		Type: AttrObject,
		Children: []Attribute{
			{Name: "secret", Type: AttrString, Required: true},
			{Name: "stage", Type: AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"},
			{Name: "fixed_text", Type: AttrBool, SqlOnly: true},
			inner,
		},
	}
	got := ClassifyAttribute(Object{Name: "Widget"}, block)
	require.Equal(t, []string{"secret", "stage", "inner"}, collections.Map(got.Children, func(f ClassifiedField) string { return f.Name }), "a SqlOnly child is not a field of the block")
	require.True(t, got.Children[0].Required)
	require.Equal(t, "sdk.SchemaObjectIdentifier", got.Children[1].SdkType)
	require.Equal(t, []ClassifiedField{{Name: "count", Storage: AttrInt, Required: true}}, got.Children[2].Children, "a block nested in a block keeps its children")
}

func Test_ClassifyAttribute_listOfObjectsHasNoChildren(t *testing.T) {
	list := Attribute{Name: "location", Type: AttrList, Elem: ObjectElem([]Attribute{{Name: "url", Type: AttrString}})}
	require.Empty(t, ClassifyAttribute(Object{Name: "Widget"}, list).Children)
}

func Test_ClassifyAttribute_storage(t *testing.T) {
	tests := map[string]struct {
		attr       Attribute
		storage    AttributeType
		intDefault bool
		boolString bool
	}{
		"string":                   {Attribute{Name: "a", Type: AttrString}, AttrString, false, false},
		"float":                    {Attribute{Name: "a", Type: AttrFloat}, AttrString, false, false},
		"time":                     {Attribute{Name: "a", Type: AttrTime}, AttrString, false, false},
		"optional bool":            {Attribute{Name: "a", Type: AttrBool}, AttrString, false, true},
		"create-only bool":         {Attribute{Name: "a", Type: AttrBool, CreateOnly: true}, AttrString, false, true},
		"required bool":            {Attribute{Name: "a", Type: AttrBool, Required: true}, AttrBool, false, false},
		"native bool":              {Attribute{Name: "a", Type: AttrBool, NativeBool: true}, AttrBool, false, false},
		"int":                      {Attribute{Name: "a", Type: AttrInt}, AttrInt, false, false},
		"int whose min is above 0": {Attribute{Name: "a", Type: AttrInt, Min: new(1)}, AttrInt, false, false},
		"int whose min allows 0":   {Attribute{Name: "a", Type: AttrInt, Min: new(0)}, AttrInt, true, false},
		"required int with min 0":  {Attribute{Name: "a", Type: AttrInt, Min: new(0), Required: true}, AttrInt, false, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := tt.attr.Classify()
			require.Equal(t, tt.storage, got.Storage)
			require.Equal(t, tt.intDefault, got.IntDefault)
			require.Equal(t, tt.boolString, got.IsBoolString())
		})
	}
}
