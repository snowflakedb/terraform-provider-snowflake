package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
)

var (
	ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef = g.NewEnum(
		"ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOption",
		"ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptions",
		"CLIENT_SECRET_POST",
	)
	ExternalOauthSecurityIntegrationTypeOptionEnumDef = g.NewEnum(
		"ExternalOauthSecurityIntegrationTypeOption",
		"ExternalOauthSecurityIntegrationTypeOptions",
		"OKTA", "AZURE", "PING_FEDERATE", "CUSTOM",
	)
	ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOptionEnumDef = g.NewEnum(
		"ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOption",
		"ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOptions",
		"LOGIN_NAME", "EMAIL_ADDRESS",
	)
	ExternalOauthSecurityIntegrationAnyRoleModeOptionEnumDef = g.NewEnum(
		"ExternalOauthSecurityIntegrationAnyRoleModeOption",
		"ExternalOauthSecurityIntegrationAnyRoleModeOptions",
		"DISABLE", "ENABLE", "ENABLE_FOR_PRIVILEGE",
	)
	OauthSecurityIntegrationUseSecondaryRolesOptionEnumDef = g.NewEnum(
		"OauthSecurityIntegrationUseSecondaryRolesOption",
		"OauthSecurityIntegrationUseSecondaryRolesOptions",
		"IMPLICIT", "NONE",
	)
	OauthSecurityIntegrationClientTypeOptionEnumDef = g.NewEnum(
		"OauthSecurityIntegrationClientTypeOption",
		"OauthSecurityIntegrationClientTypeOptions",
		"PUBLIC", "CONFIDENTIAL",
	)
	OauthSecurityIntegrationClientOptionEnumDef = g.NewEnum(
		"OauthSecurityIntegrationClientOption",
		"OauthSecurityIntegrationClientOptions",
		"LOOKER", "TABLEAU_DESKTOP", "TABLEAU_SERVER",
	)
	Saml2SecurityIntegrationSaml2ProviderOptionEnumDef = g.NewEnum(
		"Saml2SecurityIntegrationSaml2ProviderOption",
		"Saml2SecurityIntegrationSaml2ProviderOptions",
		"OKTA", "ADFS", "CUSTOM",
	)
	ScimSecurityIntegrationScimClientOptionEnumDef = g.NewEnum(
		"ScimSecurityIntegrationScimClientOption",
		"ScimSecurityIntegrationScimClientOptions",
		"OKTA", "AZURE", "GENERIC",
	)
)

var (
	allowedScopeDef           = g.NewQueryStruct("AllowedScope").Text("Scope", g.KeywordOptions().SingleQuotes().Required())
	userDomainDef             = g.NewQueryStruct("UserDomain").Text("Domain", g.KeywordOptions().SingleQuotes().Required())
	emailPatternDef           = g.NewQueryStruct("EmailPattern").Text("Pattern", g.KeywordOptions().SingleQuotes().Required())
	preAuthorizedRolesListDef = g.NewQueryStruct("PreAuthorizedRolesList").
					List("PreAuthorizedRolesList", "AccountObjectIdentifier", g.ListOptions().MustParentheses()).
					WithValidation(g.ValidIdentifier, "PreAuthorizedRolesList")
	blockedRolesListDef = g.NewQueryStruct("BlockedRolesList").
				List("BlockedRolesList", "AccountObjectIdentifier", g.ListOptions().Required().MustParentheses()).
				WithValidation(g.ValidIdentifier, "BlockedRolesList")
	allowedRolesListDef = g.NewQueryStruct("AllowedRolesList").
				List("AllowedRolesList", "AccountObjectIdentifier", g.ListOptions().Required().MustParentheses()).
				WithValidation(g.ValidIdentifier, "AllowedRolesList")
	jwsKeysUrlDef       = g.NewQueryStruct("JwsKeysUrl").Text("JwsKeyUrl", g.KeywordOptions().SingleQuotes().Required())
	audienceListItemDef = g.NewQueryStruct("AudienceListItem").Text("Item", g.KeywordOptions().SingleQuotes().Required())
	audienceListDef     = g.NewQueryStruct("AudienceList").
				List("AudienceList", "AudienceListItem", g.ListOptions().Required().MustParentheses())
	tokenUserMappingClaimDef = g.NewQueryStruct("TokenUserMappingClaim").Text("Claim", g.KeywordOptions().SingleQuotes().Required())
)

// DESCRIBE projections. DESC SECURITY INTEGRATION is one property-list; Describe() still
// returns []SecurityIntegrationProperty. Fields are the property rows so today’s nested
// describe_output keys stay put. Provider v3: typed scalars + Describe*Details parse
// (API/storage-integration analog; breaking: enabled.0.value → enabled).
var scimSecurityIntegrationDetailsDef = g.PlainStruct("ScimSecurityIntegrationDetails").
	OptionalField("Enabled", "SecurityIntegrationProperty").
	OptionalField("NetworkPolicy", "SecurityIntegrationProperty").
	OptionalField("RunAsRole", "SecurityIntegrationProperty").
	OptionalField("SyncPassword", "SecurityIntegrationProperty").
	OptionalField("Comment", "SecurityIntegrationProperty")

var saml2SecurityIntegrationDetailsDef = g.PlainStruct("Saml2SecurityIntegrationDetails").
	OptionalField("Saml2Issuer", "SecurityIntegrationProperty").
	OptionalField("Saml2SsoUrl", "SecurityIntegrationProperty").
	OptionalField("Saml2Provider", "SecurityIntegrationProperty").
	OptionalField("Saml2SpInitiatedLoginPageLabel", "SecurityIntegrationProperty").
	OptionalField("Saml2EnableSpInitiated", "SecurityIntegrationProperty").
	OptionalField("Saml2SignRequest", "SecurityIntegrationProperty").
	OptionalField("Saml2RequestedNameidFormat", "SecurityIntegrationProperty").
	OptionalField("Saml2PostLogoutRedirectUrl", "SecurityIntegrationProperty").
	OptionalField("Saml2ForceAuthn", "SecurityIntegrationProperty").
	OptionalField("Saml2SnowflakeIssuerUrl", "SecurityIntegrationProperty").
	OptionalField("Saml2SnowflakeAcsUrl", "SecurityIntegrationProperty").
	OptionalField("Saml2SnowflakeMetadata", "SecurityIntegrationProperty").
	OptionalField("Saml2DigestMethodsUsed", "SecurityIntegrationProperty").
	OptionalField("Saml2SignatureMethodsUsed", "SecurityIntegrationProperty").
	OptionalField("AllowedUserDomains", "SecurityIntegrationProperty").
	OptionalField("AllowedEmailPatterns", "SecurityIntegrationProperty").
	OptionalField("Comment", "SecurityIntegrationProperty").
	OptionalField("MetadataUrl", "SecurityIntegrationProperty")

