package resources

import (
	"errors"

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
	var applicationFullyQualifiedName string
	if computePool.Application != nil {
		applicationFullyQualifiedName = computePool.Application.FullyQualifiedName()
	}
	return []outputMapping{
		{"application", "for_application", applicationFullyQualifiedName, applicationFullyQualifiedName, nil},
		{"auto_resume", "auto_resume", computePool.AutoResume, booleanStringFromBool(computePool.AutoResume), nil},
		{"auto_suspend_secs", "auto_suspend_secs", computePool.AutoSuspendSecs, computePool.AutoSuspendSecs, nil},
	}
}

func computePoolSetFieldsNotSetByReadExt(d *schema.ResourceData, id sdk.AccountObjectIdentifier, computePool *sdk.ComputePool, importPermissiveMode bool) error {
	var applicationFullyQualifiedName string
	if computePool.Application != nil {
		applicationFullyQualifiedName = computePool.Application.FullyQualifiedName()
	}
	return errors.Join(
		d.Set("name", id.Name()),
		importStringAttribute(d, "for_application", importPermissiveMode, applicationFullyQualifiedName),
		importBooleanStringAttribute(d, "auto_resume", importPermissiveMode, computePool.AutoResume),
		importIntWithIntDefaultAttribute(d, "auto_suspend_secs", importPermissiveMode, computePool.AutoSuspendSecs),
	)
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
