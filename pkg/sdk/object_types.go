package sdk

import (
	"fmt"
	"slices"
	"strings"
)

// Object bundles together the object type and name. Its used for DDL statements.
type Object struct {
	ObjectType ObjectType       `ddl:"keyword"`
	Name       ObjectIdentifier `ddl:"identifier"`
}

// ObjectType is the type of object.
type ObjectType string

const (
	ObjectTypeAccount                ObjectType = "ACCOUNT"
	ObjectTypeManagedAccount         ObjectType = "MANAGED ACCOUNT"
	ObjectTypeUser                   ObjectType = "USER"
	ObjectTypeDatabaseRole           ObjectType = "DATABASE ROLE"
	ObjectTypeDataset                ObjectType = "DATASET"
	ObjectTypeDbtProject             ObjectType = "DBT PROJECT"
	ObjectTypeRole                   ObjectType = "ROLE"
	ObjectTypeIntegration            ObjectType = "INTEGRATION"
	ObjectTypeNetworkPolicy          ObjectType = "NETWORK POLICY"
	ObjectTypePasswordPolicy         ObjectType = "PASSWORD POLICY"
	ObjectTypeSessionPolicy          ObjectType = "SESSION POLICY"
	ObjectTypePrivacyPolicy          ObjectType = "PRIVACY POLICY"
	ObjectTypeReplicationGroup       ObjectType = "REPLICATION GROUP"
	ObjectTypeFailoverGroup          ObjectType = "FAILOVER GROUP"
	ObjectTypeConnection             ObjectType = "CONNECTION"
	ObjectTypeParameter              ObjectType = "PARAMETER"
	ObjectTypeWarehouse              ObjectType = "WAREHOUSE"
	ObjectTypeResourceMonitor        ObjectType = "RESOURCE MONITOR"
	ObjectTypeDatabase               ObjectType = "DATABASE"
	ObjectTypeSchema                 ObjectType = "SCHEMA"
	ObjectTypeShare                  ObjectType = "SHARE"
	ObjectTypeTable                  ObjectType = "TABLE"
	ObjectTypeDynamicTable           ObjectType = "DYNAMIC TABLE"
	ObjectTypeInteractiveTable       ObjectType = "INTERACTIVE TABLE"
	ObjectTypeCortexSearchService    ObjectType = "CORTEX SEARCH SERVICE"
	ObjectTypeExternalTable          ObjectType = "EXTERNAL TABLE"
	ObjectTypeEventTable             ObjectType = "EVENT TABLE"
	ObjectTypeView                   ObjectType = "VIEW"
	ObjectTypeMaterializedView       ObjectType = "MATERIALIZED VIEW"
	ObjectTypeSequence               ObjectType = "SEQUENCE"
	ObjectTypeSnapshot               ObjectType = "SNAPSHOT"
	ObjectTypeSnapshotPolicy         ObjectType = "SNAPSHOT POLICY"
	ObjectTypeSnapshotSet            ObjectType = "SNAPSHOT SET"
	ObjectTypeFunction               ObjectType = "FUNCTION"
	ObjectTypeExternalFunction       ObjectType = "EXTERNAL FUNCTION"
	ObjectTypeProcedure              ObjectType = "PROCEDURE"
	ObjectTypeStream                 ObjectType = "STREAM"
	ObjectTypeTask                   ObjectType = "TASK"
	ObjectTypeMaskingPolicy          ObjectType = "MASKING POLICY"
	ObjectTypeRowAccessPolicy        ObjectType = "ROW ACCESS POLICY"
	ObjectTypeTag                    ObjectType = "TAG"
	ObjectTypeSecret                 ObjectType = "SECRET"
	ObjectTypeStage                  ObjectType = "STAGE"
	ObjectTypeFileFormat             ObjectType = "FILE FORMAT"
	ObjectTypePipe                   ObjectType = "PIPE"
	ObjectTypeAlert                  ObjectType = "ALERT"
	ObjectTypeBudget                 ObjectType = "SNOWFLAKE.CORE.BUDGET"
	ObjectTypeQuota                  ObjectType = "SNOWFLAKE.CORE.QUOTA"
	ObjectTypeClassification         ObjectType = "SNOWFLAKE.ML.CLASSIFICATION"
	ObjectTypeApplication            ObjectType = "APPLICATION"
	ObjectTypeApplicationPackage     ObjectType = "APPLICATION PACKAGE"
	ObjectTypeApplicationRole        ObjectType = "APPLICATION ROLE"
	ObjectTypeStreamlit              ObjectType = "STREAMLIT"
	ObjectTypeColumn                 ObjectType = "COLUMN"
	ObjectTypeIcebergTable           ObjectType = "ICEBERG TABLE"
	ObjectTypeJoinPolicy             ObjectType = "JOIN POLICY"
	ObjectTypeDcmProject             ObjectType = "DCM PROJECT"
	ObjectTypeExternalVolume         ObjectType = "EXTERNAL VOLUME"
	ObjectTypeNetworkRule            ObjectType = "NETWORK RULE"
	ObjectTypeNotebook               ObjectType = "NOTEBOOK"
	ObjectTypeNotebookProject        ObjectType = "NOTEBOOK PROJECT"
	ObjectTypeCodeBundle             ObjectType = "CODE BUNDLE"
	ObjectTypePackagesPolicy         ObjectType = "PACKAGES POLICY"
	ObjectTypeComputePool            ObjectType = "COMPUTE POOL"
	ObjectTypePostgresInstance       ObjectType = "POSTGRES INSTANCE"
	ObjectTypeAggregationPolicy      ObjectType = "AGGREGATION POLICY"
	ObjectTypeDataMovementRule       ObjectType = "DATA MOVEMENT RULE"
	ObjectTypeAuthenticationPolicy   ObjectType = "AUTHENTICATION POLICY"
	ObjectTypeHybridTable            ObjectType = "HYBRID TABLE"
	ObjectTypeImageRepository        ObjectType = "IMAGE REPOSITORY"
	ObjectTypeProjectionPolicy       ObjectType = "PROJECTION POLICY"
	ObjectTypeDataMovementPolicy     ObjectType = "DATA MOVEMENT POLICY"
	ObjectTypeMaintenancePolicy      ObjectType = "MAINTENANCE POLICY"
	ObjectTypeFeaturePolicy          ObjectType = "FEATURE POLICY"
	ObjectTypeIngressPolicy          ObjectType = "INGRESS POLICY"
	ObjectTypeDataMetricFunction     ObjectType = "DATA METRIC FUNCTION"
	ObjectTypeGitRepository          ObjectType = "GIT REPOSITORY"
	ObjectTypeModel                  ObjectType = "MODEL"
	ObjectTypeModelMonitor           ObjectType = "MODEL MONITOR"
	ObjectTypeService                ObjectType = "SERVICE"
	ObjectTypeStorageIntegration     ObjectType = "STORAGE INTEGRATION"
	ObjectTypeListing                ObjectType = "LISTING"
	ObjectTypeSemanticView           ObjectType = "SEMANTIC VIEW"
	ObjectTypeOnlineFeatureTable     ObjectType = "ONLINE FEATURE TABLE"
	ObjectTypeExperiment             ObjectType = "EXPERIMENT"
	ObjectTypeAgent                  ObjectType = "AGENT"
	ObjectTypeGateway                ObjectType = "GATEWAY"
	ObjectTypeMcpServer              ObjectType = "MCP SERVER"
	ObjectTypeStorageLifecyclePolicy ObjectType = "STORAGE LIFECYCLE POLICY"
	ObjectTypeWorkspace              ObjectType = "WORKSPACE"
	ObjectTypeOpenflowDeployment     ObjectType = "OPENFLOW DEPLOYMENT"
	ObjectTypeOpenflowRuntime        ObjectType = "OPENFLOW RUNTIME"
	ObjectTypeOpenflowConnector      ObjectType = "OPENFLOW CONNECTOR"
	// ObjectTypeOpenflowConnectorDefinition is a read-only, Snowflake-managed object; it supports only SHOW.
	ObjectTypeOpenflowConnectorDefinition ObjectType = "OPENFLOW CONNECTOR DEFINITION"
	ObjectTypeSnowflakeIntelligence       ObjectType = "SNOWFLAKE INTELLIGENCE"
	ObjectTypeBackupPolicy                ObjectType = "BACKUP POLICY"
	ObjectTypeBackupSet                   ObjectType = "BACKUP SET"
	// ObjectTypeProgrammaticAccessToken is a pseudo-object, as it does not support the usual operations in Snowflake, but it is handled by user functions.
	// Programmatic access tokens do not have grants and cannot be tagged.
	ObjectTypeProgrammaticAccessToken ObjectType = "PROGRAMMATIC ACCESS TOKEN" //nolint:gosec
	// ObjectTypeUserWorkloadIdentityAuthenticationMethod is a pseudo-object, as it does not support the usual operations in Snowflake, but it is handled by user functions.
	// This object does not have grants and cannot be tagged.
	ObjectTypeUserWorkloadIdentityAuthenticationMethod ObjectType = "USER WORKLOAD IDENTITY AUTHENTICATION METHOD" //nolint:gosec
	// ObjectTypeSecurityIntegration is a pseudo-object, only used in object and invoke action assertions.
	// For actual Snowflake operations where object type is needed, ObjectTypeIntegration should be used.
	ObjectTypeSecurityIntegration ObjectType = "SECURITY INTEGRATION"
	// TODO(SNOW-2683939): Remove in the following prs
	ObjectTypeListingDetails ObjectType = "LISTING DETAILS"
	// ObjectTypeApiIntegration, ObjectTypeCatalogIntegration, ObjectTypeExternalAccessIntegration, and ObjectTypeNotificationIntegration are pseudo-objects, only used in object and invoke action assertions.
	// For actual Snowflake operations where object type is needed, ObjectTypeIntegration should be used.
	ObjectTypeApiIntegration            ObjectType = "API INTEGRATION"
	ObjectTypeCatalogIntegration        ObjectType = "CATALOG INTEGRATION"
	ObjectTypeExternalAccessIntegration ObjectType = "EXTERNAL ACCESS INTEGRATION"
	ObjectTypeNotificationIntegration   ObjectType = "NOTIFICATION INTEGRATION"
	// ObjectTypeIcebergTableColumn is a pseudo-object, only used in in handling iceberg table column tags - in generic SET and UNSET,
	// and as a helper in GET TAG.
	ObjectTypeIcebergTableColumn ObjectType = "ICEBERG TABLE COLUMN"
)