func oauthIntegrationDetailsFields(name string) *g.Plain {
	return g.PlainStruct(name).
		OptionalField("OauthClientType", "SecurityIntegrationProperty").
		OptionalField("Enabled", "SecurityIntegrationProperty").
		OptionalField("OauthAllowNonTlsRedirectUri", "SecurityIntegrationProperty").
		OptionalField("OauthEnforcePkce", "SecurityIntegrationProperty").
		OptionalField("OauthUseSecondaryRoles", "SecurityIntegrationProperty").
		OptionalField("PreAuthorizedRolesList", "SecurityIntegrationProperty").
		OptionalField("AllowedRolesList", "SecurityIntegrationProperty").
		OptionalField("BlockedRolesList", "SecurityIntegrationProperty").
		OptionalField("OauthIssueRefreshTokens", "SecurityIntegrationProperty").
		OptionalField("OauthRefreshTokenValidity", "SecurityIntegrationProperty").
		OptionalField("NetworkPolicy", "SecurityIntegrationProperty").
		OptionalField("OauthClientRsaPublicKeyFp", "SecurityIntegrationProperty").
		OptionalField("OauthClientRsaPublicKey2Fp", "SecurityIntegrationProperty").
		OptionalField("Comment", "SecurityIntegrationProperty").
		OptionalField("OauthAuthorizationEndpoint", "SecurityIntegrationProperty").
		OptionalField("OauthTokenEndpoint", "SecurityIntegrationProperty").
		OptionalField("OauthAllowedAuthorizationEndpoints", "SecurityIntegrationProperty").
		OptionalField("OauthAllowedTokenEndpoints", "SecurityIntegrationProperty")
}

var oauthIntegrationForPartnerApplicationsDetailsDef = oauthIntegrationDetailsFields("OauthIntegrationForPartnerApplicationsDetails")

var oauthIntegrationForCustomClientsDetailsDef = oauthIntegrationDetailsFields("OauthIntegrationForCustomClientsDetails")

var externalOauthSecurityIntegrationDetailsDef = g.PlainStruct("ExternalOauthSecurityIntegrationDetails").
	OptionalField("Enabled", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthIssuer", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthJwsKeysUrl", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthAnyRoleMode", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthRsaPublicKey", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthRsaPublicKey2", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthBlockedRolesList", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthAllowedRolesList", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthAudienceList", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthTokenUserMappingClaim", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthSnowflakeUserMappingAttribute", "SecurityIntegrationProperty").
	OptionalField("ExternalOauthScopeDelimiter", "SecurityIntegrationProperty").
	OptionalField("Comment", "SecurityIntegrationProperty")

var apiAuthenticationSecurityIntegrationDetailsDef = g.PlainStruct("ApiAuthenticationSecurityIntegrationDetails").
	OptionalField("Enabled", "SecurityIntegrationProperty").
	OptionalField("OauthAccessTokenValidity", "SecurityIntegrationProperty").
	OptionalField("OauthRefreshTokenValidity", "SecurityIntegrationProperty").
	OptionalField("OauthClientAuthMethod", "SecurityIntegrationProperty").
	OptionalField("OauthAuthorizationEndpoint", "SecurityIntegrationProperty").
	OptionalField("OauthTokenEndpoint", "SecurityIntegrationProperty").
	OptionalField("OauthAllowedScopes", "SecurityIntegrationProperty").
	OptionalField("OauthGrant", "SecurityIntegrationProperty").
	OptionalField("ParentIntegration", "SecurityIntegrationProperty").
	OptionalField("AuthType", "SecurityIntegrationProperty").
	OptionalField("Comment", "SecurityIntegrationProperty")

func createSecurityIntegrationOperation(structName string, opts func(qs *g.QueryStruct) *g.QueryStruct) *g.QueryStruct {
	qs := g.NewQueryStruct(structName).
		Create().
		OrReplace().
		SQL("SECURITY INTEGRATION").
		IfNotExists().
		Name()
	qs = opts(qs)
	return qs.
		OptionalComment().
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists")
}

func alterSecurityIntegrationOperation(structName string, opts func(qs *g.QueryStruct) *g.QueryStruct) *g.QueryStruct {
	qs := g.NewQueryStruct(structName).
		Alter().
		SQL("SECURITY INTEGRATION").
		IfExists().
		Name().
		OptionalSetTags().
		OptionalUnsetTags().
		WithValidation(g.ValidIdentifier, "name")
	qs = opts(qs)
	return qs
}

