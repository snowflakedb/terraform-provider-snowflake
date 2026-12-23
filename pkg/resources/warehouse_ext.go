package resources

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

var (
	// Listed on the warehouse SSOT object and appended to the generated customdiff.All.
	warehouseForceNewIfSizeRemoved = customdiff.ForceNewIfChange("warehouse_size", func(_ context.Context, old, new, _ any) bool {
		return old.(string) != "" && new.(string) == ""
	})
	warehouseForceNewIfWasInteractive = customdiff.ForceNewIfChange("warehouse_type", func(_ context.Context, oldValue, _, _ any) bool {
		oldRaw, ok := oldValue.(string)
		if !ok || oldRaw == "" {
			return false
		}
		oldType, err := sdk.ToWarehouseType(oldRaw)
		return err == nil && oldType == sdk.WarehouseTypeInteractive
	})
)

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// warehouseTypeCreateBuilder sends STANDARD when warehouse_type is not set,
// so the type does not depend on the Snowflake default (which is changing to ADAPTIVE).
func warehouseTypeCreateBuilder(d *schema.ResourceData, request *sdk.CreateWarehouseRequest) error {
	if _, ok := d.GetOk("warehouse_type"); !ok {
		request.WithWarehouseType(sdk.WarehouseTypeStandard)
		return nil
	}
	return attributeMappedValueCreateBuilder(d, "warehouse_type", request.WithWarehouseType, sdk.ToWarehouseTypeUserSettable)
}

// warehouseSuspendForAlterNeededExt says whether a warehouse_type change needs the suspension: the type has to change in
// Snowflake. A removed warehouse_type sets STANDARD (see warehouseTypeUpdate), so removing STANDARD keeps the type.
// A value that cannot be parsed suspends, which is the safe choice.
func warehouseSuspendForAlterNeededExt(d *schema.ResourceData) bool {
	oldValue, newValue := d.GetChange("warehouse_type")
	effectiveType := func(value any) (sdk.WarehouseType, error) {
		if value.(string) == "" {
			return sdk.WarehouseTypeStandard, nil
		}
		return sdk.ToWarehouseType(value.(string))
	}
	oldType, oldErr := effectiveType(oldValue)
	newType, newErr := effectiveType(newValue)
	return oldErr != nil || newErr != nil || oldType != newType
}

// warehouseTypeUpdate sets STANDARD when warehouse_type is removed from the configuration instead of calling UNSET,
// because UNSET resets the type to the Snowflake default (which is changing to ADAPTIVE). The generated update calls it
// through CustomUpdate, which also passes the UNSET request; it is never used.
func warehouseTypeUpdate(d *schema.ResourceData, set *sdk.WarehouseSetRequest, _ *sdk.WarehouseUnsetRequest) error {
	if !d.HasChange("warehouse_type") {
		return nil
	}
	if _, ok := d.GetOk("warehouse_type"); !ok {
		set.WithWarehouseType(sdk.WarehouseTypeStandard)
		return nil
	}
	var unused *bool
	return attributeMappedValueUpdate(d, "warehouse_type", &set.WarehouseType, &unused, sdk.ToWarehouseTypeUserSettable)
}

func warehouseNewCreateRequestExt(_ *schema.ResourceData, id sdk.AccountObjectIdentifier) (*sdk.CreateWarehouseRequest, error) {
	return sdk.NewCreateWarehouseRequest(id), nil
}

func warehouseApplyCreateOptionalsExt(d *schema.ResourceData, request *sdk.CreateWarehouseRequest) error {
	return errors.Join(
		warehouseTypeCreateBuilder(d, request),
		attributeMappedValueCreateBuilder(d, "warehouse_size", request.WithWarehouseSize, sdk.ToWarehouseSize),
		intAttributeCreateBuilder(d, "max_cluster_count", request.WithMaxClusterCount),
		intAttributeCreateBuilder(d, "min_cluster_count", request.WithMinClusterCount),
		attributeMappedValueCreateBuilder(d, "scaling_policy", request.WithScalingPolicy, sdk.ToScalingPolicy),
		intAttributeWithSpecialDefaultCreateBuilder(d, "auto_suspend", request.WithAutoSuspend),
		booleanStringAttributeCreateBuilder(d, "auto_resume", request.WithAutoResume),
		boolAttributeCreateBuilder(d, "initially_suspended", request.WithInitiallySuspended),
		accountObjectIdentifierAttributeCreateBuilder(d, "resource_monitor", request.WithResourceMonitor),
		stringAttributeCreateBuilder(d, "comment", request.WithComment),
		booleanStringAttributeCreateBuilder(d, "enable_query_acceleration", request.WithEnableQueryAcceleration),
		intAttributeWithSpecialDefaultCreateBuilder(d, "query_acceleration_max_scale_factor", request.WithQueryAccelerationMaxScaleFactor),
		attributeMappedValueCreateBuilder(d, "resource_constraint", request.WithResourceConstraint, sdk.ToWarehouseResourceConstraint),
		attributeMappedValueCreateBuilder(d, "generation", request.WithGeneration, sdk.ToWarehouseGeneration),
	)
}