func (o ObjectType) String() string {
	return string(o)
}

func (o ObjectType) IsWithArguments() bool {
	return slices.Contains([]ObjectType{ObjectTypeExternalFunction, ObjectTypeFunction, ObjectTypeProcedure}, o)
}

var allObjectTypes = []ObjectType{
	ObjectTypeAccount,
	ObjectTypeManagedAccount,
	ObjectTypeUser,
	ObjectTypeDatabaseRole,
	ObjectTypeDataset,
	ObjectTypeDbtProject,
	ObjectTypeRole,
	ObjectTypeIntegration,
	ObjectTypeNetworkPolicy,
	ObjectTypePasswordPolicy,
	ObjectTypeSessionPolicy,
	ObjectTypePrivacyPolicy,
	ObjectTypeReplicationGroup,
	ObjectTypeFailoverGroup,
	ObjectTypeConnection,
	ObjectTypeParameter,
	ObjectTypeWarehouse,
	ObjectTypeResourceMonitor,
	ObjectTypeDatabase,
	ObjectTypeSchema,
	ObjectTypeShare,
	ObjectTypeTable,
	ObjectTypeDynamicTable,
	ObjectTypeInteractiveTable,
	ObjectTypeCortexSearchService,
	ObjectTypeExternalTable,
	ObjectTypeEventTable,
	ObjectTypeExperiment,
	ObjectTypeView,
	ObjectTypeMaterializedView,
	ObjectTypeSequence,
	ObjectTypeSnapshot,
	ObjectTypeSnapshotPolicy,
	ObjectTypeSnapshotSet,
	ObjectTypeSemanticView,
	ObjectTypeFunction,
	ObjectTypeExternalFunction,
	ObjectTypeProcedure,
	ObjectTypeStream,
	ObjectTypeTask,
	ObjectTypeMaskingPolicy,
	ObjectTypeRowAccessPolicy,
	ObjectTypeTag,
	ObjectTypeSecret,
	ObjectTypeStage,
	ObjectTypeFileFormat,
	ObjectTypePipe,
	ObjectTypeAlert,
	ObjectTypeBudget,
	ObjectTypeQuota,
	ObjectTypeClassification,
	ObjectTypeApplication,
	ObjectTypeApplicationPackage,
	ObjectTypeApplicationRole,
	ObjectTypeStreamlit,
	ObjectTypeOnlineFeatureTable,
	ObjectTypeColumn,
	ObjectTypeIcebergTable,
	ObjectTypeIcebergTableColumn,
	ObjectTypeJoinPolicy,
	ObjectTypeDcmProject,
	ObjectTypeExternalVolume,
	ObjectTypeNetworkRule,
	ObjectTypeNotebook,
	ObjectTypeNotebookProject,
	ObjectTypeCodeBundle,
	ObjectTypePackagesPolicy,
	ObjectTypeComputePool,
	ObjectTypePostgresInstance,
	ObjectTypeAggregationPolicy,
	ObjectTypeDataMovementRule,
	ObjectTypeAuthenticationPolicy,
	ObjectTypeHybridTable,
	ObjectTypeImageRepository,
	ObjectTypeProjectionPolicy,
	ObjectTypeDataMovementPolicy,
	ObjectTypeMaintenancePolicy,
	ObjectTypeFeaturePolicy,
	ObjectTypeIngressPolicy,
	ObjectTypeDataMetricFunction,
	ObjectTypeGitRepository,
	ObjectTypeModel,
	ObjectTypeModelMonitor,
	ObjectTypeService,
	ObjectTypeListing,
	ObjectTypeStorageIntegration,
	ObjectTypeAgent,
	ObjectTypeGateway,
	ObjectTypeMcpServer,
	ObjectTypeStorageLifecyclePolicy,
	ObjectTypeWorkspace,
	ObjectTypeOpenflowDeployment,
	ObjectTypeOpenflowRuntime,
	ObjectTypeOpenflowConnector,
	ObjectTypeOpenflowConnectorDefinition,
	ObjectTypeProgrammaticAccessToken,
	ObjectTypeCatalogIntegration,
	ObjectTypeNotificationIntegration,
	ObjectTypeBackupPolicy,
	ObjectTypeBackupSet,
}

