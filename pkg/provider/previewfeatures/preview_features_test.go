package previewfeatures

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_StringToFeature(t *testing.T) {
	type test struct {
		input string
		want  feature
	}

	valid := []test{
		// Case insensitive.
		{input: "SNOWFLAKE_CURRENT_ACCOUNT_DATASOURCE", want: CurrentAccountDatasource},

		// Supported Values.
		{input: "snowflake_account_authentication_policy_attachment_resource", want: AccountAuthenticationPolicyAttachmentResource},
		{input: "snowflake_account_password_policy_attachment_resource", want: AccountPasswordPolicyAttachmentResource},
		{input: "snowflake_account_session_policy_attachment_resource", want: AccountSessionPolicyAttachmentResource},
		{input: "snowflake_aggregation_policies_datasource", want: AggregationPoliciesDatasource},
		{input: "snowflake_aggregation_policy_resource", want: AggregationPolicyResource},
		{input: "snowflake_alert_resource", want: AlertResource},
		{input: "snowflake_alerts_datasource", want: AlertsDatasource},
		{input: "snowflake_api_integrations_datasource", want: ApiIntegrationsDatasource},
		{input: "snowflake_api_integration_resource", want: ApiIntegrationResource},
		{input: "snowflake_api_integration_amazon_api_gateway_resource", want: ApiIntegrationAmazonApiGatewayResource},
		{input: "snowflake_api_integration_azure_api_management_resource", want: ApiIntegrationAzureApiManagementResource},
		{input: "snowflake_api_integration_external_mcp_dynamic_client_resource", want: ApiIntegrationExternalMcpDynamicClientResource},
		{input: "snowflake_api_integration_external_mcp_oauth2_resource", want: ApiIntegrationExternalMcpOAuth2Resource},
		{input: "snowflake_api_integration_git_repository_github_app_resource", want: ApiIntegrationGitRepositoryGithubAppResource},
		{input: "snowflake_api_integration_git_repository_oauth2_resource", want: ApiIntegrationGitRepositoryOauth2Resource},
		{input: "snowflake_api_integration_git_repository_private_link_resource", want: ApiIntegrationGitRepositoryPrivateLinkResource},
		{input: "snowflake_api_integration_git_repository_token_resource", want: ApiIntegrationGitRepositoryTokenResource},
		{input: "snowflake_api_integration_google_cloud_api_gateway_resource", want: ApiIntegrationGoogleCloudApiGatewayResource},
		{input: "snowflake_authentication_policy_resource", want: AuthenticationPolicyResource},
		{input: "snowflake_authentication_policies_datasource", want: AuthenticationPoliciesDatasource},
		{input: "snowflake_backup_policies_datasource", want: BackupPoliciesDatasource},
		{input: "snowflake_backup_policy_resource", want: BackupPolicyResource},
		{input: "snowflake_backup_set_resource", want: BackupSetResource},
		{input: "snowflake_backup_sets_datasource", want: BackupSetsDatasource},
		{input: "snowflake_code_bundle_resource", want: CodeBundleResource},
		{input: "snowflake_code_bundles_datasource", want: CodeBundlesDatasource},
		{input: "snowflake_catalog_integration_aws_glue_resource", want: CatalogIntegrationAwsGlueResource},
		{input: "snowflake_catalog_integration_object_storage_resource", want: CatalogIntegrationObjectStorageResource},
		{input: "snowflake_catalog_integration_open_catalog_resource", want: CatalogIntegrationOpenCatalogResource},
		{input: "snowflake_catalog_integration_iceberg_rest_resource", want: CatalogIntegrationIcebergRestResource},
		{input: "snowflake_catalog_integrations_datasource", want: CatalogIntegrationsDatasource},
		{input: "snowflake_compute_pool_resource", want: ComputePoolResource},
		{input: "snowflake_compute_pools_datasource", want: ComputePoolsDatasource},
		{input: "snowflake_cortex_agent_resource", want: CortexAgentResource},
		{input: "snowflake_cortex_agents_datasource", want: CortexAgentsDatasource},
		{input: "snowflake_cortex_search_service_resource", want: CortexSearchServiceResource},
		{input: "snowflake_cortex_search_services_datasource", want: CortexSearchServicesDatasource},
		{input: "snowflake_current_account_resource", want: CurrentAccountResource},
		{input: "snowflake_current_account_datasource", want: CurrentAccountDatasource},
		{input: "snowflake_current_organization_account_resource", want: CurrentOrganizationAccountResource},
		{input: "snowflake_data_movement_policies_datasource", want: DataMovementPoliciesDatasource},
		{input: "snowflake_data_movement_policy_resource", want: DataMovementPolicyResource},
		{input: "snowflake_data_movement_rule_resource", want: DataMovementRuleResource},
		{input: "snowflake_data_movement_rules_datasource", want: DataMovementRulesDatasource},
		{input: "snowflake_database_datasource", want: DatabaseDatasource},
		{input: "snowflake_database_role_datasource", want: DatabaseRoleDatasource},
		{input: "snowflake_dbt_project_resource", want: DbtProjectResource},
		{input: "snowflake_dbt_projects_datasource", want: DbtProjectsDatasource},
		{input: "snowflake_dcm_project_resource", want: DcmProjectResource},
		{input: "snowflake_dcm_projects_datasource", want: DcmProjectsDatasource},
		{input: "snowflake_dynamic_table_resource", want: DynamicTableResource},
		{input: "snowflake_dynamic_tables_datasource", want: DynamicTablesDatasource},
		{input: "snowflake_email_notification_integration_resource", want: EmailNotificationIntegrationResource},
		{input: "snowflake_external_access_integration_resource", want: ExternalAccessIntegrationResource},
		{input: "snowflake_external_access_integrations_datasource", want: ExternalAccessIntegrationsDatasource},
		{input: "snowflake_stage_external_azure_resource", want: ExternalAzureStageResource},
		{input: "snowflake_external_function_resource", want: ExternalFunctionResource},
		{input: "snowflake_external_functions_datasource", want: ExternalFunctionsDatasource},
		{input: "snowflake_stage_external_gcs_resource", want: ExternalGcsStageResource},
		{input: "snowflake_stage_external_s3_resource", want: ExternalS3StageResource},
		{input: "snowflake_stage_external_s3_compatible_resource", want: ExternalS3CompatibleStageResource},
		{input: "snowflake_external_table_resource", want: ExternalTableResource},
		{input: "snowflake_external_tables_datasource", want: ExternalTablesDatasource},
		{input: "snowflake_external_volume_resource", want: ExternalVolumeResource},
		{input: "snowflake_external_volumes_datasource", want: ExternalVolumesDatasource},
		{input: "snowflake_failover_group_resource", want: FailoverGroupResource},
		{input: "snowflake_failover_groups_datasource", want: FailoverGroupsDatasource},
		{input: "snowflake_feature_policies_datasource", want: FeaturePoliciesDatasource},
		{input: "snowflake_feature_policy_resource", want: FeaturePolicyResource},
		{input: "snowflake_file_format_resource", want: FileFormatResource},
		{input: "snowflake_file_format_avro_resource", want: FileFormatAvroResource},
		{input: "snowflake_file_format_csv_resource", want: FileFormatCsvResource},
		{input: "snowflake_file_format_json_resource", want: FileFormatJsonResource},
		{input: "snowflake_file_format_parquet_resource", want: FileFormatParquetResource},
		{input: "snowflake_file_format_xml_resource", want: FileFormatXmlResource},
		{input: "snowflake_file_formats_datasource", want: FileFormatsDatasource},
		{input: "snowflake_function_java_resource", want: FunctionJavaResource},
		{input: "snowflake_function_javascript_resource", want: FunctionJavascriptResource},
		{input: "snowflake_function_python_resource", want: FunctionPythonResource},
		{input: "snowflake_function_scala_resource", want: FunctionScalaResource},
		{input: "snowflake_function_sql_resource", want: FunctionSqlResource},
		{input: "snowflake_functions_datasource", want: FunctionsDatasource},
		{input: "snowflake_git_repository_resource", want: GitRepositoryResource},
		{input: "snowflake_git_repositories_datasource", want: GitRepositoriesDatasource},
		{input: "snowflake_hybrid_table_resource", want: HybridTableResource},
		{input: "snowflake_hybrid_tables_datasource", want: HybridTablesDatasource},
		{input: "snowflake_iceberg_table_from_delta_files_resource", want: IcebergTableFromDeltaFilesResource},
		{input: "snowflake_iceberg_table_from_files_resource", want: IcebergTableFromFilesResource},
		{input: "snowflake_iceberg_table_from_aws_glue_resource", want: IcebergTableFromAwsGlueResource},
		{input: "snowflake_iceberg_table_from_rest_resource", want: IcebergTableFromRestResource},
		{input: "snowflake_iceberg_tables_datasource", want: IcebergTablesDatasource},
		{input: "snowflake_image_repository_resource", want: ImageRepositoryResource},
		{input: "snowflake_image_repositories_datasource", want: ImageRepositoriesDatasource},
		{input: "snowflake_ingress_policies_datasource", want: IngressPoliciesDatasource},
		{input: "snowflake_ingress_policy_resource", want: IngressPolicyResource},
		{input: "snowflake_intelligence_cortex_agent_attachment_resource", want: IntelligenceCortexAgentAttachmentResource},
		{input: "snowflake_stage_internal_resource", want: InternalStageResource},
		{input: "snowflake_job_service_resource", want: JobServiceResource},
		{input: "snowflake_join_policies_datasource", want: JoinPoliciesDatasource},
		{input: "snowflake_join_policy_resource", want: JoinPolicyResource},
		{input: "snowflake_listing_resource", want: ListingResource},
		{input: "snowflake_listings_datasource", want: ListingsDatasource},
		{input: "snowflake_maintenance_policies_datasource", want: MaintenancePoliciesDatasource},
		{input: "snowflake_maintenance_policy_resource", want: MaintenancePolicyResource},
		{input: "snowflake_managed_account_resource", want: ManagedAccountResource},
		{input: "snowflake_materialized_view_resource", want: MaterializedViewResource},
		{input: "snowflake_materialized_views_datasource", want: MaterializedViewsDatasource},
		{input: "snowflake_mcp_server_resource", want: McpServerResource},
		{input: "snowflake_mcp_servers_datasource", want: McpServersDatasource},
		{input: "snowflake_network_policy_attachment_resource", want: NetworkPolicyAttachmentResource},
		{input: "snowflake_network_rule_resource", want: NetworkRuleResource},
		{input: "snowflake_network_rules_datasource", want: NetworkRulesDatasource},
		{input: "snowflake_notebook_resource", want: NotebookResource},
		{input: "snowflake_notebooks_datasource", want: NotebooksDatasource},
		{input: "snowflake_notification_integration_resource", want: NotificationIntegrationResource},
		{input: "snowflake_notification_integration_email_resource", want: NotificationIntegrationEmailResource},
		{input: "snowflake_notification_integration_inbound_azure_storage_queue_resource", want: NotificationIntegrationInboundAzureStorageQueueResource},
		{input: "snowflake_notification_integration_inbound_gcp_pubsub_resource", want: NotificationIntegrationInboundGcpPubsubResource},
		{input: "snowflake_notification_integration_inbound_multi_queue_resource", want: NotificationIntegrationInboundMultiQueueResource},
		{input: "snowflake_notification_integration_outbound_aws_sns_resource", want: NotificationIntegrationOutboundAwsSnsResource},
		{input: "snowflake_notification_integration_outbound_azure_event_grid_resource", want: NotificationIntegrationOutboundAzureEventGridResource},
		{input: "snowflake_notification_integration_outbound_gcp_pubsub_resource", want: NotificationIntegrationOutboundGcpPubsubResource},
		{input: "snowflake_notification_integration_webhook_resource", want: NotificationIntegrationWebhookResource},
		{input: "snowflake_notification_integrations_datasource", want: NotificationIntegrationsDatasource},
		{input: "snowflake_object_parameter_resource", want: ObjectParameterResource},
		{input: "snowflake_openflow_connector_definitions_datasource", want: OpenflowConnectorDefinitionsDatasource},
		{input: "snowflake_openflow_connector_resource", want: OpenflowConnectorResource},
		{input: "snowflake_openflow_connectors_datasource", want: OpenflowConnectorsDatasource},
		{input: "snowflake_openflow_deployment_byoc_resource", want: OpenflowDeploymentByocResource},
		{input: "snowflake_openflow_deployment_snowflake_managed_resource", want: OpenflowDeploymentSnowflakeManagedResource},
		{input: "snowflake_openflow_deployments_datasource", want: OpenflowDeploymentsDatasource},
		{input: "snowflake_openflow_runtime_resource", want: OpenflowRuntimeResource},
		{input: "snowflake_openflow_runtimes_datasource", want: OpenflowRuntimesDatasource},
		{input: "snowflake_packages_policies_datasource", want: PackagesPoliciesDatasource},
		{input: "snowflake_packages_policy_resource", want: PackagesPolicyResource},
		{input: "snowflake_organization_listing_resource", want: OrganizationListingResource},
		{input: "snowflake_password_policies_datasource", want: PasswordPoliciesDatasource},
		{input: "snowflake_password_policy_resource", want: PasswordPolicyResource},
		{input: "snowflake_pipe_resource", want: PipeResource},
		{input: "snowflake_pipes_datasource", want: PipesDatasource},
		// {input: "snowflake_postgres_fork_resource", want: PostgresForkResource},
		// {input: "snowflake_postgres_instance_resource", want: PostgresInstanceResource},
		{input: "snowflake_postgres_mirror_resource", want: PostgresMirrorResource},
		{input: "snowflake_postgres_mirrors_datasource", want: PostgresMirrorsDatasource},
		{input: "snowflake_privacy_policies_datasource", want: PrivacyPoliciesDatasource},
		{input: "snowflake_privacy_policy_resource", want: PrivacyPolicyResource},
		{input: "snowflake_procedure_java_resource", want: ProcedureJavaResource},
		{input: "snowflake_procedure_javascript_resource", want: ProcedureJavascriptResource},
		{input: "snowflake_procedure_python_resource", want: ProcedurePythonResource},
		{input: "snowflake_procedure_scala_resource", want: ProcedureScalaResource},
		{input: "snowflake_procedure_sql_resource", want: ProcedureSqlResource},
		{input: "snowflake_procedures_datasource", want: ProceduresDatasource},
		{input: "snowflake_projection_policies_datasource", want: ProjectionPoliciesDatasource},
		{input: "snowflake_projection_policy_resource", want: ProjectionPolicyResource},
		{input: "snowflake_replication_group_resource", want: ReplicationGroupResource},
		{input: "snowflake_failover_group_secondary_resource", want: FailoverGroupSecondaryResource},
		{input: "snowflake_replication_group_secondary_resource", want: ReplicationGroupSecondaryResource},
		{input: "snowflake_replication_groups_datasource", want: ReplicationGroupsDatasource},
		{input: "snowflake_current_role_datasource", want: CurrentRoleDatasource},
		{input: "snowflake_semantic_view_resource", want: SemanticViewResource},
		{input: "snowflake_semantic_views_datasource", want: SemanticViewDatasource},
		{input: "snowflake_session_policies_datasource", want: SessionPoliciesDatasource},
		{input: "snowflake_session_policy_resource", want: SessionPolicyResource},
		{input: "snowflake_service_resource", want: ServiceResource},
		{input: "snowflake_services_datasource", want: ServicesDatasource},
		{input: "snowflake_sequence_resource", want: SequenceResource},
		{input: "snowflake_sequences_datasource", want: SequencesDatasource},
		{input: "snowflake_share_resource", want: ShareResource},
		{input: "snowflake_shares_datasource", want: SharesDatasource},
		{input: "snowflake_parameters_datasource", want: ParametersDatasource},
		{input: "snowflake_stage_resource", want: StageResource},
		{input: "snowflake_stages_datasource", want: StagesDatasource},
		{input: "snowflake_storage_integration_resource", want: StorageIntegrationResource},
		{input: "snowflake_storage_integration_aws_resource", want: StorageIntegrationAwsResource},
		{input: "snowflake_storage_integration_azure_resource", want: StorageIntegrationAzureResource},
		{input: "snowflake_storage_integration_gcs_resource", want: StorageIntegrationGcsResource},
		{input: "snowflake_storage_integrations_datasource", want: StorageIntegrationsDatasource},
		{input: "snowflake_storage_lifecycle_policy_resource", want: StorageLifecyclePolicyResource},
		{input: "snowflake_storage_lifecycle_policies_datasource", want: StorageLifecyclePoliciesDatasource},
		{input: "snowflake_system_generate_scim_access_token_datasource", want: SystemGenerateSCIMAccessTokenDatasource},
		{input: "snowflake_system_get_aws_sns_iam_policy_datasource", want: SystemGetAWSSNSIAMPolicyDatasource},
		{input: "snowflake_system_get_privatelink_config_datasource", want: SystemGetPrivateLinkConfigDatasource},
		{input: "snowflake_system_get_snowflake_egress_ip_ranges_datasource", want: SystemGetSnowflakeEgressIpRangesDatasource},
		{input: "snowflake_system_get_snowflake_platform_info_datasource", want: SystemGetSnowflakePlatformInfoDatasource},
		{input: "snowflake_table_resource", want: TableResource},
		{input: "snowflake_tables_datasource", want: TablesDatasource},
		{input: "snowflake_table_column_masking_policy_application_resource", want: TableColumnMaskingPolicyApplicationResource},
		{input: "snowflake_table_constraint_resource", want: TableConstraintResource},
		{input: "snowflake_table_storage_lifecycle_policy_attachment_resource", want: TableStorageLifecyclePolicyAttachmentResource},
		{input: "snowflake_user_authentication_policy_attachment_resource", want: UserAuthenticationPolicyAttachmentResource},
		{input: "snowflake_user_public_keys_resource", want: UserPublicKeysResource},
		{input: "snowflake_user_password_policy_attachment_resource", want: UserPasswordPolicyAttachmentResource},
		{input: "snowflake_user_session_policy_attachment_resource", want: UserSessionPolicyAttachmentResource},
		{input: "snowflake_user_programmatic_access_token_resource", want: UserProgrammaticAccessTokenResource},
		{input: "snowflake_user_programmatic_access_tokens_datasource", want: UserProgrammaticAccessTokensDatasource},
		{input: "snowflake_warehouse_adaptive_resource", want: WarehouseAdaptiveResource},
		{input: "snowflake_warehouse_interactive_resource", want: WarehouseInteractiveResource},
	}

	invalid := []test{
		{input: ""},
		{input: "foo"},
	}

	for _, tc := range valid {
		t.Run(tc.input, func(t *testing.T) {
			got, err := StringToFeature(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}

	for _, tc := range invalid {
		t.Run(tc.input, func(t *testing.T) {
			_, err := StringToFeature(tc.input)
			require.ErrorContains(t, err, "invalid feature")
		})
	}
}

func Test_GetPromotedFeatures(t *testing.T) {
	type test struct {
		enabledList []string
		expected    []string
	}

	promotedFeature1 := string(GitRepositoryResource)
	promotedFeature2 := string(GitRepositoriesDatasource)
	previewFeature1 := string(TableResource)
	previewFeature2 := string(TablesDatasource)

	previewOnly := []string{previewFeature1, previewFeature2}
	promotedOnly := []string{promotedFeature1, promotedFeature2}
	mixed1 := []string{promotedFeature1, previewFeature2, promotedFeature2}
	mixed2 := []string{previewFeature1, promotedFeature1, previewFeature2}
	var empty []string

	valid := []test{
		{enabledList: nil, expected: empty},
		{enabledList: empty, expected: empty},
		{enabledList: previewOnly, expected: empty},
		{enabledList: promotedOnly, expected: promotedOnly},
		{enabledList: mixed1, expected: promotedOnly},
		{enabledList: mixed2, expected: []string{promotedFeature1}},
	}

	for _, tc := range valid {
		t.Run(fmt.Sprintf("Enabled list: %v, expected promoted list: %v", tc.enabledList, tc.expected), func(t *testing.T) {
			promoted := GetPromotedFeatures(tc.enabledList)
			require.ElementsMatch(t, tc.expected, promoted)
		})
	}
}

func Test_IsPromotedFeature(t *testing.T) {
	type test struct {
		input    string
		expected bool
	}

	promotedFeature1 := string(GitRepositoryResource)
	previewFeature1 := string(TableResource)
	unknownFeature := string(TableResource)

	valid := []test{
		{input: promotedFeature1, expected: true},
		{input: previewFeature1, expected: false},
		{input: unknownFeature, expected: false},
		{input: "", expected: false},
	}

	for _, tc := range valid {
		t.Run(fmt.Sprintf("Feature: %s, expected: %t", tc.input, tc.expected), func(t *testing.T) {
			got := IsPromotedFeature(tc.input)
			require.Equal(t, tc.expected, got)
		})
	}
}
