package objectassert

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (q *QuotaScopeAssert) HasIncludedUsersInAnyOrder(subAsserts ...*QuotaScopeUserAssert) *QuotaScopeAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScope) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "included users", o.IncludedUsers, subAsserts)
	})
	return q
}

func (q *QuotaScopeAssert) HasExcludedUsersInAnyOrder(subAsserts ...*QuotaScopeUserAssert) *QuotaScopeAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScope) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "excluded users", o.ExcludedUsers, subAsserts)
	})
	return q
}

func (q *QuotaScopeAssert) HasSharedResourcesInAnyOrder(subAsserts ...*QuotaScopeSharedResourceAssert) *QuotaScopeAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScope) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "shared resources", o.SharedResources, subAsserts)
	})
	return q
}

// HasSelectionTagsInAnyOrder asserts the tags set with SET_USER_TAGS (see sdk.QuotaScope.SelectionTags).
func (q *QuotaScopeAssert) HasSelectionTagsInAnyOrder(subAsserts ...*QuotaScopeTagAssert) *QuotaScopeAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScope) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "selection tags", o.SelectionTags(), subAsserts)
	})
	return q
}

// HasExclusionTagsInAnyOrder asserts the tags set with EXCLUDE_USERS('TAG', ...) (see sdk.QuotaScope.ExclusionTags).
func (q *QuotaScopeAssert) HasExclusionTagsInAnyOrder(subAsserts ...*QuotaScopeTagAssert) *QuotaScopeAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScope) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "exclusion tags", o.ExclusionTags(), subAsserts)
	})
	return q
}

func (q *QuotaScopeAssert) HasNoSelectionTags() *QuotaScopeAssert {
	return q.HasSelectionTagsInAnyOrder()
}

func (q *QuotaScopeAssert) HasNoExclusionTags() *QuotaScopeAssert {
	return q.HasExclusionTagsInAnyOrder()
}

func (q *QuotaDetailsAssert) HasNotificationThresholdsInAnyOrder(subAsserts ...*QuotaNotificationThresholdAssert) *QuotaDetailsAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaDetails) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "notification thresholds", o.NotificationThresholds, subAsserts)
	})
	return q
}

func (q *QuotaDetailsAssert) HasNotificationIntegrationsInAnyOrder(subAsserts ...*QuotaNotificationIntegrationAssert) *QuotaDetailsAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaDetails) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "notification integrations", o.NotificationIntegrations, subAsserts)
	})
	return q
}

func (q *QuotaDetailsAssert) HasCustomActionsInAnyOrder(subAsserts ...*QuotaCustomActionAssert) *QuotaDetailsAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaDetails) error {
		t.Helper()
		return assert.MatchInAnyOrder(t, "custom actions", o.CustomActions, subAsserts)
	})
	return q
}

func (q *QuotaScopeTagAssert) HasTagId(expected sdk.SchemaObjectIdentifier) *QuotaScopeTagAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScopeTag) error {
		t.Helper()
		if o.TagId().FullyQualifiedName() != expected.FullyQualifiedName() {
			return fmt.Errorf("expected tag id: %v; got: %v", expected.FullyQualifiedName(), o.TagId().FullyQualifiedName())
		}
		return nil
	})
	return q
}

// HasTagValuesInAnyOrder is HasTagValues without relying on the order of the values.
func (q *QuotaScopeTagAssert) HasTagValuesInAnyOrder(expected ...string) *QuotaScopeTagAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScopeTag) error {
		t.Helper()
		if !slices.Equal(sortedStrings(o.TagValues), sortedStrings(expected)) {
			return fmt.Errorf("expected tag values (in any order): %v; got: %v", expected, o.TagValues)
		}
		return nil
	})
	return q
}

func (q *QuotaScopeSharedResourceAssert) HasWholeDomain(expected bool) *QuotaScopeSharedResourceAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScopeSharedResource) error {
		t.Helper()
		if o.IsWholeDomain() != expected {
			return fmt.Errorf("expected whole domain: %v; got: %v", expected, o.IsWholeDomain())
		}
		return nil
	})
	return q
}

// HasNormalizedDomain asserts the domain under its current name, as GET_QUOTA_SCOPE returns some of them by their former names.
func (q *QuotaScopeSharedResourceAssert) HasNormalizedDomain(expected sdk.QuotaSharedResourceDomain) *QuotaScopeSharedResourceAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaScopeSharedResource) error {
		t.Helper()
		domain, err := o.NormalizedDomain()
		if err != nil {
			return err
		}
		if domain != expected {
			return fmt.Errorf("expected normalized domain: %v; got: %v", expected, domain)
		}
		return nil
	})
	return q
}

func (q *QuotaCustomActionAssert) HasProcedureId(expected sdk.SchemaObjectIdentifierWithArguments) *QuotaCustomActionAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaCustomAction) error {
		t.Helper()
		procedureId, err := o.ProcedureId()
		if err != nil {
			return err
		}
		if procedureId.FullyQualifiedName() != expected.FullyQualifiedName() {
			return fmt.Errorf("expected procedure id: %v; got: %v", expected.FullyQualifiedName(), procedureId.FullyQualifiedName())
		}
		return nil
	})
	return q
}

func (q *QuotaCycleStartActionAssert) HasProcedureId(expected sdk.SchemaObjectIdentifierWithArguments) *QuotaCycleStartActionAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaCycleStartAction) error {
		t.Helper()
		procedureId, err := o.ProcedureId()
		if err != nil {
			return err
		}
		if procedureId.FullyQualifiedName() != expected.FullyQualifiedName() {
			return fmt.Errorf("expected procedure id: %v; got: %v", expected.FullyQualifiedName(), procedureId.FullyQualifiedName())
		}
		return nil
	})
	return q
}

func (q *QuotaConfigAssert) HasQuotaIdNotEmpty() *QuotaConfigAssert {
	q.AddAssertion(func(t *testing.T, o *sdk.QuotaConfig) error {
		t.Helper()
		if o.QuotaId == nil || *o.QuotaId == "" {
			return fmt.Errorf("expected quota id to be not empty; got: %v", o.QuotaId)
		}
		return nil
	})
	return q
}
