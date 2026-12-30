package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (t *OauthIntegrationForPartnerApplicationsModel) WithAllowedRoles(roles ...sdk.AccountObjectIdentifier) *OauthIntegrationForPartnerApplicationsModel {
	t.AllowedRolesList = config.SetVariableOf(roles, func(role sdk.AccountObjectIdentifier) string { return role.Name() })
	return t
}

func (t *OauthIntegrationForPartnerApplicationsModel) WithAllowedRolesEmpty() *OauthIntegrationForPartnerApplicationsModel {
	t.AllowedRolesList = config.EmptyListVariable()
	return t
}