// TODO(SNOW-1834370): use ToObjectType in other places with type conversion (instead of sdk.ObjectType)
func ToObjectType(s string) (ObjectType, error) {
	s = strings.ToUpper(s)
	if err := validateUserInput(s); err != nil {
		return "", fmt.Errorf("invalid object type: %w", err)
	}
	return ObjectType(s), nil
}

// allPluralObjectTypes returns the set of known plural object types, derived from the singular-to-plural mapping.
func allPluralObjectTypes() []PluralObjectType {
	singularToPlural := objectTypeSingularToPluralMap()
	pluralObjectTypes := make([]PluralObjectType, 0, len(singularToPlural))
	for _, plural := range singularToPlural {
		pluralObjectTypes = append(pluralObjectTypes, plural)
	}
	return pluralObjectTypes
}

// ToPluralObjectType validates and converts a string into a PluralObjectType. It should be used instead of the raw
// PluralObjectType conversion whenever the input is not trusted (e.g. user-provided resource identifiers parsed during import).
func ToPluralObjectType(s string) (PluralObjectType, error) {
	s = strings.ToUpper(s)
	if err := validateUserInput(s); err != nil {
		return "", fmt.Errorf("invalid plural object type: %w", err)
	}
	return PluralObjectType(s), nil
}

func objectTypeSingularToPluralMap() map[ObjectType]PluralObjectType {
	return map[ObjectType]PluralObjectType{
		ObjectTypeAccount:                     PluralObjectTypeAccounts,
		ObjectTypeManagedAccount:              PluralObjectTypeManagedAccounts,
		ObjectTypeUser:                        PluralObjectTypeUsers,
		ObjectTypeDatabaseRole:                PluralObjectTypeDatabaseRoles,
		ObjectTypeDataset:                     PluralObjectTypeDatasets,
		ObjectTypeDbtProject:                  PluralObjectTypeDbtProjects,
		ObjectTypeRole:                        PluralObjectTypeRoles,
		ObjectTypeIntegration:                 PluralObjectTypeIntegrations,
		ObjectTypeNetworkPolicy:               PluralObjectTypeNetworkPolicies,
		ObjectTypePasswordPolicy:              PluralObjectTypePasswordPolicies,
		ObjectTypeSessionPolicy:               PluralObjectTypeSessionPolicies,
		ObjectTypePrivacyPolicy:               PluralObjectTypePrivacyPolicies,
		ObjectTypeReplicationGroup:            PluralObjectTypeReplicationGroups,
		ObjectTypeFailoverGroup:               PluralObjectTypeFailoverGroups,
		ObjectTypeConnection:                  PluralObjectTypeConnections,
		ObjectTypeParameter:                   PluralObjectTypeParameters,
		ObjectTypeWarehouse:                   PluralObjectTypeWarehouses,
		ObjectTypeResourceMonitor:             PluralObjectTypeResourceMonitors,
		ObjectTypeDatabase:                    PluralObjectTypeDatabases,
		ObjectTypeSchema:                      PluralObjectTypeSchemas,
		ObjectTypeShare:                       PluralObjectTypeShares,
		ObjectTypeTable:                       PluralObjectTypeTables,
		ObjectTypeDynamicTable:                PluralObjectTypeDynamicTables,
		ObjectTypeInteractiveTable:            PluralObjectTypeInteractiveTables,
		ObjectTypeCortexSearchService:         PluralObjectTypeCortexSearchServices,
		ObjectTypeExternalTable:               PluralObjectTypeExternalTables,
		ObjectTypeEventTable:                  PluralObjectTypeEventTables,
		ObjectTypeExperiment:                  PluralObjectTypeExperiments,
		ObjectTypeView:                        PluralObjectTypeViews,
		ObjectTypeMaterializedView:            PluralObjectTypeMaterializedViews,
		ObjectTypeSequence:                    PluralObjectTypeSequences,
		ObjectTypeSnapshot:                    PluralObjectTypeSnapshots,
		ObjectTypeSnapshotPolicy:              PluralObjectTypeSnapshotPolicies,
		ObjectTypeSnapshotSet:                 PluralObjectTypeSnapshotSets,
		ObjectTypeSemanticView:                PluralObjectTypeSemanticViews,
		ObjectTypeFunction:                    PluralObjectTypeFunctions,
		ObjectTypeExternalFunction:            PluralObjectTypeExternalFunctions,
		ObjectTypeProcedure:                   PluralObjectTypeProcedures,
		ObjectTypeStream:                      PluralObjectTypeStreams,
		ObjectTypeTask:                        PluralObjectTypeTasks,
		ObjectTypeMaskingPolicy:               PluralObjectTypeMaskingPolicies,
		ObjectTypeRowAccessPolicy:             PluralObjectTypeRowAccessPolicies,
		ObjectTypeTag:                         PluralObjectTypeTags,
		ObjectTypeSecret:                      PluralObjectTypeSecrets,
		ObjectTypeStage:                       PluralObjectTypeStages,
		ObjectTypeFileFormat:                  PluralObjectTypeFileFormats,
		ObjectTypePipe:                        PluralObjectTypePipes,
		ObjectTypeAlert:                       PluralObjectTypeAlerts,
		ObjectTypeBudget:                      PluralObjectTypeBudgets,
		ObjectTypeQuota:                       PluralObjectTypeQuotas,
		ObjectTypeClassification:              PluralObjectTypeClassifications,
		ObjectTypeApplication:                 PluralObjectTypeApplications,
		ObjectTypeApplicationPackage:          PluralObjectTypeApplicationPackages,
		ObjectTypeApplicationRole:             PluralObjectTypeApplicationRoles,
		ObjectTypeStreamlit:                   PluralObjectTypeStreamlits,
		ObjectTypeOnlineFeatureTable:          PluralObjectTypeOnlineFeatureTables,
		ObjectTypeIcebergTable:                PluralObjectTypeIcebergTables,
		ObjectTypeJoinPolicy:                  PluralObjectTypeJoinPolicies,
		ObjectTypeDcmProject:                  PluralObjectTypeDcmProjects,
		ObjectTypeExternalVolume:              PluralObjectTypeExternalVolumes,
		ObjectTypeNetworkRule:                 PluralObjectTypeNetworkRules,
		ObjectTypeNotebook:                    PluralObjectTypeNotebooks,
		ObjectTypeNotebookProject:             PluralObjectTypeNotebookProjects,
		ObjectTypeCodeBundle:                  PluralObjectTypeCodeBundles,
		ObjectTypePackagesPolicy:              PluralObjectTypePackagesPolicies,
		ObjectTypeComputePool:                 PluralObjectTypeComputePool,
		ObjectTypePostgresInstance:            PluralObjectTypePostgresInstances,
		ObjectTypeAggregationPolicy:           PluralObjectTypeAggregationPolicies,
		ObjectTypeDataMovementRule:            PluralObjectTypeDataMovementRules,
		ObjectTypeAuthenticationPolicy:        PluralObjectTypeAuthenticationPolicies,
		ObjectTypeHybridTable:                 PluralObjectTypeHybridTables,
		ObjectTypeImageRepository:             PluralObjectTypeImageRepositories,
		ObjectTypeProjectionPolicy:            PluralObjectTypeProjectionPolicies,
		ObjectTypeDataMovementPolicy:          PluralObjectTypeDataMovementPolicies,
		ObjectTypeMaintenancePolicy:           PluralObjectTypeMaintenancePolicies,
		ObjectTypeFeaturePolicy:               PluralObjectTypeFeaturePolicies,
		ObjectTypeIngressPolicy:               PluralObjectTypeIngressPolicies,
		ObjectTypeDataMetricFunction:          PluralObjectTypeDataMetricFunctions,
		ObjectTypeGitRepository:               PluralObjectTypeGitRepositories,
		ObjectTypeModel:                       PluralObjectTypeModels,
		ObjectTypeModelMonitor:                PluralObjectTypeModelMonitors,
		ObjectTypeService:                     PluralObjectTypeServices,
		ObjectTypeProgrammaticAccessToken:     PluralObjectTypeProgrammaticAccessTokens,
		ObjectTypeStorageIntegration:          PluralObjectTypeStorageIntegrations,
		ObjectTypeAgent:                       PluralObjectTypeAgents,
		ObjectTypeGateway:                     PluralObjectTypeGateways,
		ObjectTypeMcpServer:                   PluralObjectTypeMcpServers,
		ObjectTypeStorageLifecyclePolicy:      PluralObjectTypeStorageLifecyclePolicies,
		ObjectTypeWorkspace:                   PluralObjectTypeWorkspaces,
		ObjectTypeOpenflowDeployment:          PluralObjectTypeOpenflowDeployments,
		ObjectTypeOpenflowRuntime:             PluralObjectTypeOpenflowRuntimes,
		ObjectTypeOpenflowConnector:           PluralObjectTypeOpenflowConnectors,
		ObjectTypeOpenflowConnectorDefinition: PluralObjectTypeOpenflowConnectorDefinitions,
		ObjectTypeCatalogIntegration:          PluralObjectTypeCatalogIntegrations,
		ObjectTypeNotificationIntegration:     PluralObjectTypeNotificationIntegrations,
		ObjectTypeBackupPolicy:                PluralObjectTypeBackupPolicies,
		ObjectTypeBackupSet:                   PluralObjectTypeBackupSets,
	}
}

