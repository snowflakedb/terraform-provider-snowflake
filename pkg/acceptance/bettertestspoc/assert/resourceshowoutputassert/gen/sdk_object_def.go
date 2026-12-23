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
	// enumCollections maps a column's Go field name to its enum collection. Only the ssot adapter fills it.
	enumCollections map[string]enumCollection
	// enumFields maps the Go name of a string field of the SDK struct to the SDK enum it holds. Only the legacy table fills it.
	enumFields map[string]string
	genhelpers.SdkObjectDetails
}

// enumCollection is a list or a set of enums. sdkType is the Go type of one element, such as sdk.LogLevel.
type enumCollection struct {
	sdkType string
	ordered bool
}

var dataSourceMappingNormalized = map[string]dataSourceDef{
	// Show output - standard:
	normalized(sdk.Account{}):                     {"Accounts"},
	normalized(sdk.ApiIntegration{}):              {"ApiIntegrations"},
	normalized(sdk.CortexAgent{}):                 {"CortexAgents"},
	normalized(sdk.Database{}):                    {"Databases"},
	normalized(sdk.DatabaseRole{}):                {"DatabaseRoles"},
	normalized(sdk.ExternalAccessIntegration{}):   {"ExternalAccessIntegrations"},
	normalized(sdk.FileFormat{}):                  {"FileFormats"},
	normalized(sdk.GitRepository{}):               {"GitRepositories"},
	normalized(sdk.HybridTable{}):                 {"HybridTables"},
	normalized(sdk.IcebergTable{}):                {"IcebergTables"},
	normalized(sdk.ImageRepository{}):             {"ImageRepositories"},
	normalized(sdk.Listing{}):                     {"Listings"},
	normalized(sdk.MaskingPolicy{}):               {"MaskingPolicies"},
	normalized(sdk.McpServer{}):                   {"McpServers"},
	normalized(sdk.McpServerDetails{}):            {"McpServers"},
	normalized(sdk.NetworkPolicy{}):               {"NetworkPolicies"},
	normalized(sdk.NetworkRule{}):                 {"NetworkRules"},
	normalized(sdk.NetworkRuleDetails{}):          {"NetworkRules"},
	normalized(sdk.OpenflowConnector{}):           {"OpenflowConnectors"},
	normalized(sdk.OpenflowConnectorDefinition{}): {"OpenflowConnectorDefinitions"},
	normalized(sdk.OpenflowDeployment{}):          {"OpenflowDeployments"},
	normalized(sdk.OpenflowRuntime{}):             {"OpenflowRuntimes"},
	normalized(sdk.PackagesPolicy{}):              {"PackagesPolicies"},
	normalized(sdk.PasswordPolicy{}):              {"PasswordPolicies"},
	normalized(sdk.ProgrammaticAccessToken{}):     {"UserProgrammaticAccessTokens"},
	normalized(sdk.Quota{}):                       {"Quotas"},
	normalized(sdk.ResourceMonitor{}):             {"ResourceMonitors"},
	normalized(sdk.Role{}):                        {"AccountRoles"},
	normalized(sdk.RowAccessPolicy{}):             {"RowAccessPolicies"},
	normalized(sdk.Secret{}):                      {"Secrets"},
	normalized(sdk.SecurityIntegration{}):         {"SecurityIntegrations"},
	normalized(sdk.SemanticView{}):                {"SemanticViews"},
	normalized(sdk.Service{}):                     {"Services"},
	normalized(sdk.SessionPolicy{}):               {"SessionPolicies"},
	normalized(sdk.Stage{}):                       {"Stages"},
	normalized(sdk.StorageIntegration{}):          {"StorageIntegrations"},
	normalized(sdk.StorageLifecyclePolicy{}):      {"StorageLifecyclePolicies"},
	normalized(sdk.Stream{}):                      {"Streams"},
	normalized(sdk.Streamlit{}):                   {"Streamlits"},
	normalized(sdk.Tag{}):                         {"Tags"},
	normalized(sdk.View{}):                        {"Views"},
	normalized(sdk.Task{}):                        {"Tasks"},
	normalized(sdk.User{}):                        {"Users"},

	// Describe output:
	// TODO [next PRs]: the describe output of these data sources has no flat SDK struct to generate the describe assertions (and the
	// data source constructors) from, so their describe_output checks stay raw: Database (rows), GitRepository, SecurityIntegration
	// (property rows), Stream, Streamlit, and View (one row per column). The quota get_methods_output assertions are hand-written
	// (quota_get_methods_output.go), because the generated ones hardcode the describe_output attribute name.
	normalized(sdk.ApiIntegrationAllDetails{}):      {"ApiIntegrations"},
	normalized(sdk.CortexAgentDetails{}):            {"CortexAgents"},
	normalized(sdk.DatabaseDetails{}):               {"Databases"},
	normalized(sdk.FileFormatAllDetails{}):          {"FileFormats"},
	normalized(sdk.IcebergTableDetails{}):           {"IcebergTables"},
	normalized(sdk.ListingDetails{}):                {"Listings"},
	normalized(sdk.NetworkPolicyDetails{}):          {"NetworkPolicies"},
	normalized(sdk.OpenflowConnectorDetails{}):      {"OpenflowConnectors"},
	normalized(sdk.OpenflowDeploymentDetails{}):     {"OpenflowDeployments"},
	normalized(sdk.OpenflowRuntimeDetails{}):        {"OpenflowRuntimes"},
	normalized(sdk.PackagesPolicyDetails{}):         {"PackagesPolicies"},
	normalized(sdk.PasswordPolicyDetails{}):         {"PasswordPolicies"},
	normalized(sdk.RowAccessPolicyDescription{}):    {"RowAccessPolicies"},
	normalized(sdk.SecretDetails{}):                 {"Secrets"},
	normalized(sdk.ServiceDetails{}):                {"Services"},
	normalized(sdk.SessionPolicyDetails{}):          {"SessionPolicies"},
	normalized(sdk.StageDetails{}):                  {"Stages"},
	normalized(sdk.StorageIntegrationAllDetails{}):  {"StorageIntegrations"},
	normalized(sdk.StorageLifecyclePolicyDetails{}): {"StorageLifecyclePolicies"},
	normalized(sdk.TableColumnDetails{}):            {"Tables"},
	normalized(sdk.UserDetails{}):                   {"Users"},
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
		// The quota get_methods_output assertions are hand-written (quota_get_methods_output.go).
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
