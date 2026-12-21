package resources

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
)

// =============================================================================
// Constructor
// =============================================================================

var computePoolCustomizeDiffExt = TrackingCustomDiffWrapper(resources.ComputePool, customdiff.All(
	// For now, the list fields have to be excluded.
	// TODO [SNOW-1648997]: address the above comment
	ComputedIfAnyAttributeChanged(computePoolSchema, ShowOutputAttributeName, "auto_suspend_secs", "auto_resume", "min_nodes", "max_nodes", "comment"),
	ComputedIfAnyAttributeChanged(computePoolSchema, DescribeOutputAttributeName, "auto_suspend_secs", "auto_resume", "min_nodes", "max_nodes", "comment"),
))

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// =============================================================================
// Pre-existing mappers
// =============================================================================

func toComputePoolBackupInstanceFamilies(value any) (sdk.ComputePoolInstanceFamily, error) {
	return sdk.ToComputePoolInstanceFamily(value.(string))
}
