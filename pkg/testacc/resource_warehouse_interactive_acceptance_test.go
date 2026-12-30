//go:build account_level_tests

package testacc

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	tfjson "github.com/hashicorp/terraform-json"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/invokeactionassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_WarehouseInteractive_BasicUseCase(t *testing.T) {
	warehouseId := testClient().Ids.RandomAccountObjectIdentifier()
	comment := random.Comment()

	basic := model.WarehouseInteractiveWithId(warehouseId)
	// warehouse_size is not toggled in this set/unset cycle: removing it from config forces a resource
	// recreate (Snowflake has no UNSET WAREHOUSE_SIZE), which does not fit an update-only unset step.
	// The warehouse_size resize (update) and its removal (recreate) are exercised in the dedicated
	// TestAcc_WarehouseInteractive_WarehouseSize test.
	//
	// Every optional value below is chosen to differ from the interactive warehouse defaults
	// (auto_suspend=86400, auto_resume=true, min_cluster_count=1, max_cluster_count=1). If a config value
	// equals the current Snowflake value, IgnoreChangeToCurrentSnowflakeValueInShow correctly suppresses it
	// as a no-op and the attribute is never written to state, so the SET must be a genuine change.
	// auto_suspend must be >= 86400 for interactive warehouses, so we use a larger value to force a change.
	withOptionals := model.WarehouseInteractiveWithId(warehouseId).
		WithMaxClusterCount(3).
		WithMinClusterCount(2).
		WithAutoSuspend(172800).
		WithAutoResume(r.BooleanFalse).
		WithComment(comment).
		WithMaxConcurrencyLevel(8)

	ref := basic.ResourceReference()

	basicAssertions := []assert.TestCheckFuncProvider{
		resourceassert.WarehouseInteractiveResource(t, ref).
			HasNameString(warehouseId.Name()).
			HasWarehouseTypeString(string(sdk.WarehouseTypeInteractive)).
			HasNoWarehouseSize().
			HasAutoSuspendString(r.IntDefaultString).
			HasCommentEmpty().
			HasFullyQualifiedNameString(warehouseId.FullyQualifiedName()),
		resourceshowoutputassert.WarehouseInteractiveShowOutput(t, ref).
			HasName(warehouseId.Name()).
			HasStateNotEmpty(),
	}

	withOptionalsAssertions := []assert.TestCheckFuncProvider{
		resourceassert.WarehouseInteractiveResource(t, ref).
			HasNameString(warehouseId.Name()).
			HasMaxClusterCount(3).
			HasMinClusterCount(2).
			HasAutoSuspend(172800).
			HasAutoResumeString(r.BooleanFalse).
			HasCommentString(comment).
			HasMaxConcurrencyLevel(8),
		resourceshowoutputassert.WarehouseInteractiveShowOutput(t, ref).
			HasName(warehouseId.Name()).
			HasComment(comment),
	}

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			// create with only required fields
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				Config:                   accconfig.FromModels(t, basic),
				Check:                    assertThat(t, basicAssertions...),
			},
			// import - without optionals, permissive mode
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// set all optional fields
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				Config:                   accconfig.FromModels(t, withOptionals),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Check: assertThat(t, withOptionalsAssertions...),
			},
			// unset all optional fields
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				Config:                   accconfig.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Check: assertThat(t, basicAssertions...),
			},
			// change auto_suspend and auto_resume externally
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				PreConfig: func() {
					testClient().Warehouse.UpdateAutoSuspend(t, warehouseId, 172800)
					testClient().Warehouse.UpdateAutoResume(t, warehouseId, false)
				},
				Config: accconfig.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "auto_suspend", new(r.IntDefaultString), new("172800")),
						planchecks.ExpectDrift(ref, "show_output.0.auto_suspend", new("86400"), new("172800")),
						planchecks.ExpectChange(ref, "auto_suspend", tfjson.ActionUpdate, new("172800"), new(r.IntDefaultString)),
						planchecks.ExpectDrift(ref, "auto_resume", new(r.BooleanDefault), new(r.BooleanFalse)),
						planchecks.ExpectDrift(ref, "show_output.0.auto_resume", new("true"), new("false")),
						planchecks.ExpectChange(ref, "auto_resume", tfjson.ActionUpdate, new(r.BooleanFalse), new(r.BooleanDefault)),
						planchecks.ExpectComputed(ref, r.ShowOutputAttributeName, true),
					},
				},
				Check: assertThat(t, basicAssertions...),
			},
			// change "warehouse_type" externally
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				PreConfig: func() {
					testClient().Warehouse.CreateWarehouseWithRequest(t,
						sdk.NewCreateWarehouseRequest(warehouseId).WithOrReplace(true))
				},
				Config: accconfig.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "warehouse_type", new(string(sdk.WarehouseTypeInteractive)), new(string(sdk.WarehouseTypeStandard))),
						planchecks.ExpectChange(ref, "warehouse_type", tfjson.ActionDelete, new(string(sdk.WarehouseTypeStandard)), nil),
					},
				},
				Check: assertThat(t, basicAssertions...),
			},
			// change "warehouse_type" externally to a type other than standard
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				PreConfig: func() {
					testClient().Warehouse.DropWarehouseFunc(t, warehouseId)()
					testClient().Warehouse.CreateAdaptiveWithRequest(t, sdk.NewCreateAdaptiveWarehouseRequest(warehouseId))
				},
				Config: accconfig.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "warehouse_type", new(string(sdk.WarehouseTypeInteractive)), new(string(sdk.WarehouseTypeAdaptive))),
						planchecks.ExpectChange(ref, "warehouse_type", tfjson.ActionDelete, new(string(sdk.WarehouseTypeAdaptive)), nil),
					},
				},
				Check: assertThat(t, basicAssertions...),
			},
		},
	})
}

