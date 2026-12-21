package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var apiIntegrationGitRepositoryOauth2Schema = func() map[string]*schema.Schema {
	apiIntegrationGitRepositoryOauth2 := map[string]*schema.Schema{
		"oauth_authorization_endpoint": {
			Type:         schema.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			Description:  "The OAuth 2.0 authorization endpoint for the Git repository.",
		},
		"oauth_token_endpoint": {
			Type:         schema.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			Description:  "The OAuth 2.0 token endpoint for the Git repository.",
		},
		"oauth_client_id": {
			Type:         schema.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			Description:  "The client ID for the OAuth 2.0 application.",
		},
		"oauth_client_secret": {
			Type:        schema.TypeString,
			Required:    true,
			Sensitive:   true,
			ForceNew:    true,
			Description: externalChangesNotDetectedFieldDescription("The client secret for the OAuth 2.0 application."),
		},
		"oauth_access_token_validity": {
			Type:         schema.TypeInt,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.IntAtLeast(1),
			Description:  "Specifies the validity period (in seconds) for the OAuth 2.0 access token.",
		},
		"oauth_refresh_token_validity": {
			Type:         schema.TypeInt,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.IntAtLeast(1),
			Description:  "Specifies the validity period (in seconds) for the OAuth 2.0 refresh token.",
		},
		"oauth_allowed_scopes": {
			Type:        schema.TypeList,
			Optional:    true,
			ForceNew:    true,
			Description: "Specifies a list of scopes to use when making a request from the OAuth by a role with USAGE on the integration.",
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		},
		"oauth_username": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			Description:  "Specifies the username to authenticate with the Git repository using OAuth 2.0.",
		},
		"use_privatelink_endpoint": {
			Type:             schema.TypeString,
			Optional:         true,
			Default:          BooleanDefault,
			ValidateDiagFunc: validateBooleanString,
			DiffSuppressFunc: IgnoreChangeToCurrentSnowflakeValueInDescribe("use_privatelink_endpoint"),
			Description:      booleanStringFieldDescription("Specifies whether to use the private link endpoint for Git HTTPS. Set this on the API integration, not inside the OAuth user authentication block."),
		},
		"tls_trusted_certificates": {
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Schema{
				Type:             schema.TypeString,
				ValidateDiagFunc: IsValidIdentifier[sdk.SchemaObjectIdentifier](),
			},
			DiffSuppressFunc: suppressIdentifierQuoting,
			Description:      "Specifies secrets containing certificates Snowflake trusts when connecting to a Git host over private link. Needed when the host uses a self-signed certificate or a private CA. Each entry must be a fully-qualified name of a Snowflake secret of type generic string.",
		},
		DescribeOutputAttributeName: {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Outputs the result of `DESCRIBE API INTEGRATION` for the given integration.",
			Elem: &schema.Resource{
				Schema: schemas.DescribeApiIntegrationGitRepositoryOauth2Schema,
			},
		},
	}
	return collections.MergeMaps(apiIntegrationCommonSchema, apiIntegrationGitRepositoryOauth2)
}()

func ApiIntegrationGitRepositoryOauth2() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		sdk.ParseAccountObjectIdentifier,
		func(client *sdk.Client) DropSafelyFunc[sdk.AccountObjectIdentifier] {
			return client.ApiIntegrations.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: TrackingCreateWrapper(resources.ApiIntegrationGitRepositoryOauth2, CreateApiIntegrationGitRepositoryOauth2),
		ReadContext:   TrackingReadWrapper(resources.ApiIntegrationGitRepositoryOauth2, ReadApiIntegrationGitRepositoryOauth2),
		UpdateContext: TrackingUpdateWrapper(resources.ApiIntegrationGitRepositoryOauth2, UpdateApiIntegrationGitRepositoryOauth2),
		DeleteContext: TrackingDeleteWrapper(resources.ApiIntegrationGitRepositoryOauth2, deleteFunc),
		Description:   "Resource used to manage API integration Git Repository OAuth2 objects. For more information, check [api integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-api-integration).",

		Schema: apiIntegrationGitRepositoryOauth2Schema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.ApiIntegrationGitRepositoryOauth2, ImportApiIntegrationGitRepositoryOauth2),
		},
		Timeouts: defaultTimeouts,
		CustomizeDiff: customdiff.All(
			ComputedIfAnyAttributeChanged(apiIntegrationGitRepositoryOauth2Schema, ShowOutputAttributeName, "enabled", "comment"),
			ComputedIfAnyAttributeChanged(apiIntegrationGitRepositoryOauth2Schema, DescribeOutputAttributeName, "enabled", "api_allowed_prefixes", "api_blocked_prefixes", "comment", "use_privatelink_endpoint", "tls_trusted_certificates"),
		),
	}
}

