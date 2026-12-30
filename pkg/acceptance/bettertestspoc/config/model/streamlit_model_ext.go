package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func StreamlitWithIds(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
	mainFile string,
	stageId sdk.SchemaObjectIdentifier,
) *StreamlitModel {
	return Streamlit(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), mainFile, stageId.FullyQualifiedName())
}

func (s *StreamlitModel) WithExternalAccessIntegrations(integrations ...sdk.AccountObjectIdentifier) *StreamlitModel {
	s.ExternalAccessIntegrations = config.SetVariableOf(integrations, func(role sdk.AccountObjectIdentifier) string { return role.Name() })
	return s
}
