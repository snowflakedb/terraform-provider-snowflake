package resources_test

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/stretchr/testify/assert"
)

func Test_DatabaseResources_DefaultMetadataWriteFormatAttribute(t *testing.T) {
	const attribute = "default_metadata_write_format"

	assert.Contains(t, resources.Database().Schema, attribute)
	assert.Contains(t, resources.SharedDatabase().Schema, attribute)
	// The parameter is not part of the CREATE DATABASE ... AS REPLICA OF syntax.
	assert.NotContains(t, resources.SecondaryDatabase().Schema, attribute)
}
