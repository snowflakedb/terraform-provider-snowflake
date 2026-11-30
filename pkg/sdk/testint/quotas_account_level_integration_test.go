//go:build account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func TestInt_QuotasAccountLevel(t *testing.T) {
	// SNOWFLAKE COWORK instances are Snowflake Intelligence objects, and an account can have only one, so this can't run in parallel
	// with other tests creating one
	t.Run("add and remove shared resources: Snowflake CoWork instance", func(t *testing.T) {
		intelligenceId, intelligenceCleanup := testClientHelper().SnowflakeIntelligence.Create(t)
		t.Cleanup(intelligenceCleanup)
		quota, quotaCleanup := testClientHelper().Quota.Create(t)
		t.Cleanup(quotaCleanup)
		quotaId := quota.ID()

		testClientHelper().Quota.AddSharedResourceWithId(t, quotaId, sdk.QuotaSharedResourceDomainSnowflakeCowork, intelligenceId)
		assertThatObject(t, objectassert.QuotaDetails(t, quotaId).
			HasScopeWith(objectassert.NewQuotaScopeAssert().
				HasSharedResourcesWith(objectassert.NewQuotaScopeSharedResourceAssert().
					HasNormalizedDomain(sdk.QuotaSharedResourceDomainSnowflakeCowork).
					HasWholeDomain(false).
					HasName(intelligenceId.Name()),
				),
			),
		)

		testClientHelper().Quota.RemoveSharedResourceWithId(t, quotaId, sdk.QuotaSharedResourceDomainSnowflakeCowork, intelligenceId)
		assertThatObject(t, objectassert.QuotaDetails(t, quotaId).
			HasScopeWith(objectassert.NewQuotaScopeAssert().HasNoSharedResources()),
		)
	})
}
