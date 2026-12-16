package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func PackagesPolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
) *PackagesPolicyModel {
	return PackagesPolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name())
}

func (p *PackagesPolicyModel) WithAllowlist(specs ...string) *PackagesPolicyModel {
	return p.WithAllowlistValue(packagesPolicySpecsVariable(specs))
}

func (p *PackagesPolicyModel) WithBlocklist(specs ...string) *PackagesPolicyModel {
	return p.WithBlocklistValue(packagesPolicySpecsVariable(specs))
}

func (p *PackagesPolicyModel) WithAdditionalCreationBlocklist(specs ...string) *PackagesPolicyModel {
	return p.WithAdditionalCreationBlocklistValue(packagesPolicySpecsVariable(specs))
}

func packagesPolicySpecsVariable(specs []string) tfconfig.Variable {
	return tfconfig.SetVariable(collections.Map(specs, func(spec string) tfconfig.Variable { return tfconfig.StringVariable(spec) })...)
}