func pluralObjectTypeToSingularMap() map[PluralObjectType]ObjectType {
	m := make(map[PluralObjectType]ObjectType)
	for k, v := range objectTypeSingularToPluralMap() {
		m[v] = k
	}
	return m
}

func (o ObjectType) Plural() PluralObjectType {
	if plural, ok := objectTypeSingularToPluralMap()[o]; ok {
		return plural
	}
	return PluralObjectType(o + "S")
}

// GetObjectIdentifier returns the ObjectIdentifier for the ObjectType and fully qualified name.
func (o ObjectType) GetObjectIdentifier(fullyQualifiedName string) ObjectIdentifier {
	accountObjectIdentifiers := []ObjectType{
		ObjectTypeParameter,
		ObjectTypeDatabase,
		ObjectTypeFailoverGroup,
		ObjectTypeIntegration,
		ObjectTypeResourceMonitor,
		ObjectTypeRole,
		ObjectTypeShare,
		ObjectTypeUser,
		ObjectTypeWarehouse,
	}
	if slices.Contains(accountObjectIdentifiers, o) {
		return NewAccountObjectIdentifier(fullyQualifiedName)
	}
	parts := strings.Split(fullyQualifiedName, ".")
	dbName := parts[0]
	if o == ObjectTypeSchema {
		schemaName := strings.Join(parts[1:], ".")
		return NewDatabaseObjectIdentifier(dbName, schemaName)
	}
	schemaName := parts[1]
	objectName := strings.Join(parts[2:], ".")
	return NewSchemaObjectIdentifier(dbName, schemaName, objectName)
}

