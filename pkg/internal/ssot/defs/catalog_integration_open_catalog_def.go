package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// CatalogIntegrationOpenCatalogAttrs holds reusable Open Catalog integration fields so SHOW
// and DESCRIBE Columns can point at the same definitions instead of restating names.
//
// rest_config and rest_authentication are nested blocks. Sensitive is on the attributes.
// Empty-string checks and describe diff suppressors stay in the schema ext.
var CatalogIntegrationOpenCatalogAttrs = struct {
	Enabled                ssot.Attribute
	RefreshIntervalSeconds ssot.Attribute
	Comment                ssot.Attribute
	CatalogNamespace       ssot.Attribute
	RestConfig             ssot.Attribute
	RestAuthentication     ssot.Attribute
	Id                     ssot.Attribute
	CatalogSource          ssot.Attribute
	TableFormat            ssot.Attribute
	Name                   ssot.Attribute
	Type                   ssot.Attribute
	Category               ssot.Attribute
	CreatedOn              ssot.Attribute
}{
	Enabled: ssot.Attribute{
		Name:     "enabled",
		Type:     ssot.AttrBool,
		Required: true,
		Description: "Specifies whether the catalog integration is available for use for Iceberg tables. " +
			"`true` allows users to create new Iceberg tables that reference this integration. Existing Iceberg tables that reference this integration function normally. " +
			"`false` prevents users from creating new Iceberg tables that reference this integration. Existing Iceberg tables that reference this integration cannot access the catalog in the table definition.",
	},
	RefreshIntervalSeconds: ssot.Attribute{
		Name:          "refresh_interval_seconds",
		UpdateMapping: ssot.IntAttributeUnsetFallbackUpdateWithZeroDefault(30),
		Type:          ssot.AttrInt,
		Description: "Specifies the number of seconds to wait between attempts to poll the external Iceberg catalog for metadata updates for automated refresh. " +
			"For Delta-based tables, specifies the number of seconds to wait between attempts to poll your external cloud storage for new metadata.",
		Min:                 new(1),
		HasSnowflakeDefault: true,
		CreateSql:           ssot.IntParameter(ssot.NoQuotes()),
		DiffSuppress:        ssot.SuppressDescribe,
	},
	Comment: ssot.Attribute{
		Name:          "comment",
		UpdateMapping: ssot.StringAttributeUpdateSetOnly,
		Type:          ssot.AttrString,
		Description:   "Specifies a comment for the catalog integration.",
		OptionalInDb:  true,
	},
	CatalogNamespace: ssot.Attribute{
		Name:        "catalog_namespace",
		Type:        ssot.AttrString,
		ForceNew:    true,
		Description: "Specifies the default Open Catalog namespace for all Iceberg tables that you associate with the catalog integration.",
	},
	RestConfig: ssot.Attribute{
		Name:        "rest_config",
		Type:        ssot.AttrObject,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies information about the Open Catalog account and catalog name.",
		CreateSql:   ssot.ObjectParameter(ssot.Sql("REST_CONFIG ="), ssot.Parentheses()),
		Children: []ssot.Attribute{
			{
				Name:        "catalog_uri",
				Type:        ssot.AttrString,
				Required:    true,
				ForceNew:    true,
				Description: "Specifies Open Catalog account URL.",
			},
			{
				Name:        "catalog_api_type",
				Type:        ssot.AttrEnum,
				ForceNew:    true,
				Description: "Specifies how Snowflake connects to Open Catalog.",
				Enum:        CatalogIntegrationCatalogApiType,
			},
			{
				Name:        "catalog_name",
				Type:        ssot.AttrString,
				Required:    true,
				ForceNew:    true,
				Description: "Specifies the name of the catalog to use in Open Catalog.",
			},
			{
				Name:        "access_delegation_mode",
				Type:        ssot.AttrEnum,
				ForceNew:    true,
				Description: "Specifies the access delegation mode for accessing Iceberg table files in your external cloud storage.",
				Enum:        CatalogIntegrationAccessDelegationMode,
			},
		},
	},
	RestAuthentication: ssot.Attribute{
		Name:          "rest_authentication",
		UpdateMapping: ssot.CustomUpdate("updateCatalogIntegrationOpenCatalogOauthClientSecret"),
		Type:          ssot.AttrObject,
		Required:      true,
		Description:   "Specifies authentication details that Snowflake uses to connect to Open Catalog.",
		CreateSql:     ssot.ObjectParameter(ssot.Sql("REST_AUTHENTICATION ="), ssot.Parentheses()),
		Children: []ssot.Attribute{
			catalogIntegrationRestAuthTypeOauth,
			{
				Name:        "oauth_token_uri",
				Type:        ssot.AttrString,
				ForceNew:    true,
				Description: "Specifies URL for the third-party identity provider. If not specified, Snowflake assumes the remote catalog provider is the identity provider.",
			},
			{
				Name:        "oauth_client_id",
				Type:        ssot.AttrString,
				Required:    true,
				ForceNew:    true,
				Sensitive:   true,
				Description: "Specifies the client ID of the OAuth2 credential associated with your Open Catalog service connection.",
			},
			{
				Name:        "oauth_client_secret",
				Type:        ssot.AttrString,
				Required:    true,
				Sensitive:   true,
				Description: "Specifies the secret of the OAuth2 credential associated with your Open Catalog service connection.",
			},
			{
				Name:        "oauth_allowed_scopes",
				Type:        ssot.AttrList,
				Required:    true,
				ForceNew:    true,
				Description: "Specifies one or more scopes for the OAuth token.",
				Elem:        &ssot.Attribute{Type: ssot.AttrString},
			},
		},
	},
	Id: ssot.Attribute{Name: "id", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", Readonly: true},
	CatalogSource: ssot.Attribute{
		Name:         "catalog_source",
		Type:         ssot.AttrEnum,
		Description:  "Specifies the type of catalog source. This field is used to detect when the catalog source was changed outside of Terraform and to recreate the resource when that happens.",
		Enum:         CatalogIntegrationCatalogSourceTypeSupported,
		DescribeEnum: CatalogIntegrationCatalogSourceType,
		FixedValue:   "POLARIS",
	},
	TableFormat: ssot.Attribute{Name: "table_format", Type: ssot.AttrEnum, Enum: CatalogIntegrationTableFormat, Readonly: true},
	Name:        ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	Type:        ssot.Attribute{Name: "type", Type: ssot.AttrString, Readonly: true},
	Category:    ssot.Attribute{Name: "category", Type: ssot.AttrString, Readonly: true},
	CreatedOn:   ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
}

var catalogIntegrationOpenCatalogCatalogSourceStatic = ssot.Attribute{
	Name:      "catalog_source_polaris",
	SqlOnly:   true,
	CreateSql: ssot.StaticSQL("catalogSource", "CATALOG_SOURCE = POLARIS"),
}

var CatalogIntegrationOpenCatalog = ssot.Object{
	Name:       "CatalogIntegrationOpenCatalog",
	NamePlural: "CatalogIntegrations",
	Variant: &ssot.ObjectVariant{
		Of:                          &CatalogIntegration,
		SchemaShowFromBase:          true,
		ObjectAssertShowRowFromBase: true,
		ShowOutputShowRowFromBase:   true,
	},
	DescribeFailRead:       true,
	IdType:                 "AccountObjectIdentifier",
	AttributesModification: true,
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithAllGenerators(
			ssot.WithSchema(
				ssot.SchemaShow(),
				ssot.SchemaDescribe(ssot.SchemaDescribeManualFields(
					&CatalogIntegrationOpenCatalogAttrs.RestConfig,
					&CatalogIntegrationOpenCatalogAttrs.RestAuthentication,
				)),
			),
			ssot.WithModel(
				ssot.ModelRequestType(&CatalogIntegrationOpenCatalogAttrs.RestConfig, "[]sdk.CatalogIntegrationOpenCatalogRestConfigRequest"),
				ssot.ModelRequestType(&CatalogIntegrationOpenCatalogAttrs.RestAuthentication, "[]sdk.CatalogIntegrationOpenCatalogRestAuthenticationRequest"),
			),
			ssot.WithObjectAssert(
				ssot.ObjectAssertShow(),
				ssot.ObjectAssertDescribe(
					ssot.ObjectAssertDescribeFromBase("DescribeOpenCatalog"),
					ssot.ObjectAssertDescribeNestedField(&CatalogIntegrationOpenCatalogAttrs.RestConfig),
					ssot.ObjectAssertDescribeNestedField(&CatalogIntegrationOpenCatalogAttrs.RestAuthentication),
				),
			),
			ssot.WithShowOutputAssert(
				ssot.ShowOutputShow(),
				ssot.ShowOutputDescribe(ssot.ShowOutputDescribeSkipFields(
					&CatalogIntegrationOpenCatalogAttrs.RestConfig,
					&CatalogIntegrationOpenCatalogAttrs.RestAuthentication,
				))),
		),
		// DESCRIBE CATALOG INTEGRATION is shared by every catalog integration variant. The details are parsed in the SDK ext.
		ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeSql("CATALOG INTEGRATION"), ssot.SdkDescribeDetails())),
	},
	ResourceDescription: "Resource used to manage catalog integration objects for Apache Iceberg™ tables that integrate with Snowflake Open Catalog. For more information, check [catalog integration documentation](https://docs.snowflake.com/en/sql-reference/sql/create-catalog-integration-open-catalog).",
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithCustomizeDiff(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChangesInDescribe(ssot.Generated()),
		ssot.WithAfterHandleExternalChangesInDescribe(ssot.ExtCall()),
		// SHOW has name, enabled, and comment only. catalog_source and catalog_namespace
		// come from DESCRIBE, so SetConfigFields stays on the describe hook.
		ssot.WithSetConfigFields(ssot.Omitted()),
		ssot.WithConstructor(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		CatalogIntegrationOpenCatalogAttrs.Enabled,
		CatalogIntegrationOpenCatalogAttrs.RefreshIntervalSeconds,
		CatalogIntegrationOpenCatalogAttrs.Comment,
		CatalogIntegrationOpenCatalogAttrs.CatalogNamespace,
		CatalogIntegrationOpenCatalogAttrs.RestConfig,
		CatalogIntegrationOpenCatalogAttrs.RestAuthentication,
		CatalogIntegrationOpenCatalogAttrs.CatalogSource,
	},
	Create: ssot.CreateSpec{
		Doc: "https://docs.snowflake.com/en/sql-reference/sql/create-catalog-integration-open-catalog",
		Clauses: []*ssot.Attribute{
			&catalogIntegrationOpenCatalogCatalogSourceStatic,
			&catalogIntegrationTableFormatIceberg,
			&CatalogIntegrationOpenCatalogAttrs.CatalogNamespace,
			&CatalogIntegrationOpenCatalogAttrs.RestConfig,
			&CatalogIntegrationOpenCatalogAttrs.RestAuthentication,
			&CatalogIntegrationOpenCatalogAttrs.Enabled,
			&CatalogIntegrationOpenCatalogAttrs.RefreshIntervalSeconds,
			&CatalogIntegrationOpenCatalogAttrs.Comment,
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&CatalogIntegrationOpenCatalogAttrs.Name,
			&CatalogIntegrationOpenCatalogAttrs.Enabled,
			&CatalogIntegrationOpenCatalogAttrs.Type,
			&CatalogIntegrationOpenCatalogAttrs.Category,
			&CatalogIntegrationOpenCatalogAttrs.Comment,
			&CatalogIntegrationOpenCatalogAttrs.CreatedOn,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&CatalogIntegrationOpenCatalogAttrs.Id,
			&CatalogIntegrationOpenCatalogAttrs.CatalogSource,
			&CatalogIntegrationOpenCatalogAttrs.TableFormat,
			&CatalogIntegrationOpenCatalogAttrs.Enabled,
			&CatalogIntegrationOpenCatalogAttrs.RefreshIntervalSeconds,
			&CatalogIntegrationOpenCatalogAttrs.Comment,
			&CatalogIntegrationOpenCatalogAttrs.CatalogNamespace,
			&CatalogIntegrationOpenCatalogAttrs.RestConfig,
			&CatalogIntegrationOpenCatalogAttrs.RestAuthentication,
		},
	},
}
