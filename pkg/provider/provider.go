package provider

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/datasources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/oswrapper"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/validators"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/telemetry"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/snowflakedb/gosnowflake/v2"
)

func init() {
	// useful links:
	// - https://github.com/hashicorp/terraform-plugin-docs/issues/10#issuecomment-767682837
	// - https://github.com/hashicorp/terraform-plugin-docs/issues/156#issuecomment-1600427216
	// TODO(SNOW-1901053): Rework handling deprecated objects' descriptions.
	schema.ResourceDescriptionBuilder = func(r *schema.Resource) string {
		desc := r.Description
		if r.DeprecationMessage != "" {
			deprecationMessage := r.DeprecationMessage
			for _, replacement := range docs.GetDeprecatedObjectReplacements(deprecationMessage) {
				deprecationMessage = strings.ReplaceAll(deprecationMessage, replacement.Quoted(), docs.RelativeLink(replacement.Name, replacement.Page()))
			}
			// <deprecation> tag is a hack to split description into two parts (deprecation/real description) nicely. This tag won't be rendered.
			// Check resources.md.tmpl for usage example.
			// A <preview_feature> mark may already be present in the description. Leave it in place; the generic resource and data source templates use it.
			desc = fmt.Sprintf("~> **Deprecation** %v <deprecation>\n\n%s", deprecationMessage, r.Description)
		}
		return strings.TrimSpace(desc)
	}

	schema.SchemaDescriptionBuilder = func(s *schema.Schema) string {
		desc := s.Description
		if s.Default != nil {
			if slices.Contains([]any{
				provider.IntDefault,
				provider.BooleanDefault,
			}, s.Default) {
				desc = fmt.Sprintf("(Default: fallback to Snowflake default - uses special value that cannot be set in the configuration manually (`%v`)) %s", s.Default, s.Description)
			} else {
				desc = fmt.Sprintf("(Default: `%v`) %s", s.Default, s.Description)
			}
		}
		return desc
	}
}

// Provider returns a Terraform Provider using configuration. It is based on https://pkg.go.dev/github.com/snowflakedb/gosnowflake#Config.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema:               GetProviderSchema(),
		ResourcesMap:         getResources(),
		DataSourcesMap:       getDataSources(),
		ConfigureContextFunc: ConfigureProvider,
		ProviderMetaSchema:   map[string]*schema.Schema{},
	}
}

func GetProviderSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"account": {
			Type:        schema.TypeString,
			Description: fmt.Sprintf("Specifies the Snowflake account identifier. Can be provided in the `org-name` format (e.g. `\"myorg-myaccount\"`) or as an account locator (e.g. `\"xy12345\"`). Use as a fallback when `account_name` and `organization_name` are not set. If both `account_name` and `organization_name` are set, they take precedence. Requires the [`PROVIDER_CONFIGURATION_ACCOUNT_FALLBACK`](../#provider_configuration_account_fallback) experiment to be enabled. Can also be sourced from the `%s` environment variable; without the experiment, the variable's value is ignored with a warning instead of resulting in an error.", snowflakeenvs.Account),
			Optional:    true,
		},
		"account_name": {
			Type:         schema.TypeString,
			Description:  envNameFieldDescription("Specifies your Snowflake account name assigned by Snowflake. For information about account identifiers, see the [Snowflake documentation](https://docs.snowflake.com/en/user-guide/admin-account-identifier#account-name). Required unless using `profile`.", snowflakeenvs.AccountName),
			Optional:     true,
			DefaultFunc:  schema.EnvDefaultFunc(snowflakeenvs.AccountName, nil),
			RequiredWith: []string{"account_name", "organization_name"},
		},
		"organization_name": {
			Type:         schema.TypeString,
			Description:  envNameFieldDescription("Specifies your Snowflake organization name assigned by Snowflake. For information about account identifiers, see the [Snowflake documentation](https://docs.snowflake.com/en/user-guide/admin-account-identifier#organization-name). Required unless using `profile`.", snowflakeenvs.OrganizationName),
			Optional:     true,
			DefaultFunc:  schema.EnvDefaultFunc(snowflakeenvs.OrganizationName, nil),
			RequiredWith: []string{"account_name", "organization_name"},
		},
		"user": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Username. Required unless using `profile`.", snowflakeenvs.User),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.User, nil),
			ValidateDiagFunc: validators.IsValidIdentifier[sdk.AccountObjectIdentifier](),
		},
		"password": {
			Type:          schema.TypeString,
			Description:   envNameFieldDescription("Password for user + password or [token](https://docs.snowflake.com/en/user-guide/programmatic-access-tokens#generating-a-programmatic-access-token) for [PAT auth](https://docs.snowflake.com/en/user-guide/programmatic-access-tokens). Cannot be used with `private_key` and `private_key_passphrase`.", snowflakeenvs.Password),
			Optional:      true,
			Sensitive:     true,
			DefaultFunc:   schema.EnvDefaultFunc(snowflakeenvs.Password, nil),
			ConflictsWith: []string{"private_key", "private_key_passphrase"},
		},
		"warehouse": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Specifies the virtual warehouse to use by default for queries, loading, etc. in the client session.", snowflakeenvs.Warehouse),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.Warehouse, nil),
			ValidateDiagFunc: validators.IsValidIdentifier[sdk.AccountObjectIdentifier](),
		},
		"role": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Specifies the role to use by default for accessing Snowflake objects in the client session.", snowflakeenvs.Role),
			Optional:         true,
			ValidateDiagFunc: validators.IsValidIdentifier[sdk.AccountObjectIdentifier](),
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.Role, nil),
		},
		"validate_default_parameters": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("True by default. If false, disables the validation checks for Database, Schema, Warehouse and Role at the time a connection is established.", snowflakeenvs.ValidateDefaultParameters),
			Optional:         true,
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ValidateDefaultParameters, provider.BooleanDefault),
		},
		// TODO(SNOW-999056): optionally rename to session_params
		"params": {
			Type:        schema.TypeMap,
			Description: "Sets other connection (i.e. session) parameters. [Parameters](https://docs.snowflake.com/en/sql-reference/parameters). This field can not be set with environmental variables.",
			Optional:    true,
		},
		"client_ip": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("This field is deprecated. It will be removed in the next major release. The driver was accepting this value in the previous versions but it had no impact. Setting this field causes no action on the provider side.", snowflakeenvs.ClientIp),
			Optional:         true,
			Deprecated:       "This field is deprecated. It will be removed in the next major release. The driver was accepting this value in the previous versions but it had no impact. Setting this field causes no action on the provider side.",
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ClientIp, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IsIPAddress),
		},
		"protocol": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription(fmt.Sprintf("A protocol used in the connection. Valid options are: %v.", docs.PossibleValuesListed(allProtocols)), snowflakeenvs.Protocol),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.Protocol, nil),
			ValidateDiagFunc: validators.NormalizeValidation(toProtocol),
		},
		"host": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Specifies a custom host value used by the driver for privatelink connections.", snowflakeenvs.Host),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.Host, nil),
		},
		"port": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("Specifies a custom port value used by the driver for privatelink connections.", snowflakeenvs.Port),
			Optional:         true,
			ValidateDiagFunc: validation.ToDiagFunc(validation.IsPortNumberOrZero),
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.Port, nil),
		},
		"authenticator": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription(fmt.Sprintf("Specifies the [authentication type](https://pkg.go.dev/github.com/snowflakedb/gosnowflake#AuthType) to use when connecting to Snowflake. Valid options are: %v.", docs.PossibleValuesListed(sdk.AllAuthenticationTypes)), snowflakeenvs.Authenticator),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.Authenticator, string(sdk.AuthenticationTypeEmpty)),
			ValidateDiagFunc: validators.NormalizeValidation(sdk.ToExtendedAuthenticatorType),
		},
		"passcode": {
			Type:          schema.TypeString,
			Description:   envNameFieldDescription("Specifies the passcode provided by Duo when using multi-factor authentication (MFA) for login.", snowflakeenvs.Passcode),
			Optional:      true,
			Sensitive:     true,
			ConflictsWith: []string{"passcode_in_password"},
			DefaultFunc:   schema.EnvDefaultFunc(snowflakeenvs.Passcode, nil),
		},
		"passcode_in_password": {
			Type:          schema.TypeBool,
			Description:   envNameFieldDescription("False by default. Set to true if the MFA passcode is embedded to the configured password.", snowflakeenvs.PasscodeInPassword),
			Optional:      true,
			ConflictsWith: []string{"passcode"},
			DefaultFunc:   schema.EnvDefaultFunc(snowflakeenvs.PasscodeInPassword, nil),
		},
		"okta_url": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("The URL of the Okta server. e.g. https://example.okta.com. Okta URL host needs to to have a suffix `okta.com`. Read more in Snowflake [docs](https://docs.snowflake.com/en/user-guide/oauth-okta).", snowflakeenvs.OktaUrl),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.OktaUrl, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IsURLWithHTTPorHTTPS),
		},
		"login_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("Login retry timeout in seconds EXCLUDING network roundtrip and read out http response.", snowflakeenvs.LoginTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.LoginTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"request_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("request retry timeout in seconds EXCLUDING network roundtrip and read out http response.", snowflakeenvs.RequestTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.RequestTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"jwt_expire_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("JWT expire after timeout in seconds.", snowflakeenvs.JwtExpireTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.JwtExpireTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"client_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("The timeout in seconds for the client to complete the authentication.", snowflakeenvs.ClientTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ClientTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"jwt_client_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("The timeout in seconds for the JWT client to complete the authentication.", snowflakeenvs.JwtClientTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.JwtClientTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"external_browser_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("The timeout in seconds for the external browser to complete the authentication.", snowflakeenvs.ExternalBrowserTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ExternalBrowserTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"insecure_mode": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("This field is deprecated. It will be removed in the next major release. Use `disable_ocsp_checks` instead. Setting this field sets `disable_ocsp_checks` in the underlying driver. If true, bypass the Online Certificate Status Protocol (OCSP) certificate revocation check. IMPORTANT: Change the default value for testing or emergency situations only.", snowflakeenvs.InsecureMode),
			Optional:    true,
			Deprecated:  "This field is deprecated. It will be removed in the next major release. Use `disable_ocsp_checks` instead. Setting this field sets `disable_ocsp_checks` in the underlying driver.",
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.InsecureMode, nil),
		},
		"ocsp_fail_open": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("True represents OCSP fail open mode. False represents OCSP fail closed mode. Fail open true by default.", snowflakeenvs.OcspFailOpen),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.OcspFailOpen, provider.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
		"token": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Token to use for OAuth and other forms of token based auth. When this field is set here, or in the TOML file, the provider sets the `authenticator` to `OAUTH`. Optionally, set the `authenticator` field to the authenticator you want to use.", snowflakeenvs.Token),
			Sensitive:   true,
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.Token, nil),
		},
		"token_file_path": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Path to a file containing the token for OAuth, programmatic access token, and OIDC workload identity authentication. The driver re-reads this file on every new connection. Cannot be set together with `token`, including when `token` comes from a TOML profile. AWS, GCP, and Azure workload identity do not read this file.", snowflakeenvs.TokenFilePath),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TokenFilePath, nil),
		},
		"token_accessor": {
			Type:        schema.TypeList,
			Optional:    true,
			MaxItems:    1,
			Description: "If you are using the OAuth authentication flows, use the dedicated `authenticator` and `oauth...` fields instead. See our [authentication methods guide](./guides/authentication_methods) for more information.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"token_endpoint": {
						Type:             schema.TypeString,
						Description:      envNameFieldDescription("The token endpoint for the OAuth provider e.g. https://{yourDomain}/oauth/token when using a refresh token to renew access token.", snowflakeenvs.TokenAccessorTokenEndpoint),
						Required:         true,
						Sensitive:        true,
						DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.TokenAccessorTokenEndpoint, nil),
						ValidateDiagFunc: validation.ToDiagFunc(validation.IsURLWithHTTPorHTTPS),
					},
					"refresh_token": {
						Type:        schema.TypeString,
						Description: envNameFieldDescription("The refresh token for the OAuth provider when using a refresh token to renew access token.", snowflakeenvs.TokenAccessorRefreshToken),
						Required:    true,
						Sensitive:   true,
						DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TokenAccessorRefreshToken, nil),
					},
					"client_id": {
						Type:        schema.TypeString,
						Description: envNameFieldDescription("The client ID for the OAuth provider when using a refresh token to renew access token.", snowflakeenvs.TokenAccessorClientId),
						Required:    true,
						Sensitive:   true,
						DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TokenAccessorClientId, nil),
					},
					"client_secret": {
						Type:        schema.TypeString,
						Description: envNameFieldDescription("The client secret for the OAuth provider when using a refresh token to renew access token.", snowflakeenvs.TokenAccessorClientSecret),
						Required:    true,
						Sensitive:   true,
						DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TokenAccessorClientSecret, nil),
					},
					"redirect_uri": {
						Type:        schema.TypeString,
						Description: envNameFieldDescription("The redirect URI for the OAuth provider when using a refresh token to renew access token.", snowflakeenvs.TokenAccessorRedirectUri),
						Required:    true,
						Sensitive:   true,
						DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TokenAccessorRedirectUri, nil),
					},
					"min_tls_version": {
						Type:             schema.TypeString,
						Description:      envNameFieldDescription(fmt.Sprintf("Specifies the minimum TLS version for the HTTP client this block uses to exchange a refresh token. The Snowflake driver connection uses `%s`, which the driver reads itself. Valid options are: %v. The value is case-insensitive. This does not handle driver connections. If you want to set a minimum TLS version for the Snowflake driver connection, read the [driver documentation](https://pkg.go.dev/github.com/snowflakedb/gosnowflake/v2).", snowflakeenvs.MinTLSVersion, docs.PossibleValuesListed(allMinTLSVersionsString)), snowflakeenvs.TokenAccessorMinTLSVersion),
						Optional:         true,
						DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.TokenAccessorMinTLSVersion, nil),
						ValidateDiagFunc: validators.NormalizeValidation(toMinTLSVersion),
					},
				},
			},
		},
		"keep_session_alive": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("Enables the session to persist even after the connection is closed.", snowflakeenvs.KeepSessionAlive),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.KeepSessionAlive, nil),
		},
		"private_key": {
			Type: schema.TypeString,
			Description: envNameFieldDescription("Private Key for username+private-key auth. Must be PEM-encoded with literal newlines (escaped `\\n` sequences are not supported). "+
				"See the [authentication methods guide](./guides/authentication_methods#jwt-authenticator-flow). Cannot be used with `password`.", snowflakeenvs.PrivateKey),
			Optional:      true,
			Sensitive:     true,
			DefaultFunc:   schema.EnvDefaultFunc(snowflakeenvs.PrivateKey, nil),
			ConflictsWith: []string{"password"},
		},
		"private_key_passphrase": {
			Type:          schema.TypeString,
			Description:   envNameFieldDescription("Supports the encryption ciphers aes-128-cbc, aes-128-gcm, aes-192-cbc, aes-192-gcm, aes-256-cbc, aes-256-gcm, and des-ede3-cbc.", snowflakeenvs.PrivateKeyPassphrase),
			Optional:      true,
			Sensitive:     true,
			DefaultFunc:   schema.EnvDefaultFunc(snowflakeenvs.PrivateKeyPassphrase, nil),
			ConflictsWith: []string{"password"},
		},
		"disable_telemetry": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("This field is deprecated. It will be removed in the next major release. Use `params` to set `CLIENT_TELEMETRY_ENABLED` session parameter instead. Setting this field adds `CLIENT_TELEMETRY_ENABLED` with value `false` to `params`. Disables telemetry in the driver.", snowflakeenvs.DisableTelemetry),
			Optional:    true,
			Deprecated:  "This field is deprecated. It will be removed in the next major release. Use `params` to set `CLIENT_TELEMETRY_ENABLED` session parameter instead. Setting this field adds `CLIENT_TELEMETRY_ENABLED` with value `false` to `params`.",
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.DisableTelemetry, nil),
		},
		"client_request_mfa_token": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("When true the MFA token is cached in the credential manager. True by default in Windows/OSX. False for Linux.", snowflakeenvs.ClientRequestMfaToken),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ClientRequestMfaToken, provider.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
		"client_store_temporary_credential": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("When true the ID token is cached in the credential manager. True by default in Windows/OSX. False for Linux.", snowflakeenvs.ClientStoreTemporaryCredential),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ClientStoreTemporaryCredential, provider.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
		"disable_query_context_cache": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("Disables HTAP query context cache in the driver.", snowflakeenvs.DisableQueryContextCache),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.DisableQueryContextCache, nil),
		},
		"include_retry_reason": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Should retried request contain retry reason.", snowflakeenvs.IncludeRetryReason),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.IncludeRetryReason, resources.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
		"max_retry_count": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("Specifies how many times non-periodic HTTP request can be retried by the driver.", snowflakeenvs.MaxRetryCount),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.MaxRetryCount, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"driver_tracing": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription(fmt.Sprintf("Specifies the logging level to be used by the driver. Valid options are (case-insensitive): %v. The following values are deprecated and will be removed in v3: `WARNING` (uses `WARN` instead), `PRINT` (uses `INFO` instead), `PANIC` (uses `FATAL` instead).", docs.PossibleValuesListed(sdk.AllDriverLogLevels)), snowflakeenvs.DriverTracing),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.DriverTracing, nil),
			ValidateDiagFunc: validators.NormalizeValidation(sdk.ToDriverLogLevelWithDeprecatedMappings),
		},
		"tmp_directory_path": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Sets temporary directory used by the driver for operations like encrypting, compressing etc.", snowflakeenvs.TmpDirectoryPath),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TmpDirectoryPath, nil),
		},
		"disable_console_login": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Indicates whether console login should be disabled in the driver.", snowflakeenvs.DisableConsoleLogin),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.DisableConsoleLogin, resources.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
		"profile": {
			Type: schema.TypeString,
			// TODO(SNOW-1754364): Note that a default file path is already filled on sdk side.
			Description: envNameFieldDescription("Sets the profile to read from ~/.snowflake/config file.", snowflakeenvs.Profile),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.Profile, "default"),
		},
		"preview_features_enabled": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Schema{
				Type:             schema.TypeString,
				ValidateDiagFunc: validators.StringInSlice(previewfeatures.ValidPreviewFeatures, true),
			},
			Description: fmt.Sprintf(
				"A list of preview features that are handled by the provider. See [preview features list](https://github.com/Snowflake-Labs/terraform-provider-snowflake/blob/main/v1-preparations/LIST_OF_PREVIEW_FEATURES_FOR_V1.md)."+
					" Preview features may have breaking changes in future releases, even without raising the major version. This field can not be set with environmental variables."+
					" Preview features that can be enabled are: %v. Promoted features that are stable and are enabled by default are: %v. Promoted features can be safely removed from this field. They will be removed in the next major version.",
				docs.PossibleValuesListed(previewfeatures.AllPreviewFeatures), docs.PossibleValuesListed(previewfeatures.PromotedFeatures),
			),
		},
		"experimental_features_enabled": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Schema{
				Type:             schema.TypeString,
				ValidateDiagFunc: validators.StringInSlice(experimentalfeatures.AllExperimentalFeatureNames, true),
			},
			Description: fmt.Sprintf("A list of opt-in experimental features to enable. Opt-in experiments are not yet stable; enabling one is still considered a preview feature, even when applied to a stable resource. Experiments that are already enabled by default are not preview — listing them here is redundant. These switches offer experiments altering the provider behavior. This field can not be set with environmental variables. Check more details in the [experimental features section](#experimental-features). Opt-in experiments you can enable are: %v. Names of experiments that are enabled by default, promoted, or discontinued are still accepted (listing them is redundant or a no-op; see the experimental features section).", docs.PossibleValuesListed(experimentalfeatures.OptInExperimentalFeatureNames)),
		},
		"experimental_features_disabled": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Schema{
				Type:             schema.TypeString,
				ValidateDiagFunc: validators.StringInSlice(experimentalfeatures.AcceptedInDisabledExperimentalFeatureNames, true),
			},
			Description: fmt.Sprintf("A list of experimental features to disable. Use this to opt out of experiments that are enabled by default (current default behavior, not preview features). This field can not be set with environmental variables. Check more details in the [experimental features section](#experimental-features). Experiments you can disable are: %v. Promoted and discontinued experiment names are still accepted as no-ops. Opt-in experiment names are accepted with a warning: opt-in experiments are disabled unless listed in `experimental_features_enabled`, so they don't need to be listed here.", docs.PossibleValuesListed(experimentalfeatures.EnabledByDefaultExperimentalFeatureNames)),
		},
		"skip_toml_file_permission_verification": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("This field is deprecated. It will be removed in the next major release. False by default. Skips TOML configuration file permission verification. This flag has no effect on Windows systems, as the permissions are not checked on this platform. Instead of skipping the permissions verification, we recommend setting the proper privileges - see [the section below](#toml-file-limitations).", snowflakeenvs.SkipTomlFilePermissionVerification),
			Optional:    true,
			Deprecated:  "This field is deprecated. It will be removed in the next major release. Skipping TOML configuration file permission verification will be disallowed in the next major release. Make sure the TOML configuration file permissions are set correctly before removing this flag.",
			// Note: the default has to be nil (and not false). Otherwise, the deprecation warning is raised even when the field is not set in the configuration
			// (terraform-plugin-sdk treats a non-nil DefaultFunc result as "the argument has a value" during validation).
			// The effective default is still false, because it's the zero value of schema.TypeBool.
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.SkipTomlFilePermissionVerification, nil),
		},
		"use_legacy_toml_file": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("False by default. When this is set to true, the provider expects the legacy TOML format. Otherwise, it expects the new format. See more in [the section below](#examples)", snowflakeenvs.UseLegacyTomlFile),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.UseLegacyTomlFile, false),
		},
		"oauth_client_id": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Client id for OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth).", snowflakeenvs.OauthClientId),
			Optional:    true,
			Sensitive:   true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.OauthClientId, nil),
		},
		"oauth_client_secret": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Client secret for OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth).", snowflakeenvs.OauthClientSecret),
			Optional:    true,
			Sensitive:   true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.OauthClientSecret, nil),
		},
		"oauth_authorization_url": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Authorization URL of OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth).", snowflakeenvs.OauthAuthorizationUrl),
			Optional:    true,
			Sensitive:   true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.OauthAuthorizationUrl, nil),
		},
		"oauth_token_request_url": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Token request URL of OAuth2 external IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth).", snowflakeenvs.OauthTokenRequestUrl),
			Optional:    true,
			Sensitive:   true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.OauthTokenRequestUrl, nil),
		},
		"oauth_redirect_uri": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Redirect URI registered in IdP. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth).", snowflakeenvs.OauthRedirectUri),
			Optional:    true,
			Sensitive:   true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.OauthRedirectUri, nil),
		},
		"oauth_scope": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("Comma separated list of scopes. If empty it is derived from role. See [Snowflake OAuth documentation](https://docs.snowflake.com/en/user-guide/oauth).", snowflakeenvs.OauthScope),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.OauthScope, nil),
		},
		"enable_single_use_refresh_tokens": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("Enables single use refresh tokens for Snowflake IdP.", snowflakeenvs.EnableSingleUseRefreshTokens),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.EnableSingleUseRefreshTokens, nil),
		},
		"workload_identity_provider": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("The workload identity provider to use for WIF authentication.", snowflakeenvs.WorkloadIdentityProvider),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.WorkloadIdentityProvider, nil),
		},
		"workload_identity_entra_resource": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("The resource to use for WIF authentication on Azure environment.", snowflakeenvs.WorkloadIdentityEntraResource),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.WorkloadIdentityEntraResource, nil),
		},
		"tfc_workload_identity_token_tag": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription(fmt.Sprintf("Tag suffix used to read the Terraform Cloud/Enterprise workload identity token from the `%s<TAG>` environment variable (the tag is upper-cased). Requires `authenticator` to be `%s` and `workload_identity_provider` to be `%s`. Takes precedence over `token` and every other token source.", tfcWorkloadIdentityTokenEnvPrefix, sdk.AuthenticationTypeWorkloadIdentityFederation, tfcWorkloadIdentityProviderOidc), snowflakeenvs.TfcWorkloadIdentityTokenTag),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.TfcWorkloadIdentityTokenTag, nil),
		},
		"log_query_text": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("When set to true, the full query text will be logged. Be aware that it may include sensitive information. Default value is false.", snowflakeenvs.LogQueryText),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.LogQueryText, nil),
		},
		"log_query_parameters": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("When set to true, the parameters will be logged. Requires logQueryText to be enabled first. Be aware that it may include sensitive information. Default value is false.", snowflakeenvs.LogQueryParameters),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.LogQueryParameters, nil),
		},
		"proxy_host": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("The host of the proxy to use for the connection. See more in [the proxy section below](#proxy).", snowflakeenvs.ProxyHost),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.ProxyHost, nil),
		},
		"proxy_port": {
			Type:        schema.TypeInt,
			Description: envNameFieldDescription("The port of the proxy to use for the connection. See more in [the proxy section below](#proxy).", snowflakeenvs.ProxyPort),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.ProxyPort, nil),
		},
		"proxy_user": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("The user of the proxy to use for the connection. See more in [the proxy section below](#proxy).", snowflakeenvs.ProxyUser),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.ProxyUser, nil),
		},
		"proxy_password": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("The password of the proxy to use for the connection. See more in [the proxy section below](#proxy).", snowflakeenvs.ProxyPassword),
			Optional:    true,
			Sensitive:   true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.ProxyPassword, nil),
		},
		"proxy_protocol": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription(fmt.Sprintf("The protocol of the proxy to use for the connection. Valid options are: %v. The value is case-insensitive. See more in [the proxy section below](#proxy).", docs.PossibleValuesListed(allProtocols)), snowflakeenvs.ProxyProtocol),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.ProxyProtocol, nil),
			ValidateDiagFunc: validators.NormalizeValidation(toProtocol),
		},
		"no_proxy": {
			Type:        schema.TypeString,
			Description: envNameFieldDescription("A comma-separated list of hostnames, domains, and IP addresses to exclude from proxying. See more in [the proxy section below](#proxy).", snowflakeenvs.NoProxy),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.NoProxy, nil),
		},
		"disable_ocsp_checks": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("False by default. When set to true, the driver doesn't check certificate revocation status.", snowflakeenvs.DisableOCSPChecks),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.DisableOCSPChecks, false),
		},
		"cert_revocation_check_mode": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription(fmt.Sprintf("Specifies the certificate revocation check mode. Valid options are: %v. The value is case-insensitive.", docs.PossibleValuesListed(sdk.AllCertRevocationCheckModes)), snowflakeenvs.CertRevocationCheckMode),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.CertRevocationCheckMode, nil),
			ValidateDiagFunc: validators.NormalizeValidation(sdk.ToCertRevocationCheckMode),
		},
		"crl_allow_certificates_without_crl_url": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Allow certificates (not short-lived) without CRL DP included to be treated as correct ones.", snowflakeenvs.CrlAllowCertificatesWithoutCrlURL),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.CrlAllowCertificatesWithoutCrlURL, provider.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
		"crl_in_memory_cache_disabled": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("False by default. When set to true, the CRL in-memory cache is disabled.", snowflakeenvs.CrlInMemoryCacheDisabled),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.CrlInMemoryCacheDisabled, nil),
		},
		"crl_on_disk_cache_disabled": {
			Type:        schema.TypeBool,
			Description: envNameFieldDescription("False by default. When set to true, the CRL on-disk cache is disabled.", snowflakeenvs.CrlOnDiskCacheDisabled),
			Optional:    true,
			DefaultFunc: schema.EnvDefaultFunc(snowflakeenvs.CrlOnDiskCacheDisabled, nil),
		},
		"crl_http_client_timeout": {
			Type:             schema.TypeInt,
			Description:      envNameFieldDescription("Timeout in seconds for HTTP client used to download CRL.", snowflakeenvs.CrlHTTPClientTimeout),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.CrlHTTPClientTimeout, nil),
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"disable_saml_url_check": {
			Type:             schema.TypeString,
			Description:      envNameFieldDescription("Indicates whether the SAML URL check should be disabled.", snowflakeenvs.DisableSamlURLCheck),
			Optional:         true,
			DefaultFunc:      schema.EnvDefaultFunc(snowflakeenvs.DisableSamlURLCheck, provider.BooleanDefault),
			ValidateDiagFunc: validators.ValidateBooleanStringWithDefault,
		},
	}
}

