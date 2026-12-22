package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func Test_goTypeKinds(t *testing.T) {
	tests := map[string][2]string{
		"string":                        {"string", "string"},
		"*int":                          {"*int", "*int"},
		"time.Time":                     {"time.Time", "struct"},
		"WarehouseType":                 {"sdk.WarehouseType", "struct"},
		"sdk.ExternalVolumeDetails":     {"sdk.ExternalVolumeDetails", "struct"},
		"*sdk.ExternalVolumeDetails":    {"*sdk.ExternalVolumeDetails", "*struct"},
		"[]AuthenticationMethodsOption": {"[]sdk.AuthenticationMethodsOption", "slice"},
		"[]sdk.StorageLocationDetails":  {"[]sdk.StorageLocationDetails", "slice"},
	}
	for goType, want := range tests {
		t.Run(goType, func(t *testing.T) {
			concrete, underlying := goTypeKinds(goType)
			require.Equal(t, want, [2]string{concrete, underlying})
		})
	}
}

func Test_columnGoType(t *testing.T) {
	scope := ssot.NewEnum("TargetScope", "TargetScopes", "ALL")
	scopes := &ssot.Attribute{Name: "scopes", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrEnum, Enum: scope}}
	owner := &ssot.Attribute{Name: "owner", Type: ssot.AttrString}

	plain := ssot.Object{Name: "Widget", Generators: []ssot.GeneratorOption{ssot.WithSdk(ssot.SdkShow(ssot.SdkShowPlainOnly(scopes, "[]TargetScope")))}}
	concrete, underlying := columnGoType(plain, ssot.Column{Attr: scopes, Kind: ssot.ShowOutput})
	require.Equal(t, [2]string{"[]sdk.TargetScope", "slice"}, [2]string{concrete, underlying})

	details := ssot.Object{Name: "Widget", Generators: []ssot.GeneratorOption{ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeDetails()))}}
	concrete, underlying = columnGoType(details, ssot.Column{Attr: scopes, Kind: ssot.DescribeOutput})
	require.Equal(t, [2]string{"[]sdk.TargetScope", "slice"}, [2]string{concrete, underlying})

	concrete, underlying = columnGoType(plain, ssot.Column{Attr: owner, Kind: ssot.ShowOutput})
	require.Equal(t, [2]string{"string", "string"}, [2]string{concrete, underlying})

	arguments := &ssot.Attribute{Name: "arguments", Type: ssot.AttrString, PairedPlainKind: "[]datatypes.DataType"}
	concrete, underlying = columnGoType(plain, ssot.Column{Attr: arguments, Kind: ssot.ShowOutput})
	require.Equal(t, [2]string{"[]datatypes.DataType", "slice"}, [2]string{concrete, underlying})

	returns := &ssot.Attribute{Name: "returns", Type: ssot.AttrString, PairedPlainKind: "NormalizedReturns"}
	concrete, underlying = columnGoType(details, ssot.Column{Attr: returns, Kind: ssot.DescribeOutput})
	require.Equal(t, [2]string{"sdk.NormalizedReturns", "struct"}, [2]string{concrete, underlying})
}

func Test_nestedGoType(t *testing.T) {
	obj := ssot.Object{Name: "ExternalVolume"}
	locations := &ssot.Attribute{Name: "storage_locations", Type: ssot.AttrList, Elem: ssot.ObjectElem(nil)}
	config := &ssot.Attribute{Name: "rest_config", Type: ssot.AttrObject}
	require.Equal(t, "[]sdk.ExternalVolumeStorageLocationDetails", nestedGoType(obj, ssot.Column{Attr: locations, Kind: ssot.DescribeOutput}))
	require.Equal(t, "sdk.ExternalVolumeRestConfigDetails", nestedGoType(obj, ssot.Column{Attr: config, Kind: ssot.DescribeOutput}))
	require.Panics(t, func() {
		nestedGoType(obj, ssot.Column{Attr: &ssot.Attribute{Name: "name", Type: ssot.AttrString}})
	})
}
