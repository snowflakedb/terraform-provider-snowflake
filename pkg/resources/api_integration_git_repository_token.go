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
)

var apiIntegrationGitRepositoryTokenSchema = func() map[string]*schema.Schema {
	apiIntegrationGitRepositoryToken := map[string]*schema.Schema{
		"use_privatelink_endpoint": {
			Type:             schema.TypeString,
			Optional:         true,
			Default:          BooleanDefault,
			ValidateDiagFunc: validateBooleanString,
			DiffSuppressFunc: IgnoreChangeToCurrentSnowflakeValueInDescribe("use_privatelink_endpoint"),
			Description:      booleanStringFieldDescription("Specifies whether to use the private link endpoint for Git HTTPS."),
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
				Schema: schemas.DescribeApiIntegrationGitRepositoryTokenSchema,
			},
		},
	}
	return collections.MergeMaps(apiIntegrationCommonSchema, apiIntegrationAllowedAuthSecretsSchema, apiIntegrationGitRepositoryToken)
}()

func ApiIntegrationGitRepositoryToken() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		sdk.ParseAccountObjectIdentifier,
		func(client *sdk.Client) DropSafelyFunc[sdk.AccountObjectIdentifier] {
			return client.ApiIntegrations.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: TrackingCreateWrapper(resources.ApiIntegrationGitRepositoryToken, CreateApiIntegrationGitRepositoryToken),
		ReadContext:   TrackingReadWrapper(resources.ApiIntegrationGitRepositoryToken, ReadApiIntegrationGitRepositoryToken),
		UpdateContext: TrackingUpdateWrapper(resources.ApiIntegrationGitRepositoryToken, UpdateApiIntegrationGitRepositoryToken),
		DeleteContext: TrackingDeleteWrapper(resources.ApiIntegrationGitRepositoryToken, deleteFunc),
		Description:   "Resource used to manage API integration for git HTTPS API with token-based authentication. For more information, check [api integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-api-integration).",

		Schema: apiIntegrationGitRepositoryTokenSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.ApiIntegrationGitRepositoryToken, ImportApiIntegrationGitRepositoryToken),
		},
		Timeouts: defaultTimeouts,
		CustomizeDiff: customdiff.All(
			ComputedIfAnyAttributeChanged(apiIntegrationGitRepositoryTokenSchema, ShowOutputAttributeName, "enabled", "comment"),
			ComputedIfAnyAttributeChanged(apiIntegrationGitRepositoryTokenSchema, DescribeOutputAttributeName, "enabled", "api_allowed_prefixes", "api_blocked_prefixes", "comment", "all_allowed_authentication_secrets", "no_allowed_authentication_secrets", "allowed_authentication_secrets", "use_privatelink_endpoint", "tls_trusted_certificates"),
		),
	}
}

func ImportApiIntegrationGitRepositoryToken(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	importPermissiveMode := meta.(*provider.Context).Experiments.IsEnabled(experimentalfeatures.ImportPermissiveMode)
	return importApiIntegrationWithDetails(
		ctx, d, meta,
		func(ctx context.Context, client *sdk.Client, id sdk.AccountObjectIdentifier) (*sdk.ApiIntegrationGitHttpsApiDetails, error) {
			return client.ApiIntegrations.DescribeGitHttpsApiDetails(ctx, id)
		},
		func(details *sdk.ApiIntegrationGitHttpsApiDetails, id sdk.AccountObjectIdentifier) error {
			if _, err := sdk.ToApiIntegrationGitApiProviderType(details.ApiProvider); err != nil {
				return fmt.Errorf(
					"api integration %s has api_provider %q, not compatible with snowflake_api_integration_git_repository_token; use the appropriate resource type",
					id.FullyQualifiedName(),
					details.ApiProvider,
				)
			}
			return importBooleanStringAttribute(d, "use_privatelink_endpoint", importPermissiveMode, details.UsePrivatelinkEndpoint)
		},
	)
}

func CreateApiIntegrationGitRepositoryToken(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id, request, err := handleApiIntegrationCommonCreate(d)
	if err != nil {
		return diag.FromErr(err)
	}

	gitParams := sdk.NewGitHttpsApiTokenBasedParamsRequest()

	secretsReq, err := buildAllowedAuthSecretsRequestFromState(d)
	if err != nil {
		return diag.FromErr(err)
	}
	if secretsReq != nil {
		gitParams.WithAllowedAuthenticationSecrets(*secretsReq)
	}
	if err = errors.Join(
		booleanStringAttributeCreateBuilder(d, "use_privatelink_endpoint", gitParams.WithUsePrivatelinkEndpoint),
		listValueCreate(d, "tls_trusted_certificates", &gitParams.TlsTrustedCertificates, func(v any) (sdk.SchemaObjectIdentifier, error) { return sdk.ParseSchemaObjectIdentifier(v.(string)) }),
	); err != nil {
		return diag.FromErr(err)
	}

	if err = client.ApiIntegrations.Create(ctx, request.WithGitHttpsApiTokenBasedProviderParams(*gitParams)); err != nil {
		return diag.FromErr(fmt.Errorf("error creating git HTTPS API token-based API integration: %w", err))
	}

	d.SetId(helpers.EncodeResourceIdentifier(id))

	return ReadApiIntegrationGitRepositoryToken(ctx, d, meta)
}