func ImportApiIntegrationGitRepositoryOauth2(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	setDefaults := meta.(*provider.Context).Experiments.IsEnabled(experimentalfeatures.ImportBooleanDefault)
	return importApiIntegrationWithDetails(
		ctx, d, meta,
		func(ctx context.Context, client *sdk.Client, id sdk.AccountObjectIdentifier) (*sdk.ApiIntegrationGitHttpsApiDetails, error) {
			return client.ApiIntegrations.DescribeGitHttpsApiDetails(ctx, id)
		},
		func(details *sdk.ApiIntegrationGitHttpsApiDetails, id sdk.AccountObjectIdentifier) error {
			if details.UserAuthType != string(sdk.ApiIntegrationUserAuthTypeOauth2) {
				return fmt.Errorf(
					"api integration %s has user auth type %s, not compatible with snowflake_api_integration_git_repository_oauth2 (expected %s); use the appropriate resource type",
					id.FullyQualifiedName(),
					details.UserAuthType,
					sdk.ApiIntegrationUserAuthTypeOauth2,
				)
			}
			usePrivatelinkEndpoint := booleanStringFromBool(details.UsePrivatelinkEndpoint)
			if setDefaults {
				usePrivatelinkEndpoint = BooleanDefault
			}
			return d.Set("use_privatelink_endpoint", usePrivatelinkEndpoint)
		},
	)
}

func CreateApiIntegrationGitRepositoryOauth2(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id, request, err := handleApiIntegrationCommonCreate(d)
	if err != nil {
		return diag.FromErr(err)
	}

	authReq := sdk.NewOAuth2GitUserAuthenticationRequest(
		d.Get("oauth_authorization_endpoint").(string),
		d.Get("oauth_token_endpoint").(string),
		d.Get("oauth_client_id").(string),
		d.Get("oauth_client_secret").(string),
	)

	if scopesRaw, ok := d.GetOk("oauth_allowed_scopes"); ok {
		authReq.WithOauthAllowedScopes(expandStringList(scopesRaw.([]any)))
	}
	if err = errors.Join(
		intAttributeCreate(d, "oauth_access_token_validity", &authReq.OauthAccessTokenValidity),
		intAttributeCreate(d, "oauth_refresh_token_validity", &authReq.OauthRefreshTokenValidity),
		stringAttributeCreate(d, "oauth_username", &authReq.OauthUsername),
	); err != nil {
		return diag.FromErr(err)
	}

	oauthParams := sdk.NewGitHttpsApiOAuth2ParamsRequest(*authReq)
	if err = errors.Join(
		booleanStringAttributeCreateBuilder(d, "use_privatelink_endpoint", oauthParams.WithUsePrivatelinkEndpoint),
		listValueCreate(d, "tls_trusted_certificates", &oauthParams.TlsTrustedCertificates, func(v any) (sdk.SchemaObjectIdentifier, error) { return sdk.ParseSchemaObjectIdentifier(v.(string)) }),
	); err != nil {
		return diag.FromErr(err)
	}

	if err = client.ApiIntegrations.Create(ctx, request.WithGitHttpsApiOAuth2ProviderParams(*oauthParams)); err != nil {
		return diag.FromErr(fmt.Errorf("error creating Git Repository OAuth2 API integration: %w", err))
	}

	d.SetId(helpers.EncodeResourceIdentifier(id))

	return ReadApiIntegrationGitRepositoryOauth2(ctx, d, meta)
}

