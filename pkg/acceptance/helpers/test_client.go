package helpers

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

type AccountInformation interface {
	GetAccountLocator() string
}

type TestClient struct {
	context *TestClientContext

	Ids *IdsGenerator
	AccountInformation

	Account                      *AccountClient
	AggregationPolicy            *AggregationPolicyClient
	Alert                        *AlertClient
	ApiIntegration               *ApiIntegrationClient
	Application                  *ApplicationClient
	ApplicationPackage           *ApplicationPackageClient
	AuthenticationPolicy         *AuthenticationPolicyClient
	BackupPolicy                 *BackupPolicyClient
	BackupSet                    *BackupSetClient
	BcrBundles                   *BcrBundlesClient
	Budget                       *BudgetClient
	ComputePool                  *ComputePoolClient
	Connection                   *ConnectionClient
	Contact                      *ContactClient
	Context                      *ContextClient
	CortexAgent                  *AgentClient
	CortexSearchService          *CortexSearchServiceClient
	CatalogIntegration           *CatalogIntegrationClient
	CodeBundle                   *CodeBundleClient
	Database                     *DatabaseClient
	DatabaseRole                 *DatabaseRoleClient
	DataMetricFunctionClient     *DataMetricFunctionClient
	DataMovementRule             *DataMovementRuleClient
	DcmProject                   *DcmProjectClient
	DbtProject                   *DbtProjectClient
	DataMetricFunctionReferences *DataMetricFunctionReferencesClient
	DynamicTable                 *DynamicTableClient
	EventTable                   *EventTableClient
	ExternalAccessIntegration    *ExternalAccessIntegrationClient
	ExternalFunction             *ExternalFunctionClient
	ExternalTable                *ExternalTableClient
	ExternalVolume               *ExternalVolumeClient
	Experiment                   *ExperimentClient
	FailoverGroup                *FailoverGroupClient
	FeaturePolicy                *FeaturePolicyClient
	FileFormat                   *FileFormatClient
	Function                     *FunctionClient
	Gateway                      *GatewayClient
	GitRepository                *GitRepositoryClient
	Grant                        *GrantClient
	HybridTable                  *HybridTableClient
	IcebergTable                 *IcebergTableClient
	ImageRepository              *ImageRepositoryClient
	IngressPolicy                *IngressPolicyClient
	InformationSchema            *InformationSchemaClient
	JoinPolicy                   *JoinPolicyClient
	Listing                      *ListingClient
	MaskingPolicy                *MaskingPolicyClient
	MaterializedView             *MaterializedViewClient
	McpServer                    *McpServerClient
	NetworkPolicy                *NetworkPolicyClient
	NetworkRule                  *NetworkRuleClient
	NotificationIntegration      *NotificationIntegrationClient
	OpenflowConnector            *OpenflowConnectorClient
	OpenflowConnectorDefinition  *OpenflowConnectorDefinitionClient
	OpenflowDeployment           *OpenflowDeploymentClient
	OpenflowRuntime              *OpenflowRuntimeClient
	OrganizationAccount          *OrganizationAccountClient
	PackagesPolicy               *PackagesPolicyClient
	Parameter                    *ParameterClient
	PasswordPolicy               *PasswordPolicyClient
	Pipe                         *PipeClient
	PostgresInstance             *PostgresInstanceClient
	PostgresMirror               *PostgresMirrorClient
	PrivacyPolicy                *PrivacyPolicyClient
	Procedure                    *ProcedureClient
	ProjectionPolicy             *ProjectionPolicyClient
	DataMovementPolicy           *DataMovementPolicyClient
	MaintenancePolicy            *MaintenancePolicyClient
	PolicyReferences             *PolicyReferencesClient
	Quota                        *QuotaClient
	ReplicationGroup             *ReplicationGroupClient
	ResourceMonitor              *ResourceMonitorClient
	Role                         *RoleClient
	RowAccessPolicy              *RowAccessPolicyClient
	Schema                       *SchemaClient
	Secret                       *SecretClient
	SecurityIntegration          *SecurityIntegrationClient
	Service                      *ServiceClient
	Sequence                     *SequenceClient
	SessionPolicy                *SessionPolicyClient
	Share                        *ShareClient
	SemanticView                 *SemanticViewClient
	Snapshot                     *SnapshotClient
	SnowflakeDefaults            *SnowflakeDefaultsClient
	SnowflakeIntelligence        *SnowflakeIntelligenceClient
	Stage                        *StageClient
	StorageIntegration           *StorageIntegrationClient
	StorageLifecyclePolicy       *StorageLifecyclePolicyClient
	Stream                       *StreamClient
	Streamlit                    *StreamlitClient
	Table                        *TableClient
	Tag                          *TagClient
	Task                         *TaskClient
	User                         *UserClient
	View                         *ViewClient
	Warehouse                    *WarehouseClient
	Workspace                    *WorkspaceClient
}

