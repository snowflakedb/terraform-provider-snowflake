package resources

import (
	"context"
	"maps"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func TestSaml2IntegrationSchema_IdpFieldsAreOptionalNotComputed(t *testing.T) {
	for _, field := range []string{"saml2_issuer", "saml2_sso_url", "saml2_provider", "saml2_x509_cert"} {
		t.Run(field, func(t *testing.T) {
			require.True(t, saml2IntegrationSchema[field].Optional)
			require.False(t, saml2IntegrationSchema[field].Computed)
		})
	}
}

func TestSetSaml2IdpFields(t *testing.T) {
	properties := []sdk.SecurityIntegrationProperty{
		{Name: "METADATA_URL", Value: "https://observed.example.com/metadata"},
		{Name: "SAML2_ISSUER", Value: "observed issuer"},
		{Name: "SAML2_SSO_URL", Value: "https://observed.example.com/sso"},
		{Name: "SAML2_PROVIDER", Value: "OKTA"},
		{Name: "SAML2_X509_CERT", Value: "observed cert"},
	}

	t.Run("metadata URL configuration keeps IdP parameters only in describe output", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, saml2IntegrationSchema, map[string]any{
			"metadata_url":    "https://configured.example.com/metadata",
			"saml2_issuer":    "stale issuer",
			"saml2_sso_url":   "https://stale.example.com/sso",
			"saml2_provider":  "CUSTOM",
			"saml2_x509_cert": "stale cert",
		})

		require.NoError(t, setSaml2IdpFields(d, properties))
		require.Equal(t, "https://observed.example.com/metadata", d.Get("metadata_url"))
		for _, field := range []string{"saml2_issuer", "saml2_sso_url", "saml2_provider", "saml2_x509_cert"} {
			_, ok := d.GetOk(field)
			require.False(t, ok, field)
		}
	})

	t.Run("manual IdP configuration keeps top-level fields", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, saml2IntegrationSchema, map[string]any{
			"saml2_issuer":    "configured issuer",
			"saml2_sso_url":   "https://configured.example.com/sso",
			"saml2_provider":  "CUSTOM",
			"saml2_x509_cert": "configured cert",
		})

		require.NoError(t, setSaml2IdpFields(d, properties[1:]))
		require.Equal(t, "observed issuer", d.Get("saml2_issuer"))
		require.Equal(t, "https://observed.example.com/sso", d.Get("saml2_sso_url"))
		require.Equal(t, string(sdk.Saml2SecurityIntegrationSaml2ProviderOptionOkta), d.Get("saml2_provider"))
		require.Equal(t, "observed cert", d.Get("saml2_x509_cert"))
		_, ok := d.GetOk("metadata_url")
		require.False(t, ok)
	})

	t.Run("missing observed metadata URL detects external removal", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, saml2IntegrationSchema, map[string]any{
			"metadata_url": "https://configured.example.com/metadata",
		})

		require.NoError(t, setSaml2IdpFields(d, properties[1:]))
		_, ok := d.GetOk("metadata_url")
		require.False(t, ok)
	})

	t.Run("empty state detects metadata URL mode from describe output", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, saml2IntegrationSchema, map[string]any{})
		metadataProperties := append(
			[]sdk.SecurityIntegrationProperty(nil),
			properties...,
		)
		metadataProperties[3].Value = "AZURE_AD"

		require.NoError(t, setSaml2IdpFields(d, metadataProperties))
		require.Equal(t, "https://observed.example.com/metadata", d.Get("metadata_url"))
		for _, field := range []string{"saml2_issuer", "saml2_sso_url", "saml2_provider", "saml2_x509_cert"} {
			_, ok := d.GetOk(field)
			require.False(t, ok, field)
		}
	})

	t.Run("manual IdP with empty METADATA_URL keeps top-level fields", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, saml2IntegrationSchema, map[string]any{
			"saml2_issuer":    "configured issuer",
			"saml2_sso_url":   "https://configured.example.com/sso",
			"saml2_provider":  "CUSTOM",
			"saml2_x509_cert": "configured cert",
		})
		manualProperties := append(
			[]sdk.SecurityIntegrationProperty{{Name: "METADATA_URL", Value: ""}},
			properties[1:]...,
		)

		require.NoError(t, setSaml2IdpFields(d, manualProperties))
		require.Equal(t, "observed issuer", d.Get("saml2_issuer"))
		require.Equal(t, "https://observed.example.com/sso", d.Get("saml2_sso_url"))
		require.Equal(t, string(sdk.Saml2SecurityIntegrationSaml2ProviderOptionOkta), d.Get("saml2_provider"))
		require.Equal(t, "observed cert", d.Get("saml2_x509_cert"))
		_, ok := d.GetOk("metadata_url")
		require.False(t, ok)
	})

	t.Run("empty state with empty METADATA_URL is treated as manual IdP", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, saml2IntegrationSchema, map[string]any{})
		manualProperties := []sdk.SecurityIntegrationProperty{
			{Name: "METADATA_URL", Value: ""},
			{Name: "SAML2_ISSUER", Value: "observed issuer"},
			{Name: "SAML2_SSO_URL", Value: "https://observed.example.com/sso"},
			{Name: "SAML2_PROVIDER", Value: "CUSTOM"},
			{Name: "SAML2_X509_CERT", Value: "observed cert"},
		}

		require.NoError(t, setSaml2IdpFields(d, manualProperties))
		require.Equal(t, "observed issuer", d.Get("saml2_issuer"))
		require.Equal(t, "https://observed.example.com/sso", d.Get("saml2_sso_url"))
		require.Equal(t, "CUSTOM", d.Get("saml2_provider"))
		require.Equal(t, "observed cert", d.Get("saml2_x509_cert"))
		_, ok := d.GetOk("metadata_url")
		require.False(t, ok)
	})
}

