package providermodel

import (
	"encoding/json"
	"testing"

	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// Based on https://medium.com/picus-security-engineering/custom-json-marshaller-in-go-and-common-pitfalls-c43fa774db05.
func (m *SnowflakeModel) MarshalJSON() ([]byte, error) {
	type AliasModelType SnowflakeModel
	return json.Marshal(&struct {
		*AliasModelType
		Alias                     string                        `json:"alias,omitempty"`
		SingleAttributeWorkaround config.ReplacementPlaceholder `json:"single_attribute_workaround,omitempty"`
	}{
		AliasModelType:            (*AliasModelType)(m),
		Alias:                     m.Alias(),
		SingleAttributeWorkaround: config.SnowflakeProviderConfigSingleAttributeWorkaround,
	})
}

func (m *SnowflakeModel) WithUserId(userId sdk.AccountObjectIdentifier) *SnowflakeModel {
	return m.WithUser(userId.Name())
}

func (m *SnowflakeModel) WithRoleId(roleId sdk.AccountObjectIdentifier) *SnowflakeModel {
	return m.WithRole(roleId.Name())
}

func (m *SnowflakeModel) WithWarehouseId(warehouseId sdk.AccountObjectIdentifier) *SnowflakeModel {
	return m.WithWarehouse(warehouseId.Name())
}

// WithNoActiveWarehouse connects with a warehouse that doesn't exist and skips its validation, so the session has no
// active warehouse, even when the user has a DEFAULT_WAREHOUSE.
func (m *SnowflakeModel) WithNoActiveWarehouse() *SnowflakeModel {
	return m.WithWarehouse("NON_EXISTENT_WAREHOUSE").WithValidateDefaultParameters("false")
}

func (m *SnowflakeModel) WithAuthenticatorType(authenticationType sdk.AuthenticationType) *SnowflakeModel {
	return m.WithAuthenticator(string(authenticationType))
}

func (m *SnowflakeModel) WithCertRevocationCheckModeType(certRevocationCheckMode sdk.CertRevocationCheckMode) *SnowflakeModel {
	return m.WithCertRevocationCheckMode(string(certRevocationCheckMode))
}

func (m *SnowflakeModel) WithPrivateKeyMultiline(privateKey string) *SnowflakeModel {
	return m.WithPrivateKeyValue(config.MultilineWrapperVariable(privateKey))
}

func (m *SnowflakeModel) WithValidateDefaultParametersBool(validateDefaultParameters bool) *SnowflakeModel {
	m.ValidateDefaultParameters = tfconfig.BoolVariable(validateDefaultParameters)
	return m
}

func (m *SnowflakeModel) WithClientRequestMfaTokenBool(clientRequestMfaToken bool) *SnowflakeModel {
	m.ClientRequestMfaToken = tfconfig.BoolVariable(clientRequestMfaToken)
	return m
}

func (m *SnowflakeModel) WithClientStoreTemporaryCredentialBool(clientStoreTemporaryCredential bool) *SnowflakeModel {
	m.ClientStoreTemporaryCredential = tfconfig.BoolVariable(clientStoreTemporaryCredential)
	return m
}

func (m *SnowflakeModel) WithIncludeRetryReasonBool(includeRetryReason bool) *SnowflakeModel {
	m.IncludeRetryReason = tfconfig.BoolVariable(includeRetryReason)
	return m
}

func (m *SnowflakeModel) WithDisableConsoleLoginBool(disableConsoleLogin bool) *SnowflakeModel {
	m.DisableConsoleLogin = tfconfig.BoolVariable(disableConsoleLogin)
	return m
}

func (m *SnowflakeModel) WithPreviewFeaturesEnabled(previewFeaturesEnabled ...string) *SnowflakeModel {
	previewFeaturesEnabledStringVariables := make([]tfconfig.Variable, len(previewFeaturesEnabled))
	for i, v := range previewFeaturesEnabled {
		previewFeaturesEnabledStringVariables[i] = tfconfig.StringVariable(v)
	}
	m.PreviewFeaturesEnabled = tfconfig.SetVariable(previewFeaturesEnabledStringVariables...)
	return m
}

func (m *SnowflakeModel) WithExperimentalFeaturesEnabled(experimentalFeatures ...experimentalfeatures.ExperimentalFeature) *SnowflakeModel {
	experimentalFeaturesEnabledStringVariables := make([]tfconfig.Variable, len(experimentalFeatures))
	for i, v := range experimentalFeatures {
		experimentalFeaturesEnabledStringVariables[i] = tfconfig.StringVariable(string(v))
	}
	m.ExperimentalFeaturesEnabled = tfconfig.SetVariable(experimentalFeaturesEnabledStringVariables...)
	return m
}

func (m *SnowflakeModel) WithExperimentalFeaturesDisabled(experimentalFeatures ...experimentalfeatures.ExperimentalFeature) *SnowflakeModel {
	experimentalFeaturesDisabledStringVariables := make([]tfconfig.Variable, len(experimentalFeatures))
	for i, v := range experimentalFeatures {
		experimentalFeaturesDisabledStringVariables[i] = tfconfig.StringVariable(string(v))
	}
	m.ExperimentalFeaturesDisabled = tfconfig.SetVariable(experimentalFeaturesDisabledStringVariables...)
	return m
}

// WithAllEnabledByDefaultExperimentsDisabled lists every current ENABLED_BY_DEFAULT experiment in
// experimental_features_disabled. Pair it with a dedicated factory cache key whose first Configure
// includes this list (first Configure of a cache key wins).
func (m *SnowflakeModel) WithAllEnabledByDefaultExperimentsDisabled() *SnowflakeModel {
	features := make([]experimentalfeatures.ExperimentalFeature, 0, len(experimentalfeatures.EnabledByDefaultExperiments))
	for _, experiment := range experimentalfeatures.EnabledByDefaultExperiments {
		features = append(features, experiment.Name())
	}
	return m.WithExperimentalFeaturesDisabled(features...)
}

func (m *SnowflakeModel) AllFields(tmpConfig *helpers.TmpTomlConfig, tmpUser *helpers.TmpServiceUser) *SnowflakeModel {
	return SnowflakeProvider().
		WithProfile(tmpConfig.Profile).
		WithOrganizationName(tmpUser.AccountId.OrganizationName()).
		WithAccountName(tmpUser.AccountId.AccountName()).
		WithUserId(tmpUser.UserId).
		WithPrivateKeyMultiline(tmpUser.PrivateKey).
		WithWarehouseId(tmpUser.WarehouseId).
		WithProtocol("https").
		WithPort(443).
		WithRoleId(tmpUser.RoleId).
		WithValidateDefaultParameters("true").
		WithClientIp("3.3.3.3").
		WithAuthenticatorType(sdk.AuthenticationTypeJwt).
		WithToken("correct token").
		WithOktaUrl(testvars.ExampleOktaUrlString).
		WithLoginTimeout(101).
		WithRequestTimeout(201).
		WithJwtExpireTimeout(301).
		WithClientTimeout(401).
		WithJwtClientTimeout(501).
		WithExternalBrowserTimeout(601).
		WithInsecureMode(true).
		WithOcspFailOpen("true").
		WithKeepSessionAlive(true).
		WithDisableTelemetry(true).
		WithClientRequestMfaToken("true").
		WithClientStoreTemporaryCredential("true").
		WithDisableQueryContextCache(true).
		WithIncludeRetryReason("true").
		WithMaxRetryCount(3).
		WithDriverTracing("warning").
		WithTmpDirectoryPath("../../").
		WithDisableConsoleLogin("true").
		WithOauthClientId("oauth_client_id").
		WithOauthClientSecret("oauth_client_secret").
		WithOauthTokenRequestUrl("oauth_token_request_url").
		WithOauthAuthorizationUrl("oauth_authorization_url").
		WithOauthRedirectUri("oauth_redirect_uri").
		WithOauthScope("oauth_scope").
		WithParamsValue(
			tfconfig.ObjectVariable(
				map[string]tfconfig.Variable{
					"foo": tfconfig.StringVariable("piyo"),
				},
			),
		).
		WithEnableSingleUseRefreshTokens(true).
		WithWorkloadIdentityProvider("workload_identity_provider").
		WithWorkloadIdentityEntraResource("workload_identity_entra_resource").
		WithLogQueryText(true).
		WithLogQueryParameters(true).
		WithProxyHost("").
		WithProxyPort(443).
		WithProxyUser("proxy_user").
		WithProxyPassword("proxy_password").
		WithProxyProtocol("https").
		WithNoProxy("localhost,snowflake.computing.com").
		WithDisableOcspChecks(false).
		WithCertRevocationCheckModeType(sdk.CertRevocationCheckModeAdvisory).
		WithCrlAllowCertificatesWithoutCrlUrl("true").
		WithCrlInMemoryCacheDisabled(false).
		WithCrlOnDiskCacheDisabled(true).
		WithCrlHttpClientTimeout(30).
		WithDisableSamlUrlCheck("true")
}

func PatConfig(h helpers.TmpServiceUserWithPat) *SnowflakeModel {
	return SnowflakeProvider().
		WithAuthenticatorType(sdk.AuthenticationTypeProgrammaticAccessToken).
		WithUserId(h.UserId).
		WithToken(h.Pat).
		WithRoleId(h.RoleId).
		WithOrganizationName(h.AccountId.OrganizationName()).
		WithAccountName(h.AccountId.AccountName()).
		WithWarehouseId(h.WarehouseId)
}

// V097CompatibleProviderConfig returns a provider config for testing
// migration from v0.97 compatible provider configurations.
func V097CompatibleProviderConfig(t *testing.T) string {
	t.Helper()
	providerModel, privateKeyVar, passphraseVar := V097CompatibleProviderModels()
	return config.FromModels(t, providerModel, privateKeyVar, passphraseVar)
}

// V097CompatibleProviderModels returns a provider model and variable models for testing.
// The variable names are uppercase because GitHub forces all env variables to be uppercase.
// Values are provided via TF_VAR_* environment variables, not ConfigVariables.
func V097CompatibleProviderModels() (*SnowflakeModel, *config.VariableModel, *config.VariableModel) {
	const (
		privateKeyVarName = "V097_COMPATIBLE_PRIVATE_KEY"
		passphraseVarName = "V097_COMPATIBLE_PRIVATE_KEY_PASSPHRASE"
	)

	providerModel := SnowflakeProvider().
		WithAuthenticatorType("JWT").
		WithPrivateKeyValue(config.VariableReference(privateKeyVarName)).
		WithPrivateKeyPassphraseValue(config.VariableReference(passphraseVarName))

	privateKeyVar := config.StringVariable(privateKeyVarName).WithSensitive(true)
	passphraseVar := config.StringVariable(passphraseVarName).WithSensitive(true)

	return providerModel, privateKeyVar, passphraseVar
}
