package gen

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"

// legacySdkTypes says which string attributes of the resources that are not generated from ssot hold an SDK enum or an identifier.
// The generator then adds the typed Has<Attr>Enum and Has<Attr>Sdk assertions, like it does for an ssot object. Keep it equal to
// the table of the config model builder generator. Remove an object here once it is generated from ssot, because its definition has the types.
// TODO [SNOW-1501905]: remove together with the other overrides, when the objects are migrated to ssot
var legacySdkTypes = genhelpers.SdkTypeHints{
	"Account": {
		"admin_user_type": genhelpers.EnumHint("UserType"),
	},
	"ApiAuthenticationIntegrationWithAuthorizationCodeGrant": {
		"oauth_client_auth_method": genhelpers.EnumHint("ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOption"),
	},
	"ApiAuthenticationIntegrationWithClientCredentials": {
		"oauth_client_auth_method": genhelpers.EnumHint("ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOption"),
	},
	"ApiAuthenticationIntegrationWithJwtBearer": {
		"oauth_client_auth_method": genhelpers.EnumHint("ApiAuthenticationSecurityIntegrationOauthClientAuthMethodOption"),
	},
	"ApiIntegrationExternalMcpOAuth2": {
		"oauth_client_auth_method": genhelpers.EnumHint("ApiIntegrationOauthClientAuthMethod"),
	},
	"CurrentAccount": {
		"binary_input_format":                      genhelpers.EnumHint("BinaryInputFormat"),
		"binary_output_format":                     genhelpers.EnumHint("BinaryOutputFormat"),
		"client_timestamp_type_mapping":            genhelpers.EnumHint("ClientTimestampTypeMapping"),
		"default_null_ordering":                    genhelpers.EnumHint("DefaultNullOrdering"),
		"geography_output_format":                  genhelpers.EnumHint("GeographyOutputFormat"),
		"geometry_output_format":                   genhelpers.EnumHint("GeometryOutputFormat"),
		"log_event_level":                          genhelpers.EnumHint("LogLevel"),
		"log_level":                                genhelpers.EnumHint("LogLevel"),
		"metric_level":                             genhelpers.EnumHint("MetricLevel"),
		"serverless_task_max_statement_size":       genhelpers.EnumHint("WarehouseSize"),
		"serverless_task_min_statement_size":       genhelpers.EnumHint("WarehouseSize"),
		"storage_serialization_policy":             genhelpers.EnumHint("StorageSerializationPolicy"),
		"timestamp_type_mapping":                   genhelpers.EnumHint("TimestampTypeMapping"),
		"trace_level":                              genhelpers.EnumHint("TraceLevel"),
		"transaction_default_isolation_level":      genhelpers.EnumHint("TransactionDefaultIsolationLevel"),
		"unsupported_ddl_action":                   genhelpers.EnumHint("UnsupportedDDLAction"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"CurrentOrganizationAccount": {
		"binary_input_format":                      genhelpers.EnumHint("BinaryInputFormat"),
		"binary_output_format":                     genhelpers.EnumHint("BinaryOutputFormat"),
		"client_timestamp_type_mapping":            genhelpers.EnumHint("ClientTimestampTypeMapping"),
		"default_null_ordering":                    genhelpers.EnumHint("DefaultNullOrdering"),
		"geography_output_format":                  genhelpers.EnumHint("GeographyOutputFormat"),
		"geometry_output_format":                   genhelpers.EnumHint("GeometryOutputFormat"),
		"log_event_level":                          genhelpers.EnumHint("LogLevel"),
		"log_level":                                genhelpers.EnumHint("LogLevel"),
		"metric_level":                             genhelpers.EnumHint("MetricLevel"),
		"serverless_task_max_statement_size":       genhelpers.EnumHint("WarehouseSize"),
		"serverless_task_min_statement_size":       genhelpers.EnumHint("WarehouseSize"),
		"storage_serialization_policy":             genhelpers.EnumHint("StorageSerializationPolicy"),
		"timestamp_type_mapping":                   genhelpers.EnumHint("TimestampTypeMapping"),
		"trace_level":                              genhelpers.EnumHint("TraceLevel"),
		"transaction_default_isolation_level":      genhelpers.EnumHint("TransactionDefaultIsolationLevel"),
		"unsupported_ddl_action":                   genhelpers.EnumHint("UnsupportedDDLAction"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"Database": {
		"log_event_level":              genhelpers.EnumHint("LogLevel"),
		"log_level":                    genhelpers.EnumHint("LogLevel"),
		"metric_level":                 genhelpers.EnumHint("MetricLevel"),
		"storage_serialization_policy": genhelpers.EnumHint("StorageSerializationPolicy"),
		"trace_level":                  genhelpers.EnumHint("TraceLevel"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"ExternalOauthSecurityIntegration": {
		"external_oauth_any_role_mode":                    genhelpers.EnumHint("ExternalOauthSecurityIntegrationAnyRoleModeOption"),
		"external_oauth_snowflake_user_mapping_attribute": genhelpers.EnumHint("ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOption"),
		"external_oauth_type":                             genhelpers.EnumHint("ExternalOauthSecurityIntegrationTypeOption"),
	},
	"FileFormatAvro": {
		"compression": genhelpers.EnumHint("AvroCompression"),
	},
	"FileFormatCsv": {
		"binary_format": genhelpers.EnumHint("BinaryFormat"),
		"compression":   genhelpers.EnumHint("CsvCompression"),
		"encoding":      genhelpers.EnumHint("CsvEncoding"),
	},
	"FileFormatJson": {
		"binary_format": genhelpers.EnumHint("BinaryFormat"),
		"compression":   genhelpers.EnumHint("JsonCompression"),
	},
	"FileFormatParquet": {
		"compression": genhelpers.EnumHint("ParquetCompression"),
	},
	"FileFormatXml": {
		"compression": genhelpers.EnumHint("XmlCompression"),
	},
	"ImageRepository": {
		"encryption": genhelpers.EnumHint("ImageRepositoryEncryptionType"),
	},
	"LegacyServiceUser": userSdkTypes(),
	"OauthIntegrationForCustomClients": {
		"oauth_use_secondary_roles": genhelpers.EnumHint("OauthSecurityIntegrationUseSecondaryRolesOption"),
	},
	"OauthIntegrationForPartnerApplications": {
		"oauth_use_secondary_roles": genhelpers.EnumHint("OauthSecurityIntegrationUseSecondaryRolesOption"),
	},
	"Saml2SecurityIntegration": {
		"saml2_requested_nameid_format": genhelpers.EnumHint("Saml2SecurityIntegrationSaml2RequestedNameidFormatOption"),
	},
	"SecondaryDatabase": {
		"log_event_level":              genhelpers.EnumHint("LogLevel"),
		"log_level":                    genhelpers.EnumHint("LogLevel"),
		"metric_level":                 genhelpers.EnumHint("MetricLevel"),
		"storage_serialization_policy": genhelpers.EnumHint("StorageSerializationPolicy"),
		"trace_level":                  genhelpers.EnumHint("TraceLevel"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"ServiceUser": userSdkTypes(),
	"SharedDatabase": {
		"log_event_level":              genhelpers.EnumHint("LogLevel"),
		"log_level":                    genhelpers.EnumHint("LogLevel"),
		"metric_level":                 genhelpers.EnumHint("MetricLevel"),
		"storage_serialization_policy": genhelpers.EnumHint("StorageSerializationPolicy"),
		"trace_level":                  genhelpers.EnumHint("TraceLevel"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"StorageIntegration": {
		"storage_provider": genhelpers.EnumHint("StorageProvider"),
	},
	"StorageIntegrationAws": {
		"storage_provider": genhelpers.EnumHint("S3Protocol"),
	},
	"Tag": {
		"propagate": genhelpers.EnumHint("TagPropagation"),
	},
	"Task": {
		"after":                                    genhelpers.IdentifierHint("SchemaObjectIdentifier"),
		"binary_input_format":                      genhelpers.EnumHint("BinaryInputFormat"),
		"binary_output_format":                     genhelpers.EnumHint("BinaryOutputFormat"),
		"client_timestamp_type_mapping":            genhelpers.EnumHint("ClientTimestampTypeMapping"),
		"geography_output_format":                  genhelpers.EnumHint("GeographyOutputFormat"),
		"geometry_output_format":                   genhelpers.EnumHint("GeometryOutputFormat"),
		"log_event_level":                          genhelpers.EnumHint("LogLevel"),
		"log_level":                                genhelpers.EnumHint("LogLevel"),
		"serverless_task_max_statement_size":       genhelpers.EnumHint("WarehouseSize"),
		"serverless_task_min_statement_size":       genhelpers.EnumHint("WarehouseSize"),
		"timestamp_type_mapping":                   genhelpers.EnumHint("TimestampTypeMapping"),
		"trace_level":                              genhelpers.EnumHint("TraceLevel"),
		"transaction_default_isolation_level":      genhelpers.EnumHint("TransactionDefaultIsolationLevel"),
		"unsupported_ddl_action":                   genhelpers.EnumHint("UnsupportedDDLAction"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"User": userSdkTypes(),
}

// userSdkTypes are the attributes that the user resources have in common.
func userSdkTypes() map[string]genhelpers.SdkTypeHint {
	return map[string]genhelpers.SdkTypeHint{
		"binary_input_format":                 genhelpers.EnumHint("BinaryInputFormat"),
		"binary_output_format":                genhelpers.EnumHint("BinaryOutputFormat"),
		"client_timestamp_type_mapping":       genhelpers.EnumHint("ClientTimestampTypeMapping"),
		"default_secondary_roles_option":      genhelpers.EnumHint("SecondaryRolesOption"),
		"geography_output_format":             genhelpers.EnumHint("GeographyOutputFormat"),
		"geometry_output_format":              genhelpers.EnumHint("GeometryOutputFormat"),
		"log_event_level":                     genhelpers.EnumHint("LogLevel"),
		"log_level":                           genhelpers.EnumHint("LogLevel"),
		"network_policy":                      genhelpers.IdentifierHint("AccountObjectIdentifier"),
		"timestamp_type_mapping":              genhelpers.EnumHint("TimestampTypeMapping"),
		"trace_level":                         genhelpers.EnumHint("TraceLevel"),
		"transaction_default_isolation_level": genhelpers.EnumHint("TransactionDefaultIsolationLevel"),
		"unsupported_ddl_action":              genhelpers.EnumHint("UnsupportedDDLAction"),
	}
}

// LegacySdkTypes is exported for the test that keeps the model and the assertion tables equal.
func LegacySdkTypes() genhelpers.SdkTypeHints { return legacySdkTypes }
