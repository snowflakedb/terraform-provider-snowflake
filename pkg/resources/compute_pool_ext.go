package resources

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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

func computePoolHandleExternalChangesExt(d *schema.ResourceData, computePool *sdk.ComputePool, withExternalChangesMarking bool) error {
	if !withExternalChangesMarking {
		return nil
	}
	return handleExternalChangesToObjectInShow(d, computePoolOutputMappingsExt(computePool)...)
}

func computePoolOutputMappingsExt(computePool *sdk.ComputePool) []outputMapping {
	return []outputMapping{
		{"auto_resume", "auto_resume", computePool.AutoResume, booleanStringFromBool(computePool.AutoResume), nil},
		{"auto_suspend_secs", "auto_suspend_secs", computePool.AutoSuspendSecs, computePool.AutoSuspendSecs, nil},
	}
}

// =============================================================================
// Pre-existing mappers
// =============================================================================

func toComputePoolBackupInstanceFamilies(value any) (sdk.ComputePoolInstanceFamilyListItem, error) {
	instanceFamily, err := sdk.ToComputePoolInstanceFamily(value.(string))
	if err != nil {
		return sdk.ComputePoolInstanceFamilyListItem{}, err
	}
	return sdk.ComputePoolInstanceFamilyListItem{Value: instanceFamily}, nil
}
