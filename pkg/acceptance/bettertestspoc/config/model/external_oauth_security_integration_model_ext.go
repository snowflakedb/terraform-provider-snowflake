package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (e *ExternalOauthSecurityIntegrationModel) WithExternalOauthBlockedRoles(roles ...sdk.AccountObjectIdentifier) *ExternalOauthSecurityIntegrationModel {
	e.ExternalOauthBlockedRolesList = config.SetVariableOf(roles, func(role sdk.AccountObjectIdentifier) string { return role.Name() })
	return e
}

func (e *ExternalOauthSecurityIntegrationModel) WithExternalOauthAllowedRoles(roles ...sdk.AccountObjectIdentifier) *ExternalOauthSecurityIntegrationModel {
	e.ExternalOauthAllowedRolesList = config.SetVariableOf(roles, func(role sdk.AccountObjectIdentifier) string { return role.Name() })
	return e
}

func (e *ExternalOauthSecurityIntegrationModel) WithExternalOauthAudiences(values ...string) *ExternalOauthSecurityIntegrationModel {
	e.ExternalOauthAudienceList = config.StringSetVariable(values...)
	return e
}

func (e *ExternalOauthSecurityIntegrationModel) WithExternalOauthJwsKeysUrls(urls ...string) *ExternalOauthSecurityIntegrationModel {
	e.ExternalOauthJwsKeysUrl = config.StringSetVariable(urls...)
	return e
}