// TODO(next postgres prs): "snowflake_postgres_fork":                                                resources.PostgresFork(),
// TODO(next postgres prs): "snowflake_postgres_instance":                                            resources.PostgresInstance(),
func getResources() map[string]*schema.Resource {
	resourcesByName := map[string]*schema.Resource{
		"snowflake_account": resources.Account(),
		"snowflake_account_authentication_policy_attachment":                     resources.AccountAuthenticationPolicyAttachment(),
		"snowflake_account_role":                                                 resources.AccountRole(),
		"snowflake_account_password_policy_attachment":                           resources.AccountPasswordPolicyAttachment(),
		"snowflake_account_parameter":                                            resources.AccountParameter(),
		"snowflake_account_session_policy_attachment":                            resources.AccountSessionPolicyAttachment(),
		"snowflake_aggregation_policy":                                           resources.AggregationPolicy(),
		"snowflake_alert":                                                        resources.Alert(),
		"snowflake_api_authentication_integration_with_authorization_code_grant": resources.ApiAuthenticationIntegrationWithAuthorizationCodeGrant(),
		"snowflake_api_authentication_integration_with_client_credentials":       resources.ApiAuthenticationIntegrationWithClientCredentials(),
		"snowflake_api_authentication_integration_with_jwt_bearer":               resources.ApiAuthenticationIntegrationWithJwtBearer(),
		"snowflake_api_integration":                                              resources.APIIntegration(),
		"snowflake_api_integration_amazon_api_gateway":                           resources.ApiIntegrationAmazonApiGateway(),
		"snowflake_api_integration_azure_api_management":                         resources.ApiIntegrationAzureApiManagement(),
		"snowflake_api_integration_external_mcp_dynamic_client":                  resources.ApiIntegrationExternalMcpDynamicClient(),
		"snowflake_api_integration_external_mcp_oauth2":                          resources.ApiIntegrationExternalMcpOAuth2(),
		"snowflake_api_integration_git_repository_github_app":                    resources.ApiIntegrationGitRepositoryGithubApp(),
		"snowflake_api_integration_git_repository_oauth2":                        resources.ApiIntegrationGitRepositoryOauth2(),
		"snowflake_api_integration_git_repository_private_link":                  resources.ApiIntegrationGitRepositoryPrivateLink(),
		"snowflake_api_integration_git_repository_token":                         resources.ApiIntegrationGitRepositoryToken(),
		"snowflake_api_integration_google_cloud_api_gateway":                     resources.ApiIntegrationGoogleCloudApiGateway(),
		"snowflake_authentication_policy":                                        resources.AuthenticationPolicy(),
		"snowflake_backup_policy":                                                resources.BackupPolicy(),
		"snowflake_backup_set":                                                   resources.BackupSet(),
		"snowflake_code_bundle":                                                  resources.CodeBundle(),
		"snowflake_catalog_integration_aws_glue":                                 resources.CatalogIntegrationAwsGlue(),
		"snowflake_catalog_integration_object_storage":                           resources.CatalogIntegrationObjectStorage(),
		"snowflake_catalog_integration_open_catalog":                             resources.CatalogIntegrationOpenCatalog(),
		"snowflake_catalog_integration_iceberg_rest":                             resources.CatalogIntegrationIcebergRest(),
		"snowflake_compute_pool":                                                 resources.ComputePool(),
		"snowflake_cortex_agent":                                                 resources.CortexAgent(),
		"snowflake_cortex_search_service":                                        resources.CortexSearchService(),
		"snowflake_current_account":                                              resources.CurrentAccount(),
		"snowflake_current_organization_account":                                 resources.CurrentOrganizationAccount(),
		"snowflake_data_movement_policy":                                         resources.DataMovementPolicy(),
		"snowflake_database":                                                     resources.Database(),
		"snowflake_data_movement_rule":                                           resources.DataMovementRule(),
		"snowflake_database_role":                                                resources.DatabaseRole(),
		"snowflake_dbt_project":                                                  resources.DbtProject(),
		"snowflake_dcm_project":                                                  resources.DcmProject(),
		"snowflake_dynamic_table":                                                resources.DynamicTable(),
		"snowflake_email_notification_integration":                               resources.EmailNotificationIntegration(),
		"snowflake_execute":                                                      resources.Execute(),
		"snowflake_external_access_integration":                                  resources.ExternalAccessIntegration(),
		"snowflake_stage_external_azure":                                         resources.ExternalAzureStage(),
		"snowflake_external_function":                                            resources.ExternalFunction(),
		"snowflake_stage_external_gcs":                                           resources.ExternalGcsStage(),
		"snowflake_stage_external_s3_compatible":                                 resources.ExternalS3CompatibleStage(),
		"snowflake_external_oauth_integration":                                   resources.ExternalOauthIntegration(),
		"snowflake_stage_external_s3":                                            resources.ExternalS3Stage(),
		"snowflake_external_table":                                               resources.ExternalTable(),
		"snowflake_external_volume":                                              resources.ExternalVolume(),
		"snowflake_failover_group":                                               resources.FailoverGroup(),
		"snowflake_failover_group_secondary":                                     resources.FailoverGroupSecondary(),
		"snowflake_feature_policy":                                               resources.FeaturePolicy(),
		"snowflake_file_format":                                                  resources.FileFormat(),
		"snowflake_file_format_avro":                                             resources.FileFormatAvro(),
		"snowflake_file_format_csv":                                              resources.FileFormatCsv(),
		"snowflake_file_format_json":                                             resources.FileFormatJson(),
		"snowflake_file_format_orc":                                              resources.FileFormatOrc(),
		"snowflake_file_format_parquet":                                          resources.FileFormatParquet(),
		"snowflake_file_format_xml":                                              resources.FileFormatXml(),
		"snowflake_function_java":                                                resources.FunctionJava(),
		"snowflake_function_javascript":                                          resources.FunctionJavascript(),
		"snowflake_function_python":                                              resources.FunctionPython(),
		"snowflake_function_scala":                                               resources.FunctionScala(),
		"snowflake_function_sql":                                                 resources.FunctionSql(),
		"snowflake_grant_account_role":                                           resources.GrantAccountRole(),
		"snowflake_grant_application_role":                                       resources.GrantApplicationRole(),
		"snowflake_grant_database_role":                                          resources.GrantDatabaseRole(),
		"snowflake_grant_ownership":                                              resources.GrantOwnership(),
		"snowflake_grant_privileges_to_account_role":                             resources.GrantPrivilegesToAccountRole(),
		"snowflake_grant_privileges_to_database_role":                            resources.GrantPrivilegesToDatabaseRole(),
		"snowflake_grant_privileges_to_share":                                    resources.GrantPrivilegesToShare(),
		"snowflake_git_repository":                                               resources.GitRepository(),
		"snowflake_hybrid_table":                                                 resources.HybridTable(),
		"snowflake_iceberg_table":                                                resources.IcebergTable(),
		"snowflake_iceberg_table_from_aws_glue":                                  resources.IcebergTableFromAwsGlue(),
		"snowflake_iceberg_table_from_delta_files":                               resources.IcebergTableFromDeltaFiles(),
		"snowflake_iceberg_table_from_files":                                     resources.IcebergTableFromFiles(),
		"snowflake_iceberg_table_from_rest":                                      resources.IcebergTableFromRest(),
		"snowflake_image_repository":                                             resources.ImageRepository(),
		"snowflake_ingress_policy":                                               resources.IngressPolicy(),
		"snowflake_intelligence_cortex_agent_attachment":                         resources.IntelligenceCortexAgentAttachment(),
		"snowflake_stage_internal":                                               resources.InternalStage(),
		"snowflake_job_service":                                                  resources.JobService(),
		"snowflake_join_policy":                                                  resources.JoinPolicy(),
		"snowflake_legacy_service_user":                                          resources.LegacyServiceUser(),
		"snowflake_listing":                                                      resources.Listing(),
		"snowflake_maintenance_policy":                                           resources.MaintenancePolicy(),
		"snowflake_managed_account":                                              resources.ManagedAccount(),
		"snowflake_masking_policy":                                               resources.MaskingPolicy(),
		"snowflake_materialized_view":                                            resources.MaterializedView(),
		"snowflake_mcp_server":                                                   resources.McpServer(),
		"snowflake_network_policy":                                               resources.NetworkPolicy(),
		"snowflake_network_policy_attachment":                                    resources.NetworkPolicyAttachment(),
		"snowflake_network_rule":                                                 resources.NetworkRule(),
		"snowflake_notebook":                                                     resources.Notebook(),
		"snowflake_notification_integration":                                     resources.NotificationIntegration(),
		"snowflake_notification_integration_email":                               resources.NotificationIntegrationEmail(),
		"snowflake_notification_integration_inbound_azure_storage_queue":         resources.NotificationIntegrationInboundAzureStorageQueue(),
		"snowflake_notification_integration_inbound_gcp_pubsub":                  resources.NotificationIntegrationInboundGcpPubsub(),
		"snowflake_notification_integration_inbound_multi_queue":                 resources.NotificationIntegrationInboundMultiQueue(),
		"snowflake_notification_integration_outbound_aws_sns":                    resources.NotificationIntegrationOutboundAwsSns(),
		"snowflake_notification_integration_outbound_azure_event_grid":           resources.NotificationIntegrationOutboundAzureEventGrid(),
		"snowflake_notification_integration_outbound_gcp_pubsub":                 resources.NotificationIntegrationOutboundGcpPubsub(),
		"snowflake_notification_integration_webhook":                             resources.NotificationIntegrationWebhook(),
		"snowflake_oauth_integration_for_partner_applications":                   resources.OauthIntegrationForPartnerApplications(),
		"snowflake_oauth_integration_for_custom_clients":                         resources.OauthIntegrationForCustomClients(),
		"snowflake_object_parameter":                                             resources.ObjectParameter(),
		"snowflake_openflow_connector":                                           resources.OpenflowConnector(),
		"snowflake_openflow_deployment_byoc":                                     resources.OpenflowDeploymentByoc(),
		"snowflake_openflow_deployment_snowflake_managed":                        resources.OpenflowDeploymentSnowflakeManaged(),
		"snowflake_openflow_runtime":                                             resources.OpenflowRuntime(),
		"snowflake_packages_policy":                                              resources.PackagesPolicy(),
		"snowflake_organization_listing":                                         resources.OrganizationListing(),
		"snowflake_password_policy":                                              resources.PasswordPolicy(),
		"snowflake_pipe":                                                         resources.Pipe(),
		"snowflake_postgres_instance":                                            resources.PostgresInstance(),
		"snowflake_postgres_mirror":                                              resources.PostgresMirror(),
		"snowflake_primary_connection":                                           resources.PrimaryConnection(),
		"snowflake_privacy_policy":                                               resources.PrivacyPolicy(),
		"snowflake_procedure_java":                                               resources.ProcedureJava(),
		"snowflake_procedure_javascript":                                         resources.ProcedureJavascript(),
		"snowflake_procedure_python":                                             resources.ProcedurePython(),
		"snowflake_procedure_scala":                                              resources.ProcedureScala(),
		"snowflake_procedure_sql":                                                resources.ProcedureSql(),
		"snowflake_projection_policy":                                            resources.ProjectionPolicy(),
		"snowflake_replication_group":                                            resources.ReplicationGroup(),
		"snowflake_replication_group_secondary":                                  resources.ReplicationGroupSecondary(),
		"snowflake_resource_monitor":                                             resources.ResourceMonitor(),
		"snowflake_row_access_policy":                                            resources.RowAccessPolicy(),
		"snowflake_saml2_integration":                                            resources.SAML2Integration(),
		"snowflake_schema":                                                       resources.Schema(),
		"snowflake_scim_integration":                                             resources.SCIMIntegration(),
		"snowflake_secondary_connection":                                         resources.SecondaryConnection(),
		"snowflake_secondary_database":                                           resources.SecondaryDatabase(),
		"snowflake_secret_with_authorization_code_grant":                         resources.SecretWithAuthorizationCodeGrant(),
		"snowflake_secret_with_basic_authentication":                             resources.SecretWithBasicAuthentication(),
		"snowflake_secret_with_client_credentials":                               resources.SecretWithClientCredentials(),
		"snowflake_secret_with_generic_string":                                   resources.SecretWithGenericString(),
		"snowflake_semantic_view":                                                resources.SemanticView(),
		"snowflake_session_policy":                                               resources.SessionPolicy(),
		"snowflake_service":                                                      resources.Service(),
		"snowflake_sequence":                                                     resources.Sequence(),
		"snowflake_service_user":                                                 resources.ServiceUser(),
		"snowflake_share":                                                        resources.Share(),
		"snowflake_shared_database":                                              resources.SharedDatabase(),
		"snowflake_stage":                                                        resources.Stage(),
		"snowflake_storage_integration":                                          resources.StorageIntegration(),
		"snowflake_storage_integration_aws":                                      resources.StorageIntegrationAws(),
		"snowflake_storage_integration_azure":                                    resources.StorageIntegrationAzure(),
		"snowflake_storage_integration_gcs":                                      resources.StorageIntegrationGcs(),
		"snowflake_storage_lifecycle_policy":                                     resources.StorageLifecyclePolicy(),
		"snowflake_stream_on_directory_table":                                    resources.StreamOnDirectoryTable(),
		"snowflake_stream_on_external_table":                                     resources.StreamOnExternalTable(),
		"snowflake_stream_on_table":                                              resources.StreamOnTable(),
		"snowflake_stream_on_view":                                               resources.StreamOnView(),
		"snowflake_streamlit":                                                    resources.Streamlit(),
		"snowflake_table":                                                        resources.Table(),
		"snowflake_table_column_masking_policy_application":                      resources.TableColumnMaskingPolicyApplication(),
		"snowflake_table_constraint":                                             resources.TableConstraint(),
		"snowflake_tag":                                                          resources.Tag(),
		"snowflake_tag_association":                                              resources.TagAssociation(),
		"snowflake_task":                                                         resources.Task(),
		"snowflake_user":                                                         resources.User(),
		"snowflake_user_authentication_policy_attachment":                        resources.UserAuthenticationPolicyAttachment(),
		"snowflake_user_password_policy_attachment":                              resources.UserPasswordPolicyAttachment(),
		"snowflake_user_programmatic_access_token":                               resources.UserProgrammaticAccessToken(),
		"snowflake_user_public_keys":                                             resources.UserPublicKeys(),
		"snowflake_user_session_policy_attachment":                               resources.UserSessionPolicyAttachment(),
		"snowflake_table_storage_lifecycle_policy_attachment":                    resources.TableStorageLifecyclePolicyAttachment(),
		"snowflake_view":                                                         resources.View(),
		"snowflake_warehouse":                                                    resources.Warehouse(),
		"snowflake_warehouse_adaptive":                                           resources.WarehouseAdaptive(),
		"snowflake_warehouse_interactive":                                        resources.WarehouseInteractive(),
	}
	return resourcesByName
}

