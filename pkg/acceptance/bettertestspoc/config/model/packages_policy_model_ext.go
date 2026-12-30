package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func PackagesPolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
) *PackagesPolicyModel {
	return PackagesPolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name())
}