func ReadApiIntegrationGitRepositoryOauth2(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseAccountObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	s, err := client.ApiIntegrations.ShowByIDSafely(ctx, id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query API integration Git Repository OAuth2. Marking the resource as removed.",
					Detail:   fmt.Sprintf("API integration Git Repository OAuth2 id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	gitDetails, err := client.ApiIntegrations.DescribeGitHttpsApiDetails(ctx, id)
	if err != nil {
		return diag.FromErr(fmt.Errorf("could not describe API integration Git Repository OAuth2 (%s): %w", d.Id(), err))
	}

	normalizedCerts, err := collections.MapErr(gitDetails.TlsTrustedCertificates, func(v string) (string, error) {
		id, err := sdk.ParseSchemaObjectIdentifier(v)
		if err != nil {
			return "", err
		}
		return id.FullyQualifiedName(), nil
	})
	if err != nil {
		return diag.FromErr(fmt.Errorf("could not normalize tls_trusted_certificates: %w", err))
	}
	if err = handleExternalChangesToObjectInFlatDescribe(
		d,
		outputMapping{"use_privatelink_endpoint", "use_privatelink_endpoint", gitDetails.UsePrivatelinkEndpoint, booleanStringFromBool(gitDetails.UsePrivatelinkEndpoint), nil},
	); err != nil {
		return diag.FromErr(err)
	}
	errs := errors.Join(
		handleApiIntegrationCommonRead(d, id, s, gitDetails.AllowedPrefixes, gitDetails.BlockedPrefixes),
		d.Set("oauth_authorization_endpoint", gitDetails.OauthAuthorizationEndpoint),
		d.Set("oauth_token_endpoint", gitDetails.OauthTokenEndpoint),
		d.Set("oauth_client_id", gitDetails.OauthClientId),
		// oauth_client_secret intentionally omitted — Snowflake does not return it
		d.Set("oauth_access_token_validity", gitDetails.OauthAccessTokenValidity),
		d.Set("oauth_refresh_token_validity", gitDetails.OauthRefreshTokenValidity),
		d.Set("oauth_allowed_scopes", gitDetails.OauthAllowedScopes),
		d.Set("oauth_username", gitDetails.OauthUsername),
		// not reading use_privatelink_endpoint on purpose (handled as external change to describe output)
		d.Set("tls_trusted_certificates", normalizedCerts),
		d.Set(DescribeOutputAttributeName, []map[string]any{schemas.ApiIntegrationGitRepositoryOauth2ToSchema(gitDetails.AsOauth2())}),
	)
	return diag.FromErr(errs)
}

func UpdateApiIntegrationGitRepositoryOauth2(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseAccountObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	set := sdk.NewApiIntegrationSetRequest()
	unset := sdk.NewApiIntegrationUnsetRequest()
	oauthSet := sdk.NewSetGitHttpsApiOAuth2ParamsRequest()
	oauthUnset := sdk.NewUnsetGitHttpsApiOAuth2ParamsRequest()

	if err := handleApiIntegrationCommonUpdate(d, set, unset); err != nil {
		return diag.FromErr(err)
	}

	if err := errors.Join(
		booleanStringAttributeUpdateBuilder(d, "use_privatelink_endpoint", oauthSet.WithUsePrivatelinkEndpoint, oauthUnset.WithUsePrivatelinkEndpoint),
		listValueUpdateBuilder(d, "tls_trusted_certificates", oauthSet.WithTlsTrustedCertificates, oauthUnset.WithTlsTrustedCertificates, func(v any) (sdk.SchemaObjectIdentifier, error) { return sdk.ParseSchemaObjectIdentifier(v.(string)) }),
	); err != nil {
		return diag.FromErr(err)
	}

	if !reflect.DeepEqual(*oauthSet, *sdk.NewSetGitHttpsApiOAuth2ParamsRequest()) {
		set.WithGitHttpsApiOAuth2Params(*oauthSet)
	}
	if !reflect.DeepEqual(*set, *sdk.NewApiIntegrationSetRequest()) {
		req := sdk.NewAlterApiIntegrationRequest(id).WithSet(*set)
		if err = client.ApiIntegrations.Alter(ctx, req); err != nil {
			return diag.FromErr(fmt.Errorf("error updating Git Repository OAuth2 API integration: %w", err))
		}
	}

	if !reflect.DeepEqual(*oauthUnset, *sdk.NewUnsetGitHttpsApiOAuth2ParamsRequest()) {
		unset.WithGitHttpsApiOAuth2Params(*oauthUnset)
	}
	if !reflect.DeepEqual(*unset, *sdk.NewApiIntegrationUnsetRequest()) {
		req := sdk.NewAlterApiIntegrationRequest(id).WithUnset(*unset)
		if err = client.ApiIntegrations.Alter(ctx, req); err != nil {
			return diag.FromErr(fmt.Errorf("error updating Git Repository OAuth2 API integration: %w", err))
		}
	}

	return ReadApiIntegrationGitRepositoryOauth2(ctx, d, meta)
}