func TestAcc_WarehouseInteractive_CompleteUseCase(t *testing.T) {
	warehouseId := testClient().Ids.RandomAccountObjectIdentifier()
	comment := random.Comment()

	resourceMonitor, resourceMonitorCleanup := testClient().ResourceMonitor.CreateResourceMonitor(t)
	t.Cleanup(resourceMonitorCleanup)

	fallback, fallbackCleanup := testClient().Warehouse.CreateWarehouse(t)
	t.Cleanup(fallbackCleanup)

	table, tableCleanup := testClient().Table.CreateInteractiveTable(t)
	t.Cleanup(tableCleanup)

	complete := model.WarehouseInteractiveWithId(warehouseId).
		WithWarehouseSizeEnum(sdk.WarehouseSizeSmall).
		WithMaxClusterCount(2).
		WithMinClusterCount(1).
		WithAutoSuspend(86400).
		WithAutoResume(r.BooleanTrue).
		WithInitiallySuspended(true).
		WithResourceMonitor(resourceMonitor.ID().Name()).
		WithFallbackWarehouse(fallback.ID().Name()).
		WithComment(comment).
		WithMaxConcurrencyLevel(8).
		WithStatementQueuedTimeoutInSeconds(30).
		WithStatementTimeoutInSeconds(4).
		WithTablesSdk(table.ID())

	ref := complete.ResourceReference()

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			// create with all fields set
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				Config:                   accconfig.FromModels(t, complete),
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasNameString(warehouseId.Name()).
						HasWarehouseTypeString(string(sdk.WarehouseTypeInteractive)).
						HasWarehouseSizeEnum(sdk.WarehouseSizeSmall).
						HasMaxClusterCount(2).
						HasMinClusterCount(1).
						HasAutoSuspend(86400).
						HasAutoResumeString(r.BooleanTrue).
						HasResourceMonitorString(resourceMonitor.ID().Name()).
						HasFallbackWarehouseString(fallback.ID().Name()).
						HasCommentString(comment).
						HasMaxConcurrencyLevel(8).
						HasStatementQueuedTimeoutInSeconds(30).
						HasStatementTimeoutInSeconds(4).
						HasTablesSdk(table.ID()).
						HasFullyQualifiedNameString(warehouseId.FullyQualifiedName()),
					resourceshowoutputassert.WarehouseInteractiveShowOutput(t, ref).
						HasName(warehouseId.Name()).
						HasComment(comment).
						HasStateNotEmpty(),
				),
			},
			// import and verify state matches.
			// initially_suspended is a create-only field that is not read back from Snowflake, and show_output
			// carries volatile runtime counters, so both are ignored here.
			{
				ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateVerifyIgnore:  []string{"initially_suspended", "show_output"},
			},
			// import - complete, permissive mode
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
		},
	})
}

