package testacc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random/acceptancetests"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testprofiles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/snowflakedb/gosnowflake/v2"
)

const AcceptanceTestPrefix = "acc_test_"

var (
	TestDatabaseName  = fmt.Sprintf("%sdb_%s", AcceptanceTestPrefix, acceptancetests.ObjectsSuffix)
	TestSchemaName    = fmt.Sprintf("%ssc_%s", AcceptanceTestPrefix, acceptancetests.ObjectsSuffix)
	TestWarehouseName = fmt.Sprintf("%swh_%s", AcceptanceTestPrefix, acceptancetests.ObjectsSuffix)

	NonExistingAccountObjectIdentifier  = sdk.NewAccountObjectIdentifier("does_not_exist")
	NonExistingDatabaseObjectIdentifier = sdk.NewDatabaseObjectIdentifier(TestDatabaseName, "does_not_exist")
	NonExistingSchemaObjectIdentifier   = sdk.NewSchemaObjectIdentifier(TestDatabaseName, TestSchemaName, "does_not_exist")
)

// TODO [SNOW-1325306]: make logging level configurable
// TODO [SNOW-1325306]: adjust during logger rework (e.g. use in model builders); maybe use log/slog
var accTestLog = log.New(os.Stdout, "", log.LstdFlags)

type snowflakeTestEnvironmentContext struct {
	config     *gosnowflake.Config
	client     *sdk.Client
	testClient *helpers.TestClient
	database   *sdk.Database
	schema     *sdk.Schema
	warehouse  *sdk.Warehouse
}

type acceptanceTestContext struct {
	defaultTestEnv           snowflakeTestEnvironmentContext
	secondaryTestEnv         snowflakeTestEnvironmentContext
	thirdTestEnv             snowflakeTestEnvironmentContext
	azureTestEnv             snowflakeTestEnvironmentContext
	gcpTestEnv               snowflakeTestEnvironmentContext
	snowflakeDefaultsTestEnv snowflakeTestEnvironmentContext

	// gcpPubSubNotificationIntegration is shared by all the tests needing one and lives on the default account only,
	// because the account-wide limit of GCP Pubsub queue integrations is 10.
	gcpPubSubNotificationIntegration *sdk.NotificationIntegration

	cleanups []func()
}

var atc acceptanceTestContext

func TestMain(m *testing.M) {
	exitVal := execute(m)
	os.Exit(exitVal)
}

func execute(m *testing.M) int {
	defer timer("acceptance tests", accTestLog)()
	defer cleanup()
	setup()
	exitVal := m.Run()
	return exitVal
}

func setup() {
	accTestLog.Printf("[INFO] Running acceptance tests setup")

	err := atc.initialize()
	if err != nil {
		accTestLog.Printf("[ERROR] Acceptance test context initialization failed with: `%s`", err)
		cleanup()
		os.Exit(1)
	}
}