type PluralObjectType string

const (
	PluralObjectTypeAccounts                     PluralObjectType = "ACCOUNTS"
	PluralObjectTypeManagedAccounts              PluralObjectType = "MANAGED ACCOUNTS"
	PluralObjectTypeUsers                        PluralObjectType = "USERS"
	PluralObjectTypeDatabaseRoles                PluralObjectType = "DATABASE ROLES"
	PluralObjectTypeDatasets                     PluralObjectType = "DATASETS"
	PluralObjectTypeDbtProjects                  PluralObjectType = "DBT PROJECTS"
	PluralObjectTypeRoles                        PluralObjectType = "ROLES"
	PluralObjectTypeIntegrations                 PluralObjectType = "INTEGRATIONS"
	PluralObjectTypeNetworkPolicies              PluralObjectType = "NETWORK POLICIES"
	PluralObjectTypePasswordPolicies             PluralObjectType = "PASSWORD POLICIES"
	PluralObjectTypeSessionPolicies              PluralObjectType = "SESSION POLICIES"
	PluralObjectTypePrivacyPolicies              PluralObjectType = "PRIVACY POLICIES"
	PluralObjectTypeReplicationGroups            PluralObjectType = "REPLICATION GROUPS"
	PluralObjectTypeFailoverGroups               PluralObjectType = "FAILOVER GROUPS"
	PluralObjectTypeConnections                  PluralObjectType = "CONNECTIONS"
	PluralObjectTypeParameters                   PluralObjectType = "PARAMETERS"
	PluralObjectTypeWarehouses                   PluralObjectType = "WAREHOUSES"
	PluralObjectTypeResourceMonitors             PluralObjectType = "RESOURCE MONITORS"
	PluralObjectTypeDatabases                    PluralObjectType = "DATABASES"
	PluralObjectTypeSchemas                      PluralObjectType = "SCHEMAS"
	PluralObjectTypeShares                       PluralObjectType = "SHARES"
	PluralObjectTypeTables                       PluralObjectType = "TABLES"
	PluralObjectTypeDynamicTables                PluralObjectType = "DYNAMIC TABLES"
	PluralObjectTypeInteractiveTables            PluralObjectType = "INTERACTIVE TABLES"
	PluralObjectTypeCortexSearchServices         PluralObjectType = "CORTEX SEARCH SERVICES"
	PluralObjectTypeExternalTables               PluralObjectType = "EXTERNAL TABLES"
	PluralObjectTypeEventTables                  PluralObjectType = "EVENT TABLES"
	PluralObjectTypeExperiments                  PluralObjectType = "EXPERIMENTS"
	PluralObjectTypeViews                        PluralObjectType = "VIEWS"
	PluralObjectTypeMaterializedViews            PluralObjectType = "MATERIALIZED VIEWS"
	PluralObjectTypeSequences                    PluralObjectType = "SEQUENCES"
	PluralObjectTypeSnapshots                    PluralObjectType = "SNAPSHOTS"
	PluralObjectTypeSnapshotPolicies             PluralObjectType = "SNAPSHOT POLICIES"
	PluralObjectTypeSnapshotSets                 PluralObjectType = "SNAPSHOT SETS"
	PluralObjectTypeSemanticViews                PluralObjectType = "SEMANTIC VIEWS"
	PluralObjectTypeFunctions                    PluralObjectType = "FUNCTIONS"
	PluralObjectTypeExternalFunctions            PluralObjectType = "EXTERNAL FUNCTIONS"
	PluralObjectTypeProcedures                   PluralObjectType = "PROCEDURES"
	PluralObjectTypeStreams                      PluralObjectType = "STREAMS"
	PluralObjectTypeTasks                        PluralObjectType = "TASKS"
	PluralObjectTypeMaskingPolicies              PluralObjectType = "MASKING POLICIES"
	PluralObjectTypeRowAccessPolicies            PluralObjectType = "ROW ACCESS POLICIES"
	PluralObjectTypeTags                         PluralObjectType = "TAGS"
	PluralObjectTypeSecrets                      PluralObjectType = "SECRETS"
	PluralObjectTypeStages                       PluralObjectType = "STAGES"
	PluralObjectTypeFileFormats                  PluralObjectType = "FILE FORMATS"
	PluralObjectTypePipes                        PluralObjectType = "PIPES"
	PluralObjectTypeAlerts                       PluralObjectType = "ALERTS"
	PluralObjectTypeBudgets                      PluralObjectType = "SNOWFLAKE.CORE.BUDGET"
	PluralObjectTypeQuotas                       PluralObjectType = "SNOWFLAKE.CORE.QUOTA"
	PluralObjectTypeClassifications              PluralObjectType = "SNOWFLAKE.ML.CLASSIFICATION"
	PluralObjectTypeApplications                 PluralObjectType = "APPLICATIONS"
	PluralObjectTypeApplicationPackages          PluralObjectType = "APPLICATION PACKAGES"
	PluralObjectTypeApplicationRoles             PluralObjectType = "APPLICATION ROLES"
	PluralObjectTypeStreamlits                   PluralObjectType = "STREAMLITS"
	PluralObjectTypeOnlineFeatureTables          PluralObjectType = "ONLINE FEATURE TABLES"
	PluralObjectTypeIcebergTables                PluralObjectType = "ICEBERG TABLES"
	PluralObjectTypeJoinPolicies                 PluralObjectType = "JOIN POLICIES"
	PluralObjectTypeDcmProjects                  PluralObjectType = "DCM PROJECTS"
	PluralObjectTypeExternalVolumes              PluralObjectType = "EXTERNAL VOLUMES"
	PluralObjectTypeNetworkRules                 PluralObjectType = "NETWORK RULES"
	PluralObjectTypeNotebooks                    PluralObjectType = "NOTEBOOKS"
	PluralObjectTypeNotebookProjects             PluralObjectType = "NOTEBOOK PROJECTS"
	PluralObjectTypeCodeBundles                  PluralObjectType = "CODE BUNDLES"
	PluralObjectTypePackagesPolicies             PluralObjectType = "PACKAGES POLICIES"
	PluralObjectTypeComputePool                  PluralObjectType = "COMPUTE POOLS"
	PluralObjectTypePostgresInstances            PluralObjectType = "POSTGRES INSTANCES"
	PluralObjectTypeAggregationPolicies          PluralObjectType = "AGGREGATION POLICIES"
	PluralObjectTypeDataMovementRules            PluralObjectType = "DATA MOVEMENT RULES"
	PluralObjectTypeAuthenticationPolicies       PluralObjectType = "AUTHENTICATION POLICIES"
	PluralObjectTypeHybridTables                 PluralObjectType = "HYBRID TABLES"
	PluralObjectTypeImageRepositories            PluralObjectType = "IMAGE REPOSITORIES"
	PluralObjectTypeProjectionPolicies           PluralObjectType = "PROJECTION POLICIES"
	PluralObjectTypeDataMovementPolicies         PluralObjectType = "DATA MOVEMENT POLICIES"
	PluralObjectTypeMaintenancePolicies          PluralObjectType = "MAINTENANCE POLICIES"
	PluralObjectTypeFeaturePolicies              PluralObjectType = "FEATURE POLICIES"
	PluralObjectTypeIngressPolicies              PluralObjectType = "INGRESS POLICIES"
	PluralObjectTypeDataMetricFunctions          PluralObjectType = "DATA METRIC FUNCTIONS"
	PluralObjectTypeGitRepositories              PluralObjectType = "GIT REPOSITORIES"
	PluralObjectTypeModels                       PluralObjectType = "MODELS"
	PluralObjectTypeModelMonitors                PluralObjectType = "MODEL MONITORS"
	PluralObjectTypeServices                     PluralObjectType = "SERVICES"
	PluralObjectTypeProgrammaticAccessTokens     PluralObjectType = "PROGRAMMATIC ACCESS TOKENS" //nolint:gosec
	PluralObjectTypeStorageIntegrations          PluralObjectType = "STORAGE INTEGRATIONS"
	PluralObjectTypeWorkspaces                   PluralObjectType = "WORKSPACES"
	PluralObjectTypeStorageLifecyclePolicies     PluralObjectType = "STORAGE LIFECYCLE POLICIES"
	PluralObjectTypeAgents                       PluralObjectType = "AGENTS"
	PluralObjectTypeGateways                     PluralObjectType = "GATEWAYS"
	PluralObjectTypeMcpServers                   PluralObjectType = "MCP SERVERS"
	PluralObjectTypeCatalogIntegrations          PluralObjectType = "CATALOG INTEGRATIONS"
	PluralObjectTypeNotificationIntegrations     PluralObjectType = "NOTIFICATION INTEGRATIONS"
	PluralObjectTypeOpenflowDeployments          PluralObjectType = "OPENFLOW DEPLOYMENTS"
	PluralObjectTypeOpenflowRuntimes             PluralObjectType = "OPENFLOW RUNTIMES"
	PluralObjectTypeOpenflowConnectors           PluralObjectType = "OPENFLOW CONNECTORS"
	PluralObjectTypeOpenflowConnectorDefinitions PluralObjectType = "OPENFLOW CONNECTOR DEFINITIONS"
	PluralObjectTypeSnowflakeIntelligences       PluralObjectType = "SNOWFLAKE INTELLIGENCES"
	PluralObjectTypeBackupPolicies               PluralObjectType = "BACKUP POLICIES"
	PluralObjectTypeBackupSets                   PluralObjectType = "BACKUP SETS"
)

func (p PluralObjectType) String() string {
	return string(p)
}

func (p PluralObjectType) Singular() ObjectType {
	if singular, ok := pluralObjectTypeToSingularMap()[p]; ok {
		return singular
	}
	return ObjectType(strings.TrimSuffix(string(p), "S"))
}