func warehouseHandleExternalChangesExt(d *schema.ResourceData, warehouse *sdk.WarehouseRegular, withExternalChangesMarking bool) error {
	if !withExternalChangesMarking {
		return nil
	}
	var generation, resourceConstraint string
	if warehouse.Generation != nil {
		generation = string(*warehouse.Generation)
	}
	if warehouse.ResourceConstraint != nil {
		resourceConstraint = string(*warehouse.ResourceConstraint)
	}
	sizeVal, sizeStr := optionalStringOutputMapping(warehouse.Size)
	scalingPolicyVal, scalingPolicyStr := optionalStringOutputMapping(warehouse.ScalingPolicy)
	autoResumeVal, autoResumeStr := warehouse.AutoResume, booleanStringFromBool(warehouse.AutoResume)
	enableQAVal, enableQAStr := optionalBooleanStringOutputMapping(warehouse.EnableQueryAcceleration)
	maxClusterCount := optionalIntOutputMapping(warehouse.MaxClusterCount)
	minClusterCount := optionalIntOutputMapping(warehouse.MinClusterCount)
	autoSuspend := optionalIntOutputMappingIntDefault(warehouse.AutoSuspend)
	queryAccelerationMaxScaleFactor := optionalIntOutputMappingIntDefault(warehouse.QueryAccelerationMaxScaleFactor)
	return handleExternalChangesToObjectInShow(d,
		outputMapping{"type", "warehouse_type", string(warehouse.Type), warehouse.Type, nil},
		outputMapping{"size", "warehouse_size", sizeStr, sizeVal, nil},
		outputMapping{"max_cluster_count", "max_cluster_count", maxClusterCount, maxClusterCount, nil},
		outputMapping{"min_cluster_count", "min_cluster_count", minClusterCount, minClusterCount, nil},
		outputMapping{"scaling_policy", "scaling_policy", scalingPolicyStr, scalingPolicyVal, nil},
		outputMapping{"auto_suspend", "auto_suspend", autoSuspend, autoSuspend, nil},
		outputMapping{"auto_resume", "auto_resume", autoResumeVal, autoResumeStr, nil},
		outputMapping{"enable_query_acceleration", "enable_query_acceleration", enableQAVal, enableQAStr, nil},
		outputMapping{"query_acceleration_max_scale_factor", "query_acceleration_max_scale_factor", queryAccelerationMaxScaleFactor, queryAccelerationMaxScaleFactor, nil},
		outputMapping{"generation", "generation", warehouseGenerationNormalizer(warehouse.Type)(generation), generation, warehouseGenerationNormalizer(previousWarehouseType(d, warehouse.Type))},
		outputMapping{"resource_constraint", "resource_constraint", resourceConstraint, resourceConstraint, nil},
	)
}

// previousWarehouseType returns the type saved in the show output, so the generation saved there is normalized according
// to the type it was read from, not to the current one (the type may have changed outside of Terraform). The current type
// is the fallback for a show output without a type.
func previousWarehouseType(d *schema.ResourceData, currentType sdk.WarehouseType) sdk.WarehouseType {
	if previousType, ok := d.Get("show_output.0.type").(string); ok && previousType != "" {
		return sdk.WarehouseType(previousType)
	}
	return currentType
}

// warehouseGenerationNormalizer maps an empty generation of a standard warehouse to gen1. Show outputs saved before
// Snowflake replaced NULL with gen1 for standard warehouses hold an empty generation, which must not be reported
// as an external change. Other warehouse types still report NULL.
func warehouseGenerationNormalizer(warehouseType sdk.WarehouseType) func(any) any {
	return func(generation any) any {
		if warehouseType == sdk.WarehouseTypeStandard && generation == "" {
			return string(sdk.WarehouseGenerationStandardGen1)
		}
		return generation
	}
}

func warehouseAfterSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, warehouse *sdk.WarehouseRegular) error {
	return errors.Join(
		d.Set(ShowOutputAttributeName, []map[string]any{schemas.WarehouseRegularToSchema(warehouse)}),
	)
}

// warehouseSizeUpdate sets the size, which is never unset, and waits for the resize to complete, for now always.
// In the future, we may parametrize it. The size cannot be unset, so the UNSET request is never used.
func warehouseSizeUpdate(d *schema.ResourceData, set *sdk.WarehouseSetRequest, _ *sdk.WarehouseUnsetRequest) error {
	if err := attributeMappedValueUpdateSetOnlyAlways(d, "warehouse_size", &set.WarehouseSize, sdk.ToWarehouseSize); err != nil {
		return err
	}
	if set.WarehouseSize != nil {
		set.WithWaitForCompletion(true)
	}
	return nil
}

