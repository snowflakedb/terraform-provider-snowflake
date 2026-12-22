package objectassert

import (
	"fmt"
	"testing"

	assert2 "github.com/stretchr/testify/assert"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (f *FunctionDetailsAssert) HasExactlySignature(expected ...sdk.NormalizedArgument) *FunctionDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.FunctionDetails) error {
		t.Helper()
		toSql := func(a sdk.NormalizedArgument) string {
			return fmt.Sprintf("%s %s", a.Name, a.DataType.ToLegacyDataTypeSql())
		}
		expectedSql := collections.Map(expected, toSql)
		gotSql := collections.Map(o.Signature, toSql)
		if !assert2.ObjectsAreEqual(expectedSql, gotSql) {
			return fmt.Errorf("expected arguments: %v; got: %v", expectedSql, gotSql)
		}
		return nil
	})
	return f
}

func (f *FunctionDetailsAssert) HasNoSignature() *FunctionDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.FunctionDetails) error {
		t.Helper()
		if len(o.Signature) > 0 {
			return fmt.Errorf("expected no arguments; got: %v", o.Signature)
		}
		return nil
	})
	return f
}

func (f *FunctionDetailsAssert) HasInstalledPackagesNotEmpty() *FunctionDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.FunctionDetails) error {
		t.Helper()
		if len(o.InstalledPackages) == 0 {
			return fmt.Errorf("expected installed packages to not be empty")
		}
		return nil
	})
	return f
}

func (f *FunctionDetailsAssert) HasExternalAccessIntegrationsInAnyOrder(expected ...sdk.AccountObjectIdentifier) *FunctionDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.FunctionDetails) error {
		t.Helper()
		if !assert2.ElementsMatch(t, expected, o.ExternalAccessIntegrations) {
			return fmt.Errorf("expected external access integrations (in any order): %v; got: %v", expected, o.ExternalAccessIntegrations)
		}
		return nil
	})
	return f
}

func (f *FunctionDetailsAssert) HasImportsInAnyOrder(expected ...sdk.NormalizedPath) *FunctionDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.FunctionDetails) error {
		t.Helper()
		if !assert2.ElementsMatch(t, expected, o.Imports) {
			return fmt.Errorf("expected imports (in any order): %v; got: %v", expected, o.Imports)
		}
		return nil
	})
	return f
}

func (f *FunctionDetailsAssert) HasExactlyPackagesInAnyOrder(packages ...string) *FunctionDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.FunctionDetails) error {
		t.Helper()
		if !assert2.ElementsMatch(t, packages, o.Packages) {
			return fmt.Errorf("expected %v packages, got %v", packages, o.Packages)
		}
		return nil
	})
	return f
}
