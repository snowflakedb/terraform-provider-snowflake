package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func IngressPolicyFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
	policyDefinition string,
) *IngressPolicyModel {
	return IngressPolicy(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), policyDefinition)
}
