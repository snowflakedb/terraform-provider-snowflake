package helpers

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// IcebergExternalCatalogFixtures describes the preconfigured objects used by the tests that create
// Iceberg tables from external catalogs (AWS Glue and Iceberg REST). Snowflake generates the IAM user and
// external ID for these objects, so they cannot be created per test run; see
// pkg/sdk/testint/testdata/iceberg_tables/README.md for the setup.
type IcebergExternalCatalogFixtures struct {
	ExternalVolumeId sdk.AccountObjectIdentifier
	AwsGlueCatalogId sdk.AccountObjectIdentifier
	RestCatalogId    sdk.AccountObjectIdentifier
	CatalogTableName string
	CatalogNamespace string
}

// GetIcebergExternalCatalogFixturesOrSkip returns the fixtures for the Iceberg tables from the AWS Glue and
// the Iceberg REST catalogs, or skips the test when any of them is not configured.
func GetIcebergExternalCatalogFixturesOrSkip(t *testing.T) IcebergExternalCatalogFixtures {
	t.Helper()
	return IcebergExternalCatalogFixtures{
		ExternalVolumeId: sdk.NewAccountObjectIdentifier(testenvs.GetOrSkipTest(t, testenvs.IcebergExternalVolume)),
		AwsGlueCatalogId: sdk.NewAccountObjectIdentifier(testenvs.GetOrSkipTest(t, testenvs.IcebergAwsGlueCatalogIntegration)),
		RestCatalogId:    sdk.NewAccountObjectIdentifier(testenvs.GetOrSkipTest(t, testenvs.IcebergRestCatalogIntegration)),
		CatalogTableName: testenvs.GetOrSkipTest(t, testenvs.IcebergExternalCatalogTableName),
		CatalogNamespace: testenvs.GetOrSkipTest(t, testenvs.IcebergExternalCatalogNamespace),
	}
}