func TestAcc_WarehouseInteractive_BasicUseCase_Import(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	resourceId := helpers.EncodeResourceIdentifier(id)

	basicModel := model.WarehouseInteractiveWithId(id)
	ref := basicModel.ResourceReference()

	_, cleanup := testClient().Warehouse.CreateInteractiveWithRequest(t, sdk.NewCreateInteractiveWarehouseRequest(id))
	t.Cleanup(cleanup)

	warehouse, err := testClient().Warehouse.ShowByIDInteractive(t, id)
	require.NoError(t, err)
	require.NotNil(t, warehouse.Size)
	require.NotNil(t, warehouse.MaxClusterCount)
	require.NotNil(t, warehouse.MinClusterCount)
	require.NotNil(t, warehouse.AutoSuspend)
	warehouseSize := string(*warehouse.Size)
	maxClusterCount := *warehouse.MaxClusterCount
	minClusterCount := *warehouse.MinClusterCount
	autoSuspend := *warehouse.AutoSuspend
	autoResume := strconv.FormatBool(warehouse.AutoResume)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			// Import - without optionals
			{
				Config:             accconfig.FromModels(t, basicModel),
				ResourceName:       ref,
				ImportState:        true,
				ImportStateId:      resourceId,
				ImportStatePersist: true,
				ImportStateCheck: assertThatImport(
					t,
					resourceassert.ImportedWarehouseInteractiveResource(t, resourceId).
						HasName(id.Name()).
						HasFullyQualifiedName(id.FullyQualifiedName()).
						HasWarehouseType(string(sdk.WarehouseTypeInteractive)).
						HasWarehouseSizeEnum(*warehouse.Size).
						HasMaxClusterCount(maxClusterCount).
						HasMinClusterCount(minClusterCount).
						HasAutoSuspend(autoSuspend).
						HasAutoResume(autoResume).
						HasNoInitiallySuspended().
						HasResourceMonitorEmpty().
						HasCommentEmpty().
						HasTables().
						HasFallbackWarehouseEmpty().
						HasMaxConcurrencyLevel(8).
						HasStatementQueuedTimeoutInSeconds(0).
						HasStatementTimeoutInSeconds(5),
				),
			},
			// Expect empty plan after the plan after import is applied.
			// Removing warehouse_size from the config forces a replacement.
			{
				Config: accconfig.FromModels(t, basicModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "warehouse_size", tfjson.ActionDelete, new(warehouseSize), nil),
						planchecks.ExpectChange(ref, "max_cluster_count", tfjson.ActionDelete, new(strconv.Itoa(maxClusterCount)), nil),
						planchecks.ExpectChange(ref, "min_cluster_count", tfjson.ActionDelete, new(strconv.Itoa(minClusterCount)), nil),
						planchecks.ExpectChange(ref, "auto_suspend", tfjson.ActionDelete, new(strconv.Itoa(autoSuspend)), new(r.IntDefaultString)),
						planchecks.ExpectChange(ref, "auto_resume", tfjson.ActionDelete, new(autoResume), new(r.BooleanDefault)),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasName(id.Name()).
						HasFullyQualifiedName(id.FullyQualifiedName()).
						HasWarehouseType(string(sdk.WarehouseTypeInteractive)).
						HasNoWarehouseSize().
						HasNoMaxClusterCount().
						HasNoMinClusterCount().
						HasAutoSuspend(r.IntDefault).
						HasAutoResume(r.BooleanDefault).
						HasNoInitiallySuspended().
						HasResourceMonitorEmpty().
						HasCommentEmpty().
						HasTables().
						HasFallbackWarehouseEmpty().
						HasMaxConcurrencyLevel(8).
						HasStatementQueuedTimeoutInSeconds(0).
						HasStatementTimeoutInSeconds(5),
				),
			},
		},
	})
}

