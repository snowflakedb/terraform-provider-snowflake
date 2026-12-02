//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func countShowGrantsOnDatabaseQueries(t *testing.T, databaseId sdk.AccountObjectIdentifier) int {
	t.Helper()
	return countShowQueries(t, fmt.Sprintf("SHOW GRANTS ON DATABASE %s", databaseId.FullyQualifiedName()))
}

// TestAcc_GrantsShowCaching_AccountRolePrivileges_SharedObjectIssuesSingleShow proves the cache
// effect for snowflake_grant_privileges_to_account_role, then contrasts it against the same setup
// without the experiment enabled, reusing the same database/role fixtures via per-step provider
// factory overrides.
func TestAcc_GrantsShowCaching_AccountRolePrivileges_SharedObjectIssuesSingleShow(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)
	roleA, roleACleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleACleanup)
	roleB, roleBCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleBCleanup)

	experimentProviderModel := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.GrantsShowCaching)
	grantToRoleA := model.GrantPrivilegesToAccountRole("to_role_a", roleA.ID().Name()).
		WithPrivileges("USAGE").
		WithOnAccountObject(sdk.ObjectTypeDatabase, database.ID())
	grantToRoleB := model.GrantPrivilegesToAccountRole("to_role_b", roleB.ID().Name()).
		WithPrivileges("USAGE").
		WithOnAccountObject(sdk.ObjectTypeDatabase, database.ID())

	checkAttrs := resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr("snowflake_grant_privileges_to_account_role.to_role_a", "account_role_name", roleA.ID().Name()),
		resource.TestCheckResourceAttr("snowflake_grant_privileges_to_account_role.to_role_b", "account_role_name", roleB.ID().Name()),
	)

	// Distinct provider-cache key so this refresh starts with an empty GrantShowCache.
	// Create invalidates the shared key after each GRANT, so Create-time SHOW counts are
	// racy; a cold-cache refresh has no mutations and must issue exactly one SHOW for both Reads.
	coldCacheProviderFactory := providerFactoryUsingCache("GrantsShowCachingAccountRolePrivilegesColdCache")
	var showsAfterCreate int
	var showsWithCachingEnabled int

	resource.Test(t, resource.TestCase{
		CheckDestroy: CheckAccountRolePrivilegesRevoked(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: grantsShowCachingProviderFactory,
				Config:                   config.FromModels(t, experimentProviderModel, grantToRoleA, grantToRoleB),
				Check: resource.ComposeTestCheckFunc(
					checkAttrs,
					func(_ *terraform.State) error {
						showsAfterCreate = countShowGrantsOnDatabaseQueries(t, database.ID())
						return nil
					},
				),
			},
			{
				ProtoV6ProviderFactories: coldCacheProviderFactory,
				Config:                   config.FromModels(t, experimentProviderModel, grantToRoleA, grantToRoleB),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: func(_ *terraform.State) error {
					got := countShowGrantsOnDatabaseQueries(t, database.ID())
					if additional := got - showsAfterCreate; additional != 1 {
						return fmt.Errorf("expected exactly 1 additional `SHOW GRANTS ON DATABASE %s` on a cold-cache refresh with caching enabled, got %d", database.ID().FullyQualifiedName(), additional)
					}
					showsWithCachingEnabled = got
					return nil
				},
			},
			// same config, without the experiment: the shared database must now be shown again on
			// every Read pass, which is exactly the redundancy the experiment removes.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, grantToRoleA, grantToRoleB),
				Check:                    checkAttrs,
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, grantToRoleA, grantToRoleB),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: func(_ *terraform.State) error {
					// Compare against the count captured under caching, rather than asserting an
					// absolute number, so this isn't sensitive to exactly how many of the two
					// preceding (uncached) steps' Read passes each issued their own SHOW.
					newShows := countShowGrantsOnDatabaseQueries(t, database.ID()) - showsWithCachingEnabled
					if newShows < 2 {
						return fmt.Errorf("expected more than 1 additional `SHOW GRANTS ON DATABASE %s` without the experiment, got %d", database.ID().FullyQualifiedName(), newShows)
					}
					return nil
				},
			},
		},
	})
}

