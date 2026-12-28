//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_Schemas_DefaultMetadataWriteFormat(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	id := testClientHelper().Ids.RandomDatabaseObjectIdentifier()
	_, cleanup := testClientHelper().Schema.CreateSchemaWithRequest(t, id, sdk.NewCreateSchemaRequest(id).
		WithDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatIceberg))
	t.Cleanup(cleanup)

	assertFormat := func(t *testing.T, expected sdk.DefaultMetadataWriteFormat, expectedLevel sdk.ParameterType) {
		t.Helper()
		params, err := client.Schemas.ShowParameters(ctx, id)
		require.NoError(t, err)
		param := helpers.FindParameter(t, params, sdk.SchemaParameterDefaultMetadataWriteFormat)
		assert.Equal(t, string(expected), param.Value)
		assert.Equal(t, expectedLevel, param.Level)
	}

	t.Run("create with the parameter", func(t *testing.T) {
		assertFormat(t, sdk.DefaultMetadataWriteFormatIceberg, sdk.ParameterTypeSchema)
	})

	t.Run("alter: set to the default value", func(t *testing.T) {
		err := client.Schemas.Alter(ctx, sdk.NewAlterSchemaRequest(id).WithSet(
			*sdk.NewSchemaSetRequest().WithDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatSnowflake),
		))
		require.NoError(t, err)
		assertFormat(t, sdk.DefaultMetadataWriteFormatSnowflake, sdk.ParameterTypeSchema)
	})

	t.Run("alter: set and unset", func(t *testing.T) {
		err := client.Schemas.Alter(ctx, sdk.NewAlterSchemaRequest(id).WithSet(
			*sdk.NewSchemaSetRequest().WithDefaultMetadataWriteFormat(sdk.DefaultMetadataWriteFormatIceberg),
		))
		require.NoError(t, err)
		assertFormat(t, sdk.DefaultMetadataWriteFormatIceberg, sdk.ParameterTypeSchema)

		err = client.Schemas.Alter(ctx, sdk.NewAlterSchemaRequest(id).WithUnset(
			*sdk.NewSchemaUnsetRequest().WithDefaultMetadataWriteFormat(true),
		))
		require.NoError(t, err)
		assertFormat(t, sdk.DefaultMetadataWriteFormatSnowflake, "")
	})
}
