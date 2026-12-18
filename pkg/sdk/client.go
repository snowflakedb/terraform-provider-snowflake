package sdk

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/internal/tracking"
	"github.com/jmoiron/sqlx"
	"github.com/snowflakedb/gosnowflake/v2"
)

type Client struct {
	config         *gosnowflake.Config
	db             *sqlx.DB
	sessionID      string
	accountLocator string

	// System-Defined Functions
	ContextFunctions     ContextFunctions
	SystemFunctions      SystemFunctions
	ReplicationFunctions ReplicationFunctions

	// DDL Commands
	Accounts                     Accounts
	AggregationPolicies          AggregationPolicies
	Alerts                       Alerts
	ApiIntegrations              ApiIntegrations
	ApplicationPackages          ApplicationPackages
	ApplicationRoles             ApplicationRoles
	Applications                 Applications
	AuthenticationPolicies       AuthenticationPolicies
	BackupPolicies               BackupPolicies
	BackupSets                   BackupSets
	Budgets                      Budgets
	CatalogIntegrations          CatalogIntegrations
	CodeBundles                  CodeBundles
	ComputePools                 ComputePools
	Connections                  Connections
	CortexAgents                 CortexAgents
	CortexSearchServices         CortexSearchServices
	DataMovementRules            DataMovementRules
	DatabaseRoles                DatabaseRoles
	Databases                    Databases
	DataMetricFunctionReferences DataMetricFunctionReferences
	DynamicTables                DynamicTables
	ExternalAccessIntegrations   ExternalAccessIntegrations
	ExternalFunctions            ExternalFunctions
	ExternalVolumes              ExternalVolumes
	ExternalTables               ExternalTables
	EventTables                  EventTables
	FailoverGroups               FailoverGroups
	FeaturePolicies              FeaturePolicies
	FileFormats                  FileFormats
	FileFormatsLegacy            FileFormatsLegacy
	Functions                    Functions
	GitRepositories              GitRepositories
	Grants                       Grants
	HybridTables                 HybridTables
	IcebergTables                IcebergTables
	ImageRepositories            ImageRepositories
	IngressPolicies              IngressPolicies
	JoinPolicies                 JoinPolicies
	DcmProjects                  DcmProjects
	DbtProjects                  DbtProjects
	Listings                     Listings
	MaintenancePolicies          MaintenancePolicies
	ManagedAccounts              ManagedAccounts
	MaskingPolicies              MaskingPolicies
	MaterializedViews            MaterializedViews
	McpServers                   McpServers
	NetworkPolicies              NetworkPolicies
	NetworkRules                 NetworkRules
	Notebooks                    Notebooks
	NotificationIntegrations     NotificationIntegrations
	OpenflowConnectorDefinitions OpenflowConnectorDefinitions
	OpenflowConnectors           OpenflowConnectors
	OpenflowDeployments          OpenflowDeployments
	OpenflowRuntimes             OpenflowRuntimes
	OrganizationAccounts         OrganizationAccounts
	PackagesPolicies             PackagesPolicies
	Parameters                   Parameters
	PasswordPolicies             PasswordPolicies
	Pipes                        Pipes
	PolicyReferences             PolicyReferences
	ProjectionPolicies           ProjectionPolicies
	DataMovementPolicies         DataMovementPolicies
	PostgresInstances            PostgresInstances
	PostgresMirrors              PostgresMirrors
	PrivacyPolicies              PrivacyPolicies
	Procedures                   Procedures
	Quotas                       Quotas
	ReplicationGroups            ReplicationGroups
	ResourceMonitors             ResourceMonitors
	Roles                        Roles
	RowAccessPolicies            RowAccessPolicies
	Schemas                      Schemas
	Secrets                      Secrets
	SecurityIntegrations         SecurityIntegrations
	SemanticViews                SemanticViews
	Services                     Services
	Sequences                    Sequences
	SessionPolicies              SessionPolicies
	Sessions                     Sessions
	Shares                       Shares
	SnowflakeIntelligences       SnowflakeIntelligences
	Stages                       Stages
	StorageIntegrations          StorageIntegrations
	StorageLifecyclePolicies     StorageLifecyclePolicies
	Streamlits                   Streamlits
	Streams                      Streams
	Tables                       Tables
	TagReferences                TagReferences
	Tags                         Tags
	Tasks                        Tasks
	Users                        Users
	UserProgrammaticAccessTokens UserProgrammaticAccessTokens
	Views                        Views
	Warehouses                   Warehouses
}

func (c *Client) GetAccountLocator() string {
	return c.accountLocator
}

func (c *Client) GetConfig() *gosnowflake.Config {
	return c.config
}

func (c *Client) GetConn() *sqlx.DB {
	return c.db
}

func NewDefaultClient(opts ...func(*FileReaderConfig)) (*Client, error) {
	return NewClient(nil, opts...)
}