// TestAcc_GrantsShowCaching_CrossResource_OwnershipAndPrivilegesShareCache proves the design claim
// that the cache key is the rendered SQL of the SHOW statement, not something resource-type-scoped:
// a snowflake_grant_ownership resource and a snowflake_grant_privileges_to_account_role resource
// targeting the SAME object share one cached `SHOW GRANTS ON DATABASE` entry, even though they are
// different resource types. Ownership is transferred to roleOwner and privileges are separately
// granted to roleGrantee on the same database.
//
// outbound_privileges = COPY is required: Terraform applies the two resources in parallel, so
// GRANT USAGE often lands before GRANT OWNERSHIP. Snowflake then rejects the ownership transfer
// (error 003036) unless current grants are copied (or revoked). COPY also keeps USAGE visible to
// both Reads, which is what the shared-cache assertion needs.
func TestAcc_GrantsShowCaching_CrossResource_OwnershipAndPrivilegesShareCache(t *testing.T) {
	// Parallel Create of grant_ownership and grant_privileges_to_account_role share a SHOW GRANTS
	// cache key; Invalidate cancels the sibling's in-flight Read and apply fails with context canceled.
	// Tracked in https://github.com/snowflakedb/terraform-provider-snowflake/issues/5170
	t.Skip("TODO(#5170): skip until Cache.Invalidate no longer cancels in-flight loads")

	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)
	roleOwner, roleOwnerCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleOwnerCleanup)
	roleGrantee, roleGranteeCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleGranteeCleanup)

	experimentProviderModel := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.GrantsShowCaching)
	ownershipModel := model.GrantOwnership("ownership", []sdk.OwnershipGrantOnRequest{
		*sdk.NewOwnershipGrantOnRequest().WithObject(sdk.Object{
			ObjectType: sdk.ObjectTypeDatabase,
			Name:       database.ID(),
		}),
	}).
		WithAccountRoleName(roleOwner.ID().Name()).
		WithOutboundPrivileges("COPY")
	privilegesModel := model.GrantPrivilegesToAccountRole("privileges", roleGrantee.ID().Name()).
		WithPrivileges("USAGE").
		WithOnAccountObject(sdk.ObjectTypeDatabase, database.ID())

	// Distinct provider-cache key so the proving refresh starts with an empty GrantShowCache.
	// Create-time trailing Reads (and Create invalidations) cannot be used to count SHOWs: the
	// two resources race, and each mutation invalidates the shared key. A cold-cache refresh has
	// no mutations, so two Reads and one SHOW is exactly the shared-key claim.
	coldCacheProviderFactory := providerFactoryUsingCache("GrantsShowCachingCrossResourceColdCache")
	var showsAfterCreate int

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: grantsShowCachingProviderFactory,
				Config:                   config.FromModels(t, experimentProviderModel, ownershipModel, privilegesModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_ownership.ownership", "account_role_name", roleOwner.ID().Name()),
					resource.TestCheckResourceAttr("snowflake_grant_privileges_to_account_role.privileges", "account_role_name", roleGrantee.ID().Name()),
					func(_ *terraform.State) error {
						showsAfterCreate = countShowGrantsOnDatabaseQueries(t, database.ID())
						return nil
					},
				),
			},
			{
				ProtoV6ProviderFactories: coldCacheProviderFactory,
				Config:                   config.FromModels(t, experimentProviderModel, ownershipModel, privilegesModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: func(_ *terraform.State) error {
					got := countShowGrantsOnDatabaseQueries(t, database.ID()) - showsAfterCreate
					if got != 1 {
						return fmt.Errorf("expected exactly 1 additional `SHOW GRANTS ON DATABASE %s` on a cold-cache refresh shared across snowflake_grant_ownership and snowflake_grant_privileges_to_account_role, got %d", database.ID().FullyQualifiedName(), got)
					}
					return nil
				},
			},
		},
	})
}

