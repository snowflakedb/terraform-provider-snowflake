package gen

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"

// legacySdkTypes says which string attributes of the resources that are not generated from ssot hold an SDK enum or an identifier.
// The generator then adds the typed Has<Attr>Enum and Has<Attr>Sdk assertions, like it does for an ssot object. Keep it equal to
// the table of the config model builder generator. Remove an object here once it is generated from ssot, because its definition has the types.
// TODO [SNOW-1501905]: remove together with the other overrides, when the objects are migrated to ssot
var legacySdkTypes = genhelpers.SdkTypeHints{
	"Account": {
		"admin_user_type": genhelpers.EnumHint("UserType"),
		"edition":         genhelpers.EnumHint("AccountEdition"),
	},
	"AccountParameter": {
		"key": genhelpers.EnumHint("AccountParameter"),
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
	"ApiIntegrationGitRepositoryOauth2": {
		"tls_trusted_certificates": genhelpers.IdentifierHint("SchemaObjectIdentifier"),
	},
	"ApiIntegrationGitRepositoryPrivateLink": {
		"tls_trusted_certificates": genhelpers.IdentifierHint("SchemaObjectIdentifier"),
	},
	"ApiIntegrationGitRepositoryToken": {
		"tls_trusted_certificates": genhelpers.IdentifierHint("SchemaObjectIdentifier"),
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
		"default_metadata_write_format":            genhelpers.EnumHint("DefaultMetadataWriteFormat"),
		"log_event_level":                          genhelpers.EnumHint("LogLevel"),
		"log_level":                                genhelpers.EnumHint("LogLevel"),
		"metric_level":                             genhelpers.EnumHint("MetricLevel"),
		"storage_serialization_policy":             genhelpers.EnumHint("StorageSerializationPolicy"),
		"trace_level":                              genhelpers.EnumHint("TraceLevel"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"DynamicTable": {
		"initialize":   genhelpers.EnumHint("DynamicTableInitialize"),
		"refresh_mode": genhelpers.EnumHint("DynamicTableRefreshMode"),
	},
	"ExternalAzureStage": {
		"cloud":      genhelpers.EnumHint("StageCloud"),
		"stage_type": genhelpers.EnumHint("StageType"),
	},
	"ExternalGcsStage": {
		"cloud":      genhelpers.EnumHint("StageCloud"),
		"stage_type": genhelpers.EnumHint("StageType"),
	},
	"ExternalOauthSecurityIntegration": {
		"external_oauth_any_role_mode":                    genhelpers.EnumHint("ExternalOauthSecurityIntegrationAnyRoleModeOption"),
		"external_oauth_snowflake_user_mapping_attribute": genhelpers.EnumHint("ExternalOauthSecurityIntegrationSnowflakeUserMappingAttributeOption"),
		"external_oauth_type":                             genhelpers.EnumHint("ExternalOauthSecurityIntegrationTypeOption"),
	},
	"ExternalS3CompatibleStage": {
		"cloud":      genhelpers.EnumHint("StageCloud"),
		"stage_type": genhelpers.EnumHint("StageType"),
	},
	"ExternalS3Stage": {
		"cloud":      genhelpers.EnumHint("StageCloud"),
		"stage_type": genhelpers.EnumHint("StageType"),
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
	"FunctionJava": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"FunctionPython": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"FunctionScala": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"IcebergTable": {
		"path_layout":                  genhelpers.EnumHint("IcebergTablePathLayout"),
		"storage_serialization_policy": genhelpers.EnumHint("StorageSerializationPolicy"),
		"target_file_size":             genhelpers.EnumHint("IcebergTableTargetFileSize"),
	},
	"IcebergTableFromRest": {
		"iceberg_merge_on_read_behavior": genhelpers.EnumHint("IcebergTableIcebergMergeOnReadBehavior"),
		"path_layout":                    genhelpers.EnumHint("IcebergTablePathLayout"),
		"storage_serialization_policy":   genhelpers.EnumHint("StorageSerializationPolicy"),
		"target_file_size":               genhelpers.EnumHint("IcebergTableTargetFileSize"),
	},
	"ImageRepository": {
		"encryption": genhelpers.EnumHint("ImageRepositoryEncryptionType"),
	},
	"InternalStage": {
		"stage_type": genhelpers.EnumHint("StageType"),
	},
	"JobService": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
		"service_type":                 genhelpers.EnumHint("ServiceType"),
	},
	"LegacyServiceUser": userSdkTypes(),
	"NetworkRule": {
		"mode": genhelpers.EnumHint("NetworkRuleMode"),
		"type": genhelpers.EnumHint("NetworkRuleType"),
	},
	"OauthIntegrationForCustomClients": {
		"oauth_use_secondary_roles": genhelpers.EnumHint("OauthSecurityIntegrationUseSecondaryRolesOption"),
	},
	"OauthIntegrationForPartnerApplications": {
		"oauth_use_secondary_roles": genhelpers.EnumHint("OauthSecurityIntegrationUseSecondaryRolesOption"),
	},
	"OpenflowDeploymentByoc": {
		"type":     genhelpers.EnumHint("OpenflowDeploymentType"),
		"vpc_type": genhelpers.EnumHint("OpenflowVpcType"),
	},
	"OpenflowDeploymentSnowflakeManaged": {
		"type": genhelpers.EnumHint("OpenflowDeploymentType"),
	},
	"OpenflowRuntime": {
		"node_type":                    genhelpers.EnumHint("OpenflowRuntimeNodeType"),
		"node_type_tier":               genhelpers.EnumHint("OpenflowRuntimeNodeTypeTier"),
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"ProcedureJava": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"ProcedurePython": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"ProcedureScala": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"Quota": {
		"notification_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"ResourceMonitor": {
		"frequency": genhelpers.EnumHint("Frequency"),
	},
	"Saml2SecurityIntegration": {
		"saml2_requested_nameid_format": genhelpers.EnumHint("Saml2SecurityIntegrationSaml2RequestedNameidFormatOption"),
	},
	"SecondaryConnection": {
		"as_replica_of": genhelpers.IdentifierHint("ExternalObjectIdentifier"),
	},
	"SecondaryDatabase": {
		"log_event_level":              genhelpers.EnumHint("LogLevel"),
		"log_level":                    genhelpers.EnumHint("LogLevel"),
		"metric_level":                 genhelpers.EnumHint("MetricLevel"),
		"storage_serialization_policy": genhelpers.EnumHint("StorageSerializationPolicy"),
		"trace_level":                  genhelpers.EnumHint("TraceLevel"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"SecretWithAuthorizationCodeGrant": {
		"secret_type": genhelpers.EnumHint("SecretType"),
	},
	"SecretWithBasicAuthentication": {
		"secret_type": genhelpers.EnumHint("SecretType"),
	},
	"SecretWithClientCredentials": {
		"secret_type": genhelpers.EnumHint("SecretType"),
	},
	"SecretWithGenericString": {
		"secret_type": genhelpers.EnumHint("SecretType"),
	},
	"Service": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
		"service_type":                 genhelpers.EnumHint("ServiceType"),
	},
	"ServiceUser": userSdkTypes(),
	"SharedDatabase": {
		"default_metadata_write_format":            genhelpers.EnumHint("DefaultMetadataWriteFormat"),
		"log_event_level":                          genhelpers.EnumHint("LogLevel"),
		"log_level":                                genhelpers.EnumHint("LogLevel"),
		"metric_level":                             genhelpers.EnumHint("MetricLevel"),
		"storage_serialization_policy":             genhelpers.EnumHint("StorageSerializationPolicy"),
		"trace_level":                              genhelpers.EnumHint("TraceLevel"),
		"user_task_managed_initial_warehouse_size": genhelpers.EnumHint("WarehouseSize"),
	},
	"StorageIntegration": {
		"storage_provider": genhelpers.EnumHint("StorageProvider"),
	},
	"StorageIntegrationAws": {
		"storage_allowed_locations": genhelpers.StorageLocationHint(),
		"storage_blocked_locations": genhelpers.StorageLocationHint(),
		"storage_provider":          genhelpers.EnumHint("S3Protocol"),
	},
	"StorageIntegrationAzure": {
		"storage_allowed_locations": genhelpers.StorageLocationHint(),
		"storage_blocked_locations": genhelpers.StorageLocationHint(),
	},
	"StorageIntegrationGcs": {
		"storage_allowed_locations": genhelpers.StorageLocationHint(),
		"storage_blocked_locations": genhelpers.StorageLocationHint(),
	},
	"StorageLifecyclePolicy": {
		"archive_tier": genhelpers.EnumHint("StorageLifecyclePolicyArchiveTier"),
	},
	"StreamOnDirectoryTable": {
		"stream_type": genhelpers.EnumHint("StreamSourceType"),
	},
	"StreamOnExternalTable": {
		"stream_type": genhelpers.EnumHint("StreamSourceType"),
	},
	"StreamOnTable": {
		"stream_type": genhelpers.EnumHint("StreamSourceType"),
	},
	"StreamOnView": {
		"stream_type": genhelpers.EnumHint("StreamSourceType"),
	},
	"Streamlit": {
		"external_access_integrations": genhelpers.IdentifierHint("AccountObjectIdentifier"),
	},
	"Tag": {
		"propagate":        genhelpers.EnumHint("TagPropagation"),
		"masking_policies": genhelpers.IdentifierHint("SchemaObjectIdentifier"),
	},
	"TagAssociation": {
		"object_type":        genhelpers.EnumHint("ObjectType"),
		"object_identifiers": genhelpers.IdentifierHint("ObjectIdentifier"),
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
	"User": userResourceSdkTypes(),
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

// userResourceSdkTypes are the attributes of the user resource: the common ones and the user type, which the service users do not have.
func userResourceSdkTypes() map[string]genhelpers.SdkTypeHint {
	hints := userSdkTypes()
	hints["user_type"] = genhelpers.EnumHint("UserType")
	return hints
}
