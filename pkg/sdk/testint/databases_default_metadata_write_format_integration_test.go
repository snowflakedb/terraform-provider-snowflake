//go:build account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_Databases_DefaultMetadataWriteFormat(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	id := testClientHelper().Ids.RandomAccountObjectIdentifier()
	_, cleanup := testClientHelper().Database.CreateDatabaseWithRequest(t, sdk.NewCreateDatabaseRequest(id).
		WithDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatIceberg))
	t.Cleanup(cleanup)

	assertFormat := func(t *testing.T, expected sdk.DefaultMetadataWriteFormat, expectedLevel sdk.ParameterType) {
		t.Helper()
		params, err := client.Databases.ShowParameters(ctx, id)
		require.NoError(t, err)
		param := helpers.FindParameter(t, params, sdk.DatabaseParameterDefaultMetadataWriteFormat)
		assert.Equal(t, string(expected), param.Value)
		assert.Equal(t, expectedLevel, param.Level)
	}

	t.Run("create with the parameter", func(t *testing.T) {
		assertFormat(t, sdk.DefaultMetadataWriteFormatIceberg, sdk.ParameterTypeDatabase)
	})

	t.Run("alter: set to the default value", func(t *testing.T) {
		err := client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithSet(
			*sdk.NewDatabaseSetRequest().WithDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatSnowflake),
		))
		require.NoError(t, err)
		assertFormat(t, sdk.DefaultMetadataWriteFormatSnowflake, sdk.ParameterTypeDatabase)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		err := client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithSet(
			*sdk.NewDatabaseSetRequest().WithDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatIceberg),
		))
		require.NoError(t, err)
		assertFormat(t, sdk.DefaultMetadataWriteFormatIceberg, sdk.ParameterTypeDatabase)

		err = client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithUnset(
			*sdk.NewDatabaseUnsetRequest().WithDefaultMetadataWriteFormat(true),
		))
		require.NoError(t, err)
		assertFormat(t, sdk.DefaultMetadataWriteFormatSnowflake, "")
	})
}