// TODO [SNOW-2298294]: extract more convenience methods for reuse
// TODO [SNOW-2298294]: potentially extract test context logic into separate directory
func (atc *acceptanceTestContext) initialize() error {
	accTestLog.Printf("[INFO] Initializing acceptance test context")

	enableAcceptance := os.Getenv(fmt.Sprintf("%v", testenvs.EnableAcceptance))
	if enableAcceptance == "" {
		return fmt.Errorf("acceptance tests cannot be run; set %s env to run them", testenvs.EnableAcceptance)
	}

	testObjectSuffix := os.Getenv(fmt.Sprintf("%v", testenvs.TestObjectsSuffix))
	requireTestObjectSuffix := os.Getenv(fmt.Sprintf("%v", testenvs.RequireTestObjectsSuffix))
	if requireTestObjectSuffix != "" && testObjectSuffix == "" {
		return fmt.Errorf("test object suffix is required for this test run; set %s env", testenvs.TestObjectsSuffix)
	}

	ctx := context.Background()

	if err := atc.initializeSnowflakeEnvironment(ctx, testprofiles.Default, &atc.defaultTestEnv); err != nil {
		return err
	}

	// the cleanup is registered even on error, because the creation may have partially succeeded
	notificationIntegration, notificationIntegrationCleanup, err := testClient().CreateTestGcpPubSubNotificationIntegration(ctx)
	atc.cleanups = append(atc.cleanups, notificationIntegrationCleanup)
	if err != nil {
		return err
	}
	atc.gcpPubSubNotificationIntegration = notificationIntegration

	// TODO [SNOW-1763603]: what do we do with SimplifiedIntegrationTestsSetup
	if os.Getenv(string(testenvs.SimplifiedIntegrationTestsSetup)) == "" {
		if err := logCurrentSnowflakeVersion(ctx, atc.defaultTestEnv.testClient, testprofiles.Default); err != nil {
			return err
		}

		if err := atc.initializeSnowflakeEnvironment(ctx, testprofiles.Secondary, &atc.secondaryTestEnv); err != nil {
			return err
		}
		if err := logCurrentSnowflakeVersion(ctx, atc.secondaryTestEnv.testClient, testprofiles.Secondary); err != nil {
			return err
		}

		if atc.secondaryTestEnv.config.Account == atc.defaultTestEnv.config.Account {
			accTestLog.Printf("[WARN] Default and secondary configs are set to the same account; it may cause problems in tests requiring multiple accounts")
		}

		if errs := errors.Join(
			atc.initializeSnowflakeEnvironment(ctx, testprofiles.Third, &atc.thirdTestEnv),
			atc.initializeSnowflakeEnvironment(ctx, testprofiles.Azure, &atc.azureTestEnv),
			atc.initializeSnowflakeEnvironment(ctx, testprofiles.Gcp, &atc.gcpTestEnv),
		); errs != nil {
			return errs
		}
		if errs := errors.Join(
			logCurrentSnowflakeVersion(ctx, atc.thirdTestEnv.testClient, testprofiles.Third),
			logCurrentSnowflakeVersion(ctx, atc.azureTestEnv.testClient, testprofiles.Azure),
			logCurrentSnowflakeVersion(ctx, atc.gcpTestEnv.testClient, testprofiles.Gcp),
		); errs != nil {
			return errs
		}

		if errs := errors.Join(
			testClient().EnsureQuotedIdentifiersIgnoreCaseIsSetToFalse(ctx),
			testClient().EnsureEnableIdentifierFirstLoginIsSetToTrue(ctx),
			testClient().EnsureTestUserProperties(ctx),
			testClient().EnsureEssentialRolesExist(ctx),
			secondaryTestClient().EnsureQuotedIdentifiersIgnoreCaseIsSetToFalse(ctx),
			secondaryTestClient().EnsureEnableIdentifierFirstLoginIsSetToTrue(ctx),
			secondaryTestClient().EnsureTestUserProperties(ctx),
			secondaryTestClient().EnsureEssentialRolesExist(ctx),
			azureTestClient().EnsureQuotedIdentifiersIgnoreCaseIsSetToFalse(ctx),
			azureTestClient().EnsureEnableIdentifierFirstLoginIsSetToTrue(ctx),
			azureTestClient().EnsureTestUserProperties(ctx),
			azureTestClient().EnsureEssentialRolesExist(ctx),
			gcpTestClient().EnsureQuotedIdentifiersIgnoreCaseIsSetToFalse(ctx),
			gcpTestClient().EnsureEnableIdentifierFirstLoginIsSetToTrue(ctx),
			gcpTestClient().EnsureTestUserProperties(ctx),
			gcpTestClient().EnsureEssentialRolesExist(ctx),
		); errs != nil {
			return errs
		}

		if testenvs.GetSnowflakeEnvironmentWithProdDefault() == testenvs.SnowflakeNonProdEnvironment {
			if err := atc.initializeSnowflakeEnvironment(ctx, testprofiles.SnowflakeDefaults, &atc.snowflakeDefaultsTestEnv); err != nil {
				return err
			}
			if err := logCurrentSnowflakeVersion(ctx, atc.snowflakeDefaultsTestEnv.testClient, testprofiles.SnowflakeDefaults); err != nil {
				return err
			}

			// no setup assertions as the snowflake defaults account is expected to have no predefined objects
		}
	}

	// The Openflow connector tests need the pre-provisioned runtime to be ACTIVE, which only the Openflow pipeline guarantees.
	if os.Getenv(string(testenvs.TestOpenflow)) != "" {
		if err := testClient().EnsureOpenflowRuntimeIsActive(ctx); err != nil {
			return err
		}
	}

	if err := setUpProvider(); err != nil {
		return fmt.Errorf("cannot set up the provider for the acceptance tests, err: %w", err)
	}

	return nil
}

