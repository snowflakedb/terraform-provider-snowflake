package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func FeaturePolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
) *FeaturePolicyModel {
	return FeaturePolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name())
}

func (f *FeaturePolicyModel) WithBlockedObjectTypesForCreation(objectTypes ...string) *FeaturePolicyModel {
	return f.WithBlockedObjectTypesForCreationValue(config.StringSetVariable(objectTypes...))
}