// TestAcc_GrantsShowCaching_AccountRolePrivileges_UpdateInvalidatesCache proves that Update
// invalidates this resource's own cache entry: after changing the granted privileges, the next
// refresh must observe the new privileges (empty plan) rather than a stale cached SHOW GRANTS
// result from before the Update, and that observing them required a fresh SHOW, not a stale hit.
func TestAcc_GrantsShowCaching_AccountRolePrivileges_UpdateInvalidatesCache(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)
	role, roleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleCleanup)

	experimentProviderModel := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.GrantsShowCaching)
	resourceName := "snowflake_grant_privileges_to_account_role.test"
	grantWithUsage := model.GrantPrivilegesToAccountRole("test", role.ID().Name()).
		WithPrivileges("USAGE").
		WithOnAccountObject(sdk.ObjectTypeDatabase, database.ID())
	grantWithUsageAndCreateSchema := model.GrantPrivilegesToAccountRole("test", role.ID().Name()).
		WithPrivileges("USAGE", "CREATE SCHEMA").
		WithOnAccountObject(sdk.ObjectTypeDatabase, database.ID())

	var showsAfterUpdate int

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: grantsShowCachingProviderFactory,
		CheckDestroy:             CheckAccountRolePrivilegesRevoked(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, experimentProviderModel, grantWithUsage),
				Check:  resource.TestCheckResourceAttr(resourceName, "privileges.#", "1"),
			},
			{
				Config: config.FromModels(t, experimentProviderModel, grantWithUsageAndCreateSchema),
				Check: func(s *terraform.State) error {
					showsAfterUpdate = countShowGrantsOnDatabaseQueries(t, database.ID())
					return resource.TestCheckResourceAttr(resourceName, "privileges.#", "2")(s)
				},
			},
			// If Update failed to invalidate the cache, this refresh would either still see the
			// pre-Update, single-privilege SHOW GRANTS result (non-empty plan, drift back to 1) or
			// simply reuse the Update step's own already-fresh result without a new SHOW at all. The
			// query count confirms it's the latter case done correctly: no additional SHOW is needed
			// because Update already invalidated and Read already repopulated the cache, not because
			// the invalidation never happened.
			{
				Config: config.FromModels(t, experimentProviderModel, grantWithUsageAndCreateSchema),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: func(_ *terraform.State) error {
					if got := countShowGrantsOnDatabaseQueries(t, database.ID()); got != showsAfterUpdate {
						return fmt.Errorf("expected no additional `SHOW GRANTS ON DATABASE %s` after Update already repopulated the cache, had %d, now %d", database.ID().FullyQualifiedName(), showsAfterUpdate, got)
					}
					return nil
				},
			},
		},
	})
}

// TestAcc_GrantsShowCaching_DatabaseRole_SharedParentIssuesSingleShow proves that snowflake_grant_database_role
// reads with_grant_option through the GRANTS_SHOW_CACHING cache: two database roles granted to the same
// account role share one `SHOW GRANTS TO ROLE <parent>`, and Update invalidates that entry.
func TestAcc_GrantsShowCaching_DatabaseRole_SharedParentIssuesSingleShow(t *testing.T) {
	databaseRoleA, databaseRoleACleanup := testClient().DatabaseRole.CreateDatabaseRole(t)
	t.Cleanup(databaseRoleACleanup)
	databaseRoleB, databaseRoleBCleanup := testClient().DatabaseRole.CreateDatabaseRole(t)
	t.Cleanup(databaseRoleBCleanup)
	parentRole, parentRoleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(parentRoleCleanup)

	grantA := func() *model.GrantDatabaseRoleModel {
		return model.GrantDatabaseRole("a", databaseRoleA.ID().FullyQualifiedName()).WithParentRoleName(parentRole.ID().Name())
	}
	grantB := model.GrantDatabaseRole("b", databaseRoleB.ID().FullyQualifiedName()).WithParentRoleName(parentRole.ID().Name())

	testGrantsShowCachingSharedParent(t, parentRole.ID(), CheckGrantDatabaseRoleDestroy(t),
		[]config.ResourceModel{grantA(), grantB},
		[]config.ResourceModel{grantA().WithWithGrantOption(true), grantB},
		grantA().ResourceReference(),
		func(expected bool) resource.TestCheckFunc {
			return func(_ *terraform.State) error {
				grants, err := testClient().Grant.ShowGrantsToAccountRole(t, parentRole.ID())
				if err != nil {
					return err
				}
				return checkRoleGrantOptionInGrants(grants, sdk.ObjectTypeDatabaseRole, databaseRoleA.ID(), expected)
			}
		},
	)
}

