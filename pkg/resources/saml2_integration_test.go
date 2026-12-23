package resources

import (
	"testing"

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