func getDataSources() map[string]*schema.Resource {
	dataSourcesByName := map[string]*schema.Resource{
		"snowflake_accounts":                              datasources.Accounts(),
		"snowflake_account_roles":                         datasources.AccountRoles(),
		"snowflake_aggregation_policies":                  datasources.AggregationPolicies(),
		"snowflake_alerts":                                datasources.Alerts(),
		"snowflake_api_integrations":                      datasources.ApiIntegrations(),
		"snowflake_authentication_policies":               datasources.AuthenticationPolicies(),
		"snowflake_backup_policies":                       datasources.BackupPolicies(),
		"snowflake_backup_sets":                           datasources.BackupSets(),
		"snowflake_catalog_integrations":                  datasources.CatalogIntegrations(),
		"snowflake_code_bundles":                          datasources.CodeBundles(),
		"snowflake_compute_pools":                         datasources.ComputePools(),
		"snowflake_connections":                           datasources.Connections(),
		"snowflake_cortex_agents":                         datasources.CortexAgents(),
		"snowflake_cortex_search_services":                datasources.CortexSearchServices(),
		"snowflake_current_account":                       datasources.CurrentAccount(),
		"snowflake_current_role":                          datasources.CurrentRole(),
		"snowflake_data_movement_policies":                datasources.DataMovementPolicies(),
		"snowflake_database":                              datasources.Database(),
		"snowflake_data_movement_rules":                   datasources.DataMovementRules(),
		"snowflake_database_role":                         datasources.DatabaseRole(),
		"snowflake_database_roles":                        datasources.DatabaseRoles(),
		"snowflake_databases":                             datasources.Databases(),
		"snowflake_dbt_projects":                          datasources.DbtProjects(),
		"snowflake_dcm_projects":                          datasources.DcmProjects(),
		"snowflake_dynamic_tables":                        datasources.DynamicTables(),
		"snowflake_external_access_integrations":          datasources.ExternalAccessIntegrations(),
		"snowflake_external_functions":                    datasources.ExternalFunctions(),
		"snowflake_external_tables":                       datasources.ExternalTables(),
		"snowflake_external_volumes":                      datasources.ExternalVolumes(),
		"snowflake_failover_groups":                       datasources.FailoverGroups(),
		"snowflake_feature_policies":                      datasources.FeaturePolicies(),
		"snowflake_file_formats":                          datasources.FileFormats(),
		"snowflake_functions":                             datasources.Functions(),
		"snowflake_git_repositories":                      datasources.GitRepositories(),
		"snowflake_grants":                                datasources.Grants(),
		"snowflake_hybrid_tables":                         datasources.HybridTables(),
		"snowflake_iceberg_tables":                        datasources.IcebergTables(),
		"snowflake_image_repositories":                    datasources.ImageRepositories(),
		"snowflake_ingress_policies":                      datasources.IngressPolicies(),
		"snowflake_join_policies":                         datasources.JoinPolicies(),
		"snowflake_listings":                              datasources.Listings(),
		"snowflake_maintenance_policies":                  datasources.MaintenancePolicies(),
		"snowflake_masking_policies":                      datasources.MaskingPolicies(),
		"snowflake_materialized_views":                    datasources.MaterializedViews(),
		"snowflake_mcp_servers":                           datasources.McpServers(),
		"snowflake_network_policies":                      datasources.NetworkPolicies(),
		"snowflake_network_rules":                         datasources.NetworkRules(),
		"snowflake_notification_integrations":             datasources.NotificationIntegrations(),
		"snowflake_notebooks":                             datasources.Notebooks(),
		"snowflake_openflow_connector_definitions":        datasources.OpenflowConnectorDefinitions(),
		"snowflake_openflow_connectors":                   datasources.OpenflowConnectors(),
		"snowflake_openflow_deployments":                  datasources.OpenflowDeployments(),
		"snowflake_openflow_runtimes":                     datasources.OpenflowRuntimes(),
		"snowflake_parameters":                            datasources.Parameters(),
		"snowflake_packages_policies":                     datasources.PackagesPolicies(),
		"snowflake_password_policies":                     datasources.PasswordPolicies(),
		"snowflake_pipes":                                 datasources.Pipes(),
		"snowflake_postgres_mirrors":                      datasources.PostgresMirrors(),
		"snowflake_privacy_policies":                      datasources.PrivacyPolicies(),
		"snowflake_procedures":                            datasources.Procedures(),
		"snowflake_projection_policies":                   datasources.ProjectionPolicies(),
		"snowflake_replication_groups":                    datasources.ReplicationGroups(),
		"snowflake_resource_monitors":                     datasources.ResourceMonitors(),
		"snowflake_row_access_policies":                   datasources.RowAccessPolicies(),
		"snowflake_schemas":                               datasources.Schemas(),
		"snowflake_secrets":                               datasources.Secrets(),
		"snowflake_security_integrations":                 datasources.SecurityIntegrations(),
		"snowflake_semantic_views":                        datasources.SemanticViews(),
		"snowflake_services":                              datasources.Services(),
		"snowflake_sequences":                             datasources.Sequences(),
		"snowflake_session_policies":                      datasources.SessionPolicies(),
		"snowflake_shares":                                datasources.Shares(),
		"snowflake_stages":                                datasources.Stages(),
		"snowflake_storage_integrations":                  datasources.StorageIntegrations(),
		"snowflake_storage_lifecycle_policies":            datasources.StorageLifecyclePolicies(),
		"snowflake_streams":                               datasources.Streams(),
		"snowflake_streamlits":                            datasources.Streamlits(),
		"snowflake_system_generate_scim_access_token":     datasources.SystemGenerateSCIMAccessToken(),
		"snowflake_system_get_aws_sns_iam_policy":         datasources.SystemGetAWSSNSIAMPolicy(),
		"snowflake_system_get_privatelink_config":         datasources.SystemGetPrivateLinkConfig(),
		"snowflake_system_get_snowflake_egress_ip_ranges": datasources.SystemGetSnowflakeEgressIpRanges(),
		"snowflake_system_get_snowflake_platform_info":    datasources.SystemGetSnowflakePlatformInfo(),
		"snowflake_tables":                                datasources.Tables(),
		"snowflake_tags":                                  datasources.Tags(),
		"snowflake_tasks":                                 datasources.Tasks(),
		"snowflake_users":                                 datasources.Users(),
		"snowflake_user_programmatic_access_tokens":       datasources.UserProgrammaticAccessTokens(),
		"snowflake_views":                                 datasources.Views(),
		"snowflake_warehouses":                            datasources.Warehouses(),
	}
	return dataSourcesByName
}