func TestAcc_WarehouseInteractive_WarehouseSize(t *testing.T) {
	warehouseId := testClient().Ids.RandomAccountObjectIdentifier()

	small := model.WarehouseInteractiveWithId(warehouseId).
		WithWarehouseSizeEnum(sdk.WarehouseSizeSmall)
	medium := model.WarehouseInteractiveWithId(warehouseId).
		WithWarehouseSizeEnum(sdk.WarehouseSizeMedium)
	noSize := model.WarehouseInteractiveWithId(warehouseId)

	ref := small.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			// create with a concrete size
			{
				Config: accconfig.FromModels(t, small),
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasWarehouseSizeEnum(sdk.WarehouseSizeSmall),
				),
			},
			// changing the size updates in place: an interactive warehouse rejects an ALTER resize while
			// running, so the provider suspends it, applies the resize, and resumes it (no recreation).
			{
				Config: accconfig.FromModels(t, medium),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasWarehouseSizeEnum(sdk.WarehouseSizeMedium),
				),
			},
			// removing the size recreates the warehouse: Snowflake has no UNSET WAREHOUSE_SIZE, so the
			// provider force-recreates (letting Snowflake apply its default size) instead.
			{
				Config: accconfig.FromModels(t, noSize),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasNoWarehouseSize(),
				),
			},
		},
	})
}

func TestAcc_WarehouseInteractive_TablesDelta(t *testing.T) {
	warehouseId := testClient().Ids.RandomAccountObjectIdentifier()

	table1, table1Cleanup := testClient().Table.CreateInteractiveTable(t)
	t.Cleanup(table1Cleanup)
	table2, table2Cleanup := testClient().Table.CreateInteractiveTable(t)
	t.Cleanup(table2Cleanup)
	table3, table3Cleanup := testClient().Table.CreateInteractiveTable(t)
	t.Cleanup(table3Cleanup)

	modelWithTwoTables := model.WarehouseInteractiveWithId(warehouseId).
		WithTablesSdk(table1.ID(), table2.ID())
	// Drop table2, add table3 — should result in a single ADD + single DROP, no full replace.
	modelWithSwappedTable := model.WarehouseInteractiveWithId(warehouseId).
		WithTablesSdk(table1.ID(), table3.ID())

	ref := modelWithTwoTables.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, modelWithTwoTables),
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasTablesSdk(table1.ID(), table2.ID()),
				),
			},
			{
				Config: accconfig.FromModels(t, modelWithSwappedTable),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Check: assertThat(
					t,
					resourceassert.WarehouseInteractiveResource(t, ref).
						HasTablesSdk(table1.ID(), table3.ID()),
				),
			},
		},
	})
}

func TestAcc_WarehouseInteractive_Import_WrongWarehouseType(t *testing.T) {
	interactiveId := testClient().Ids.RandomAccountObjectIdentifier()
	regularId := testClient().Ids.RandomAccountObjectIdentifier()

	// Create a regular (non-interactive) warehouse outside of Terraform to use as the import target.
	_, regularCleanup := testClient().Warehouse.CreateWarehouseWithRequest(t, sdk.NewCreateWarehouseRequest(regularId))
	t.Cleanup(regularCleanup)

	interactiveModel := model.WarehouseInteractiveWithId(interactiveId)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, interactiveModel),
			},
			{
				ResourceName:  interactiveModel.ResourceReference(),
				ImportState:   true,
				ImportStateId: regularId.Name(),
				ExpectError:   regexp.MustCompile("invalid warehouse_type, expected INTERACTIVE, got STANDARD"),
			},
		},
	})
}

