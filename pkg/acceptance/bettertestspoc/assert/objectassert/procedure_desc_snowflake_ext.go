package objectassert

import (
	"fmt"
	"testing"

	assert2 "github.com/stretchr/testify/assert"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (f *ProcedureDetailsAssert) HasExactlySignature(expected ...sdk.NormalizedArgument) *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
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

func (f *ProcedureDetailsAssert) HasNoSignature() *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if len(o.Signature) > 0 {
			return fmt.Errorf("expected no arguments; got: %v", o.Signature)
		}
		return nil
	})
	return f
}

func (f *ProcedureDetailsAssert) HasInstalledPackagesNotEmpty() *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if len(o.InstalledPackages) == 0 {
			return fmt.Errorf("expected installed packages to not be empty")
		}
		return nil
	})
	return f
}

func (f *ProcedureDetailsAssert) HasArtifactRepositoryInstalledPackagesNotEmpty() *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if len(o.ArtifactRepositoryInstalledPackages) == 0 {
			return fmt.Errorf("expected artifact repository installed packages to not be empty")
		}
		return nil
	})
	return f
}

// HasEmptyPackages checks that there are no packages other than the Snowpark package, see HasSnowparkVersion.
func (f *ProcedureDetailsAssert) HasEmptyPackages() *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if packages := o.PackagesWithoutSnowpark(); len(packages) > 0 {
			return fmt.Errorf("expected no packages other than Snowpark; got: %v", packages)
		}
		return nil
	})
	return f
}

func (f *ProcedureDetailsAssert) HasExternalAccessIntegrationsInAnyOrder(expected ...sdk.AccountObjectIdentifier) *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if !assert2.ElementsMatch(t, expected, o.ExternalAccessIntegrations) {
			return fmt.Errorf("expected external access integrations (in any order): %v; got: %v", expected, o.ExternalAccessIntegrations)
		}
		return nil
	})
	return f
}

func (f *ProcedureDetailsAssert) HasImportsInAnyOrder(expected ...sdk.NormalizedPath) *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if !assert2.ElementsMatch(t, expected, o.Imports) {
			return fmt.Errorf("expected imports (in any order): %v; got: %v", expected, o.Imports)
		}
		return nil
	})
	return f
}

// HasExactlyPackagesInAnyOrder checks the packages without the Snowpark package, see HasSnowparkVersion.
func (f *ProcedureDetailsAssert) HasExactlyPackagesInAnyOrder(packages ...string) *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		got := o.PackagesWithoutSnowpark()
		if !assert2.ElementsMatch(t, packages, got) {
			return fmt.Errorf("expected %v packages, got %v", packages, got)
		}
		return nil
	})
	return f
}

func (f *ProcedureDetailsAssert) HasSnowparkVersion(expected string) *ProcedureDetailsAssert {
	f.AddAssertion(func(t *testing.T, o *sdk.ProcedureDetails) error {
		t.Helper()
		if o.SnowparkVersion() != expected {
			return fmt.Errorf("expected snowpark version: %v; got: %v", expected, o.SnowparkVersion())
		}
		return nil
	})
	return f
}