func ReadApiIntegrationGitRepositoryToken(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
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
					Summary:  "Failed to query API integration git HTTPS API token-based. Marking the resource as removed.",
					Detail:   fmt.Sprintf("API integration git HTTPS API token-based id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	gitDetails, err := client.ApiIntegrations.DescribeGitHttpsApiDetails(ctx, id)
	if err != nil {
		return diag.FromErr(fmt.Errorf("could not describe API integration git HTTPS API token-based (%s): %w", d.Id(), err))
	}

	if err = handleExternalChangesToObjectInFlatDescribe(
		d,
		outputMapping{"use_privatelink_endpoint", "use_privatelink_endpoint", gitDetails.UsePrivatelinkEndpoint, booleanStringFromBool(gitDetails.UsePrivatelinkEndpoint), nil},
	); err != nil {
		return diag.FromErr(err)
	}
	errs := errors.Join(
		handleApiIntegrationCommonRead(d, id, s, gitDetails.AllowedPrefixes, gitDetails.BlockedPrefixes),
		// not reading use_privatelink_endpoint on purpose (handled as external change to describe output)
		d.Set("tls_trusted_certificates", collections.Map(gitDetails.TlsTrustedCertificates, sdk.SchemaObjectIdentifier.FullyQualifiedName)),
		d.Set(DescribeOutputAttributeName, []map[string]any{schemas.ApiIntegrationGitRepositoryTokenToSchema(gitDetails.AsToken())}),
	)
	return diag.FromErr(errs)
}

func UpdateApiIntegrationGitRepositoryToken(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseAccountObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	set := sdk.NewApiIntegrationSetRequest()
	unset := sdk.NewApiIntegrationUnsetRequest()
	gitSet := sdk.NewSetGitHttpsApiTokenBasedParamsRequest()
	gitUnset := sdk.NewUnsetGitHttpsApiTokenBasedParamsRequest()

	if err := handleApiIntegrationCommonUpdate(d, set, unset); err != nil {
		return diag.FromErr(err)
	}

	if d.HasChanges("all_allowed_authentication_secrets", "no_allowed_authentication_secrets", "allowed_authentication_secrets") {
		secretsReq, err := buildAllowedAuthSecretsRequestFromState(d)
		if err != nil {
			return diag.FromErr(err)
		}
		if secretsReq != nil {
			gitSet.WithAllowedAuthenticationSecrets(*secretsReq)
		} else {
			gitUnset.WithAllowedAuthenticationSecrets(true)
		}
	}

	if err := errors.Join(
		booleanStringAttributeUpdateBuilder(d, "use_privatelink_endpoint", gitSet.WithUsePrivatelinkEndpoint, gitUnset.WithUsePrivatelinkEndpoint),
		listValueUpdateBuilder(d, "tls_trusted_certificates", gitSet.WithTlsTrustedCertificates, gitUnset.WithTlsTrustedCertificates, func(v any) (sdk.SchemaObjectIdentifier, error) { return sdk.ParseSchemaObjectIdentifier(v.(string)) }),
	); err != nil {
		return diag.FromErr(err)
	}

	if !reflect.DeepEqual(*gitSet, *sdk.NewSetGitHttpsApiTokenBasedParamsRequest()) {
		set.WithGitHttpsApiTokenBasedParams(*gitSet)
	}
	if !reflect.DeepEqual(*set, *sdk.NewApiIntegrationSetRequest()) {
		req := sdk.NewAlterApiIntegrationRequest(id).WithSet(*set)
		if err = client.ApiIntegrations.Alter(ctx, req); err != nil {
			return diag.FromErr(fmt.Errorf("error updating git HTTPS API token-based API integration: %w", err))
		}
	}

	if !reflect.DeepEqual(*gitUnset, *sdk.NewUnsetGitHttpsApiTokenBasedParamsRequest()) {
		unset.WithGitHttpsApiTokenBasedParams(*gitUnset)
	}
	if !reflect.DeepEqual(*unset, *sdk.NewApiIntegrationUnsetRequest()) {
		req := sdk.NewAlterApiIntegrationRequest(id).WithUnset(*unset)
		if err = client.ApiIntegrations.Alter(ctx, req); err != nil {
			return diag.FromErr(fmt.Errorf("error updating git HTTPS API token-based API integration: %w", err))
		}
	}

	return ReadApiIntegrationGitRepositoryToken(ctx, d, meta)
}
