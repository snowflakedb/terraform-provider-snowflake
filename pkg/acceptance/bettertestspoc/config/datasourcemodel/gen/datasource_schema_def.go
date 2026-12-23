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
		name:   "ApiIntegrations",
		schema: datasources.ApiIntegrations().Schema,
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
		name:   "Database",
		schema: datasources.Database().Schema,
	},
	{
		name:   "DatabaseRole",
		schema: datasources.DatabaseRole().Schema,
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
		name:   "ExternalAccessIntegrations",
		schema: datasources.ExternalAccessIntegrations().Schema,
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
		name:   "Listings",
		schema: datasources.Listings().Schema,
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
		name:   "NetworkRules",
		schema: datasources.NetworkRules().Schema,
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
		name:   "PostgresMirrors",
		schema: datasources.PostgresMirrors().Schema,
	},
	{
		name:   "Procedures",
		schema: datasources.Procedures().Schema,
	},
	{
		name:   "Quotas",
		schema: datasources.Quotas().Schema,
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
}

// legacyFilterHelpers are the block filter helpers that the legacy data source model builders get; the ssot-defined ones
// derive them from their filters. An object leaves this list when it moves to ssot.
var legacyFilterHelpers = map[string][]FilterHelper{
	"CortexAgents":                 {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterRowsAndFrom},
	"DatabaseRoles":                {FilterLimit, FilterRowsAndFrom},
	"Databases":                    {FilterLimit, FilterRowsAndFrom},
	"FileFormats":                  {FilterInDatabase, FilterInSchema},
	"GitRepositories":              {FilterEmptyIn, FilterInDatabase, FilterRowsAndFrom},
	"HybridTables":                 {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterRowsAndFrom},
	"IcebergTables":                {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterLimit},
	"ImageRepositories":            {FilterEmptyIn, FilterInDatabase},
	"Listings":                     {FilterLimit, FilterRowsAndFrom},
	"MaskingPolicies":              {FilterInDatabase, FilterInSchema, FilterInAccount, FilterLimit, FilterRowsAndFrom},
	"McpServers":                   {FilterEmptyIn, FilterInDatabase, FilterInSchema},
	"NetworkRules":                 {FilterInDatabase, FilterInSchema, FilterInAccount, FilterLimit, FilterRowsAndFrom},
	"OpenflowConnectorDefinitions": {FilterLimit},
	"OpenflowConnectors":           {FilterInDatabase, FilterInSchema, FilterInAccount, FilterLimit},
	"OpenflowDeployments":          {FilterLimit},
	"OpenflowRuntimes":             {FilterInDatabase, FilterInSchema, FilterInAccount, FilterLimit},
	"PasswordPolicies":             {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterEmptyOn, FilterOnAccount, FilterOnUser, FilterRowsAndFrom},
	"Quotas":                       {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterRowsAndFrom},
	"RowAccessPolicies":            {FilterInDatabase, FilterInSchema, FilterInAccount},
	"Secrets":                      {FilterInDatabase, FilterInSchema, FilterInAccount},
	"SemanticViews":                {FilterEmptyIn, FilterInDatabase, FilterRowsAndFrom},
	"Services":                     {FilterEmptyIn, FilterInDatabase},
	"SessionPolicies":              {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterEmptyOn, FilterOnAccount, FilterOnUser, FilterRowsAndFrom},
	"Stages":                       {FilterInSchema},
	"StorageLifecyclePolicies":     {FilterEmptyIn, FilterInDatabase, FilterInSchema},
	"Streamlits":                   {FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterInAccount},
	"Streams":                      {FilterInDatabase},
	"Tags":                         {FilterInDatabase, FilterInSchema, FilterInAccount},
	"Tasks":                        {FilterInDatabase, FilterInSchema, FilterInAccount, FilterLimit, FilterRowsAndFrom},
	"Users":                        {FilterRowsAndFrom},
	"Views":                        {FilterInDatabase, FilterInSchema, FilterRowsAndFrom},
}