func warehouseResourceConstraintUpdate(d *schema.ResourceData, set *sdk.WarehouseSetRequest, unset *sdk.WarehouseUnsetRequest) error {
	if !d.HasChange("resource_constraint") {
		return nil
	}
	warehouseTypeRaw := d.Get("warehouse_type").(string)
	// Resource constraint is only supported for SNOWPARK-OPTIMIZED warehouses.
	// Ignore the resource constraint if the warehouse type is standard or is not set.
	if warehouseTypeRaw == "" {
		return nil
	}
	warehouseType, err := sdk.ToWarehouseType(warehouseTypeRaw)
	if err != nil {
		return err
	}
	if warehouseType != sdk.WarehouseTypeSnowparkOptimized {
		log.Printf("[DEBUG] resource constraint is not supported for %s warehouses, ignoring", warehouseType)
		return nil
	}
	return attributeMappedValueUpdate(d, "resource_constraint", &set.ResourceConstraint, &unset.ResourceConstraint, sdk.ToWarehouseResourceConstraint)
}

func warehouseGenerationUpdate(d *schema.ResourceData, set *sdk.WarehouseSetRequest, unset *sdk.WarehouseUnsetRequest) error {
	if !d.HasChange("generation") {
		return nil
	}
	warehouseTypeRaw := d.Get("warehouse_type").(string)
	setGeneration := warehouseTypeRaw == ""
	if !setGeneration {
		warehouseType, err := sdk.ToWarehouseType(warehouseTypeRaw)
		if err != nil {
			return err
		}
		setGeneration = warehouseType == sdk.WarehouseTypeStandard
	}
	if !setGeneration {
		log.Printf("[DEBUG] generation is not supported for %s warehouses, ignoring", warehouseTypeRaw)
		return nil
	}
	return attributeMappedValueUpdate(d, "generation", &set.Generation, &unset.Generation, sdk.ToWarehouseGeneration)
}

// =============================================================================
// SDK incision points
// =============================================================================

func warehouseShowByIdSafelyInSdkExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier) (*sdk.WarehouseRegular, diag.Diagnostics) {
	warehouse, err := showWarehouseRegularByIDSafely(ctx, meta.(*provider.Context), id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return nil, diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query warehouse. Marking the resource as removed.",
					Detail:   fmt.Sprintf("Warehouse id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return nil, diag.FromErr(err)
	}
	return warehouse, nil
}

func warehouseShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.WarehouseRegular, error) {
	return showWarehouseRegularByID(ctx, meta.(*provider.Context), id)
}

func showWarehouseRegularByID(ctx context.Context, providerCtx *provider.Context, id sdk.AccountObjectIdentifier) (*sdk.WarehouseRegular, error) {
	warehouse, err := providerCtx.Client.Warehouses.ShowByIDExperimental(ctx, id)
	if err != nil {
		return nil, err
	}
	return warehouse.AsRegular(), nil
}

func showWarehouseRegularByIDSafely(ctx context.Context, providerCtx *provider.Context, id sdk.AccountObjectIdentifier) (*sdk.WarehouseRegular, error) {
	warehouse, err := providerCtx.Client.Warehouses.ShowByIDExperimentalSafely(ctx, id)
	if err != nil {
		return nil, err
	}
	return warehouse.AsRegular(), nil
}

func showWarehouseAdaptiveByID(ctx context.Context, providerCtx *provider.Context, id sdk.AccountObjectIdentifier) (*sdk.WarehouseAdaptive, error) {
	warehouse, err := providerCtx.Client.Warehouses.ShowByIDExperimental(ctx, id)
	if err != nil {
		return nil, err
	}
	return warehouse.AsAdaptive(), nil
}

func showWarehouseAdaptiveByIDSafely(ctx context.Context, providerCtx *provider.Context, id sdk.AccountObjectIdentifier) (*sdk.WarehouseAdaptive, error) {
	warehouse, err := providerCtx.Client.Warehouses.ShowByIDExperimentalSafely(ctx, id)
	if err != nil {
		return nil, err
	}
	return warehouse.AsAdaptive(), nil
}

func showWarehouseInteractiveByID(ctx context.Context, providerCtx *provider.Context, id sdk.AccountObjectIdentifier) (*sdk.WarehouseInteractive, error) {
	warehouse, err := providerCtx.Client.Warehouses.ShowByIDExperimental(ctx, id)
	if err != nil {
		return nil, err
	}
	return warehouse.AsInteractive(), nil
}

func showWarehouseInteractiveByIDSafely(ctx context.Context, providerCtx *provider.Context, id sdk.AccountObjectIdentifier) (*sdk.WarehouseInteractive, error) {
	warehouse, err := providerCtx.Client.Warehouses.ShowByIDExperimentalSafely(ctx, id)
	if err != nil {
		return nil, err
	}
	return warehouse.AsInteractive(), nil
}
