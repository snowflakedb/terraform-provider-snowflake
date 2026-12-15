package model

import (
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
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

// WithPolicyDefinitionMultiline renders the policy definition as a heredoc, which ends the value with a newline.
func (f *FeaturePolicyModel) WithPolicyDefinitionMultiline(policyDefinition string) *FeaturePolicyModel {
	definition := strings.ReplaceAll(policyDefinition, "\"", string(config.SnowflakeProviderConfigQuoteMarker))
	return f.WithPolicyDefinitionValue(config.MultilineWrapperVariable(definition))
}
