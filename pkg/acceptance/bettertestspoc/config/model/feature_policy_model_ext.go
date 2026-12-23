package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func FeaturePolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
) *FeaturePolicyModel {
	return FeaturePolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name())
}

func (f *FeaturePolicyModel) WithBlockedObjectTypesForCreation(objectTypes ...string) *FeaturePolicyModel {
	return f.WithBlockedObjectTypesForCreationValue(tfconfig.SetVariable(
		collections.Map(objectTypes, func(objectType string) tfconfig.Variable { return tfconfig.StringVariable(objectType) })...,
	))
}