func TestSaml2IntegrationSchema_X509CertIsNotDocumentedInDescribeOutput(t *testing.T) {
	require.NotContains(t, saml2IntegrationSchema["saml2_x509_cert"].Description, "is available in `describe_output`")
}

func TestSaml2Integration_PlanIdpConfiguration(t *testing.T) {
	const idpConfigurationError = "either metadata_url or all of saml2_issuer, saml2_sso_url, saml2_provider, and saml2_x509_cert must be set"

	unknown := cty.UnknownVal(cty.String)
	withValues := func(base map[string]cty.Value, overrides map[string]cty.Value) map[string]cty.Value {
		merged := make(map[string]cty.Value)
		maps.Copy(merged, base)
		maps.Copy(merged, overrides)
		return merged
	}
	manual := map[string]cty.Value{
		"saml2_issuer":    cty.StringVal("issuer"),
		"saml2_sso_url":   cty.StringVal("https://example.com"),
		"saml2_provider":  cty.StringVal("CUSTOM"),
		"saml2_x509_cert": cty.StringVal("cert"),
	}
	metadata := map[string]cty.Value{"metadata_url": cty.StringVal("https://idp.example.com/metadata")}
	unknownMetadata := map[string]cty.Value{"metadata_url": unknown}

	testCases := []struct {
		name            string
		prior           map[string]cty.Value
		config          map[string]cty.Value
		expectedError   string
		expectedReplace bool
	}{
		{name: "create: known manual IdP fields", config: manual},
		{name: "create: unknown certificate", config: withValues(manual, map[string]cty.Value{"saml2_x509_cert": unknown})},
		{name: "create: all manual IdP fields unknown", config: map[string]cty.Value{"saml2_issuer": unknown, "saml2_sso_url": unknown, "saml2_provider": unknown, "saml2_x509_cert": unknown}},
		{name: "create: unknown metadata URL", config: unknownMetadata},
		{name: "create: nothing set", config: map[string]cty.Value{}, expectedError: idpConfigurationError},
		{name: "create: empty metadata URL", config: map[string]cty.Value{"metadata_url": cty.StringVal("")}, expectedError: idpConfigurationError},
		{name: "create: unknown certificate with missing issuer", config: withValues(manual, map[string]cty.Value{"saml2_x509_cert": unknown, "saml2_issuer": cty.NullVal(cty.String)}), expectedError: idpConfigurationError},
		{name: "update: known metadata URL", prior: metadata, config: map[string]cty.Value{"metadata_url": cty.StringVal("https://idp.example.com/updated")}},
		{name: "update: unknown metadata URL", prior: metadata, config: unknownMetadata},
		{name: "update: unknown certificate", prior: manual, config: withValues(manual, map[string]cty.Value{"saml2_x509_cert": unknown})},
		{name: "update: metadata URL to manual", prior: metadata, config: manual, expectedReplace: true},
		{name: "update: metadata URL to manual with unknown certificate", prior: metadata, config: withValues(manual, map[string]cty.Value{"saml2_x509_cert": unknown}), expectedReplace: true},
		{name: "update: manual to metadata URL", prior: manual, config: metadata, expectedReplace: true},
		{name: "update: manual to unknown metadata URL", prior: manual, config: unknownMetadata, expectedReplace: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			response := planSaml2Integration(t, tc.prior, tc.config)

			if tc.expectedError != "" {
				require.Len(t, response.Diagnostics, 1)
				require.Contains(t, response.Diagnostics[0].Summary, tc.expectedError)
				return
			}
			require.Empty(t, response.Diagnostics)
			if tc.prior != nil {
				require.Equal(t, tc.expectedReplace, len(response.RequiresReplace) > 0)
			}
		})
	}
}

// planSaml2Integration plans the resource through the provider protocol, because unknown values are only available there.
func planSaml2Integration(t *testing.T, prior map[string]cty.Value, config map[string]cty.Value) *tfprotov5.PlanResourceChangeResponse {
	t.Helper()
	const resourceType = "snowflake_saml2_integration"
	integration := SAML2Integration()
	server := schema.NewGRPCProviderServer(&schema.Provider{ResourcesMap: map[string]*schema.Resource{resourceType: integration}})
	objectType := integration.CoreConfigSchema().ImpliedType()

	encode := func(value cty.Value) *tfprotov5.DynamicValue {
		encoded, err := msgpack.Marshal(value, objectType)
		require.NoError(t, err)
		return &tfprotov5.DynamicValue{MsgPack: encoded}
	}
	object := func(values map[string]cty.Value, withId bool) cty.Value {
		attributes := make(map[string]cty.Value)
		for name, attributeType := range objectType.AttributeTypes() {
			attributes[name] = cty.NullVal(attributeType)
		}
		attributes["name"] = cty.StringVal("TEST")
		if withId {
			attributes["id"] = cty.StringVal("TEST")
		}
		maps.Copy(attributes, values)
		return cty.ObjectVal(attributes)
	}

	priorState := cty.NullVal(objectType)
	if prior != nil {
		priorState = object(prior, true)
	}
	response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         resourceType,
		PriorState:       encode(priorState),
		ProposedNewState: encode(object(config, prior != nil)),
		Config:           encode(object(config, false)),
	})
	require.NoError(t, err)
	return response
}
