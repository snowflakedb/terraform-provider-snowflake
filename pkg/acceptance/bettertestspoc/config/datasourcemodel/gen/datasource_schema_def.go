package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/datasources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type DatasourceSchemaDef struct {
	name   string
	schema map[string]*schema.Schema
}

// TODO [SNOW-1501905]: rename ResourceSchemaDetails (because it is used for the datasources and provider too)
func GetDatasourceSchemaDetails() []genhelpers.ResourceSchemaDetails {
	allDatasourcesSchemas := allDatasourcesSchemaDefs
	allDatasourcesSchemasDetails := make([]genhelpers.ResourceSchemaDetails, len(allDatasourcesSchemas))
	for idx, s := range allDatasourcesSchemas {
		allDatasourcesSchemasDetails[idx] = genhelpers.ExtractResourceSchemaDetails(s.name, s.schema)
	}
	return allDatasourcesSchemasDetails
}

var allDatasourcesSchemaDefs = []DatasourceSchemaDef{
	{
		name:   "Accounts",
		schema: datasources.Accounts().Schema,
	},
	{
		name:   "AccountRoles",
		schema: datasources.AccountRoles().Schema,
	},
	{
		name:   "AggregationPolicies",
		schema: datasources.AggregationPolicies().Schema,
	},
	{
		name:   "Alerts",
		schema: datasources.Alerts().Schema,
	},
	{
		name:   "ApiIntegrations",
		schema: datasources.ApiIntegrations().Schema,
	},
	{
		name:   "AuthenticationPolicies",
		schema: datasources.AuthenticationPolicies().Schema,
	},
	{
		name:   "BackupPolicies",
		schema: datasources.BackupPolicies().Schema,
	},
	{
		name:   "BackupSets",
		schema: datasources.BackupSets().Schema,
	},
	{
		name:   "CatalogIntegrations",
		schema: datasources.CatalogIntegrations().Schema,
	},
	{
		name:   "CodeBundles",
		schema: datasources.CodeBundles().Schema,
	},
	{
		name:   "Connections",
		schema: datasources.Connections().Schema,
	},
	{
		name:   "CortexAgents",
		schema: datasources.CortexAgents().Schema,
	},
	{
		name:   "ComputePools",
		schema: datasources.ComputePools().Schema,
	},
	{
		name:   "DataMovementRules",
		schema: datasources.DataMovementRules().Schema,
	},
	{
		name:   "Database",
		schema: datasources.Database().Schema,
	},
	{
		name:   "DatabaseRole",
		schema: datasources.DatabaseRole().Schema,
	},
	{
		name:   "DataMovementPolicies",
		schema: datasources.DataMovementPolicies().Schema,
	},
	{
		name:   "DatabaseRoles",
		schema: datasources.DatabaseRoles().Schema,
	},
	{
		name:   "Databases",
		schema: datasources.Databases().Schema,
	},
	{
		name:   "DbtProjects",
		schema: datasources.DbtProjects().Schema,
	},
	{
		name:   "DcmProjects",
		schema: datasources.DcmProjects().Schema,
	},
	{
		name:   "ExternalAccessIntegrations",
		schema: datasources.ExternalAccessIntegrations().Schema,
	},
	{
		name:   "ExternalVolumes",
		schema: datasources.ExternalVolumes().Schema,
	},
	{
		name:   "FileFormats",
		schema: datasources.FileFormats().Schema,
	},
	{
		name:   "Functions",
		schema: datasources.Functions().Schema,
	},
	{
		name:   "GitRepositories",
		schema: datasources.GitRepositories().Schema,
	},
	{
		name:   "Grants",
		schema: datasources.Grants().Schema,
	},
	{
		name:   "HybridTables",
		schema: datasources.HybridTables().Schema,
	},
	{
		name:   "IcebergTables",
		schema: datasources.IcebergTables().Schema,
	},
	{
		name:   "ImageRepositories",
		schema: datasources.ImageRepositories().Schema,
	},
	{
		name:   "JoinPolicies",
		schema: datasources.JoinPolicies().Schema,
	},
	{
		name:   "Listings",
		schema: datasources.Listings().Schema,
	},
	{
		name:   "MaintenancePolicies",
		schema: datasources.MaintenancePolicies().Schema,
	},
	{
		name:   "MaskingPolicies",
		schema: datasources.MaskingPolicies().Schema,
	},
	{
		name:   "McpServers",
		schema: datasources.McpServers().Schema,
	},
	{
		name:   "NetworkPolicies",
		schema: datasources.NetworkPolicies().Schema,
	},
	{
		name:   "PasswordPolicies",
		schema: datasources.PasswordPolicies().Schema,
	},
	{
		name:   "FailoverGroups",
		schema: datasources.FailoverGroups().Schema,
	},
	{
		name:   "NetworkRules",
		schema: datasources.NetworkRules().Schema,
	},
	{
		name:   "NotificationIntegrations",
		schema: datasources.NotificationIntegrations().Schema,
	},
	{
		name:   "OpenflowConnectorDefinitions",
		schema: datasources.OpenflowConnectorDefinitions().Schema,
	},
	{
		name:   "OpenflowConnectors",
		schema: datasources.OpenflowConnectors().Schema,
	},
	{
		name:   "OpenflowDeployments",
		schema: datasources.OpenflowDeployments().Schema,
	},
	{
		name:   "OpenflowRuntimes",
		schema: datasources.OpenflowRuntimes().Schema,
	},
	{
		name:   "Pipes",
		schema: datasources.Pipes().Schema,
	},
	{
		name:   "PostgresMirrors",
		schema: datasources.PostgresMirrors().Schema,
	},
	{
		name:   "Procedures",
		schema: datasources.Procedures().Schema,
	},
	{
		name:   "PrivacyPolicies",
		schema: datasources.PrivacyPolicies().Schema,
	},
	{
		name:   "ProjectionPolicies",
		schema: datasources.ProjectionPolicies().Schema,
	},
	{
		name:   "Quotas",
		schema: datasources.Quotas().Schema,
	},
	{
		name:   "ReplicationGroups",
		schema: datasources.ReplicationGroups().Schema,
	},
	{
		name:   "ResourceMonitors",
		schema: datasources.ResourceMonitors().Schema,
	},
	{
		name:   "RowAccessPolicies",
		schema: datasources.RowAccessPolicies().Schema,
	},
	{
		name:   "Schemas",
		schema: datasources.Schemas().Schema,
	},
	{
		name:   "Secrets",
		schema: datasources.Secrets().Schema,
	},
	{
		name:   "SecurityIntegrations",
		schema: datasources.SecurityIntegrations().Schema,
	},
	{
		name:   "SemanticViews",
		schema: datasources.SemanticViews().Schema,
	},
	{
		name:   "SessionPolicies",
		schema: datasources.SessionPolicies().Schema,
	},
	{
		name:   "Services",
		schema: datasources.Services().Schema,
	},
	{
		name:   "Shares",
		schema: datasources.Shares().Schema,
	},
	{
		name:   "StorageIntegrations",
		schema: datasources.StorageIntegrations().Schema,
	},
	{
		name:   "StorageLifecyclePolicies",
		schema: datasources.StorageLifecyclePolicies().Schema,
	},
	{
		name:   "Stages",
		schema: datasources.Stages().Schema,
	},
	{
		name:   "Streamlits",
		schema: datasources.Streamlits().Schema,
	},
	{
		name:   "Streams",
		schema: datasources.Streams().Schema,
	},
	{
		name:   "SystemGetSnowflakeEgressIpRanges",
		schema: datasources.SystemGetSnowflakeEgressIpRanges().Schema,
	},
	{
		name:   "Tables",
		schema: datasources.Tables().Schema,
	},
	{
		name:   "Tags",
		schema: datasources.Tags().Schema,
	},
	{
		name:   "Tasks",
		schema: datasources.Tasks().Schema,
	},
	{
		name:   "Users",
		schema: datasources.Users().Schema,
	},
	{
		name:   "UserProgrammaticAccessTokens",
		schema: datasources.UserProgrammaticAccessTokens().Schema,
	},
	{
		name:   "Views",
		schema: datasources.Views().Schema,
	},
	{
		name:   "Warehouses",
		schema: datasources.Warehouses().Schema,
	},
}