func ConfigureProvider(ctx context.Context, s *schema.ResourceData) (any, diag.Diagnostics) {
	var enabledExperiments []string
	if v, ok := s.GetOk("experimental_features_enabled"); ok {
		enabledExperiments = expandStringList(v.(*schema.Set).List())
	}
	var disabledExperiments []string
	if v, ok := s.GetOk("experimental_features_disabled"); ok {
		disabledExperiments = expandStringList(v.(*schema.Set).List())
	}
	experiments := experimentalfeatures.New(enabledExperiments, disabledExperiments)

	var diags diag.Diagnostics
	for _, warning := range experimentalfeatures.ExperimentListingWarnings(enabledExperiments, disabledExperiments) {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  warning.Summary,
			Detail:   warning.Detail,
		})
	}

	config, configDiags := getDriverConfigFromTerraform(s, experiments)
	diags = append(diags, configDiags...)
	if diags.HasError() {
		return nil, diags
	}

	var verifyPermissions bool
	if v := s.Get("skip_toml_file_permission_verification"); v.(bool) {
		verifyPermissions = false
	} else {
		verifyPermissions = true
	}
	var useLegacyTomlFile bool
	if v := s.Get("use_legacy_toml_file"); v.(bool) {
		useLegacyTomlFile = true
	} else {
		useLegacyTomlFile = false
	}

	if v, ok := s.GetOk("profile"); ok && v.(string) != "" {
		profile := v.(string)
		rejectAccountField := !experiments.IsEnabled(experimentalfeatures.ProviderConfigurationAccountFallback)
		tomlConfig, err := GetDriverConfigFromTOML(profile, verifyPermissions, useLegacyTomlFile, rejectAccountField)
		if err != nil {
			return nil, append(diags, diag.FromErr(err)...)
		}
		config = sdk.MergeConfig(config, tomlConfig)
		fixBooleanConfigFields(s, config)
	}

	// This has to run after the TOML config is merged in, so that the authenticator and the workload
	// identity provider are validated against the effective configuration, and so that the resulting
	// token takes precedence over the token from every other source.
	if err := applyTfcWorkloadIdentityToken(s.Get("tfc_workload_identity_token_tag").(string), config); err != nil {
		return nil, append(diags, diag.FromErr(err)...)
	}
	// If authenticator was not set but the token was, we set to OAuth for backward compatibility. Will be removed in v3.
	if !experiments.IsEnabled(experimentalfeatures.AuthenticatorExplicitOnly) {
		if config.Authenticator == sdk.GosnowflakeAuthTypeEmpty {
			if config.Token != "" {
				config.Authenticator = gosnowflake.AuthTypeOAuth
			}
		}
	}

	providerCtx := &provider.Context{
		GrantShowOfRoleCache: provider.NewCache[[]sdk.Grant](),
		RoleShowCache:        provider.NewCache[*sdk.Role](),
		GrantShowCache:       provider.NewCache[[]sdk.Grant](),
	}
	if client, err := sdk.NewClient(config); err != nil {
		return nil, append(diags, diag.FromErr(err)...)
	} else {
		providerCtx.Client = client
	}

	if v, ok := s.GetOk("preview_features_enabled"); ok {
		providerCtx.EnabledFeatures = expandStringList(v.(*schema.Set).List())
		promotedFeatures := previewfeatures.GetPromotedFeatures(providerCtx.EnabledFeatures)
		for _, pf := range promotedFeatures {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Stable feature used on preview feature list.",
				Detail:   fmt.Sprintf("Preview feature %s was already promoted to stable feature. Please remove it from your preview_features_enabled configuration", pf),
			})
		}
	}

	providerCtx.Experiments = experiments

	providerCtx.SpanID = telemetry.NewSpanID()
	telemetry.EmitProviderInit(ctx, providerCtx)

	return providerCtx, diags
}

