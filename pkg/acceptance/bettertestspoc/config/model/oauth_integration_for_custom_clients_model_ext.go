package model

import (
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (t *OauthIntegrationForCustomClientsModel) WithAllowedRoles(roles ...sdk.AccountObjectIdentifier) *OauthIntegrationForCustomClientsModel {
	t.AllowedRolesList = config.SetVariableOf(roles, func(role sdk.AccountObjectIdentifier) string { return role.Name() })
	return t
}

func (t *OauthIntegrationForCustomClientsModel) WithAllowedRolesEmpty() *OauthIntegrationForCustomClientsModel {
	t.AllowedRolesList = config.EmptyListVariable()
	return t
}

func (t *OauthIntegrationForCustomClientsModel) WithPreAuthorizedRoles(roles ...sdk.AccountObjectIdentifier) *OauthIntegrationForCustomClientsModel {
	t.PreAuthorizedRolesList = config.SetVariableOf(roles, func(role sdk.AccountObjectIdentifier) string { return role.Name() })
	return t
}

func (t *OauthIntegrationForCustomClientsModel) WithPreAuthorizedRolesEmpty() *OauthIntegrationForCustomClientsModel {
	t.PreAuthorizedRolesList = config.EmptyListVariable()
	return t
}

func (t *OauthIntegrationForCustomClientsModel) WithOauthClientRsaPublicKeyEmpty() *OauthIntegrationForCustomClientsModel {
	t.OauthClientRsaPublicKey = tfconfig.StringVariable("")
	return t
}

func (t *OauthIntegrationForCustomClientsModel) WithOauthClientRsaPublicKey2Empty() *OauthIntegrationForCustomClientsModel {
	t.OauthClientRsaPublicKey2 = tfconfig.StringVariable("")
	return t
}
