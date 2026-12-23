package genhelpers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_SdkMethodSuffix(t *testing.T) {
	require.Equal(t, "Bool", SdkMethodSuffix("bool"))
	require.Equal(t, "Enum", SdkMethodSuffix("enum"))
	require.Equal(t, "Sdk", SdkMethodSuffix("identifier"))
}

func Test_SdkValueMapper(t *testing.T) {
	require.Equal(t, "strconv.FormatBool(autoResume)", RunMapper(SdkValueMapper("bool", "bool"), "autoResume"))
	require.Equal(t, "forApplication.Name()", RunMapper(SdkValueMapper("identifier", "sdk.AccountObjectIdentifier"), "forApplication"))
	require.Equal(t, "backupPolicy.FullyQualifiedName()", RunMapper(SdkValueMapper("identifier", "sdk.SchemaObjectIdentifier"), "backupPolicy"))
	require.Equal(t, "forSchema.FullyQualifiedName()", RunMapper(SdkValueMapper("identifier", "sdk.DatabaseObjectIdentifier"), "forSchema"))
	require.Equal(t, "primary.FullyQualifiedName()", RunMapper(SdkValueMapper("identifier", "sdk.ExternalObjectIdentifier"), "primary"))
	require.Equal(t, "account.FullyQualifiedName()", RunMapper(SdkValueMapper("identifier", "sdk.AccountIdentifier"), "account"))
	require.Equal(t, "string(instanceFamily)", RunMapper(SdkValueMapper("enum", "sdk.WarehouseType"), "instanceFamily"))
	require.Equal(t, "strconv.FormatBool(expected)", RunMapper(SdkValueMapper("bool", "bool"), "expected"))
}