// fixBooleanConfigFields is a temporary function to fix the boolean config fields that are set in the Terraform configuration.
// Without this function, if the users set a value to false explicitly, it will be overridden by the TOML profile value because of MergeConfig logic.
// Instead, MergeConfig should have an abstraction that does this correctly, so this workaround can be removed.
// TODO(SNOW-3174224): Remove this function after the merging logic is fixed.
func fixBooleanConfigFields(s *schema.ResourceData, config *gosnowflake.Config) {
	// MergeConfig prefers the TOML value for plain boolean fields whenever the Terraform value equals
	// the bool zero value (false), so an explicit `false` in the Terraform configuration would otherwise
	// be lost. Re-apply the exact values taken from the raw configuration so that the Terraform
	// configuration always takes precedence over the TOML profile for these fields.
	overrideBooleanConfigField(s, "passcode_in_password", &config.PasscodeInPassword)
	overrideBooleanConfigField(s, "keep_session_alive", &config.ServerSessionKeepAlive)
	overrideBooleanConfigField(s, "disable_query_context_cache", &config.DisableQueryContextCache)
	overrideBooleanConfigField(s, "enable_single_use_refresh_tokens", &config.EnableSingleUseRefreshTokens)
	overrideBooleanConfigField(s, "log_query_text", &config.LogQueryText)
	overrideBooleanConfigField(s, "log_query_parameters", &config.LogQueryParameters)
	overrideBooleanConfigField(s, "crl_in_memory_cache_disabled", &config.CrlInMemoryCacheDisabled)
	overrideBooleanConfigField(s, "crl_on_disk_cache_disabled", &config.CrlOnDiskCacheDisabled)
	// insecure_mode and disable_ocsp_checks both map to DisableOCSPChecks. When at least one of them is set
	// explicitly in the Terraform configuration, the Terraform value wins over the TOML profile, and true
	// wins over false between the two (mimicking the pre-v2 driver behavior).
	if insecureMode, disableOcspChecks := getBooleanConfigValue(s, "insecure_mode"), getBooleanConfigValue(s, "disable_ocsp_checks"); insecureMode != nil || disableOcspChecks != nil {
		config.DisableOCSPChecks = (insecureMode != nil && *insecureMode) || (disableOcspChecks != nil && *disableOcspChecks)
	}
}

