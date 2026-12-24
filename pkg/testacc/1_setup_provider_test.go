package testacc

import (
	"context"
	"fmt"

	internalprovider "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/datasources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/oswrapper"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-mux/tf5to6server"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ProviderFactory = map[string]func() (tfprotov6.ProviderServer, error)

var (
	// TODO [SNOW-2661409]: check all the places using TestAccProvider directly
	TestAccProvider                 *schema.Provider
	TestAccProtoV6ProviderFactories map[string]func() (tfprotov6.ProviderServer, error)

	acceptanceTestsProviderCache *providerInitializationCache[cacheEntry]
)

type cacheEntry struct {
	clientErrorDiag diag.Diagnostics
	providerCtx     *internalprovider.Context
}

func setUpProvider() error {
	acceptanceTestsProviderCache = newProviderInitializationCache[cacheEntry]()

	TestAccProtoV6ProviderFactories, TestAccProvider = providerFactoryUsingCacheReturningProvider("AcceptanceTestDefault")

	return nil
}

var (
	functionsAndProceduresProviderFactory = providerFactoryUsingCache("FunctionsAndProcedures")
	tagsWithExperimentFlagProviderFactory = providerFactoryUsingCache("TagsWithExperimentFlag")
	// warehouseRequiredProviderFactory is for tests whose resources run statements that need an active warehouse:
	// queries (e.g., SELECT from POLICY_REFERENCES, TAG_REFERENCES, or ACCOUNT_USAGE), CALLs, CREATE SNOWFLAKE.CORE.<class>
	// instances, and CREATE DBT PROJECT. The default session can lose its warehouse, because the tests that create or
	// drop warehouses run on it, so these tests use this dedicated one; tests using it must not create warehouses.
	// Check that a resource needs a warehouse with noActiveWarehouseProviderFactory before using this one.
	warehouseRequiredProviderFactory = providerFactoryUsingCache("WarehouseRequired")
	// noActiveWarehouseProviderFactory runs on a session without an active warehouse. Every step using it must configure
	// the provider with providermodel.SnowflakeProvider().WithNoActiveWarehouse(), because the first Configure of a cache key wins.
	noActiveWarehouseProviderFactory = providerFactoryUsingCache("NoActiveWarehouse")
	// interactiveWarehouseProviderFactory should be used by interactive warehouse tests. CREATE INTERACTIVE WAREHOUSE
	// switches the session onto the new warehouse and there is no way to un-use it, so these tests must run on a
	// dedicated (isolated) session rather than the shared default one to avoid leaking that state into other tests.
	interactiveWarehouseProviderFactory, interactiveWarehouseProvider = providerFactoryUsingCacheReturningProvider("InteractiveWarehouse")
	adaptiveWarehouseProviderFactory                                  = providerFactoryUsingCache("AdaptiveWarehouse")
	explicitAccountAdminRoleProviderFactory                           = providerFactoryUsingCache("ExplicitAccountAdminRole")
	s3StageProviderFactory                                            = providerFactoryUsingCache("StageExternalS3")
	enabledByDefaultExperimentsDisabledProviderFactory                = providerFactoryUsingCache("EnabledByDefaultExperimentsDisabled")
	objectParameterUnsetOnDeleteProviderFactory                       = providerFactoryUsingCache("ObjectParameterUnsetOnDelete")
	grantAccountRoleShowCachingProviderFactory                        = providerFactoryUsingCache("GrantAccountRoleShowCaching")
	accountRoleShowCachingProviderFactory                             = providerFactoryUsingCache("AccountRoleShowCaching")
	grantsShowCachingProviderFactory                                  = providerFactoryUsingCache("GrantsShowCaching")
	experimentalHierarchyRenamesProviderFactory                       = providerFactoryUsingCache("ExperimentalHierarchyRenames")
	writeOnlyAttributesProviderFactory                                = providerFactoryUsingCache("WriteOnlyAttributes")
	importBooleanDefaultProviderFactory                               = providerFactoryUsingCache("ImportBooleanDefault")
	importPermissiveModeProviderFactory                               = providerFactoryUsingCache("ImportPermissiveMode")
	failoverGroupReadOnlyAutoSwitchProviderFactory                    = providerFactoryUsingCache("FailoverGroupReadOnlyAutoSwitch")
	viewCreateOrAlterProviderFactory                                  = providerFactoryUsingCache("ViewCreateOrAlter")
)

// TODO [SNOW-2661409]: secondary account can have also a different configuration, so for now we need to be careful; let's add some hash check for the config or something else to mitigate
var (
	secondaryAccountProviderFactory         = providerFactoryUsingCache("SecondaryAccount")
	gcpAccountProviderFactory               = providerFactoryUsingCache("GcpAccount")
	azureAccountProviderFactory             = providerFactoryUsingCache("AzureAccount")
	snowflakeDefaultsAccountProviderFactory = providerFactoryUsingCache("SnowflakeDefaultsAccount")
)

func acceptanceTestsProvider() *schema.Provider {
	p := provider.Provider()
	provider.MergeRegistered(p.ResourcesMap, resources.RegisteredAcceptanceResources())
	provider.MergeRegistered(p.DataSourcesMap, datasources.RegisteredAcceptanceDataSources())
	// Resources that are not generated yet stay here.
	// TODO(next postgres prs): Remove postgres resources from here
	mustSetResource(p.ResourcesMap, "snowflake_postgres_fork", resources.PostgresFork())
	mustSetResource(p.ResourcesMap, "snowflake_quota", resources.Quota())
	mustSetResource(p.DataSourcesMap, "snowflake_quotas", datasources.Quotas())
	return p
}

func mustSetResource(resources map[string]*schema.Resource, name string, resource *schema.Resource) {
	if _, exists := resources[name]; exists {
		panic("resource " + name + " is already registered")
	}
	resources[name] = resource
}

// TODO [SNOW-2661409]: we could keep the cache of provider configuration/provider per cache key
func providerFactoryUsingCache(key string) map[string]func() (tfprotov6.ProviderServer, error) {
	factory, _ := providerFactoryUsingCacheReturningProvider(key)
	return factory
}

func providerFactoryUsingCacheReturningProvider(key string) (map[string]func() (tfprotov6.ProviderServer, error), *schema.Provider) {
	p := acceptanceTestsProvider()
	p.ConfigureContextFunc = configureAcceptanceTestProviderWithCacheFunc(key)

	return map[string]func() (tfprotov6.ProviderServer, error){
		"snowflake": func() (tfprotov6.ProviderServer, error) {
			return tf5to6server.UpgradeServer(
				context.Background(),
				p.GRPCProvider,
			)
		},
	}, p
}

// TODO [SNOW-2661409]: check which of the usages wants to really be without cache and which could utilize a dedicated cache entry
func providerFactoryWithoutCache() map[string]func() (tfprotov6.ProviderServer, error) {
	factory, _ := providerFactoryWithoutCacheReturningProvider()
	return factory
}

func providerFactoryWithoutCacheReturningProvider() (map[string]func() (tfprotov6.ProviderServer, error), *schema.Provider) {
	p := acceptanceTestsProvider()
	p.ConfigureContextFunc = configureAcceptanceTestProvider

	return map[string]func() (tfprotov6.ProviderServer, error){
		"snowflake": func() (tfprotov6.ProviderServer, error) {
			return tf5to6server.UpgradeServer(
				context.Background(),
				p.GRPCProvider,
			)
		},
	}, p
}

func configureAcceptanceTestProviderWithCacheFunc(key string) func(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
	return func(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
		entry := acceptanceTestsProviderCache.getOrInit(key, func() cacheEntry {
			providerCtx, clientErrorDiag := configureAcceptanceTestProvider(ctx, d)
			return cacheEntry{
				providerCtx:     providerCtx.(*internalprovider.Context),
				clientErrorDiag: clientErrorDiag,
			}
		})
		return entry.providerCtx, entry.clientErrorDiag
	}
}

func configureAcceptanceTestProvider(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
	accTestLog.Printf("[DEBUG] Initializing acceptance test provider")

	providerCtx, clientErrorDiag := provider.ConfigureProvider(ctx, d)

	if providerCtx != nil && oswrapper.Getenv(fmt.Sprintf("%v", testenvs.EnableAllPreviewFeatures)) == "true" {
		providerCtx.(*internalprovider.Context).EnabledFeatures = previewfeatures.AllPreviewFeatures
	}

	return providerCtx, clientErrorDiag
}