func NewClient(cfg *gosnowflake.Config, opts ...func(*FileReaderConfig)) (*Client, error) {
	var err error
	if cfg == nil {
		log.Printf("[DEBUG] Searching for default config in credentials chain...")
		cfg = DefaultConfig(opts...)
	}

	// If authenticator was not set on any level we use the driver's default.
	if cfg.Authenticator == GosnowflakeAuthTypeEmpty {
		cfg.Authenticator = gosnowflake.AuthTypeSnowflake
	}

	dsn, err := gosnowflake.DSN(cfg)
	if err != nil {
		return nil, err
	}

	db, err := sqlx.Connect("snowflake", dsn)
	if err != nil {
		return nil, fmt.Errorf("open snowflake connection: %w", err)
	}

	client := &Client{
		// snowflake does not adhere to the normal sql driver interface, so we have to use unsafe
		db:     db.Unsafe(),
		config: cfg,
	}
	client.initialize()

	err = client.Ping()
	if err != nil {
		return nil, fmt.Errorf("ping snowflake: %w", err)
	}
	ctx := context.Background()
	currentAccount, err := client.ContextFunctions.CurrentAccount(ctx)
	if err != nil {
		return nil, fmt.Errorf("get current account: %w", err)
	}
	client.accountLocator = currentAccount.Value

	sessionID, err := client.ContextFunctions.CurrentSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("get current session: %w", err)
	}
	client.sessionID = sessionID.Value
	log.Printf("[DEBUG] connection success! Account: %s", currentAccount.Value)

	return client, nil
}

func (c *Client) initialize() {
	c.Accounts = &accounts{client: c}
	c.AggregationPolicies = &aggregationPolicies{client: c}
	c.Alerts = &alerts{client: c}
	c.ApiIntegrations = &apiIntegrations{client: c}
	c.ApplicationPackages = &applicationPackages{client: c}
	c.ApplicationRoles = &applicationRoles{client: c}
	c.Applications = &applications{client: c}
	c.AuthenticationPolicies = &authenticationPolicies{client: c}
	c.BackupPolicies = &backupPolicies{client: c}
	c.BackupSets = &backupSets{client: c}
	c.Budgets = &budgets{client: c}
	c.CatalogIntegrations = &catalogIntegrations{client: c}
	c.CodeBundles = &codeBundles{client: c}
	c.ComputePools = &computePools{client: c}
	c.Connections = &connections{client: c}
	c.ContextFunctions = &contextFunctions{client: c}
	c.CortexAgents = &cortexAgents{client: c}
	c.CortexSearchServices = &cortexSearchServices{client: c}
	c.DataMovementRules = &dataMovementRules{client: c}
	c.DatabaseRoles = &databaseRoles{client: c}
	c.Databases = &databases{client: c}
	c.DataMetricFunctionReferences = &dataMetricFunctionReferences{client: c}
	c.DynamicTables = &dynamicTables{client: c}
	c.ExternalAccessIntegrations = &externalAccessIntegrations{client: c}
	c.ExternalFunctions = &externalFunctions{client: c}
	c.ExternalVolumes = &externalVolumes{client: c}
	c.ExternalTables = &externalTables{client: c}
	c.EventTables = &eventTables{client: c}
	c.FailoverGroups = &failoverGroups{client: c}
	c.FeaturePolicies = &featurePolicies{client: c}
	c.FileFormats = &fileFormats{client: c}
	c.FileFormatsLegacy = &fileFormatsLegacy{client: c}
	c.Functions = &functions{client: c}
	c.GitRepositories = &gitRepositories{client: c}
	c.Grants = &grants{client: c}
	c.HybridTables = &hybridTables{client: c}
	c.IcebergTables = &icebergTables{client: c}
	c.ImageRepositories = &imageRepositories{client: c}
	c.IngressPolicies = &ingressPolicies{client: c}
	c.JoinPolicies = &joinPolicies{client: c}
	c.DcmProjects = &dcmProjects{client: c}
	c.DbtProjects = &dbtProjects{client: c}
	c.Listings = &listings{client: c}
	c.MaintenancePolicies = &maintenancePolicies{client: c}
	c.ManagedAccounts = &managedAccounts{client: c}
	c.MaskingPolicies = &maskingPolicies{client: c}
	c.MaterializedViews = &materializedViews{client: c}
	c.McpServers = &mcpServers{client: c}
	c.NetworkPolicies = &networkPolicies{client: c}
	c.NetworkRules = &networkRules{client: c}
	c.Notebooks = &notebooks{client: c}
	c.NotificationIntegrations = &notificationIntegrations{client: c}
	c.OpenflowConnectorDefinitions = &openflowConnectorDefinitions{client: c}
	c.OpenflowConnectors = &openflowConnectors{client: c}
	c.OpenflowDeployments = &openflowDeployments{client: c}
	c.OpenflowRuntimes = &openflowRuntimes{client: c}
	c.OrganizationAccounts = &organizationAccounts{client: c}
	c.PackagesPolicies = &packagesPolicies{client: c}
	c.Parameters = &parameters{client: c}
	c.PasswordPolicies = &passwordPolicies{client: c}
	c.Pipes = &pipes{client: c}
	c.PolicyReferences = &policyReferences{client: c}
	c.ProjectionPolicies = &projectionPolicies{client: c}
	c.DataMovementPolicies = &dataMovementPolicies{client: c}
	c.PostgresInstances = &postgresInstances{client: c}
	c.PostgresMirrors = &postgresMirrors{client: c}
	c.PrivacyPolicies = &privacyPolicies{client: c}
	c.Procedures = &procedures{client: c}
	c.Quotas = &quotas{client: c}
	c.ReplicationFunctions = &replicationFunctions{client: c}
	c.ReplicationGroups = &replicationGroups{client: c}
	c.ResourceMonitors = &resourceMonitors{client: c}
	c.Roles = &roles{client: c}
	c.RowAccessPolicies = &rowAccessPolicies{client: c}
	c.Schemas = &schemas{client: c}
	c.Secrets = &secrets{client: c}
	c.SecurityIntegrations = &securityIntegrations{client: c}
	c.SemanticViews = &semanticViews{client: c}
	c.Sequences = &sequences{client: c}
	c.Services = &services{client: c}
	c.SessionPolicies = &sessionPolicies{client: c}
	c.Sessions = &sessions{client: c}
	c.Shares = &shares{client: c}
	c.SnowflakeIntelligences = &snowflakeIntelligences{client: c}
	c.Stages = &stages{client: c}
	c.StorageIntegrations = &storageIntegrations{client: c}
	c.StorageLifecyclePolicies = &storageLifecyclePolicies{client: c}
	c.Streamlits = &streamlits{client: c}
	c.Streams = &streams{client: c}
	c.SystemFunctions = &systemFunctions{client: c}
	c.Tables = &tables{client: c}
	c.TagReferences = &tagReferences{client: c}
	c.Tags = &tags{client: c}
	c.Tasks = &tasks{client: c}
	c.Users = &users{client: c}
	c.UserProgrammaticAccessTokens = &userProgrammaticAccessTokens{client: c}
	c.Views = &views{client: c}
	c.Warehouses = &warehouses{client: c}
}

