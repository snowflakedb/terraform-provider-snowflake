package resources

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_shareAfterSetFieldsNotSetByReadExt(t *testing.T) {
	id := sdk.NewAccountObjectIdentifier("SHARE")

	t.Run("outbound share", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, shareSchema, map[string]any{})
		err := shareAfterSetFieldsNotSetByReadExt(context.Background(), d, nil, id, &sdk.Share{Kind: sdk.ShareKindOutbound}, false)
		require.NoError(t, err)
	})

	t.Run("inbound share", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, shareSchema, map[string]any{})
		err := shareAfterSetFieldsNotSetByReadExt(context.Background(), d, nil, id, &sdk.Share{Kind: sdk.ShareKindInbound}, false)
		require.ErrorContains(t, err, "invalid share kind, expected OUTBOUND, got INBOUND")
	})
}

func Test_accountIdentifiersFromSlice(t *testing.T) {
	t.Run("valid accounts", func(t *testing.T) {
		result, err := accountIdentifiersFromSlice([]string{"org1.account1", `"org2"."account2"`})
		require.NoError(t, err)
		assert.Equal(t, []sdk.AccountIdentifier{sdk.NewAccountIdentifier("org1", "account1"), sdk.NewAccountIdentifier("org2", "account2")}, result)
	})

	t.Run("empty", func(t *testing.T) {
		result, err := accountIdentifiersFromSlice(nil)
		require.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("invalid account does not panic", func(t *testing.T) {
		_, err := accountIdentifiersFromSlice([]string{"org1.account1", "incorrect"})
		require.Error(t, err)
	})
}

func Test_shareAccountsDifference(t *testing.T) {
	account := func(name string) sdk.AccountIdentifier { return sdk.NewAccountIdentifier("org", name) }

	t.Run("accounts of the first list that are not in the second one", func(t *testing.T) {
		result := shareAccountsDifference(
			[]sdk.AccountIdentifier{account("a"), account("b"), account("c")},
			[]sdk.AccountIdentifier{account("b")},
		)
		assert.Equal(t, []sdk.AccountIdentifier{account("a"), account("c")}, result)
	})

	t.Run("the accounts are compared ignoring case", func(t *testing.T) {
		result := shareAccountsDifference(
			[]sdk.AccountIdentifier{account("ACCOUNT_A"), account("account_b")},
			[]sdk.AccountIdentifier{account("account_a"), account("ACCOUNT_B")},
		)
		assert.Empty(t, result)
	})

	t.Run("empty lists", func(t *testing.T) {
		assert.Empty(t, shareAccountsDifference(nil, []sdk.AccountIdentifier{account("a")}))
		assert.Equal(t, []sdk.AccountIdentifier{account("a")}, shareAccountsDifference([]sdk.AccountIdentifier{account("a")}, nil))
		assert.Empty(t, shareAccountsDifference(nil, nil))
	})
}

// fakeShares records the ALTER SHARE calls and fails the one with the number failAlter (counted from 1).
type fakeShares struct {
	sdk.Shares
	databaseName   string
	failAlter      int
	calls          []string
	added, removed []string
}

func (f *fakeShares) Alter(_ context.Context, request *sdk.AlterShareRequest) error {
	if request.Add != nil {
		f.calls = append(f.calls, fmt.Sprintf("add %d", len(request.Add.Accounts)))
		f.added = append(f.added, collections.Map(request.Add.Accounts, sdk.AccountIdentifier.Name)...)
	} else {
		f.calls = append(f.calls, fmt.Sprintf("remove %d", len(request.Remove.Accounts)))
		f.removed = append(f.removed, collections.Map(request.Remove.Accounts, sdk.AccountIdentifier.Name)...)
	}
	if f.failAlter--; f.failAlter == 0 {
		return errors.New("alter failed")
	}
	return nil
}

func (f *fakeShares) ShowByID(context.Context, sdk.AccountObjectIdentifier) (*sdk.Share, error) {
	return &sdk.Share{DatabaseName: sdk.NewAccountObjectIdentifier(f.databaseName)}, nil
}

type fakeShareDatabases struct {
	sdk.Databases
	shares *fakeShares
}

func (f fakeShareDatabases) Create(context.Context, *sdk.CreateDatabaseRequest) error {
	f.shares.calls = append(f.shares.calls, "create database")
	return nil
}

func (f fakeShareDatabases) Drop(context.Context, *sdk.DropDatabaseRequest) error {
	f.shares.calls = append(f.shares.calls, "drop database")
	return nil
}

type fakeShareGrants struct{ sdk.Grants }

func (fakeShareGrants) GrantPrivilegeToShare(context.Context, *sdk.GrantPrivilegeToShareRequest) error {
	return nil
}

func (fakeShareGrants) RevokePrivilegeFromShare(context.Context, *sdk.RevokePrivilegeFromShareRequest) error {
	return nil
}

func Test_shareBeforeAlterExt_accountsInBatches(t *testing.T) {
	for _, tc := range []struct {
		name         string
		remove, add  int
		databaseName string
		failAlter    int
		calls        []string
	}{
		{name: "at the limit", remove: 10, add: 10, databaseName: "DB", calls: []string{"remove 10", "add 10"}},
		{name: "over the limit", remove: 11, add: 25, databaseName: "DB", calls: []string{"remove 10", "remove 1", "add 10", "add 10", "add 5"}},
		{name: "one temporary database for all batches", add: 25, calls: []string{"create database", "add 10", "add 10", "add 5", "drop database"}},
		{name: "failed remove", remove: 25, add: 1, databaseName: "DB", failAlter: 2, calls: []string{"remove 10", "remove 10"}},
		{name: "failed add", add: 25, failAlter: 2, calls: []string{"create database", "add 10", "add 10", "drop database"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The diff is built directly, because resourceDataWithPlan leaves a blank set element.
			state := &terraform.InstanceState{ID: "SHARE", Attributes: map[string]string{"accounts.#": fmt.Sprint(tc.remove)}}
			diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{"accounts.#": {Old: fmt.Sprint(tc.remove), New: fmt.Sprint(tc.add)}}}
			toRemove, toAdd := make([]string, 0, tc.remove), make([]string, 0, tc.add)
			for i := range tc.remove {
				account := fmt.Sprintf("ORG.OLD%d", i)
				toRemove = append(toRemove, account)
				state.Attributes[fmt.Sprintf("accounts.%d", schema.HashString(account))] = account
				diff.Attributes[fmt.Sprintf("accounts.%d", schema.HashString(account))] = &terraform.ResourceAttrDiff{Old: account, NewRemoved: true}
			}
			for i := range tc.add {
				account := fmt.Sprintf("ORG.NEW%d", i)
				toAdd = append(toAdd, account)
				diff.Attributes[fmt.Sprintf("accounts.%d", schema.HashString(account))] = &terraform.ResourceAttrDiff{New: account}
			}
			d, err := schema.InternalMap(shareSchema).Data(state, diff)
			require.NoError(t, err)

			shares := &fakeShares{databaseName: tc.databaseName, failAlter: tc.failAlter}
			client := &sdk.Client{Shares: shares, Databases: fakeShareDatabases{shares: shares}, Grants: fakeShareGrants{}}
			diags := shareBeforeAlterExt(context.Background(), d, &provider.Context{Client: client}, sdk.NewAccountObjectIdentifier("SHARE"))

			assert.Equal(t, tc.calls, shares.calls)
			require.Equal(t, tc.failAlter > 0, diags.HasError())
			if tc.failAlter == 0 {
				assert.ElementsMatch(t, toRemove, shares.removed)
				assert.ElementsMatch(t, toAdd, shares.added)
			}
		})
	}
}
