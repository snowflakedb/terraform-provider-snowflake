package helpers

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/snowflakedb/gosnowflake/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type AccountClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewAccountClient(context *TestClientContext, idsGenerator *IdsGenerator) *AccountClient {
	return &AccountClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *AccountClient) client() sdk.Accounts {
	return c.context.client.Accounts
}

func (c *AccountClient) UseOrgadmin(t *testing.T) func() {
	t.Helper()
	currentRole, err := c.context.client.ContextFunctions.CurrentRole(context.Background())
	assert.NoError(t, err)
	assert.NoError(t, c.context.client.Sessions.UseRole(context.Background(), sdk.NewUseRoleSessionRequest(snowflakeroles.Orgadmin)))
	return func() {
		assert.NoError(t, c.context.client.Sessions.UseRole(context.Background(), sdk.NewUseRoleSessionRequest(currentRole.Value)))
	}
}

// GetAccountIdentifier gets the account identifier from Snowflake API, by fetching the account locator
// and by filtering the list of accounts in replication accounts by it (because there is no direct way to get).
func (c *AccountClient) GetAccountIdentifier(t *testing.T) sdk.AccountIdentifier {
	t.Helper()
	ctx := context.Background()

	currentAccountLocator, err := c.context.client.ContextFunctions.CurrentAccount(ctx)
	require.NoError(t, err)

	replicationAccounts, err := c.context.client.ReplicationFunctions.ShowReplicationAccounts(ctx, sdk.NewShowReplicationAccountsRequest())
	require.NoError(t, err)

	for _, replicationAccount := range replicationAccounts {
		if replicationAccount.AccountLocator == currentAccountLocator.Value {
			return sdk.NewAccountIdentifier(replicationAccount.OrganizationName, replicationAccount.AccountName)
		}
	}
	t.Fatal("could not find the account identifier for the locator")
	return sdk.AccountIdentifier{}
}

func (c *AccountClient) Create(t *testing.T) (*sdk.Account, func()) {
	t.Helper()
	id := sdk.NewAccountObjectIdentifier(random.AccountName())
	name := random.AdminName()
	email := random.Email()
	publicKey, _ := random.GenerateRSAPublicKey(t)

	return c.CreateWithRequest(t, id, sdk.NewCreateAccountRequest(id, name, email).
		WithAdminRsaPublicKey(publicKey).
		WithEdition(sdk.AccountEditionStandard))
}

func (c *AccountClient) CreateWithRequest(t *testing.T, id sdk.AccountObjectIdentifier, req *sdk.CreateAccountRequest) (*sdk.Account, func()) {
	t.Helper()
	revertRole := c.UseOrgadmin(t)
	defer revertRole()

	err := c.client().Create(context.Background(), req)
	require.NoError(t, err)

	account, err := c.client().ShowByID(context.Background(), id)
	require.NoError(t, err)

	return account, c.DropFunc(t, id)
}

func (c *AccountClient) Alter(t *testing.T, req *sdk.AlterAccountRequest) {
	t.Helper()
	// Only alters that change other accounts (which require passing account name) require the ORGADMIN role.
	if req.Name != nil {
		revertRole := c.UseOrgadmin(t)
		defer revertRole()
	}
	err := c.client().Alter(context.Background(), req)
	require.NoError(t, err)
}

func (c *AccountClient) DropFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	return func() {
		require.NoError(t, c.Drop(t, id))
	}
}

func (c *AccountClient) Drop(t *testing.T, id sdk.AccountObjectIdentifier) error {
	t.Helper()
	ctx := context.Background()
	revertRole := c.UseOrgadmin(t)
	defer revertRole()
	return c.client().Drop(ctx, sdk.NewDropAccountRequest(id).WithIfExists(true).WithGracePeriodInDays(3))
}

type Region struct {
	SnowflakeRegion string `db:"snowflake_region"`
	Cloud           string `db:"cloud"`
	Region          string `db:"region"`
	DisplayName     string `db:"display_name"`
}

func (c *AccountClient) ShowRegions(t *testing.T) []Region {
	t.Helper()

	var regions []Region
	err := c.context.client.QueryForTests(context.Background(), &regions, "SHOW REGIONS")
	require.NoError(t, err)

	return regions
}

// ShowOrganizationContracts returns the contracts of the organization (SHOW ORGANIZATION CONTRACTS) using the ORGADMIN role.
func (c *AccountClient) ShowOrganizationContracts(t *testing.T) []sdk.OrganizationContract {
	t.Helper()
	revertRole := c.UseOrgadmin(t)
	defer revertRole()

	contracts, err := c.context.client.OrganizationAccounts.ShowContracts(context.Background())
	require.NoError(t, err)
	return contracts
}

func (c *AccountClient) Show(t *testing.T, id sdk.AccountObjectIdentifier) (*sdk.Account, error) {
	t.Helper()
	return c.client().ShowByID(context.Background(), id)
}

func (c *AccountClient) CreateAndLogIn(t *testing.T) (*sdk.Account, *sdk.Client, func()) {
	t.Helper()
	id := sdk.NewAccountObjectIdentifier(random.AccountName())
	name := random.AdminName()
	privateKey := random.GenerateRSAPrivateKey(t)
	publicKey, _ := random.GenerateRSAPublicKeyFromPrivateKey(t, privateKey)
	email := random.Email()

	account, accountCleanup := c.CreateWithRequest(t, id, sdk.NewCreateAccountRequest(id, name, email).
		WithAdminRsaPublicKey(publicKey).
		WithAdminUserType(sdk.UserTypeService).
		WithEdition(sdk.AccountEditionStandard))

	var client *sdk.Client
	require.Eventually(t, func() bool {
		newClient, err := sdk.NewClient(&gosnowflake.Config{
			Account:       fmt.Sprintf("%s-%s", account.OrganizationName, account.AccountName),
			User:          name,
			Host:          strings.TrimPrefix(*account.AccountLocatorUrl, `https://`),
			Authenticator: gosnowflake.AuthTypeJwt,
			PrivateKey:    privateKey,
			Role:          snowflakeroles.Accountadmin.Name(),
		})
		client = newClient
		return err == nil
	}, 2*time.Minute, time.Second*15)

	return account, client, accountCleanup
}