func (atc *acceptanceTestContext) initializeSnowflakeEnvironment(
	ctx context.Context,
	profile string,
	envCtx *snowflakeTestEnvironmentContext,
) error {
	config, client, err := setUpSdkClient(profile, "acceptance")
	if err != nil {
		return err
	}
	tc := helpers.NewTestClient(
		client,
		TestDatabaseName,
		TestSchemaName,
		TestWarehouseName,
		acceptancetests.ObjectsSuffix,
		testenvs.GetSnowflakeEnvironmentWithProdDefault(),
	)

	database, databaseCleanup, err := tc.CreateTestDatabase(ctx, true)
	if err != nil {
		return err
	}
	atc.cleanups = append(atc.cleanups, databaseCleanup)

	schema, schemaCleanup, err := tc.CreateTestSchema(ctx, true)
	if err != nil {
		return err
	}
	atc.cleanups = append(atc.cleanups, schemaCleanup)

	warehouse, warehouseCleanup, err := tc.CreateTestWarehouse(ctx, true)
	if err != nil {
		return err
	}
	atc.cleanups = append(atc.cleanups, warehouseCleanup)

	*envCtx = snowflakeTestEnvironmentContext{
		config:     config,
		client:     client,
		testClient: tc,
		database:   database,
		schema:     schema,
		warehouse:  warehouse,
	}

	return nil
}

func cleanup() {
	accTestLog.Printf("[INFO] Running acceptance tests cleanup")
	for _, cleanupFunc := range atc.cleanups {
		if cleanupFunc != nil {
			defer cleanupFunc()
		}
	}
}

func logCurrentSnowflakeVersion(ctx context.Context, tc *helpers.TestClient, profile string) error {
	version, err := tc.GetCurrentSnowflakeVersion(ctx)
	if err != nil {
		return fmt.Errorf("getting current Snowflake version for profile %s: %w", profile, err)
	}
	accTestLog.Printf("[INFO] Current Snowflake version for profile %s: %s", profile, version)
	return nil
}

func testClient() *helpers.TestClient {
	return atc.defaultTestEnv.testClient
}

func secondaryTestClient() *helpers.TestClient {
	return atc.secondaryTestEnv.testClient
}

func thirdTestClient() *helpers.TestClient {
	return atc.thirdTestEnv.testClient
}

func azureTestClient() *helpers.TestClient {
	return atc.azureTestEnv.testClient
}

func gcpTestClient() *helpers.TestClient {
	return atc.gcpTestEnv.testClient
}

func snowflakeDefaultsTestClient() *helpers.TestClient {
	return atc.snowflakeDefaultsTestEnv.testClient
}

// gcpPubSubNotificationIntegration returns the notification integration shared by the whole test run.
// Do not drop it in the tests; it's cleaned up together with the rest of the test setup.
func gcpPubSubNotificationIntegration() *sdk.NotificationIntegration {
	return atc.gcpPubSubNotificationIntegration
}