// TestAcc_GrantsShowCaching_ApplicationRole_SharedParentIssuesSingleShow is the snowflake_grant_application_role
// counterpart of TestAcc_GrantsShowCaching_DatabaseRole_SharedParentIssuesSingleShow.
func TestAcc_GrantsShowCaching_ApplicationRole_SharedParentIssuesSingleShow(t *testing.T) {
	parentRole, parentRoleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(parentRoleCleanup)

	app := createApp(t)
	applicationRoleAId := sdk.NewDatabaseObjectIdentifier(app.Name, testvars.ApplicationRole1)
	applicationRoleBId := sdk.NewDatabaseObjectIdentifier(app.Name, testvars.ApplicationRole2)

	grantA := func() *model.GrantApplicationRoleModel {
		return model.GrantApplicationRole("a", applicationRoleAId.FullyQualifiedName()).WithParentAccountRoleName(parentRole.ID().FullyQualifiedName())
	}
	grantB := model.GrantApplicationRole("b", applicationRoleBId.FullyQualifiedName()).WithParentAccountRoleName(parentRole.ID().FullyQualifiedName())

	testGrantsShowCachingSharedParent(t, parentRole.ID(), CheckGrantApplicationRoleDestroy,
		[]config.ResourceModel{grantA(), grantB},
		[]config.ResourceModel{grantA().WithWithGrantOption(true), grantB},
		grantA().ResourceReference(),
		func(expected bool) resource.TestCheckFunc {
			return func(_ *terraform.State) error {
				grants, err := testClient().Grant.ShowGrantsToAccountRole(t, parentRole.ID())
				if err != nil {
					return err
				}
				return checkRoleGrantOptionInGrants(grants, sdk.ObjectTypeApplicationRole, applicationRoleAId, expected)
			}
		},
	)
}

// testGrantsShowCachingSharedParent runs two role grants to the same parent account role:
//   - a cold-cache refresh with GRANTS_SHOW_CACHING issues exactly one `SHOW GRANTS TO ROLE <parent>` for both Reads,
//   - the same refresh without the experiment issues one per Read,
//   - turning on with_grant_option for the first grant with the experiment reads the new value, so Update invalidated the cached entry.
//
// The query history is counted only in steps that don't run the Snowflake check, because that check also runs `SHOW GRANTS TO ROLE <parent>`.
func testGrantsShowCachingSharedParent(
	t *testing.T,
	parentRoleId sdk.AccountObjectIdentifier,
	checkDestroy resource.TestCheckFunc,
	grants []config.ResourceModel,
	grantsWithGrantOption []config.ResourceModel,
	resourceNameA string,
	checkGrantOptionInSnowflake func(expected bool) resource.TestCheckFunc,
) {
	t.Helper()
	experimentProviderModel := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.GrantsShowCaching)
	withExperiment := func(models []config.ResourceModel) string {
		all := []any{experimentProviderModel}
		for _, m := range models {
			all = append(all, m)
		}
		return config.FromModels(t, all...)
	}
	withoutExperiment := func(models []config.ResourceModel) string {
		all := make([]any, 0, len(models))
		for _, m := range models {
			all = append(all, m)
		}
		return config.FromModels(t, all...)
	}
	needle := fmt.Sprintf("SHOW GRANTS TO ROLE %s", parentRoleId.FullyQualifiedName())
	coldCacheProviderFactory := providerFactoryUsingCache(t.Name() + "ColdCache")
	var showsBefore int
	recordShows := func(_ *terraform.State) error {
		showsBefore = countShowQueries(t, needle)
		return nil
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy: checkDestroy,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: grantsShowCachingProviderFactory,
				Config:                   withExperiment(grants),
				Check:                    recordShows,
			},
			{
				ProtoV6ProviderFactories: coldCacheProviderFactory,
				Config:                   withExperiment(grants),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: func(s *terraform.State) error {
					if additional := countShowQueries(t, needle) - showsBefore; additional != 1 {
						return fmt.Errorf("expected exactly 1 additional `%s` on a cold-cache refresh with caching enabled, got %d", needle, additional)
					}
					return recordShows(s)
				},
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   withoutExperiment(grants),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: func(_ *terraform.State) error {
					if additional := countShowQueries(t, needle) - showsBefore; additional < 2 {
						return fmt.Errorf("expected more than 1 additional `%s` without the experiment, got %d", needle, additional)
					}
					return nil
				},
			},
			{
				ProtoV6ProviderFactories: grantsShowCachingProviderFactory,
				Config:                   withExperiment(grantsWithGrantOption),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameA, "with_grant_option", "true"),
					checkGrantOptionInSnowflake(true),
				),
			},
		},
	})
}