var apiAuthClientCredentialsFlowIntegrationSetDef = g.NewQueryStruct("ApiAuthenticationWithClientCredentialsFlowIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalTextAssignment("OAUTH_TOKEN_ENDPOINT", g.ParameterOptions().SingleQuotes()).
	OptionalEnumAssignment(
		"OAUTH_CLIENT_AUTH_METHOD", ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
		g.ParameterOptions(),
	).
	OptionalTextAssignment("OAUTH_CLIENT_ID", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("OAUTH_CLIENT_SECRET", g.ParameterOptions().SingleQuotes()).
	OptionalSQL("OAUTH_GRANT = CLIENT_CREDENTIALS").
	OptionalNumberAssignment("OAUTH_ACCESS_TOKEN_VALIDITY", g.ParameterOptions()).
	OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
	ListAssignment("OAUTH_ALLOWED_SCOPES", "AllowedScope", g.ParameterOptions().Parentheses()).
	OptionalComment().
	WithValidation(g.AtLeastOneValueSet, "Enabled", "OauthTokenEndpoint", "OauthClientAuthMethod", "OauthClientId", "OauthClientSecret", "OauthGrantClientCredentials",
		"OauthAccessTokenValidity", "OauthRefreshTokenValidity", "OauthAllowedScopes", "Comment")

var apiAuthClientCredentialsFlowIntegrationUnsetDef = g.NewQueryStruct("ApiAuthenticationWithClientCredentialsFlowIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("COMMENT").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "Comment")

var apiAuthCodeGrantFlowIntegrationSetDef = g.NewQueryStruct("ApiAuthenticationWithAuthorizationCodeGrantFlowIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalTextAssignment("OAUTH_AUTHORIZATION_ENDPOINT", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("OAUTH_TOKEN_ENDPOINT", g.ParameterOptions().SingleQuotes()).
	OptionalEnumAssignment(
		"OAUTH_CLIENT_AUTH_METHOD", ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
		g.ParameterOptions(),
	).
	OptionalTextAssignment("OAUTH_CLIENT_ID", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("OAUTH_CLIENT_SECRET", g.ParameterOptions().SingleQuotes()).
	OptionalSQL("OAUTH_GRANT = AUTHORIZATION_CODE").
	OptionalNumberAssignment("OAUTH_ACCESS_TOKEN_VALIDITY", g.ParameterOptions()).
	OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
	ListAssignment("OAUTH_ALLOWED_SCOPES", "AllowedScope", g.ParameterOptions().Parentheses()).
	OptionalComment().
	WithValidation(g.AtLeastOneValueSet, "Enabled", "OauthAuthorizationEndpoint", "OauthTokenEndpoint", "OauthClientAuthMethod", "OauthClientId", "OauthClientSecret", "OauthGrantAuthorizationCode",
		"OauthAccessTokenValidity", "OauthRefreshTokenValidity", "OauthAllowedScopes", "Comment")

var apiAuthCodeGrantFlowIntegrationUnsetDef = g.NewQueryStruct("ApiAuthenticationWithAuthorizationCodeGrantFlowIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("COMMENT").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "Comment")

var apiAuthJwtBearerFlowIntegrationSetDef = g.NewQueryStruct("ApiAuthenticationWithJwtBearerFlowIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalTextAssignment("OAUTH_AUTHORIZATION_ENDPOINT", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("OAUTH_TOKEN_ENDPOINT", g.ParameterOptions().SingleQuotes()).
	OptionalEnumAssignment(
		"OAUTH_CLIENT_AUTH_METHOD", ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
		g.ParameterOptions(),
	).
	OptionalTextAssignment("OAUTH_CLIENT_ID", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("OAUTH_CLIENT_SECRET", g.ParameterOptions().SingleQuotes()).
	OptionalSQL("OAUTH_GRANT = JWT_BEARER").
	OptionalNumberAssignment("OAUTH_ACCESS_TOKEN_VALIDITY", g.ParameterOptions()).
	OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
	OptionalComment().
	WithValidation(g.AtLeastOneValueSet, "Enabled", "OauthAuthorizationEndpoint", "OauthTokenEndpoint", "OauthClientAuthMethod", "OauthClientId", "OauthClientSecret", "OauthGrantJwtBearer",
		"OauthAccessTokenValidity", "OauthRefreshTokenValidity", "Comment")

var apiAuthJwtBearerFlowIntegrationUnsetDef = g.NewQueryStruct("ApiAuthenticationWithJwtBearerFlowIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("COMMENT").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "Comment")

var externalOauthIntegrationSetDef = g.NewQueryStruct("ExternalOauthIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalEnumAssignment(
		"EXTERNAL_OAUTH_TYPE", ExternalOauthSecurityIntegrationTypeOptionEnumDef,
		g.ParameterOptions(),
	).
	OptionalTextAssignment("EXTERNAL_OAUTH_ISSUER", g.ParameterOptions().SingleQuotes()).
	ListAssignment("EXTERNAL_OAUTH_TOKEN_USER_MAPPING_CLAIM", "TokenUserMappingClaim", g.ParameterOptions().Parentheses()).
	OptionalEnumAssignment(
		"EXTERNAL_OAUTH_SNOWFLAKE_USER_MAPPING_ATTRIBUTE", ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOptionEnumDef,
		g.ParameterOptions().SingleQuotes(),
	).
	ListAssignment("EXTERNAL_OAUTH_JWS_KEYS_URL", "JwsKeysUrl", g.ParameterOptions().Parentheses()).
	OptionalQueryStructField("ExternalOauthBlockedRolesList", blockedRolesListDef, g.ParameterOptions().SQL("EXTERNAL_OAUTH_BLOCKED_ROLES_LIST").Parentheses()).
	OptionalQueryStructField("ExternalOauthAllowedRolesList", allowedRolesListDef, g.ParameterOptions().SQL("EXTERNAL_OAUTH_ALLOWED_ROLES_LIST").Parentheses()).
	OptionalTextAssignment("EXTERNAL_OAUTH_RSA_PUBLIC_KEY", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("EXTERNAL_OAUTH_RSA_PUBLIC_KEY_2", g.ParameterOptions().SingleQuotes()).
	OptionalQueryStructField("ExternalOauthAudienceList", audienceListDef, g.ParameterOptions().SQL("EXTERNAL_OAUTH_AUDIENCE_LIST").Parentheses()).
	OptionalEnumAssignment(
		"EXTERNAL_OAUTH_ANY_ROLE_MODE", ExternalOauthSecurityIntegrationAnyRoleModeOptionEnumDef,
		g.ParameterOptions(),
	).
	OptionalTextAssignment("EXTERNAL_OAUTH_SCOPE_DELIMITER", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("EXTERNAL_OAUTH_SCOPE_MAPPING_ATTRIBUTE", g.ParameterOptions().SingleQuotes()).
	// TODO(SNOW-1461780): use COMMENT in unset and here use OptionalComment
	OptionalAssignment("COMMENT", "StringAllowEmpty", g.ParameterOptions()).
	WithValidation(g.ConflictingFields, "ExternalOauthBlockedRolesList", "ExternalOauthAllowedRolesList").
	WithValidation(g.ConflictingFields, "ExternalOauthJwsKeysUrl", "ExternalOauthRsaPublicKey").
	WithValidation(g.ConflictingFields, "ExternalOauthJwsKeysUrl", "ExternalOauthRsaPublicKey2").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "ExternalOauthType", "ExternalOauthIssuer", "ExternalOauthTokenUserMappingClaim", "ExternalOauthSnowflakeUserMappingAttribute",
		"ExternalOauthJwsKeysUrl", "ExternalOauthBlockedRolesList", "ExternalOauthAllowedRolesList", "ExternalOauthRsaPublicKey", "ExternalOauthRsaPublicKey2",
		"ExternalOauthAudienceList", "ExternalOauthAnyRoleMode", "ExternalOauthScopeDelimiter", "ExternalOauthScopeMappingAttribute", "Comment")

var externalOauthIntegrationUnsetDef = g.NewQueryStruct("ExternalOauthIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("EXTERNAL_OAUTH_AUDIENCE_LIST").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "ExternalOauthAudienceList")

var oauthForPartnerApplicationsIntegrationSetDef = g.NewQueryStruct("OauthForPartnerApplicationsIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalBooleanAssignment("OAUTH_ISSUE_REFRESH_TOKENS", g.ParameterOptions()).
	OptionalTextAssignment("OAUTH_REDIRECT_URI", g.ParameterOptions().SingleQuotes()).
	OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
	OptionalEnumAssignment(
		"OAUTH_USE_SECONDARY_ROLES", OauthSecurityIntegrationUseSecondaryRolesOptionEnumDef,
		g.ParameterOptions(),
	).
	// AllowedRolesList can only be set when OAUTH_USE_SECONDARY_ROLES = NONE (the default); it is incompatible with IMPLICIT.
	OptionalQueryStructField("AllowedRolesList", allowedRolesListDef, g.ParameterOptions().SQL("ALLOWED_ROLES_LIST").Parentheses()).
	OptionalQueryStructField("BlockedRolesList", blockedRolesListDef, g.ParameterOptions().SQL("BLOCKED_ROLES_LIST").Parentheses()).
	OptionalAssignment("COMMENT", "StringAllowEmpty", g.ParameterOptions()).
	WithValidation(g.AtLeastOneValueSet, "Enabled", "OauthIssueRefreshTokens", "OauthRedirectUri", "OauthRefreshTokenValidity", "OauthUseSecondaryRoles",
		"AllowedRolesList", "BlockedRolesList", "Comment")

var oauthForPartnerApplicationsIntegrationUnsetDef = g.NewQueryStruct("OauthForPartnerApplicationsIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("OAUTH_USE_SECONDARY_ROLES").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "OauthUseSecondaryRoles")

var oauthForCustomClientsIntegrationSetDef = g.NewQueryStruct("OauthForCustomClientsIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalTextAssignment("OAUTH_REDIRECT_URI", g.ParameterOptions().SingleQuotes()).
	OptionalBooleanAssignment("OAUTH_ALLOW_NON_TLS_REDIRECT_URI", g.ParameterOptions()).
	OptionalBooleanAssignment("OAUTH_ENFORCE_PKCE", g.ParameterOptions()).
	OptionalQueryStructField("PreAuthorizedRolesList", preAuthorizedRolesListDef, g.ParameterOptions().SQL("PRE_AUTHORIZED_ROLES_LIST").Parentheses()).
	// AllowedRolesList can only be set when OAUTH_USE_SECONDARY_ROLES = NONE (the default); it is incompatible with IMPLICIT.
	OptionalQueryStructField("AllowedRolesList", allowedRolesListDef, g.ParameterOptions().SQL("ALLOWED_ROLES_LIST").Parentheses()).
	OptionalQueryStructField("BlockedRolesList", blockedRolesListDef, g.ParameterOptions().SQL("BLOCKED_ROLES_LIST").Parentheses()).
	OptionalBooleanAssignment("OAUTH_ISSUE_REFRESH_TOKENS", g.ParameterOptions()).
	OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
	OptionalEnumAssignment(
		"OAUTH_USE_SECONDARY_ROLES", OauthSecurityIntegrationUseSecondaryRolesOptionEnumDef,
		g.ParameterOptions(),
	).
	OptionalIdentifier("NetworkPolicy", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("NETWORK_POLICY").Equals().SingleQuotes()).
	OptionalTextAssignment("OAUTH_CLIENT_RSA_PUBLIC_KEY", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("OAUTH_CLIENT_RSA_PUBLIC_KEY_2", g.ParameterOptions().SingleQuotes()).
	OptionalComment().
	WithValidation(g.AtLeastOneValueSet, "Enabled", "OauthRedirectUri", "OauthAllowNonTlsRedirectUri", "OauthEnforcePkce", "PreAuthorizedRolesList",
		"AllowedRolesList", "BlockedRolesList", "OauthIssueRefreshTokens", "OauthRefreshTokenValidity", "OauthUseSecondaryRoles", "NetworkPolicy", "OauthClientRsaPublicKey",
		"OauthClientRsaPublicKey2", "Comment")

var oauthForCustomClientsIntegrationUnsetDef = g.NewQueryStruct("OauthForCustomClientsIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("NETWORK_POLICY").
	OptionalSQL("OAUTH_CLIENT_RSA_PUBLIC_KEY").
	OptionalSQL("OAUTH_CLIENT_RSA_PUBLIC_KEY_2").
	OptionalSQL("OAUTH_USE_SECONDARY_ROLES").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "NetworkPolicy", "OauthUseSecondaryRoles", "OauthClientRsaPublicKey", "OauthClientRsaPublicKey2")

func saml2IdpParametersDef() *g.QueryStruct {
	return g.NewQueryStruct("Saml2IdpParameters").
		TextAssignment("SAML2_ISSUER", g.ParameterOptions().Required().SingleQuotes()).
		TextAssignment("SAML2_SSO_URL", g.ParameterOptions().Required().SingleQuotes()).
		EnumAssignment(
			"SAML2_PROVIDER", Saml2SecurityIntegrationSaml2ProviderOptionEnumDef,
			g.ParameterOptions().Required().SingleQuotes(),
		).
		TextAssignment("SAML2_X509_CERT", g.ParameterOptions().Required().SingleQuotes())
}

func saml2IdpConfigDef() *g.QueryStruct {
	return g.NewQueryStruct("Saml2IdpConfig").
		OptionalTextAssignment("METADATA_URL", g.ParameterOptions().SingleQuotes()).
		OptionalQueryStructField("IdpParameters", saml2IdpParametersDef(), g.KeywordOptions()).
		WithValidation(g.ExactlyOneValueSet, "MetadataUrl", "IdpParameters")
}

func saml2SetIdpParametersDef() *g.QueryStruct {
	return g.NewQueryStruct("Saml2SetIdpParameters").
		OptionalTextAssignment("SAML2_ISSUER", g.ParameterOptions().SingleQuotes()).
		OptionalTextAssignment("SAML2_SSO_URL", g.ParameterOptions().SingleQuotes()).
		OptionalEnumAssignment(
			"SAML2_PROVIDER", Saml2SecurityIntegrationSaml2ProviderOptionEnumDef,
			g.ParameterOptions().SingleQuotes(),
		).
		OptionalTextAssignment("SAML2_X509_CERT", g.ParameterOptions().SingleQuotes()).
		WithValidation(g.AtLeastOneValueSet, "Saml2Issuer", "Saml2SsoUrl", "Saml2Provider", "Saml2X509Cert")
}

func saml2SetIdpConfigDef() *g.QueryStruct {
	return g.NewQueryStruct("Saml2SetIdpConfig").
		OptionalTextAssignment("METADATA_URL", g.ParameterOptions().SingleQuotes()).
		OptionalQueryStructField("IdpParameters", saml2SetIdpParametersDef(), g.ListOptions().NoParentheses()).
		WithValidation(g.ExactlyOneValueSet, "MetadataUrl", "IdpParameters")
}

var saml2IntegrationSetDef = g.NewQueryStruct("Saml2IntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalQueryStructField("IdpConfig", saml2SetIdpConfigDef(), g.ListOptions().NoParentheses()).
	ListAssignment("ALLOWED_USER_DOMAINS", "UserDomain", g.ParameterOptions().Parentheses()).
	ListAssignment("ALLOWED_EMAIL_PATTERNS", "EmailPattern", g.ParameterOptions().Parentheses()).
	OptionalTextAssignment("SAML2_SP_INITIATED_LOGIN_PAGE_LABEL", g.ParameterOptions().SingleQuotes()).
	OptionalBooleanAssignment("SAML2_ENABLE_SP_INITIATED", g.ParameterOptions()).
	OptionalTextAssignment("SAML2_SNOWFLAKE_X509_CERT", g.ParameterOptions().SingleQuotes()).
	OptionalBooleanAssignment("SAML2_SIGN_REQUEST", g.ParameterOptions()).
	OptionalAssignment(
		"SAML2_REQUESTED_NAMEID_FORMAT",
		g.KindOfT[sdkcommons.Saml2SecurityIntegrationSaml2RequestedNameidFormatOption](),
		g.ParameterOptions().SingleQuotes(),
	).
	OptionalTextAssignment("SAML2_POST_LOGOUT_REDIRECT_URL", g.ParameterOptions().SingleQuotes()).
	OptionalBooleanAssignment("SAML2_FORCE_AUTHN", g.ParameterOptions()).
	OptionalTextAssignment("SAML2_SNOWFLAKE_ISSUER_URL", g.ParameterOptions().SingleQuotes()).
	OptionalTextAssignment("SAML2_SNOWFLAKE_ACS_URL", g.ParameterOptions().SingleQuotes()).
	OptionalComment().
	WithValidation(g.AtLeastOneValueSet, "Enabled", "IdpConfig", "AllowedUserDomains", "AllowedEmailPatterns",
		"Saml2SpInitiatedLoginPageLabel", "Saml2EnableSpInitiated", "Saml2SnowflakeX509Cert", "Saml2SignRequest", "Saml2RequestedNameidFormat", "Saml2PostLogoutRedirectUrl",
		"Saml2ForceAuthn", "Saml2SnowflakeIssuerUrl", "Saml2SnowflakeAcsUrl", "Comment")

var saml2IntegrationUnsetDef = g.NewQueryStruct("Saml2IntegrationUnset").
	OptionalSQL("SAML2_FORCE_AUTHN").
	OptionalSQL("SAML2_REQUESTED_NAMEID_FORMAT").
	OptionalSQL("SAML2_POST_LOGOUT_REDIRECT_URL").
	OptionalSQL("COMMENT").
	WithValidation(g.AtLeastOneValueSet, "Saml2ForceAuthn", "Saml2RequestedNameidFormat", "Saml2PostLogoutRedirectUrl", "Comment")

var scimIntegrationSetDef = g.NewQueryStruct("ScimIntegrationSet").
	OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
	OptionalIdentifier("NetworkPolicy", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("NETWORK_POLICY").Equals().SingleQuotes()).
	OptionalBooleanAssignment("SYNC_PASSWORD", g.ParameterOptions()).
	// TODO(SNOW-1461780): use COMMENT in unset and here use OptionalComment
	OptionalAssignment("COMMENT", "StringAllowEmpty", g.ParameterOptions()).
	WithValidation(g.AtLeastOneValueSet, "Enabled", "NetworkPolicy", "SyncPassword", "Comment")

var scimIntegrationUnsetDef = g.NewQueryStruct("ScimIntegrationUnset").
	OptionalSQL("ENABLED").
	OptionalSQL("NETWORK_POLICY").
	OptionalSQL("SYNC_PASSWORD").
	WithValidation(g.AtLeastOneValueSet, "Enabled", "NetworkPolicy", "SyncPassword")

var securityIntegrationsDef = g.NewInterface(
	"SecurityIntegrations",
	"SecurityIntegration",
	g.KindOfT[sdkcommons.AccountObjectIdentifier](),
).
	CustomOperation(
		"CreateApiAuthenticationWithClientCredentialsFlow",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-api-auth",
		createSecurityIntegrationOperation("CreateApiAuthenticationWithClientCredentialsFlow", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = API_AUTHENTICATION").
				SQLWithCustomFieldName("authType", "AUTH_TYPE = OAUTH2").
				BooleanAssignment("ENABLED", g.ParameterOptions().Required()).
				OptionalTextAssignment("OAUTH_TOKEN_ENDPOINT", g.ParameterOptions().SingleQuotes()).
				OptionalEnumAssignment(
					"OAUTH_CLIENT_AUTH_METHOD", ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
					g.ParameterOptions(),
				).
				TextAssignment("OAUTH_CLIENT_ID", g.ParameterOptions().Required().SingleQuotes()).
				TextAssignment("OAUTH_CLIENT_SECRET", g.ParameterOptions().Required().SingleQuotes()).
				OptionalSQL("OAUTH_GRANT = CLIENT_CREDENTIALS").
				OptionalNumberAssignment("OAUTH_ACCESS_TOKEN_VALIDITY", g.ParameterOptions()).
				OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
				ListAssignment("OAUTH_ALLOWED_SCOPES", "AllowedScope", g.ParameterOptions().Parentheses())
		}),
		allowedScopeDef,
	).
	CustomOperation(
		"CreateApiAuthenticationWithAuthorizationCodeGrantFlow",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-api-auth",
		createSecurityIntegrationOperation("CreateApiAuthenticationWithAuthorizationCodeGrantFlow", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = API_AUTHENTICATION").
				SQLWithCustomFieldName("authType", "AUTH_TYPE = OAUTH2").
				BooleanAssignment("ENABLED", g.ParameterOptions().Required()).
				OptionalTextAssignment("OAUTH_AUTHORIZATION_ENDPOINT", g.ParameterOptions().SingleQuotes()).
				OptionalTextAssignment("OAUTH_TOKEN_ENDPOINT", g.ParameterOptions().SingleQuotes()).
				OptionalEnumAssignment(
					"OAUTH_CLIENT_AUTH_METHOD", ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
					g.ParameterOptions(),
				).
				TextAssignment("OAUTH_CLIENT_ID", g.ParameterOptions().Required().SingleQuotes()).
				TextAssignment("OAUTH_CLIENT_SECRET", g.ParameterOptions().Required().SingleQuotes()).
				OptionalSQL("OAUTH_GRANT = AUTHORIZATION_CODE").
				OptionalNumberAssignment("OAUTH_ACCESS_TOKEN_VALIDITY", g.ParameterOptions()).
				OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
				ListAssignment("OAUTH_ALLOWED_SCOPES", "AllowedScope", g.ParameterOptions().Parentheses())
		}),
	).
	CustomOperation(
		"CreateApiAuthenticationWithJwtBearerFlow",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-api-auth",
		createSecurityIntegrationOperation("CreateApiAuthenticationWithJwtBearerFlow", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = API_AUTHENTICATION").
				SQLWithCustomFieldName("authType", "AUTH_TYPE = OAUTH2").
				BooleanAssignment("ENABLED", g.ParameterOptions().Required()).
				TextAssignment("OAUTH_ASSERTION_ISSUER", g.ParameterOptions().Required().SingleQuotes()).
				OptionalTextAssignment("OAUTH_AUTHORIZATION_ENDPOINT", g.ParameterOptions().SingleQuotes()).
				OptionalTextAssignment("OAUTH_TOKEN_ENDPOINT", g.ParameterOptions().SingleQuotes()).
				OptionalEnumAssignment(
					"OAUTH_CLIENT_AUTH_METHOD", ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
					g.ParameterOptions(),
				).
				TextAssignment("OAUTH_CLIENT_ID", g.ParameterOptions().Required().SingleQuotes()).
				TextAssignment("OAUTH_CLIENT_SECRET", g.ParameterOptions().Required().SingleQuotes()).
				OptionalSQL("OAUTH_GRANT = JWT_BEARER").
				OptionalNumberAssignment("OAUTH_ACCESS_TOKEN_VALIDITY", g.ParameterOptions()).
				OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions())
		}),
	).
	CustomOperation(
		"CreateExternalOauth",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-oauth-external",
		createSecurityIntegrationOperation("CreateExternalOauth", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = EXTERNAL_OAUTH").
				BooleanAssignment("ENABLED", g.ParameterOptions().Required()).
				EnumAssignment(
					"EXTERNAL_OAUTH_TYPE", ExternalOauthSecurityIntegrationTypeOptionEnumDef,
					g.ParameterOptions().Required(),
				).
				TextAssignment("EXTERNAL_OAUTH_ISSUER", g.ParameterOptions().Required().SingleQuotes()).
				ListAssignment("EXTERNAL_OAUTH_TOKEN_USER_MAPPING_CLAIM", "TokenUserMappingClaim", g.ParameterOptions().Required().Parentheses()).
				EnumAssignment(
					"EXTERNAL_OAUTH_SNOWFLAKE_USER_MAPPING_ATTRIBUTE", ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOptionEnumDef,
					g.ParameterOptions().SingleQuotes().Required(),
				).
				ListAssignment("EXTERNAL_OAUTH_JWS_KEYS_URL", "JwsKeysUrl", g.ParameterOptions().Parentheses()).
				OptionalQueryStructField("ExternalOauthBlockedRolesList", blockedRolesListDef, g.ParameterOptions().SQL("EXTERNAL_OAUTH_BLOCKED_ROLES_LIST").Parentheses()).
				OptionalQueryStructField("ExternalOauthAllowedRolesList", allowedRolesListDef, g.ParameterOptions().SQL("EXTERNAL_OAUTH_ALLOWED_ROLES_LIST").Parentheses()).
				OptionalTextAssignment("EXTERNAL_OAUTH_RSA_PUBLIC_KEY", g.ParameterOptions().SingleQuotes()).
				OptionalTextAssignment("EXTERNAL_OAUTH_RSA_PUBLIC_KEY_2", g.ParameterOptions().SingleQuotes()).
				OptionalQueryStructField("ExternalOauthAudienceList", audienceListDef, g.ParameterOptions().SQL("EXTERNAL_OAUTH_AUDIENCE_LIST").Parentheses()).
				OptionalEnumAssignment(
					"EXTERNAL_OAUTH_ANY_ROLE_MODE", ExternalOauthSecurityIntegrationAnyRoleModeOptionEnumDef,
					g.ParameterOptions(),
				).
				OptionalTextAssignment("EXTERNAL_OAUTH_SCOPE_DELIMITER", g.ParameterOptions().SingleQuotes()).
				OptionalTextAssignment("EXTERNAL_OAUTH_SCOPE_MAPPING_ATTRIBUTE", g.ParameterOptions().SingleQuotes()).
				WithValidation(g.ConflictingFields, "ExternalOauthBlockedRolesList", "ExternalOauthAllowedRolesList").
				WithValidation(g.ExactlyOneValueSet, "ExternalOauthJwsKeysUrl", "ExternalOauthRsaPublicKey").
				WithValidation(g.ConflictingFields, "ExternalOauthJwsKeysUrl", "ExternalOauthRsaPublicKey2")
		}),
		allowedRolesListDef,
		blockedRolesListDef,
		jwsKeysUrlDef,
		audienceListDef,
		audienceListItemDef,
		tokenUserMappingClaimDef,
	).
	CustomOperation(
		"CreateOauthForPartnerApplications",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-oauth-snowflake",
		createSecurityIntegrationOperation("CreateOauthForPartnerApplications", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = OAUTH").
				EnumAssignment(
					"OAUTH_CLIENT", OauthSecurityIntegrationClientOptionEnumDef,
					g.ParameterOptions().Required(),
				).
				OptionalTextAssignment("OAUTH_REDIRECT_URI", g.ParameterOptions().SingleQuotes()).
				OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
				OptionalBooleanAssignment("OAUTH_ISSUE_REFRESH_TOKENS", g.ParameterOptions()).
				OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
				OptionalEnumAssignment(
					"OAUTH_USE_SECONDARY_ROLES", OauthSecurityIntegrationUseSecondaryRolesOptionEnumDef,
					g.ParameterOptions(),
				).
				// AllowedRolesList can only be set when OAUTH_USE_SECONDARY_ROLES = NONE (the default); it is incompatible with IMPLICIT.
				OptionalQueryStructField("AllowedRolesList", allowedRolesListDef, g.ParameterOptions().SQL("ALLOWED_ROLES_LIST").Parentheses()).
				OptionalQueryStructField("BlockedRolesList", blockedRolesListDef, g.ParameterOptions().SQL("BLOCKED_ROLES_LIST").Parentheses())
		}).WithAdditionalValidations(),
		preAuthorizedRolesListDef,
		blockedRolesListDef,
	).
	CustomOperation(
		"CreateOauthForCustomClients",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-oauth-snowflake",
		createSecurityIntegrationOperation("CreateOauthForCustomClients", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = OAUTH").
				SQLWithCustomFieldName("oauthClient", "OAUTH_CLIENT = CUSTOM").
				EnumAssignment(
					"OAUTH_CLIENT_TYPE", OauthSecurityIntegrationClientTypeOptionEnumDef,
					g.ParameterOptions().Required().SingleQuotes(),
				).
				TextAssignment("OAUTH_REDIRECT_URI", g.ParameterOptions().Required().SingleQuotes()).
				OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
				OptionalBooleanAssignment("OAUTH_ALLOW_NON_TLS_REDIRECT_URI", g.ParameterOptions()).
				OptionalBooleanAssignment("OAUTH_ENFORCE_PKCE", g.ParameterOptions()).
				OptionalEnumAssignment(
					"OAUTH_USE_SECONDARY_ROLES", OauthSecurityIntegrationUseSecondaryRolesOptionEnumDef,
					g.ParameterOptions(),
				).
				OptionalQueryStructField("PreAuthorizedRolesList", preAuthorizedRolesListDef, g.ParameterOptions().SQL("PRE_AUTHORIZED_ROLES_LIST").Parentheses()).
				// AllowedRolesList can only be set when OAUTH_USE_SECONDARY_ROLES = NONE (the default); it is incompatible with IMPLICIT.
				OptionalQueryStructField("AllowedRolesList", allowedRolesListDef, g.ParameterOptions().SQL("ALLOWED_ROLES_LIST").Parentheses()).
				OptionalQueryStructField("BlockedRolesList", blockedRolesListDef, g.ParameterOptions().SQL("BLOCKED_ROLES_LIST").Parentheses()).
				OptionalBooleanAssignment("OAUTH_ISSUE_REFRESH_TOKENS", g.ParameterOptions()).
				OptionalNumberAssignment("OAUTH_REFRESH_TOKEN_VALIDITY", g.ParameterOptions()).
				OptionalIdentifier("NetworkPolicy", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("NETWORK_POLICY").Equals().SingleQuotes()).
				OptionalTextAssignment("OAUTH_CLIENT_RSA_PUBLIC_KEY", g.ParameterOptions().SingleQuotes()).
				OptionalTextAssignment("OAUTH_CLIENT_RSA_PUBLIC_KEY_2", g.ParameterOptions().SingleQuotes())
		}),
	).
	CustomOperation(
		"CreateSaml2",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-saml2",
		createSecurityIntegrationOperation("CreateSaml2", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = SAML2").
				OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
				QueryStructField("IdpConfig", saml2IdpConfigDef(), g.KeywordOptions().Required()).
				ListAssignment("ALLOWED_USER_DOMAINS", "UserDomain", g.ParameterOptions().Parentheses()).
				ListAssignment("ALLOWED_EMAIL_PATTERNS", "EmailPattern", g.ParameterOptions().Parentheses()).
				OptionalTextAssignment("SAML2_SP_INITIATED_LOGIN_PAGE_LABEL", g.ParameterOptions().SingleQuotes()).
				OptionalBooleanAssignment("SAML2_ENABLE_SP_INITIATED", g.ParameterOptions()).
				OptionalTextAssignment("SAML2_SNOWFLAKE_X509_CERT", g.ParameterOptions().SingleQuotes()).
				OptionalBooleanAssignment("SAML2_SIGN_REQUEST", g.ParameterOptions()).
				OptionalAssignment(
					"SAML2_REQUESTED_NAMEID_FORMAT",
					g.KindOfT[sdkcommons.Saml2SecurityIntegrationSaml2RequestedNameidFormatOption](),
					g.ParameterOptions().SingleQuotes(),
				).
				OptionalTextAssignment("SAML2_POST_LOGOUT_REDIRECT_URL", g.ParameterOptions().SingleQuotes()).
				OptionalBooleanAssignment("SAML2_FORCE_AUTHN", g.ParameterOptions()).
				OptionalTextAssignment("SAML2_SNOWFLAKE_ISSUER_URL", g.ParameterOptions().SingleQuotes()).
				OptionalTextAssignment("SAML2_SNOWFLAKE_ACS_URL", g.ParameterOptions().SingleQuotes())
		}),
		userDomainDef,
		emailPatternDef,
	).
	CustomOperation(
		"CreateScim",
		"https://docs.snowflake.com/en/sql-reference/sql/create-security-integration-scim",
		createSecurityIntegrationOperation("CreateScim", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.
				SQLWithCustomFieldName("integrationType", "TYPE = SCIM").
				OptionalBooleanAssignment("ENABLED", g.ParameterOptions()).
				EnumAssignment("SCIM_CLIENT", ScimSecurityIntegrationScimClientOptionEnumDef, g.ParameterOptions().SingleQuotes().Required()).
				Identifier("RunAsRole", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("RUN_AS_ROLE").Required().Equals().SingleQuotes()).
				OptionalIdentifier("NetworkPolicy", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("NETWORK_POLICY").Equals().SingleQuotes()).
				OptionalBooleanAssignment("SYNC_PASSWORD", g.ParameterOptions())
		}).WithAdditionalValidations(),
	).
	CustomOperation(
		"AlterApiAuthenticationWithClientCredentialsFlow",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-api-auth",
		alterSecurityIntegrationOperation("AlterApiAuthenticationWithClientCredentialsFlow", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				apiAuthClientCredentialsFlowIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				apiAuthClientCredentialsFlowIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterApiAuthenticationWithAuthorizationCodeGrantFlow",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-api-auth",
		alterSecurityIntegrationOperation("AlterApiAuthenticationWithAuthorizationCodeGrantFlow", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				apiAuthCodeGrantFlowIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				apiAuthCodeGrantFlowIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterApiAuthenticationWithJwtBearerFlow",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-api-auth",
		alterSecurityIntegrationOperation("AlterApiAuthenticationWithJwtBearerFlow", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				apiAuthJwtBearerFlowIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				apiAuthJwtBearerFlowIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterExternalOauth",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-oauth-external",
		alterSecurityIntegrationOperation("AlterExternalOauth", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				externalOauthIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				externalOauthIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterOauthForPartnerApplications",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-oauth-snowflake",
		alterSecurityIntegrationOperation("AlterOauthForPartnerApplications", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				oauthForPartnerApplicationsIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				oauthForPartnerApplicationsIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterOauthForCustomClients",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-oauth-snowflake",
		alterSecurityIntegrationOperation("AlterOauthForCustomClients", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				oauthForCustomClientsIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				oauthForCustomClientsIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterSaml2",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-saml2",
		alterSecurityIntegrationOperation("AlterSaml2", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				saml2IntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				saml2IntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).OptionalSQL("REFRESH SAML2_SNOWFLAKE_PRIVATE_KEY").
				WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "RefreshSaml2SnowflakePrivateKey", "SetTags", "UnsetTags")
		}),
	).
	CustomOperation(
		"AlterScim",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-security-integration-scim",
		alterSecurityIntegrationOperation("AlterScim", func(qs *g.QueryStruct) *g.QueryStruct {
			return qs.OptionalQueryStructField(
				"Set",
				scimIntegrationSetDef,
				g.ListOptions().NoParentheses().SQL("SET"),
			).OptionalQueryStructField(
				"Unset",
				scimIntegrationUnsetDef,
				g.ListOptions().NoParentheses().SQL("UNSET"),
			).WithValidation(g.ExactlyOneValueSet, "Set", "Unset", "SetTags", "UnsetTags")
		}),
	).
	DropOperation(
		"https://docs.snowflake.com/en/sql-reference/sql/drop-integration",
		g.NewQueryStruct("DropSecurityIntegration").
			Drop().
			SQL("SECURITY INTEGRATION").
			IfExists().
			Name().
			WithValidation(g.ValidIdentifier, "name"),
	).
	DescribeOperationWithPairedStructs(
		g.DescriptionMappingKindSlice,
		"https://docs.snowflake.com/en/sql-reference/sql/desc-integration",
		g.StructPair("securityIntegrationDescRow", "SecurityIntegrationProperty").
			Text("property", g.WithPlainFieldName("Name")).
			Text("property_type", g.WithPlainFieldName("Type")).
			Text("property_value", g.WithPlainFieldName("Value")).
			Text("property_default", g.WithPlainFieldName("Default")),
		g.NewQueryStruct("DescSecurityIntegration").
			Describe().
			SQL("SECURITY INTEGRATION").
			Name().
			WithValidation(g.ValidIdentifier, "name"),
		scimSecurityIntegrationDetailsDef,
		saml2SecurityIntegrationDetailsDef,
		oauthIntegrationForPartnerApplicationsDetailsDef,
		oauthIntegrationForCustomClientsDetailsDef,
		externalOauthSecurityIntegrationDetailsDef,
		apiAuthenticationSecurityIntegrationDetailsDef,
	).
	ShowOperationWithPairedStructs(
		"https://docs.snowflake.com/en/sql-reference/sql/show-integrations",
		g.StructPair("securityIntegrationShowRow", "SecurityIntegration").
			Text("name").
			Text("type", g.WithPlainFieldName("IntegrationType")).
			Text("category").
			Bool("enabled").
			OptionalText("comment", g.WithRequiredInPlain()).
			Time("created_on"),
		g.NewQueryStruct("ShowSecurityIntegrations").
			Show().
			SQL("SECURITY INTEGRATIONS").
			OptionalLike(),
	).
	WithEnums(
		ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOptionEnumDef,
		ExternalOauthSecurityIntegrationTypeOptionEnumDef,
		ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOptionEnumDef,
		ExternalOauthSecurityIntegrationAnyRoleModeOptionEnumDef,
		OauthSecurityIntegrationUseSecondaryRolesOptionEnumDef,
		OauthSecurityIntegrationClientTypeOptionEnumDef,
		OauthSecurityIntegrationClientOptionEnumDef,
		Saml2SecurityIntegrationSaml2ProviderOptionEnumDef,
		ScimSecurityIntegrationScimClientOptionEnumDef,
	).
	WithShowObjectType("Integration")
