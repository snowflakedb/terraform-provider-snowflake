//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_CatalogIntegrations(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	const (
		glueAwsRoleArn              = "arn:aws:iam::123456789012:role/sqsAccess"
		glueCatalogId               = "123456789012"
		glueRegion                  = "us-east-2"
		catalogName                 = "TEST_CATALOG"
		catalogNamespace            = "TEST_NAMESPACE"
		oAuthAllowedScope           = "PRINCIPAL_ROLE:PRINCIPAL"
		additionalOAuthAllowedScope = "PRINCIPAL_ROLE:SECONDARY"
		sigV4CatalogUri             = "https://api.tabular.io/ws"
		sigV4IamRole                = "arn:aws:iam::123456789012:role/sigv4-role"
		sigV4SigningRegion          = "us-west-2"
		sigV4ExternalId             = "external-id"
	)

	loadOpenCatalogConfig := func(t *testing.T) (catalogUri, privateCatalogUri, oAuthClientId, oAuthClientSecret string) {
		t.Helper()
		accountLocator := testenvs.GetOrSkipTest(t, testenvs.OpenCatalogAccountLocator)
		oAuthClientId = testenvs.GetOrSkipTest(t, testenvs.OpenCatalogPrimaryOAuthClientId)
		oAuthClientSecret = testenvs.GetOrSkipTest(t, testenvs.OpenCatalogPrimaryOAuthClientSecret)
		catalogUri = fmt.Sprintf("https://%s.snowflakecomputing.com/polaris/api/catalog", accountLocator)
		privateCatalogUri = fmt.Sprintf("https://%s.privatelink.snowflakecomputing.com/polaris/api/catalog", accountLocator)
		return
	}

	assertCatalogIntegration := func(t *testing.T, s *sdk.CatalogIntegration, name sdk.AccountObjectIdentifier, comment string) {
		t.Helper()
		assertThatObject(t, objectassert.CatalogIntegrationFromObject(t, s).
			HasName(name.Name()).
			HasEnabled(false).
			HasType("CATALOG").
			HasCategory("CATALOG").
			HasComment(comment))
	}

	showCreatedCatalogIntegration := func(t *testing.T, id sdk.AccountObjectIdentifier) *sdk.CatalogIntegration {
		t.Helper()
		t.Cleanup(testClientHelper().CatalogIntegration.DropFunc(t, id))

		integration, err := client.CatalogIntegrations.ShowByID(ctx, id)
		require.NoError(t, err)

		return integration
	}

	createAwsGlueWithRequest := func(t *testing.T, request *sdk.CreateAwsGlueCatalogIntegrationRequest) *sdk.CatalogIntegration {
		t.Helper()
		require.NoError(t, client.CatalogIntegrations.CreateAwsGlue(ctx, request))
		return showCreatedCatalogIntegration(t, request.GetName())
	}

	createObjectStorageWithRequest := func(t *testing.T, request *sdk.CreateObjectStorageCatalogIntegrationRequest) *sdk.CatalogIntegration {
		t.Helper()
		require.NoError(t, client.CatalogIntegrations.CreateObjectStorage(ctx, request))
		return showCreatedCatalogIntegration(t, request.GetName())
	}

	createOpenCatalogWithRequest := func(t *testing.T, request *sdk.CreateOpenCatalogCatalogIntegrationRequest) *sdk.CatalogIntegration {
		t.Helper()
		require.NoError(t, client.CatalogIntegrations.CreateOpenCatalog(ctx, request))
		return showCreatedCatalogIntegration(t, request.GetName())
	}

	createIcebergRestWithRequest := func(t *testing.T, request *sdk.CreateIcebergRestCatalogIntegrationRequest) *sdk.CatalogIntegration {
		t.Helper()
		require.NoError(t, client.CatalogIntegrations.CreateIcebergRest(ctx, request))
		return showCreatedCatalogIntegration(t, request.GetName())
	}

	createCatalogIntegrationAwsGlueRequest := func(t *testing.T) *sdk.CreateAwsGlueCatalogIntegrationRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return sdk.NewCreateAwsGlueCatalogIntegrationRequest(id, glueAwsRoleArn, glueCatalogId, false).
			WithGlueRegion(glueRegion)
	}

	createCatalogIntegrationObjectStorageRequest := func(t *testing.T) *sdk.CreateObjectStorageCatalogIntegrationRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return sdk.NewCreateObjectStorageCatalogIntegrationRequest(id, sdk.CatalogIntegrationTableFormatDelta, false)
	}

	createCatalogIntegrationOpenCatalogRequest := func(t *testing.T, catalogUri, oAuthClientId, oAuthClientSecret string) *sdk.CreateOpenCatalogCatalogIntegrationRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return sdk.NewCreateOpenCatalogCatalogIntegrationRequest(
			id,
			sdk.CatalogIntegrationOpenCatalogRestConfigRequest{
				CatalogUri:  catalogUri,
				CatalogName: catalogName,
			},
			sdk.CatalogIntegrationOpenCatalogRestAuthenticationRequest{
				OauthClientId:      oAuthClientId,
				OauthClientSecret:  oAuthClientSecret,
				OauthAllowedScopes: []sdk.StringListItemWrapper{{Value: oAuthAllowedScope}},
			},
			false,
		)
	}

	createCatalogIntegrationIcebergRestRequest := func(t *testing.T, catalogUri, oAuthClientId, oAuthClientSecret string) *sdk.CreateIcebergRestCatalogIntegrationRequest {
		t.Helper()
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()

		return sdk.NewCreateIcebergRestCatalogIntegrationRequest(
			id,
			sdk.CatalogIntegrationIcebergRestRestConfigRequest{
				CatalogUri:  catalogUri,
				CatalogName: new(catalogName),
			},
			false,
		).WithOAuthRestAuthentication(sdk.CatalogIntegrationIcebergRestOauthRestAuthenticationRequest{
			OauthClientId:      oAuthClientId,
			OauthClientSecret:  oAuthClientSecret,
			OauthAllowedScopes: []sdk.StringListItemWrapper{{Value: oAuthAllowedScope}},
		})
	}

	createAwsGlueCatalogIntegration := func(t *testing.T) *sdk.CatalogIntegration {
		t.Helper()
		return createAwsGlueWithRequest(t, createCatalogIntegrationAwsGlueRequest(t))
	}

	createObjectStorageCatalogIntegration := func(t *testing.T) *sdk.CatalogIntegration {
		t.Helper()
		return createObjectStorageWithRequest(t, createCatalogIntegrationObjectStorageRequest(t))
	}

	createOpenCatalogCatalogIntegration := func(t *testing.T) *sdk.CatalogIntegration {
		t.Helper()
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		return createOpenCatalogWithRequest(t, createCatalogIntegrationOpenCatalogRequest(t, catalogUri, oAuthClientId, oAuthClientSecret))
	}

	createIcebergRestCatalogIntegration := func(t *testing.T) *sdk.CatalogIntegration {
		t.Helper()
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		return createIcebergRestWithRequest(t, createCatalogIntegrationIcebergRestRequest(t, catalogUri, oAuthClientId, oAuthClientSecret))
	}

	t.Run("create catalog integration: AWS Glue basic", func(t *testing.T) {
		request := createCatalogIntegrationAwsGlueRequest(t)

		integration := createAwsGlueWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "")
		assertThatObject(t, objectassert.CatalogIntegrationAwsGlueDetails(t, integration.ID()).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeGlue).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasGlueAwsRoleArn(glueAwsRoleArn).
			HasGlueCatalogId(glueCatalogId).
			HasGlueRegion(glueRegion).
			HasCatalogNamespace("").
			HasGlueAwsIamUserArnNotEmpty().
			HasGlueAwsExternalIdNotEmpty())
	})

	t.Run("create catalog integration: object storage basic", func(t *testing.T) {
		request := createCatalogIntegrationObjectStorageRequest(t)

		integration := createObjectStorageWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "")
		assertThatObject(t, objectassert.CatalogIntegrationObjectStorageDetails(t, integration.ID()).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeObjectStore).
			HasTableFormat(sdk.CatalogIntegrationTableFormatDelta).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment(""))
	})

	t.Run("create catalog integration: Open Catalog basic", func(t *testing.T) {
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		request := createCatalogIntegrationOpenCatalogRequest(t, catalogUri, oAuthClientId, oAuthClientSecret)

		integration := createOpenCatalogWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "")

		openCatalogDetails, err := client.CatalogIntegrations.DescribeOpenCatalogDetails(ctx, integration.ID())
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationOpenCatalogDetailsFromObject(t, openCatalogDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypePolaris).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasCatalogNamespace("").
			HasRestConfigWith(objectassert.NewCatalogIntegrationOpenCatalogRestConfigDetailsAssert().
				HasCatalogUri(catalogUri).
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypePublic).
				HasCatalogName(catalogName).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeExternalVolumeCredentials)).
			HasRestAuthenticationWith(objectassert.NewCatalogIntegrationOpenCatalogRestAuthenticationDetailsAssert().
				HasOauthTokenUri(catalogUri+"/v1/oauth/tokens").
				HasOauthClientId(oAuthClientId).
				HasOauthAllowedScopes(oAuthAllowedScope)))
	})

	t.Run("create catalog integration: Iceberg REST basic", func(t *testing.T) {
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		request := createCatalogIntegrationIcebergRestRequest(t, catalogUri, oAuthClientId, oAuthClientSecret)

		integration := createIcebergRestWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "")

		icebergRestDetails, err := client.CatalogIntegrations.DescribeIcebergRestDetails(ctx, integration.ID())
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetailsFromObject(t, icebergRestDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeIcebergRest).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasCatalogNamespace("").
			HasOauthRestAuthenticationWith(objectassert.NewCatalogIntegrationIcebergRestOauthRestAuthenticationDetailsAssert().
				HasOauthTokenUri(catalogUri+"/v1/oauth/tokens").
				HasOauthClientId(oAuthClientId).
				HasOauthAllowedScopes(oAuthAllowedScope)).
			HasNoSigv4RestAuthentication().
			HasApiAwsIamUserArn("").
			HasRestConfigWith(objectassert.NewCatalogIntegrationIcebergRestRestConfigDetailsAssert().
				HasCatalogUri(catalogUri).
				HasPrefix("").
				HasCatalogName(catalogName).
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypePublic).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeExternalVolumeCredentials)))
	})

	t.Run("create catalog integration: Iceberg REST SigV4 basic", func(t *testing.T) {
		t.Skip("SNOW-3888393: no real Iceberg REST catalog with SigV4 auth available; fake credentials fail when CREATE validates the catalog")
		request := sdk.NewCreateIcebergRestCatalogIntegrationRequest(
			testClientHelper().Ids.RandomAccountObjectIdentifier(),
			sdk.CatalogIntegrationIcebergRestRestConfigRequest{
				CatalogUri:     sigV4CatalogUri,
				CatalogApiType: new(sdk.CatalogIntegrationCatalogApiTypeAwsApiGateway),
			},
			false,
		).WithSigV4RestAuthentication(*sdk.NewCatalogIntegrationIcebergRestSigv4RestAuthenticationRequest(sigV4IamRole))

		integration := createIcebergRestWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "")

		icebergRestDetails, err := client.CatalogIntegrations.DescribeIcebergRestDetails(ctx, integration.ID())
		require.NoError(t, err)

		// Snowflake fills the signing region and the external ID when they are not specified.
		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetailsFromObject(t, icebergRestDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeIcebergRest).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasCatalogNamespace("").
			HasNoOauthRestAuthentication().
			HasSigv4RestAuthenticationWith(objectassert.NewCatalogIntegrationIcebergRestSigv4RestAuthenticationDetailsAssert().
				HasSigv4IamRole(sigV4IamRole).
				HasSigv4SigningRegionNotEmpty().
				HasSigv4ExternalIdNotEmpty()).
			HasApiAwsIamUserArnNotEmpty().
			HasRestConfigWith(objectassert.NewCatalogIntegrationIcebergRestRestConfigDetailsAssert().
				HasCatalogUri(sigV4CatalogUri).
				HasPrefix("").
				HasCatalogName("").
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypeAwsApiGateway).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeExternalVolumeCredentials)))
	})

	t.Run("create catalog integration: Iceberg REST SigV4 all options", func(t *testing.T) {
		t.Skip("SNOW-3888393: no real Iceberg REST catalog with SigV4 auth available; fake credentials fail when CREATE validates the catalog")
		request := sdk.NewCreateIcebergRestCatalogIntegrationRequest(
			testClientHelper().Ids.RandomAccountObjectIdentifier(),
			sdk.CatalogIntegrationIcebergRestRestConfigRequest{
				CatalogUri:     sigV4CatalogUri,
				CatalogApiType: new(sdk.CatalogIntegrationCatalogApiTypeAwsApiGateway),
			},
			false,
		).WithSigV4RestAuthentication(*sdk.NewCatalogIntegrationIcebergRestSigv4RestAuthenticationRequest(sigV4IamRole).
			WithSigv4SigningRegion(sigV4SigningRegion).
			WithSigv4ExternalId(sigV4ExternalId))

		integration := createIcebergRestWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "")

		icebergRestDetails, err := client.CatalogIntegrations.DescribeIcebergRestDetails(ctx, integration.ID())
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetailsFromObject(t, icebergRestDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeIcebergRest).
			HasNoOauthRestAuthentication().
			HasSigv4RestAuthenticationWith(objectassert.NewCatalogIntegrationIcebergRestSigv4RestAuthenticationDetailsAssert().
				HasSigv4IamRole(sigV4IamRole).
				HasSigv4SigningRegion(sigV4SigningRegion).
				HasSigv4ExternalId(sigV4ExternalId)).
			HasApiAwsIamUserArnNotEmpty())

		assertThatObject(t, objectassert.CatalogIntegrationDetails(t, integration.ID()).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeIcebergRest).
			HasNoOauthRestAuthentication().
			HasNoBearerRestAuthentication().
			HasSigv4RestAuthentication(sdk.CatalogIntegrationSigv4RestAuthenticationDetails{
				Sigv4IamRole:       sigV4IamRole,
				Sigv4SigningRegion: sigV4SigningRegion,
				Sigv4ExternalId:    sigV4ExternalId,
			}).
			HasApiAwsIamUserArnNotEmpty())
	})

	t.Run("create catalog integration: AWS Glue all options", func(t *testing.T) {
		request := createCatalogIntegrationAwsGlueRequest(t).
			WithIfNotExists(true).
			WithGlueRegion(glueRegion).
			WithCatalogNamespace(catalogNamespace).
			WithRefreshIntervalSeconds(120).
			WithComment("test comment")

		integration := createAwsGlueWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "test comment")
		assertThatObject(t, objectassert.CatalogIntegrationAwsGlueDetails(t, integration.ID()).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeGlue).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("test comment").
			HasGlueAwsRoleArn(glueAwsRoleArn).
			HasGlueCatalogId(glueCatalogId).
			HasGlueRegion(glueRegion).
			HasCatalogNamespace(catalogNamespace).
			HasGlueAwsIamUserArnNotEmpty().
			HasGlueAwsExternalIdNotEmpty())
	})

	t.Run("create catalog integration: object storage all options", func(t *testing.T) {
		request := createCatalogIntegrationObjectStorageRequest(t).
			WithIfNotExists(true).
			WithRefreshIntervalSeconds(120).
			WithComment("test comment")

		integration := createObjectStorageWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "test comment")
		assertThatObject(t, objectassert.CatalogIntegrationObjectStorageDetails(t, integration.ID()).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeObjectStore).
			HasTableFormat(sdk.CatalogIntegrationTableFormatDelta).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("test comment"))
	})

	t.Run("create catalog integration: Open Catalog all options", func(t *testing.T) {
		_, privateCatalogUri, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		privateOAuthTokenUri := privateCatalogUri + "/v1/oauth/tokens"
		request := createCatalogIntegrationOpenCatalogRequest(t, privateCatalogUri, oAuthClientId, oAuthClientSecret)
		request.RestConfig = sdk.CatalogIntegrationOpenCatalogRestConfigRequest{
			CatalogUri:           privateCatalogUri,
			CatalogApiType:       sdk.Pointer(sdk.CatalogIntegrationCatalogApiTypePrivate),
			CatalogName:          catalogName,
			AccessDelegationMode: sdk.Pointer(sdk.CatalogIntegrationAccessDelegationModeVendedCredentials),
		}
		request.RestAuthentication = sdk.CatalogIntegrationOpenCatalogRestAuthenticationRequest{
			OauthTokenUri:      sdk.String(privateOAuthTokenUri),
			OauthClientId:      oAuthClientId,
			OauthClientSecret:  oAuthClientSecret,
			OauthAllowedScopes: []sdk.StringListItemWrapper{{Value: oAuthAllowedScope}, {Value: additionalOAuthAllowedScope}},
		}
		request.
			WithIfNotExists(true).
			WithCatalogNamespace(catalogNamespace).
			WithRefreshIntervalSeconds(120).
			WithComment("test comment")

		integration := createOpenCatalogWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "test comment")

		openCatalogDetails, err := client.CatalogIntegrations.DescribeOpenCatalogDetails(ctx, integration.ID())
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationOpenCatalogDetailsFromObject(t, openCatalogDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypePolaris).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("test comment").
			HasCatalogNamespace(catalogNamespace).
			HasRestConfigWith(objectassert.NewCatalogIntegrationOpenCatalogRestConfigDetailsAssert().
				HasCatalogUri(privateCatalogUri).
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypePrivate).
				HasCatalogName(catalogName).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeVendedCredentials)).
			HasRestAuthenticationWith(objectassert.NewCatalogIntegrationOpenCatalogRestAuthenticationDetailsAssert().
				HasOauthTokenUri(privateOAuthTokenUri).
				HasOauthClientId(oAuthClientId).
				HasOauthAllowedScopes(oAuthAllowedScope, additionalOAuthAllowedScope)))
	})

	t.Run("create catalog integration: Iceberg REST all options", func(t *testing.T) {
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		oAuthTokenUri := catalogUri + "/v1/oauth/tokens"
		const prefix = "prefix"
		request := createCatalogIntegrationIcebergRestRequest(t, catalogUri, oAuthClientId, oAuthClientSecret)
		request.RestConfig = sdk.CatalogIntegrationIcebergRestRestConfigRequest{
			CatalogUri:           catalogUri,
			Prefix:               sdk.String(prefix),
			CatalogName:          sdk.String(catalogName),
			CatalogApiType:       sdk.Pointer(sdk.CatalogIntegrationCatalogApiTypePublic),
			AccessDelegationMode: sdk.Pointer(sdk.CatalogIntegrationAccessDelegationModeVendedCredentials),
		}
		request.
			WithIfNotExists(true).
			WithCatalogNamespace(catalogNamespace).
			WithOAuthRestAuthentication(sdk.CatalogIntegrationIcebergRestOauthRestAuthenticationRequest{
				OauthTokenUri:      new(oAuthTokenUri),
				OauthClientId:      oAuthClientId,
				OauthClientSecret:  oAuthClientSecret,
				OauthAllowedScopes: []sdk.StringListItemWrapper{{Value: oAuthAllowedScope}, {Value: additionalOAuthAllowedScope}},
			}).
			WithRefreshIntervalSeconds(120).
			WithComment("test comment")

		integration := createIcebergRestWithRequest(t, request)

		assertCatalogIntegration(t, integration, request.GetName(), "test comment")

		icebergRestDetails, err := client.CatalogIntegrations.DescribeIcebergRestDetails(ctx, integration.ID())
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetailsFromObject(t, icebergRestDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeIcebergRest).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("test comment").
			HasCatalogNamespace(catalogNamespace).
			HasOauthRestAuthenticationWith(objectassert.NewCatalogIntegrationIcebergRestOauthRestAuthenticationDetailsAssert().
				HasOauthTokenUri(oAuthTokenUri).
				HasOauthClientId(oAuthClientId).
				HasOauthAllowedScopes(oAuthAllowedScope, additionalOAuthAllowedScope)).
			HasNoSigv4RestAuthentication().
			HasApiAwsIamUserArn("").
			HasRestConfigWith(objectassert.NewCatalogIntegrationIcebergRestRestConfigDetailsAssert().
				HasCatalogUri(catalogUri).
				HasPrefix(prefix).
				HasCatalogName(catalogName).
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypePublic).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeVendedCredentials)))
	})

	t.Run("alter catalog integration: shared options", func(t *testing.T) {
		id := createObjectStorageCatalogIntegration(t).ID()

		err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(id).WithSet(*sdk.NewCatalogIntegrationSetRequest().
			WithComment(sdk.StringAllowEmpty{Value: "new comment"}).
			WithEnabled(false).
			WithRefreshIntervalSeconds(120)))
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationObjectStorageDetails(t, id).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("new comment"))
	})

	t.Run("alter catalog integration: bearer token", func(t *testing.T) {
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		newOAuthClientId := testenvs.GetOrSkipTest(t, testenvs.OpenCatalogSecondaryOAuthClientId)
		newOAuthClientSecret := testenvs.GetOrSkipTest(t, testenvs.OpenCatalogSecondaryOAuthClientSecret)
		bearerToken := testClientHelper().CatalogIntegration.RetrieveOpenCatalogBearerToken(t, catalogUri, oAuthClientId, oAuthClientSecret, oAuthAllowedScope)
		newBearerToken := testClientHelper().CatalogIntegration.RetrieveOpenCatalogBearerToken(t, catalogUri, newOAuthClientId, newOAuthClientSecret, additionalOAuthAllowedScope)

		integrationAwsGlue := createAwsGlueCatalogIntegration(t)
		integrationObjectStorage := createObjectStorageCatalogIntegration(t)
		integrationOpenCatalog := createOpenCatalogCatalogIntegration(t)
		integrationIcebergRest := createIcebergRestWithRequest(t, sdk.NewCreateIcebergRestCatalogIntegrationRequest(
			testClientHelper().Ids.RandomAccountObjectIdentifier(),
			sdk.CatalogIntegrationIcebergRestRestConfigRequest{
				CatalogUri:  catalogUri,
				CatalogName: new(catalogName),
			},
			false,
		).WithBearerRestAuthentication(sdk.CatalogIntegrationIcebergRestBearerRestAuthenticationRequest{BearerToken: bearerToken}))

		request := *sdk.NewCatalogIntegrationSetRequest().
			WithSetBearerRestAuthentication(*sdk.NewCatalogIntegrationSetBearerRestAuthenticationRequest(newBearerToken))

		err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(integrationIcebergRest.ID()).WithSet(request))
		require.NoError(t, err)

		// Token is not returned by DESCRIBE, so only the authentication type is checked
		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetails(t, integrationIcebergRest.ID()).
			HasNoOauthRestAuthentication().
			HasNoSigv4RestAuthentication().
			HasApiAwsIamUserArn(""))

		// Token is not returned by DESCRIBE, nothing to check
		err = client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(integrationAwsGlue.ID()).WithSet(request))
		require.NoError(t, err)

		invalid := []*sdk.CatalogIntegration{
			integrationObjectStorage, integrationOpenCatalog,
		}
		for _, integration := range invalid {
			id := integration.ID()
			err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(id).WithSet(request))
			assert.ErrorContains(t, err, "Invalid option")
		}
	})

	t.Run("alter catalog integration: OAuth client secret", func(t *testing.T) {
		newOAuthClientSecret := testenvs.GetOrSkipTest(t, testenvs.OpenCatalogSecondaryOAuthClientSecret)

		integrationAwsGlue := createAwsGlueCatalogIntegration(t)
		integrationObjectStorage := createObjectStorageCatalogIntegration(t)
		integrationOpenCatalog := createOpenCatalogCatalogIntegration(t)
		integrationIcebergRest := createIcebergRestCatalogIntegration(t)

		request := *sdk.NewCatalogIntegrationSetRequest().
			WithSetOAuthRestAuthentication(*sdk.NewCatalogIntegrationSetOauthRestAuthenticationRequest(newOAuthClientSecret))

		valid := []*sdk.CatalogIntegration{
			integrationAwsGlue, integrationOpenCatalog, integrationIcebergRest,
		}
		for _, integration := range valid {
			id := integration.ID()
			err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(id).WithSet(request))
			require.NoError(t, err)

			// Client secret is not returned by DESCRIBE, nothing to check
		}

		err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(integrationObjectStorage.ID()).WithSet(request))
		assert.ErrorContains(t, err, "Invalid option")
	})

	t.Run("alter catalog integration: OAuth client secret with shared options", func(t *testing.T) {
		newOAuthClientSecret := testenvs.GetOrSkipTest(t, testenvs.OpenCatalogSecondaryOAuthClientSecret)

		integrationOpenCatalog := createOpenCatalogCatalogIntegration(t)
		integrationIcebergRest := createIcebergRestCatalogIntegration(t)

		request := *sdk.NewCatalogIntegrationSetRequest().
			WithSetOAuthRestAuthentication(*sdk.NewCatalogIntegrationSetOauthRestAuthenticationRequest(newOAuthClientSecret)).
			WithEnabled(false).
			WithRefreshIntervalSeconds(120).
			WithComment(sdk.StringAllowEmpty{Value: "new comment"})

		err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(integrationOpenCatalog.ID()).WithSet(request))
		require.NoError(t, err)

		// Client secret is not returned by DESCRIBE, so only the shared options are checked
		assertThatObject(t, objectassert.CatalogIntegrationOpenCatalogDetails(t, integrationOpenCatalog.ID()).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("new comment"))

		err = client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(integrationIcebergRest.ID()).WithSet(request))
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetails(t, integrationIcebergRest.ID()).
			HasEnabled(false).
			HasRefreshIntervalSeconds(120).
			HasComment("new comment"))
	})

	t.Run("alter catalog integration: non-existing", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(id).
			WithSet(*sdk.NewCatalogIntegrationSetRequest().WithEnabled(true)))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("alter catalog integration: non-existing with if exists option", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		err := client.CatalogIntegrations.Alter(ctx, sdk.NewAlterCatalogIntegrationRequest(id).
			WithSet(*sdk.NewCatalogIntegrationSetRequest().WithEnabled(true)).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop catalog integration: existing", func(t *testing.T) {
		id := createAwsGlueCatalogIntegration(t).ID()

		err := client.CatalogIntegrations.Drop(ctx, sdk.NewDropCatalogIntegrationRequest(id))
		require.NoError(t, err)

		_, err = client.CatalogIntegrations.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop catalog integration: non-existing", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		err := client.CatalogIntegrations.Drop(ctx, sdk.NewDropCatalogIntegrationRequest(id))
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop catalog integration: non-existing with if exists option", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		err := client.CatalogIntegrations.Drop(ctx, sdk.NewDropCatalogIntegrationRequest(id).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("show catalog integrations: default", func(t *testing.T) {
		integrationAwsGlue := createAwsGlueCatalogIntegration(t)
		integrationObjectStorage := createObjectStorageCatalogIntegration(t)
		integrationIcebergRest := createIcebergRestCatalogIntegration(t)

		showRequest := sdk.NewShowCatalogIntegrationRequest()
		returnedIntegrations, err := client.CatalogIntegrations.Show(ctx, showRequest)
		require.NoError(t, err)

		assert.Contains(t, returnedIntegrations, *integrationAwsGlue)
		assert.Contains(t, returnedIntegrations, *integrationObjectStorage)
		assert.Contains(t, returnedIntegrations, *integrationIcebergRest)
	})

	t.Run("show catalog integrations: with like option", func(t *testing.T) {
		integrationAwsGlue := createAwsGlueCatalogIntegration(t)
		integrationObjectStorage := createObjectStorageCatalogIntegration(t)

		showRequest := sdk.NewShowCatalogIntegrationRequest().
			WithLike(sdk.Like{Pattern: &integrationAwsGlue.Name})
		returnedIntegrations, err := client.CatalogIntegrations.Show(ctx, showRequest)
		require.NoError(t, err)

		assert.Contains(t, returnedIntegrations, *integrationAwsGlue)
		assert.NotContains(t, returnedIntegrations, *integrationObjectStorage)
	})

	t.Run("describe catalog integration: AWS Glue", func(t *testing.T) {
		id := createAwsGlueCatalogIntegration(t).ID()

		assertThatObject(t, objectassert.CatalogIntegrationAwsGlueDetails(t, id).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeGlue).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasGlueAwsRoleArn(glueAwsRoleArn).
			HasGlueCatalogId(glueCatalogId).
			HasGlueRegion(glueRegion).
			HasCatalogNamespace("").
			HasGlueAwsIamUserArnNotEmpty().
			HasGlueAwsExternalIdNotEmpty())
	})

	t.Run("describe catalog integration: object storage", func(t *testing.T) {
		id := createObjectStorageCatalogIntegration(t).ID()

		assertThatObject(t, objectassert.CatalogIntegrationObjectStorageDetails(t, id).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeObjectStore).
			HasTableFormat(sdk.CatalogIntegrationTableFormatDelta).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment(""))
	})

	t.Run("describe catalog integration: Open Catalog", func(t *testing.T) {
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		id := createOpenCatalogWithRequest(t, createCatalogIntegrationOpenCatalogRequest(t, catalogUri, oAuthClientId, oAuthClientSecret)).ID()

		openCatalogDetails, err := client.CatalogIntegrations.DescribeOpenCatalogDetails(ctx, id)
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationOpenCatalogDetailsFromObject(t, openCatalogDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypePolaris).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasCatalogNamespace("").
			HasRestConfigWith(objectassert.NewCatalogIntegrationOpenCatalogRestConfigDetailsAssert().
				HasCatalogUri(catalogUri).
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypePublic).
				HasCatalogName(catalogName).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeExternalVolumeCredentials)).
			HasRestAuthenticationWith(objectassert.NewCatalogIntegrationOpenCatalogRestAuthenticationDetailsAssert().
				HasOauthTokenUri(catalogUri+"/v1/oauth/tokens").
				HasOauthClientId(oAuthClientId).
				HasOauthAllowedScopes(oAuthAllowedScope)))
	})

	t.Run("describe catalog integration: Iceberg REST", func(t *testing.T) {
		catalogUri, _, oAuthClientId, oAuthClientSecret := loadOpenCatalogConfig(t)
		id := createIcebergRestWithRequest(t, createCatalogIntegrationIcebergRestRequest(t, catalogUri, oAuthClientId, oAuthClientSecret)).ID()

		icebergRestDetails, err := client.CatalogIntegrations.DescribeIcebergRestDetails(ctx, id)
		require.NoError(t, err)

		assertThatObject(t, objectassert.CatalogIntegrationIcebergRestDetailsFromObject(t, icebergRestDetails).
			HasCatalogSource(sdk.CatalogIntegrationCatalogSourceTypeIcebergRest).
			HasTableFormat(sdk.CatalogIntegrationTableFormatIceberg).
			HasEnabled(false).
			HasRefreshIntervalSeconds(30).
			HasComment("").
			HasCatalogNamespace("").
			HasOauthRestAuthenticationWith(objectassert.NewCatalogIntegrationIcebergRestOauthRestAuthenticationDetailsAssert().
				HasOauthTokenUri(catalogUri+"/v1/oauth/tokens").
				HasOauthClientId(oAuthClientId).
				HasOauthAllowedScopes(oAuthAllowedScope)).
			HasNoSigv4RestAuthentication().
			HasApiAwsIamUserArn("").
			HasRestConfigWith(objectassert.NewCatalogIntegrationIcebergRestRestConfigDetailsAssert().
				HasCatalogUri(catalogUri).
				HasPrefix("").
				HasCatalogName(catalogName).
				HasCatalogApiType(sdk.CatalogIntegrationCatalogApiTypePublic).
				HasAccessDelegationMode(sdk.CatalogIntegrationAccessDelegationModeExternalVolumeCredentials)))
	})

	t.Run("describe catalog integration: non-existing", func(t *testing.T) {
		id := NonExistingAccountObjectIdentifier

		_, err := client.CatalogIntegrations.Describe(ctx, id)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})
}
