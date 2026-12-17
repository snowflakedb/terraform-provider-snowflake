package helpers

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
)

type MockAccountInformation struct {
	AccountLocator string
}

func (m MockAccountInformation) GetAccountLocator() string {
	return m.AccountLocator
}

func TestEnsureValidAccountIsUsed(t *testing.T) {
	accountLocator := "ABC123123"

	testClient := TestClient{
		AccountInformation: &MockAccountInformation{
			AccountLocator: accountLocator,
		},
	}

	t.Run("valid account: the test shouldn't be skipped", func(t *testing.T) {
		t.Setenv(string(testenvs.TestAccountCreate), "1")
		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), accountLocator)
		defer func() {
			if t.Skipped() {
				t.Errorf("Expected test to run with valid account, but it was skipped")
			}
		}()
		testClient.EnsureValidNonProdAccountIsUsed(t)
	})

	t.Run(fmt.Sprintf("invalid account is used: should skip the tests as %s is not set", testenvs.TestAccountCreate), func(t *testing.T) {
		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), accountLocator)
		t.Setenv(string(testenvs.TestAccountCreate), "")
		defer func() {
			if !t.Skipped() {
				t.Errorf("Expected test to be skipped due to missing %s environment variable", testenvs.TestAccountCreate)
			}
		}()
		testClient.EnsureValidNonProdAccountIsUsed(t)
	})

	t.Run(fmt.Sprintf("invalid account is used: should skip the tests as %s is not set", testenvs.TestNonProdModifiableAccountLocator), func(t *testing.T) {
		t.Setenv(string(testenvs.TestAccountCreate), "1")
		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), "")
		defer func() {
			if !t.Skipped() {
				t.Errorf("Expected test to be skipped due to missing %s environment variable", testenvs.TestNonProdModifiableAccountLocator)
			}
		}()
		testClient.EnsureValidNonProdAccountIsUsed(t)
	})
}

type mockOrganizationAccounts struct {
	ShowResult    []sdk.OrganizationAccount
	ShowResultErr error
}

func (m *mockOrganizationAccounts) Show(ctx context.Context, request *sdk.ShowOrganizationAccountRequest) ([]sdk.OrganizationAccount, error) {
	return m.ShowResult, m.ShowResultErr
}

func (m *mockOrganizationAccounts) ShowByID(ctx context.Context, id sdk.AccountObjectIdentifier) (*sdk.OrganizationAccount, error) {
	return nil, nil
}

func (m *mockOrganizationAccounts) ShowByIDSafely(ctx context.Context, id sdk.AccountObjectIdentifier) (*sdk.OrganizationAccount, error) {
	return nil, nil
}

func (m *mockOrganizationAccounts) Create(ctx context.Context, request *sdk.CreateOrganizationAccountRequest) error {
	return nil
}

func (m *mockOrganizationAccounts) Alter(ctx context.Context, request *sdk.AlterOrganizationAccountRequest) error {
	return nil
}

func (m *mockOrganizationAccounts) ShowContracts(ctx context.Context) ([]sdk.OrganizationContract, error) {
	return nil, nil
}

func (m *mockOrganizationAccounts) ShowParameters(ctx context.Context) ([]*sdk.Parameter, error) {
	return nil, nil
}

func (m *mockOrganizationAccounts) ShowParametersDetails(ctx context.Context) (*sdk.AccountParametersDetails, error) {
	return nil, nil
}

func (m *mockOrganizationAccounts) UnsetAllParameters(ctx context.Context) error {
	return nil
}

func (m *mockOrganizationAccounts) UnsetPolicySafely(ctx context.Context, kind sdk.PolicyKind) error {
	return nil
}

func (m *mockOrganizationAccounts) SetPolicySafely(ctx context.Context, kind sdk.PolicyKind, id sdk.SchemaObjectIdentifier) error {
	return nil
}

func (m *mockOrganizationAccounts) UnsetAll(ctx context.Context) error { return nil }

func TestEnsureValidOrganizationAccountIsUsed(t *testing.T) {
	accountLocator := "ABC123123"
	anotherAccountLocator := "DEF456456"

	organizationAccounts := &mockOrganizationAccounts{
		ShowResult: []sdk.OrganizationAccount{
			{
				AccountLocator: accountLocator,
			},
		},
	}

	client := sdk.Client{
		OrganizationAccounts: organizationAccounts,
	}

	testClient := TestClient{
		AccountInformation: &MockAccountInformation{
			AccountLocator: accountLocator,
		},
		context: &TestClientContext{
			client: &client,
		},
	}

	t.Run("valid organization account: the test shouldn't be skipped", func(t *testing.T) {
		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), accountLocator)
		defer func() {
			if t.Skipped() {
				t.Errorf("Expected test to run with valid account, but it was skipped")
			}
		}()
		testClient.EnsureValidNonProdOrganizationAccountIsUsed(t)
	})

	t.Run(fmt.Sprintf("invalid account is used: should skip the tests as %s is not set", testenvs.TestNonProdModifiableAccountLocator), func(t *testing.T) {
		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), "")
		defer func() {
			if !t.Skipped() {
				t.Errorf("Expected test to be skipped due to missing %s environment variable", testenvs.TestNonProdModifiableAccountLocator)
			}
		}()
		testClient.EnsureValidNonProdOrganizationAccountIsUsed(t)
	})

	t.Run("invalid organization account: SHOW ORGANIZATION ACCOUNTS error", func(t *testing.T) {
		organizationAccounts.ShowResultErr = errors.New("SHOW ORGANIZATION ACCOUNTS error")
		t.Cleanup(func() {
			organizationAccounts.ShowResultErr = nil
		})

		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), accountLocator)

		// New testing.T instance has to be used to avoid failures caused by the check
		tt := new(testing.T)
		testClient.EnsureValidNonProdOrganizationAccountIsUsed(tt)
		assert.True(t, tt.Failed())
	})

	t.Run("invalid organization account: account locator not matching", func(t *testing.T) {
		t.Setenv(string(testenvs.TestNonProdModifiableAccountLocator), anotherAccountLocator)
		defer func() {
			if !t.Skipped() {
				t.Errorf("Expected test to be skipped due to SHOW ORGANIZATION ACCOUNTS error")
			}
		}()
		testClient.EnsureValidNonProdOrganizationAccountIsUsed(t)
	})
}