// TODO: reuse with the function from resources package
func expandStringList(configured []any) []string {
	vs := make([]string, 0, len(configured))
	for _, v := range configured {
		val, ok := v.(string)
		if ok && val != "" {
			vs = append(vs, val)
		}
	}
	return vs
}

func GetDriverConfigFromTOML(profile string, verifyPermissions, useLegacyTomlFile, rejectAccountField bool) (*gosnowflake.Config, error) {
	if profile == "default" {
		return sdk.DefaultConfig(
			sdk.WithVerifyPermissions(verifyPermissions),
			sdk.WithUseLegacyTomlFormat(useLegacyTomlFile),
			sdk.WithRejectAccountField(rejectAccountField),
		), nil
	}
	path, err := sdk.GetConfigFileName()
	if err != nil {
		return nil, err
	}

	profileConfig, err := sdk.ProfileConfig(
		profile,
		sdk.WithVerifyPermissions(verifyPermissions),
		sdk.WithUseLegacyTomlFormat(useLegacyTomlFile),
		sdk.WithRejectAccountField(rejectAccountField),
	)
	if err != nil {
		return nil, fmt.Errorf(`could not retrieve "%s" profile config from file %s: %w`, profile, path, err)
	}
	if profileConfig == nil {
		return nil, fmt.Errorf(`profile "%s" not found in file %s`, profile, path)
	}
	return profileConfig, nil
}

