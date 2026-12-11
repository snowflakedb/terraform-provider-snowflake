package gen

import (
	"reflect"
	"slices"

	objectassertgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

type SdkObjectShowOutputDetails struct {
	dataSourceDef *dataSourceDef
	// reusedBase is the object whose show output assertion type a reusing variant returns. Empty when the object owns its assertion.
	reusedBase string
	genhelpers.SdkObjectDetails
}

var dataSourceMappingNormalized = map[string]dataSourceDef{
	// Show output - standard:
	normalized(sdk.Account{}):                     {"Accounts"},
	normalized(sdk.AggregationPolicy{}):           {"AggregationPolicies"},
	normalized(sdk.DataMovementRule{}):            {"DataMovementRules"},
	normalized(sdk.Alert{}):                       {"Alerts"},
	normalized(sdk.ApiIntegration{}):              {"ApiIntegrations"},
	normalized(sdk.AuthenticationPolicy{}):        {"AuthenticationPolicies"},
	normalized(sdk.BackupPolicy{}):                {"BackupPolicies"},
	normalized(sdk.BackupSet{}):                   {"BackupSets"},
	normalized(sdk.CatalogIntegration{}):          {"CatalogIntegrations"},
	normalized(sdk.CodeBundle{}):                  {"CodeBundles"},
	normalized(sdk.ComputePool{}):                 {"ComputePools"},
	normalized(sdk.CortexAgent{}):                 {"CortexAgents"},
	normalized(sdk.DataMovementPolicy{}):          {"DataMovementPolicies"},
	normalized(sdk.Database{}):                    {"Databases"},
	normalized(sdk.DatabaseRole{}):                {"DatabaseRoles"},
	normalized(sdk.DbtProject{}):                  {"DbtProjects"},
	normalized(sdk.DcmProject{}):                  {"DcmProjects"},
	normalized(sdk.ExternalAccessIntegration{}):   {"ExternalAccessIntegrations"},
	normalized(sdk.ExternalVolume{}):              {"ExternalVolumes"},
	normalized(sdk.FileFormat{}):                  {"FileFormats"},
	normalized(sdk.GitRepository{}):               {"GitRepositories"},
	normalized(sdk.HybridTable{}):                 {"HybridTables"},
	normalized(sdk.IcebergTable{}):                {"IcebergTables"},
	normalized(sdk.ImageRepository{}):             {"ImageRepositories"},
	normalized(sdk.JoinPolicy{}):                  {"JoinPolicies"},
	normalized(sdk.Listing{}):                     {"Listings"},
	normalized(sdk.MaintenancePolicy{}):           {"MaintenancePolicies"},
	normalized(sdk.MaskingPolicy{}):               {"MaskingPolicies"},
	normalized(sdk.McpServer{}):                   {"McpServers"},
	normalized(sdk.McpServerDetails{}):            {"McpServers"},
	normalized(sdk.NetworkPolicy{}):               {"NetworkPolicies"},
	normalized(sdk.NetworkRule{}):                 {"NetworkRules"},
	normalized(sdk.NotificationIntegration{}):     {"NotificationIntegrations"},
	normalized(sdk.NetworkRuleDetails{}):          {"NetworkRules"},
	normalized(sdk.OpenflowConnector{}):           {"OpenflowConnectors"},
	normalized(sdk.OpenflowConnectorDefinition{}): {"OpenflowConnectorDefinitions"},
	normalized(sdk.OpenflowDeployment{}):          {"OpenflowDeployments"},
	normalized(sdk.OpenflowRuntime{}):             {"OpenflowRuntimes"},
	normalized(sdk.PasswordPolicy{}):              {"PasswordPolicies"},
	normalized(sdk.ProgrammaticAccessToken{}):     {"UserProgrammaticAccessTokens"},
	normalized(sdk.Pipe{}):                        {"Pipes"},
	normalized(sdk.PrivacyPolicy{}):               {"PrivacyPolicies"},
	normalized(sdk.ProjectionPolicy{}):            {"ProjectionPolicies"},
	normalized(sdk.Quota{}):                       {"Quotas"},
	normalized(sdk.FailoverGroup{}):               {"FailoverGroups"},
	normalized(sdk.ReplicationGroup{}):            {"ReplicationGroups"},
	normalized(sdk.ResourceMonitor{}):             {"ResourceMonitors"},
	normalized(sdk.Role{}):                        {"AccountRoles"},
	normalized(sdk.RowAccessPolicy{}):             {"RowAccessPolicies"},
	normalized(sdk.Schema{}):                      {"Schemas"},
	normalized(sdk.Secret{}):                      {"Secrets"},
	normalized(sdk.SecurityIntegration{}):         {"SecurityIntegrations"},
	normalized(sdk.SemanticView{}):                {"SemanticViews"},
	normalized(sdk.Service{}):                     {"Services"},
	normalized(sdk.SessionPolicy{}):               {"SessionPolicies"},
	normalized(sdk.Share{}):                       {"Shares"},
	normalized(sdk.Stage{}):                       {"Stages"},
	normalized(sdk.StorageIntegration{}):          {"StorageIntegrations"},
	normalized(sdk.StorageLifecyclePolicy{}):      {"StorageLifecyclePolicies"},
	normalized(sdk.Stream{}):                      {"Streams"},
	normalized(sdk.Streamlit{}):                   {"Streamlits"},
	normalized(sdk.Tag{}):                         {"Tags"},
	normalized(sdk.Task{}):                        {"Tasks"},
	normalized(sdk.User{}):                        {"Users"},
	normalized(sdk.Warehouse{}):                   {"Warehouses"},
	normalized(sdk.Table{}):                       {"Tables"},

	// Describe output:
	normalized(sdk.AggregationPolicyDetails{}):       {"AggregationPolicies"},
	normalized(sdk.DataMovementRuleDetails{}):        {"DataMovementRules"},
	normalized(sdk.DbtProjectDetails{}):              {"DbtProjects"},
	normalized(sdk.DcmProjectDetails{}):              {"DcmProjects"},
	normalized(sdk.AlertDetails{}):                   {"Alerts"},
	normalized(sdk.ApiIntegrationAllDetails{}):       {"ApiIntegrations"},
	normalized(sdk.BackupPolicyDetails{}):            {"BackupPolicies"},
	normalized(sdk.BackupSetDetails{}):               {"BackupSets"},
	normalized(sdk.CatalogIntegrationDetails{}):      {"CatalogIntegrations"},
	normalized(sdk.NotificationIntegrationDetails{}): {"NotificationIntegrations"},
	normalized(sdk.CodeBundleDetails{}):              {"CodeBundles"},
	normalized(sdk.CortexAgentDetails{}):             {"CortexAgents"},
	normalized(sdk.DataMovementPolicyDetails{}):      {"DataMovementPolicies"},
	normalized(sdk.ExternalVolumeDetails{}):          {"ExternalVolumes"},
	normalized(sdk.FileFormatAllDetails{}):           {"FileFormats"},
	normalized(sdk.IcebergTableDetails{}):            {"IcebergTables"},
	normalized(sdk.JoinPolicyDetails{}):              {"JoinPolicies"},
	normalized(sdk.MaintenancePolicyDetails{}):       {"MaintenancePolicies"},
	normalized(sdk.TableColumnDetails{}):             {"Tables"},
	normalized(sdk.OpenflowConnectorDetails{}):       {"OpenflowConnectors"},
	normalized(sdk.OpenflowDeploymentDetails{}):      {"OpenflowDeployments"},
	normalized(sdk.OpenflowRuntimeDetails{}):         {"OpenflowRuntimes"},
	normalized(sdk.PasswordPolicyDetails{}):          {"PasswordPolicies"},
	normalized(sdk.PipeDetails{}):                    {"Pipes"},
	normalized(sdk.PrivacyPolicyDetails{}):           {"PrivacyPolicies"},
	normalized(sdk.ProjectionPolicyDetails{}):        {"ProjectionPolicies"},
	normalized(sdk.SchemaDetails{}):                  {"Schemas"},
	normalized(sdk.SessionPolicyDetails{}):           {"SessionPolicies"},
	normalized(sdk.StorageIntegrationAllDetails{}):   {"StorageIntegrations"},
	normalized(sdk.StorageLifecyclePolicyDetails{}):  {"StorageLifecyclePolicies"},
	normalized(sdk.UserDetails{}):                    {"Users"},
	normalized(sdk.WarehouseDetails{}):               {"Warehouses"},
}

type dataSourceDef struct {
	pluralName string
}

// GetFilteredSdkObjectDetails is currently needed to filter out objects that are not resources because the same underlying list of objects is used.
func GetFilteredSdkObjectDetails() []SdkObjectShowOutputDetails {
	allDetails := objectassertgen.GetSdkObjectDetails()
	filtered := collections.Filter(allDetails, func(d genhelpers.SdkObjectDetails) bool {
		return !slices.Contains(objectNamesNotBeingResources, d.Name)
	})
	return collections.Map(filtered, func(d genhelpers.SdkObjectDetails) SdkObjectShowOutputDetails {
		v, _ := dataSourceMappingNormalized[d.Name]
		return SdkObjectShowOutputDetails{dataSourceDef: &v, SdkObjectDetails: d}
	})
}

var (
	objectsNotBeingResources = []any{
		sdk.CatalogIntegrationIcebergRestBearerRestAuthenticationDetails{},
		sdk.CatalogIntegrationIcebergRestOauthRestAuthenticationDetails{},
		sdk.CatalogIntegrationIcebergRestRestConfigDetails{},
		sdk.CatalogIntegrationIcebergRestSigv4RestAuthenticationDetails{},
		sdk.CatalogIntegrationOpenCatalogRestAuthenticationDetails{},
		sdk.CatalogIntegrationOpenCatalogRestConfigDetails{},
		sdk.ExternalVolumeStorageLocationDetails{},
		sdk.NotificationIntegrationQueueDetails{},
		sdk.NotificationIntegrationWebhookHeaderDetails{},
		sdk.PolicyReference{},
		sdk.QuotaConfig{},
		sdk.QuotaCustomAction{},
		sdk.QuotaCycleStartAction{},
		sdk.QuotaDetails{},
		sdk.QuotaNotificationIntegration{},
		sdk.QuotaNotificationThreshold{},
		sdk.QuotaScope{},
		sdk.QuotaScopeSharedResource{},
		sdk.QuotaScopeTag{},
		sdk.QuotaScopeUser{},
		sdk.QuotaScopeUserTags{},
		sdk.StorageLocationAzureDetails{},
		sdk.StorageLocationGcsDetails{},
		sdk.StorageLocationS3CompatDetails{},
		sdk.StorageLocationS3Details{},
		sdk.TagReference{},
		sdk.TableCheckConstraintDetails{},
		sdk.TableConstraintDetails{},
		sdk.UserWorkloadIdentityAuthenticationMethod{},
	}
	objectNamesNotBeingResources = collections.Map(objectsNotBeingResources, func(o any) string {
		return reflect.ValueOf(o).Type().String()
	})
)

func normalized(t any) string {
	return reflect.ValueOf(t).Type().String()
}