func NewTestClient(
	c *sdk.Client,
	database string,
	schema string,
	warehouse string,
	testObjectSuffix string,
	snowflakeEnvironment testenvs.SnowflakeEnvironment,
) *TestClient {
	context := &TestClientContext{
		client:               c,
		database:             database,
		schema:               schema,
		warehouse:            warehouse,
		testObjectSuffix:     testObjectSuffix,
		snowflakeEnvironment: snowflakeEnvironment,
	}

	idsGenerator := NewIdsGenerator(context)
	return &TestClient{
		context: context,

		Ids:                idsGenerator,
		AccountInformation: context.client,

		Account:                      NewAccountClient(context, idsGenerator),
		AggregationPolicy:            NewAggregationPolicyClient(context, idsGenerator),
		Alert:                        NewAlertClient(context, idsGenerator),
		ApiIntegration:               NewApiIntegrationClient(context, idsGenerator),
		Application:                  NewApplicationClient(context, idsGenerator),
		ApplicationPackage:           NewApplicationPackageClient(context, idsGenerator),
		AuthenticationPolicy:         NewAuthenticationPolicyClient(context, idsGenerator),
		BackupPolicy:                 NewBackupPolicyClient(context, idsGenerator),
		BackupSet:                    NewBackupSetClient(context, idsGenerator),
		BcrBundles:                   NewBcrBundlesClient(context),
		Budget:                       NewBudgetClient(context, idsGenerator),
		ComputePool:                  NewComputePoolClient(context, idsGenerator),
		Connection:                   NewConnectionClient(context, idsGenerator),
		Contact:                      NewContactClient(context, idsGenerator),
		Context:                      NewContextClient(context),
		CortexAgent:                  NewAgentClient(context, idsGenerator),
		CortexSearchService:          NewCortexSearchServiceClient(context, idsGenerator),
		CatalogIntegration:           NewCatalogIntegrationClient(context, idsGenerator),
		CodeBundle:                   NewCodeBundleClient(context, idsGenerator),
		Database:                     NewDatabaseClient(context, idsGenerator),
		DatabaseRole:                 NewDatabaseRoleClient(context, idsGenerator),
		DataMetricFunctionClient:     NewDataMetricFunctionClient(context, idsGenerator),
		DataMovementRule:             NewDataMovementRuleClient(context, idsGenerator),
		DcmProject:                   NewDcmProjectClient(context, idsGenerator),
		DbtProject:                   NewDbtProjectClient(context, idsGenerator),
		DataMetricFunctionReferences: NewDataMetricFunctionReferencesClient(context),
		DynamicTable:                 NewDynamicTableClient(context, idsGenerator),
		EventTable:                   NewEventTableClient(context, idsGenerator),
		ExternalAccessIntegration:    NewExternalAccessIntegrationClient(context, idsGenerator),
		ExternalFunction:             NewExternalFunctionClient(context, idsGenerator),
		ExternalTable:                NewExternalTableClient(context, idsGenerator),
		ExternalVolume:               NewExternalVolumeClient(context, idsGenerator),
		Experiment:                   NewExperimentClient(context, idsGenerator),
		FailoverGroup:                NewFailoverGroupClient(context, idsGenerator),
		FeaturePolicy:                NewFeaturePolicyClient(context, idsGenerator),
		FileFormat:                   NewFileFormatClient(context, idsGenerator),
		Function:                     NewFunctionClient(context, idsGenerator),
		Gateway:                      NewGatewayClient(context, idsGenerator),
		GitRepository:                NewGitRepositoryClient(context, idsGenerator),
		Grant:                        NewGrantClient(context, idsGenerator),
		HybridTable:                  NewHybridTableClient(context, idsGenerator),
		IcebergTable:                 NewIcebergTableClient(context, idsGenerator),
		ImageRepository:              NewImageRepositoryClient(context, idsGenerator),
		IngressPolicy:                NewIngressPolicyClient(context, idsGenerator),
		InformationSchema:            NewInformationSchemaClient(context, idsGenerator),
		JoinPolicy:                   NewJoinPolicyClient(context, idsGenerator),
		Listing:                      NewListingClient(context, idsGenerator),
		MaskingPolicy:                NewMaskingPolicyClient(context, idsGenerator),
		MaterializedView:             NewMaterializedViewClient(context, idsGenerator),
		McpServer:                    NewMcpServerClient(context, idsGenerator),
		NetworkPolicy:                NewNetworkPolicyClient(context, idsGenerator),
		NetworkRule:                  NewNetworkRuleClient(context, idsGenerator),
		NotificationIntegration:      NewNotificationIntegrationClient(context, idsGenerator),
		OpenflowConnector:            NewOpenflowConnectorClient(context, idsGenerator),
		OpenflowConnectorDefinition:  NewOpenflowConnectorDefinitionClient(context, idsGenerator),
		OpenflowDeployment:           NewOpenflowDeploymentClient(context, idsGenerator),
		OpenflowRuntime:              NewOpenflowRuntimeClient(context, idsGenerator),
		OrganizationAccount:          NewOrganizationAccountClient(context, idsGenerator),
		PackagesPolicy:               NewPackagesPolicyClient(context, idsGenerator),
		Parameter:                    NewParameterClient(context),
		PasswordPolicy:               NewPasswordPolicyClient(context, idsGenerator),
		Pipe:                         NewPipeClient(context, idsGenerator),
		PostgresInstance:             NewPostgresInstanceClient(context, idsGenerator),
		PostgresMirror:               NewPostgresMirrorClient(context, idsGenerator),
		PrivacyPolicy:                NewPrivacyPolicyClient(context, idsGenerator),
		Procedure:                    NewProcedureClient(context, idsGenerator),
		ProjectionPolicy:             NewProjectionPolicyClient(context, idsGenerator),
		DataMovementPolicy:           NewDataMovementPolicyClient(context, idsGenerator),
		MaintenancePolicy:            NewMaintenancePolicyClient(context, idsGenerator),
		PolicyReferences:             NewPolicyReferencesClient(context),
		Quota:                        NewQuotaClient(context, idsGenerator),
		ReplicationGroup:             NewReplicationGroupClient(context, idsGenerator),
		ResourceMonitor:              NewResourceMonitorClient(context, idsGenerator),
		Role:                         NewRoleClient(context, idsGenerator),
		RowAccessPolicy:              NewRowAccessPolicyClient(context, idsGenerator),
		Schema:                       NewSchemaClient(context, idsGenerator),
		Secret:                       NewSecretClient(context, idsGenerator),
		SecurityIntegration:          NewSecurityIntegrationClient(context, idsGenerator),
		SemanticView:                 NewSemanticViewClient(context, idsGenerator),
		Snapshot:                     NewSnapshotClient(context, idsGenerator),
		SnowflakeDefaults:            NewSnowflakeDefaultsClient(context),
		SnowflakeIntelligence:        NewSnowflakeIntelligenceClient(context, idsGenerator),
		Service:                      NewServiceClient(context, idsGenerator),
		Sequence:                     NewSequenceClient(context, idsGenerator),
		SessionPolicy:                NewSessionPolicyClient(context, idsGenerator),
		Share:                        NewShareClient(context, idsGenerator),
		Stage:                        NewStageClient(context, idsGenerator),
		StorageIntegration:           NewStorageIntegrationClient(context, idsGenerator),
		StorageLifecyclePolicy:       NewStorageLifecyclePolicyClient(context, idsGenerator),
		Stream:                       NewStreamClient(context, idsGenerator),
		Streamlit:                    NewStreamlitClient(context, idsGenerator),
		Table:                        NewTableClient(context, idsGenerator),
		Tag:                          NewTagClient(context, idsGenerator),
		Task:                         NewTaskClient(context, idsGenerator),
		User:                         NewUserClient(context, idsGenerator),
		View:                         NewViewClient(context, idsGenerator),
		Warehouse:                    NewWarehouseClient(context, idsGenerator),
		Workspace:                    NewWorkspaceClient(context, idsGenerator),
	}
}

type TestClientContext struct {
	client               *sdk.Client
	database             string
	schema               string
	warehouse            string
	testObjectSuffix     string
	snowflakeEnvironment testenvs.SnowflakeEnvironment
}