func getDriverConfigFromTerraform(s *schema.ResourceData, experiments experimentalfeatures.Experiments) (*gosnowflake.Config, diag.Diagnostics) {
	config := sdk.EmptyDriverConfigWithApplication("terraform-provider-snowflake")
	var diags diag.Diagnostics

	err := errors.Join(
		// account_name and organization_name are handled below
		handleStringField(s, "user", &config.User),
		handleStringField(s, "password", &config.Password),
		handleStringField(s, "warehouse", &config.Warehouse),
		handleStringField(s, "role", &config.Role),
		handleBooleanStringAttribute(s, "validate_default_parameters", &config.ValidateDefaultParameters),
		// params are handled below
		// client ip is not handled (deprecated and noop in driver)
		// protocol
		func() error {
			if v, ok := s.GetOk("protocol"); ok && v.(string) != "" {
				protocol, err := toProtocol(v.(string))
				if err != nil {
					return err
				}
				config.Protocol = string(protocol)
			}
			return nil
		}(),
		handleStringField(s, "host", &config.Host),
		handleIntAttribute(s, "port", &config.Port),
		// token
		func() error {
			if v, ok := s.GetOk("token"); ok && v.(string) != "" {
				config.Token = v.(string)
			}
			return nil
		}(),
		handleStringField(s, "token_file_path", &config.TokenFilePath),
		handleFieldWithMapping(s, "authenticator", &config.Authenticator, sdk.ToExtendedAuthenticatorType),
		handleStringField(s, "passcode", &config.Passcode),
		handleBoolField(s, "passcode_in_password", &config.PasscodeInPassword),
		handleFieldWithMappingIfSet(s, "okta_url", &config.OktaURL, url.Parse),
		handleDurationInSecondsAttribute(s, "login_timeout", &config.LoginTimeout),
		handleDurationInSecondsAttribute(s, "request_timeout", &config.RequestTimeout),
		handleDurationInSecondsAttribute(s, "jwt_expire_timeout", &config.JWTExpireTimeout),
		handleDurationInSecondsAttribute(s, "client_timeout", &config.ClientTimeout),
		handleDurationInSecondsAttribute(s, "jwt_client_timeout", &config.JWTClientTimeout),
		handleDurationInSecondsAttribute(s, "external_browser_timeout", &config.ExternalBrowserTimeout),
		// ocsp fail open
		func() error {
			if v := s.Get("ocsp_fail_open").(string); v != provider.BooleanDefault {
				parsed, err := provider.BooleanStringToBool(v)
				if err != nil {
					return err
				}
				if parsed {
					config.OCSPFailOpen = gosnowflake.OCSPFailOpenTrue
				} else {
					config.OCSPFailOpen = gosnowflake.OCSPFailOpenFalse
				}
			}
			return nil
		}(),
		// token accessor is handled below
		handleBoolField(s, "keep_session_alive", &config.ServerSessionKeepAlive),
		// private key and private key passphrase are handled below
		// disable telemetry is handled below by setting session parameter as DisableTelemetry was removed in v2 of Go driver
		handleBooleanStringAttribute(s, "client_request_mfa_token", &config.ClientRequestMfaToken),
		handleBooleanStringAttribute(s, "client_store_temporary_credential", &config.ClientStoreTemporaryCredential),
		handleBoolField(s, "disable_query_context_cache", &config.DisableQueryContextCache),
		handleBooleanStringAttribute(s, "include_retry_reason", &config.IncludeRetryReason),
		handleIntAttribute(s, "max_retry_count", &config.MaxRetryCount),
		handleFieldWithMappingIfSet(s, "driver_tracing", &config.Tracing, func(s string) (string, error) {
			level, err := sdk.ToDriverLogLevelWithDeprecatedMappings(s)
			return string(level), err
		}),
		handleStringField(s, "tmp_directory_path", &config.TmpDirPath),
		handleBooleanStringAttribute(s, "disable_console_login", &config.DisableConsoleLogin),
		// profile is handled in the calling function
		handleStringField(s, "oauth_client_id", &config.OauthClientID),
		handleStringField(s, "oauth_client_secret", &config.OauthClientSecret),
		handleStringField(s, "oauth_authorization_url", &config.OauthAuthorizationURL),
		handleStringField(s, "oauth_token_request_url", &config.OauthTokenRequestURL),
		handleStringField(s, "oauth_redirect_uri", &config.OauthRedirectURI),
		handleStringField(s, "oauth_scope", &config.OauthScope),
		handleBoolField(s, "enable_single_use_refresh_tokens", &config.EnableSingleUseRefreshTokens),
		handleStringField(s, "workload_identity_provider", &config.WorkloadIdentityProvider),
		handleStringField(s, "workload_identity_entra_resource", &config.WorkloadIdentityEntraResource),
		handleBoolField(s, "log_query_text", &config.LogQueryText),
		handleBoolField(s, "log_query_parameters", &config.LogQueryParameters),
		handleStringField(s, "proxy_host", &config.ProxyHost),
		handleIntAttribute(s, "proxy_port", &config.ProxyPort),
		handleStringField(s, "proxy_user", &config.ProxyUser),
		handleStringField(s, "proxy_password", &config.ProxyPassword),
		handleStringField(s, "proxy_protocol", &config.ProxyProtocol),
		handleStringField(s, "no_proxy", &config.NoProxy),
		// if any of the insecure_mode and disable_ocsp_checks is true, then it sets DisableOCSPChecks (mimicking the pre-v2 driver behavior)
		handleBoolField(s, "insecure_mode", &config.DisableOCSPChecks),
		handleBoolField(s, "disable_ocsp_checks", &config.DisableOCSPChecks),
		handleFieldWithMappingIfSet(s, "cert_revocation_check_mode", &config.CertRevocationCheckMode, sdk.ToCertRevocationCheckMode),
		handleBooleanStringAttribute(s, "crl_allow_certificates_without_crl_url", &config.CrlAllowCertificatesWithoutCrlURL),
		handleBoolField(s, "crl_in_memory_cache_disabled", &config.CrlInMemoryCacheDisabled),
		handleBoolField(s, "crl_on_disk_cache_disabled", &config.CrlOnDiskCacheDisabled),
		handleDurationInSecondsAttribute(s, "crl_http_client_timeout", &config.CrlHTTPClientTimeout),
		handleBooleanStringAttribute(s, "disable_saml_url_check", &config.DisableSamlURLCheck),
	)
	if err != nil {
		return nil, diag.FromErr(err)
	}

	// account_name and organization_name override legacy account field
	account := s.Get("account").(string)
	accountName := s.Get("account_name").(string)
	organizationName := s.Get("organization_name").(string)
	// The environment variable is read here instead of with schema.EnvDefaultFunc on the account field,
	// so that it can never trigger the validation below if the experiment is not enabled.
	accountEnvValue := oswrapper.Getenv(snowflakeenvs.Account)

	if experiments.IsEnabled(experimentalfeatures.ProviderConfigurationAccountFallback) {
		if account == "" {
			account = accountEnvValue
		}
		if accountName != "" && organizationName != "" {
			config.Account = fmt.Sprintf("%s-%s", organizationName, accountName)
		} else if account != "" {
			config.Account = account
		}
	} else {
		if account != "" {
			return nil, diag.FromErr(fmt.Errorf("the account field requires the %q experiment to be enabled; add it to experimental_features_enabled in provider configuration", experimentalfeatures.ProviderConfigurationAccountFallback))
		}
		if accountEnvValue != "" {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("The %s environment variable is ignored.", snowflakeenvs.Account),
				Detail:   fmt.Sprintf("The %[1]s environment variable sets the `account` field, which requires the %[2]q experiment to be enabled, so its value is currently ignored. The experiment will be enabled by default in v3, and the variable will be used as a fallback for `organization_name` and `account_name` (which take precedence over it) from that version on. To avoid an unexpected account change in v3, unset %[1]s for the Terraform run, or enable the %[2]q experiment now to verify the resulting behavior.", snowflakeenvs.Account, experimentalfeatures.ProviderConfigurationAccountFallback),
			})
		}
		if accountName != "" && organizationName != "" {
			config.Account = strings.Join([]string{organizationName, accountName}, "-")
		}
	}

	m := make(map[string]any)
	if v, ok := s.GetOk("params"); ok {
		m = v.(map[string]any)
	}

	params := make(map[string]*string)
	for key, value := range m {
		strValue := value.(string)
		params[key] = &strValue
	}
	// disable telemetry is handled by setting session parameter as DisableTelemetry was removed in v2 of Go driver
	if _, ok := s.GetOk("disable_telemetry"); ok {
		params[sdk.ClientTelemetryEnableSessionParameter] = sdk.Pointer(provider.BooleanFalse)
	}
	config.Params = params

	if v, ok := s.GetOk("token_accessor"); ok {
		if len(v.([]any)) > 0 {
			tokenAccessor := v.([]any)[0].(map[string]any)
			tokenEndpoint := tokenAccessor["token_endpoint"].(string)
			refreshToken := tokenAccessor["refresh_token"].(string)
			clientID := tokenAccessor["client_id"].(string)
			clientSecret := tokenAccessor["client_secret"].(string)
			redirectURI := tokenAccessor["redirect_uri"].(string)
			minTLSValue, _ := tokenAccessor["min_tls_version"].(string)
			minTLS, err := toMinTLSVersion(minTLSValue)
			if err != nil {
				return nil, diag.FromErr(err)
			}
			accessToken, err := GetAccessTokenWithRefreshToken(tokenEndpoint, clientID, clientSecret, refreshToken, redirectURI, minTLS)
			if err != nil {
				return nil, diag.FromErr(fmt.Errorf("could not retrieve access token from refresh token, err = %w", err))
			}
			config.Token = accessToken
			if !experiments.IsEnabled(experimentalfeatures.AuthenticatorExplicitOnly) {
				config.Authenticator = gosnowflake.AuthTypeOAuth
			}
		}
	}

	privateKey := s.Get("private_key").(string)
	privateKeyPassphrase := s.Get("private_key_passphrase").(string)
	v, err := GetPrivateKey(privateKey, privateKeyPassphrase)
	if err != nil {
		return nil, diag.FromErr(fmt.Errorf("could not retrieve private key: %w", err))
	}
	if v != nil {
		config.PrivateKey = v
	}

	return config, diags
}
