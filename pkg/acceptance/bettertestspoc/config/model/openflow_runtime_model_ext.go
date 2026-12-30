package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (o *OpenflowRuntimeModel) WithExternalAccessIntegrations(ids ...sdk.AccountObjectIdentifier) *OpenflowRuntimeModel {
	return o.WithExternalAccessIntegrationsValue(config.SetVariableOf(ids, func(id sdk.AccountObjectIdentifier) string { return id.Name() }))
}