func TestAcc_WarehouseInteractive_Validations(t *testing.T) {
	warehouseId := testClient().Ids.RandomAccountObjectIdentifier()

	// NOTE: resource_monitor and fallback_warehouse also have validators, but both use
	// IsValidIdentifier[sdk.AccountObjectIdentifier], which intentionally skips validation
	// (see SNOW-1495079) because an account object identifier may legitimately contain dots.
	// There is therefore no config value that makes them fail at plan time, so they are not
	// exercised here.
	modelInvalidWarehouseSize := model.WarehouseInteractiveWithId(warehouseId).
		WithWarehouseSize("unknown")
	modelInvalidMaxClusterCount := model.WarehouseInteractiveWithId(warehouseId).
		WithMaxClusterCount(0)
	modelInvalidMinClusterCount := model.WarehouseInteractiveWithId(warehouseId).
		WithMinClusterCount(0)
	// 0 is accepted by the validation, because Snowflake is expected to support it. -1 is the sentinel for an unset value.
	modelInvalidAutoSuspend := model.WarehouseInteractiveWithId(warehouseId).
		WithAutoSuspend(-1)
	modelInvalidAutoResume := model.WarehouseInteractiveWithId(warehouseId).
		WithAutoResume("other")
	modelInvalidTables := model.WarehouseInteractiveWithId(warehouseId).
		WithTablesValue(tfconfig.SetVariable(tfconfig.StringVariable("db.schema.table.column")))
	modelInvalidMaxConcurrencyLevel := model.WarehouseInteractiveWithId(warehouseId).
		WithMaxConcurrencyLevel(0)
	modelInvalidStatementQueuedTimeout := model.WarehouseInteractiveWithId(warehouseId).
		WithStatementQueuedTimeoutInSeconds(-1)
	modelInvalidStatementTimeout := model.WarehouseInteractiveWithId(warehouseId).
		WithStatementTimeoutInSeconds(-1)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, modelInvalidWarehouseSize),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("invalid warehouse size: UNKNOWN"),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidMaxClusterCount),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected max_cluster_count to be at least \(1\), got 0`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidMinClusterCount),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected min_cluster_count to be at least \(1\), got 0`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidAutoSuspend),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected auto_suspend to be at least \(0\), got -1`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidAutoResume),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected \[\{\{} auto_resume}] to be one of \["true" "false"], got other`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidTables),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Expected SchemaObjectIdentifier identifier type`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidMaxConcurrencyLevel),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected max_concurrency_level to be at least \(1\), got 0`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidStatementQueuedTimeout),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected statement_queued_timeout_in_seconds to be at least \(0\), got -1`),
			},
			{
				Config:      accconfig.FromModels(t, modelInvalidStatementTimeout),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected statement_timeout_in_seconds to be at least \(0\), got -1`),
			},
		},
	})
}

// TestAcc_WarehouseInteractive_PreservesSessionWarehouse exercises the fix for the session-warehouse-switch
// issue through the resource itself: CREATE INTERACTIVE WAREHOUSE implicitly switches the session onto the
// new warehouse, which used to leave later statements in the same session running against the interactive
// warehouse's short statement timeout.
func TestAcc_WarehouseInteractive_PreservesSessionWarehouse(t *testing.T) {
	interactiveWarehouseId := testClient().Ids.RandomAccountObjectIdentifier()
	interactiveModel := model.WarehouseInteractiveWithId(interactiveWarehouseId)

	sessionClient := func() *sdk.Client {
		return interactiveWarehouseProvider.Meta().(*provider.Context).Client
	}

	var previousSessionWarehouse string

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: interactiveWarehouseProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WarehouseInteractive),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, interactiveModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						planchecks.Execute(func() {
							current, err := sessionClient().ContextFunctions.CurrentWarehouse(context.Background())
							require.NoError(t, err)
							previousSessionWarehouse = current.Value
						}),
					},
				},
				Check: assertThat(t, invokeactionassert.SessionCurrentWarehouseEquals(sessionClient, func() string { return previousSessionWarehouse })),
			},
		},
	})
}