func (c *Client) Ping() error {
	return c.db.Ping()
}

func (c *Client) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// AddTelemetry queues a custom in-band driver telemetry event.
func (c *Client) AddTelemetry(ctx context.Context, data map[string]string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("client is not connected")
	}
	conn, err := c.db.Conn(ctx)
	if err != nil {
		return err
	}
	// Always go through conn.Raw: database/sql forbids using the driver conn
	// outside Raw, so we do not cache SnowflakeConnection on Client.
	addErr := conn.Raw(func(driverConn any) error {
		sc, ok := driverConn.(gosnowflake.SnowflakeConnection)
		if !ok {
			return fmt.Errorf("driver connection is %T, not gosnowflake.SnowflakeConnection", driverConn)
		}
		return sc.AddTelemetryData(ctx, time.Now(), data)
	})
	closeErr := conn.Close()
	if addErr != nil {
		return addErr
	}
	return closeErr
}

type accountLocatorContextKey struct{}

var snowflakeAccountLocatorContextKey accountLocatorContextKey

// Exec executes a query that does not return rows.
func (c *Client) exec(ctx context.Context, sql string) (sql.Result, error) {
	ctx = context.WithValue(ctx, snowflakeAccountLocatorContextKey, c.accountLocator)
	sql = appendQueryMetadata(ctx, sql)
	result, err := c.db.ExecContext(ctx, sql)
	return result, decodeDriverError(err)
}

// query runs a query and returns the rows. dest is expected to be a slice of structs.
func (c *Client) query(ctx context.Context, dest any, sql string) error {
	ctx = context.WithValue(ctx, snowflakeAccountLocatorContextKey, c.accountLocator)
	sql = appendQueryMetadata(ctx, sql)
	return decodeDriverError(c.db.SelectContext(ctx, dest, sql))
}

// queryOne runs a query and returns one row. dest is expected to be a pointer to a struct.
func (c *Client) queryOne(ctx context.Context, dest any, sql string) error {
	ctx = context.WithValue(ctx, snowflakeAccountLocatorContextKey, c.accountLocator)
	sql = appendQueryMetadata(ctx, sql)
	return decodeDriverError(c.db.GetContext(ctx, dest, sql))
}

func appendQueryMetadata(ctx context.Context, sql string) string {
	if metadata, ok := tracking.FromContext(ctx); ok {
		newSql, err := tracking.AppendMetadata(sql, metadata)
		if err != nil {
			log.Printf("[ERROR] failed to append metadata tracking: %v", err)
			return sql
		}
		return newSql
	}
	return sql
}
