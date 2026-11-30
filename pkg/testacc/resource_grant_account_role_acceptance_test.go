//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testprofiles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_GrantAccountRole_BasicUseCase(t *testing.T) {
	roleId := testClient().Ids.RandomAccountObjectIdentifier()
	roleName := roleId.Name()
	parentRoleId := testClient().Ids.RandomAccountObjectIdentifier()
	parentRoleName := parentRoleId.Name()

	roleModel := model.AccountRole("role", roleName)
	parentRoleModel := model.AccountRole("parent_role", parentRoleName)
	grantModel := model.GrantAccountRole("g", roleName).
		WithParentRoleName(parentRoleName).
		WithDependsOn(roleModel.ResourceReference(), parentRoleModel.ResourceReference())

	resourceName := "snowflake_grant_account_role.g"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, roleModel, parentRoleModel, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "role_name", roleName),
					resource.TestCheckResourceAttr(resourceName, "parent_role_name", parentRoleName),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%v"|ROLE|"%v"`, roleName, parentRoleName)),
				),
			},
			// import
			{
				Config:            accconfig.FromModels(t, roleModel, parentRoleModel, grantModel),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantAccountRole_user(t *testing.T) {
	roleId := testClient().Ids.RandomAccountObjectIdentifier()
	roleName := roleId.Name()
	userId := testClient().Ids.RandomAccountObjectIdentifier()
	userName := userId.Name()

	roleModel := model.AccountRole("role", roleName)
	userModel := model.User("user", userName)
	grantModel := model.GrantAccountRole("g", roleName).
		WithUserName(userName).
		WithDependsOn(roleModel.ResourceReference(), userModel.ResourceReference())

	resourceName := "snowflake_grant_account_role.g"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, roleModel, userModel, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "role_name", roleName),
					resource.TestCheckResourceAttr(resourceName, "user_name", userName),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%v"|USER|"%v"`, roleName, userName)),
				),
			},
			// import
			{
				Config:            accconfig.FromModels(t, roleModel, userModel, grantModel),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantAccountRole_migrateFromV0941_ensureSmoothUpgradeWithNewResourceId(t *testing.T) {
	roleId := testClient().Ids.RandomAccountObjectIdentifier()
	parentRoleId := testClient().Ids.RandomAccountObjectIdentifier()
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	roleModel := model.AccountRole("role", roleId.Name())
	parentRoleModel := model.AccountRole("parent_role", parentRoleId.Name())
	grantModel := model.GrantAccountRole("test", roleId.Name()).
		WithParentRoleName(parentRoleId.Name()).
		WithDependsOn(roleModel.ResourceReference(), parentRoleModel.ResourceReference())

	resourceConfig := accconfig.FromModels(t, roleModel, parentRoleModel, grantModel)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.94.1"),
				Config:            providerConfig + resourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "id", fmt.Sprintf(`%v|ROLE|%v`, roleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   resourceConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_account_role.test", plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_account_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "id", fmt.Sprintf(`%v|ROLE|%v`, roleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
		},
	})
}

func TestAcc_GrantAccountRole_IdentifierQuotingDiffSuppression(t *testing.T) {
	roleId := testClient().Ids.RandomAccountObjectIdentifier()
	parentRoleId := testClient().Ids.RandomAccountObjectIdentifier()
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	quotedRoleId := fmt.Sprintf(`"%s"`, roleId.Name())
	quotedParentRoleId := fmt.Sprintf(`"%s"`, parentRoleId.Name())

	roleModel := model.AccountRole("role", quotedRoleId)
	parentRoleModel := model.AccountRole("parent_role", quotedParentRoleId)
	grantModel := model.GrantAccountRole("test", roleId.Name()).
		WithRoleNameValue(accconfig.UnquotedWrapperVariable(fmt.Sprintf("%s.name", roleModel.ResourceReference()))).
		WithParentRoleNameValue(accconfig.UnquotedWrapperVariable(fmt.Sprintf("%s.name", parentRoleModel.ResourceReference())))
	grantWithGrantOptionModel := model.GrantAccountRole("test", roleId.Name()).
		WithRoleNameValue(accconfig.UnquotedWrapperVariable(fmt.Sprintf("%s.name", roleModel.ResourceReference()))).
		WithParentRoleNameValue(accconfig.UnquotedWrapperVariable(fmt.Sprintf("%s.name", parentRoleModel.ResourceReference()))).
		WithWithGrantOption(true)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.94.1"),
				ExpectError:       regexp.MustCompile("Error: Provider produced inconsistent final plan"),
				Config:            providerConfig + accconfig.FromModels(t, roleModel, parentRoleModel, grantModel),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, roleModel, parentRoleModel, grantModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_account_role.test", plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_account_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "role_name", roleId.Name()),
					resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "parent_role_name", parentRoleId.Name()),
					resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "id", fmt.Sprintf(`%v|ROLE|%v`, roleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
			// Update - with grant option, matched on the quoted role names
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, roleModel, parentRoleModel, grantWithGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_account_role.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_account_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "with_grant_option", "true"),
			},
		},
	})
}

// proves that https://github.com/snowflakedb/terraform-provider-snowflake/issues/3629 (UBAC) doesn't affect the grant account role resource
func TestAcc_GrantAccountRole_Issue_3629(t *testing.T) {
	accountRole, accountRoleCleanup := secondaryTestClient().Role.CreateRole(t)
	t.Cleanup(accountRoleCleanup)

	parentAccountRole, parentAccountRoleCleanup := secondaryTestClient().Role.CreateRole(t)
	t.Cleanup(parentAccountRoleCleanup)

	user, userCleanup := secondaryTestClient().User.CreateUser(t)
	t.Cleanup(userCleanup)

	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Secondary)
	grantModel := model.GrantAccountRole("test", accountRole.ID().Name()).
		WithParentRoleName(parentAccountRole.ID().Name())

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		ProtoV6ProviderFactories: secondaryAccountProviderFactory,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					secondaryTestClient().Role.GrantRoleToUser(t, accountRole.ID(), user.ID())
				},
				Config: accconfig.FromModels(t, providerModel, grantModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr("snowflake_grant_account_role.test", "id", helpers.EncodeResourceIdentifier(accountRole.ID().FullyQualifiedName(), sdk.ObjectTypeRole.String(), parentAccountRole.ID().FullyQualifiedName()))),
				),
			},
		},
	})
}

func TestAcc_GrantAccountRole_withGrantOption(t *testing.T) {
	// A mixed-case name checks that the granted role is matched in SHOW GRANTS TO ROLE regardless of quoting.
	roleId := testClient().Ids.RandomAccountObjectIdentifierContaining("MixedCase")
	parentRoleId := testClient().Ids.RandomAccountObjectIdentifier()

	roleModel := model.AccountRole("role", roleId.Name())
	parentRoleModel := model.AccountRole("parent_role", parentRoleId.Name())
	grantModel := func(withGrantOption *bool) *model.GrantAccountRoleModel {
		m := model.GrantAccountRole("g", roleId.Name()).
			WithParentRoleName(parentRoleId.Name()).
			WithDependsOn(roleModel.ResourceReference(), parentRoleModel.ResourceReference())
		if withGrantOption != nil {
			m.WithWithGrantOption(*withGrantOption)
		}
		return m
	}
	withGrantOptionModel := grantModel(sdk.Bool(true))
	withoutGrantOptionModel := grantModel(nil)

	resourceName := withGrantOptionModel.ResourceReference()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Create - with grant option
			{
				Config: accconfig.FromModels(t, roleModel, parentRoleModel, withGrantOptionModel),
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkAccountRoleGrantOption(t, roleId, parentRoleId, true)),
				),
			},
			// Update - unset grant option
			{
				Config: accconfig.FromModels(t, roleModel, parentRoleModel, withoutGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, resourceName).
						HasWithGrantOption(false),
					assert.Check(checkAccountRoleGrantOption(t, roleId, parentRoleId, false)),
				),
			},
			// Update - set grant option
			{
				Config: accconfig.FromModels(t, roleModel, parentRoleModel, withGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkAccountRoleGrantOption(t, roleId, parentRoleId, true)),
				),
			},
			// External change - grant option revoked outside Terraform
			{
				PreConfig: func() {
					testClient().Role.RevokeGrantOptionForRoleFromRole(t, roleId, parentRoleId)
				},
				Config: accconfig.FromModels(t, roleModel, parentRoleModel, withGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkAccountRoleGrantOption(t, roleId, parentRoleId, true)),
				),
			},
			// Import
			{
				Config:            accconfig.FromModels(t, roleModel, parentRoleModel, withGrantOptionModel),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     helpers.EncodeResourceIdentifier(roleId.FullyQualifiedName(), sdk.ObjectTypeRole.String(), parentRoleId.FullyQualifiedName()),
			},
		},
	})
}

func TestAcc_GrantAccountRole_withGrantOption_dependentGrant(t *testing.T) {
	// The parent role must be usable by the current user so that it can grant the role onward.
	parentRole, parentRoleCleanup := testClient().Role.CreateRoleGrantedToCurrentUser(t)
	t.Cleanup(parentRoleCleanup)
	role, roleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleCleanup)
	grandchildRole, grandchildRoleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(grandchildRoleCleanup)

	withGrantOptionModel := model.GrantAccountRole("g", role.ID().Name()).
		WithParentRoleName(parentRole.ID().Name()).
		WithWithGrantOption(true)
	withoutGrantOptionModel := model.GrantAccountRole("g", role.ID().Name()).
		WithParentRoleName(parentRole.ID().Name())

	resourceName := withGrantOptionModel.ResourceReference()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Create - with grant option
			{
				Config: accconfig.FromModels(t, withGrantOptionModel),
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, resourceName).
						HasWithGrantOption(true),
				),
			},
			// Update - unset grant option fails while the parent role has granted the role onward
			{
				PreConfig: func() {
					testClient().Role.GrantRoleToRoleAsRole(t, role.ID(), grandchildRole.ID(), parentRole.ID())
				},
				Config:      accconfig.FromModels(t, withoutGrantOptionModel),
				ExpectError: regexp.MustCompile("Dependent grant of privilege 'USAGE'"),
			},
			// Plan - the failed update kept the grant option in state (plan without refresh) and in Snowflake (plan after refresh).
			// Check functions don't run in PlanOnly steps, so both are asserted with plan checks.
			{
				Config:             accconfig.FromModels(t, withoutGrantOptionModel),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
					},
				},
			},
			// Update - unset grant option after the dependent grant is revoked
			{
				PreConfig: func() {
					testClient().Role.RevokeRoleFromRole(t, role.ID(), grandchildRole.ID())
				},
				Config: accconfig.FromModels(t, withoutGrantOptionModel),
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, resourceName).
						HasWithGrantOption(false),
					assert.Check(checkAccountRoleGrantOption(t, role.ID(), parentRole.ID(), false)),
				),
			},
		},
	})
}

func TestAcc_GrantAccountRole_withGrantOption_userGrantee(t *testing.T) {
	role, roleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleCleanup)
	user, userCleanup := testClient().User.CreateUser(t)
	t.Cleanup(userCleanup)

	withoutGrantOptionModel := model.GrantAccountRole("g", role.ID().Name()).
		WithUserName(user.ID().Name())
	withGrantOptionModel := model.GrantAccountRole("g", role.ID().Name()).
		WithUserName(user.ID().Name()).
		WithWithGrantOption(true)

	// The provider doesn't validate the grantee: Snowflake rejects the grant option for users.
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Create - with grant option
			{
				Config:      accconfig.FromModels(t, withGrantOptionModel),
				ExpectError: regexp.MustCompile("Unsupported feature"),
			},
			// Create - without grant option
			{
				Config: accconfig.FromModels(t, withoutGrantOptionModel),
				Check: assertThat(t,
					resourceassert.GrantAccountRoleResource(t, withoutGrantOptionModel.ResourceReference()).
						HasWithGrantOption(false),
				),
			},
			// Update - set grant option
			{
				Config:      accconfig.FromModels(t, withGrantOptionModel),
				ExpectError: regexp.MustCompile("Unsupported feature"),
			},
		},
	})
}

func checkAccountRoleGrantOption(t *testing.T, roleId sdk.AccountObjectIdentifier, parentRoleId sdk.AccountObjectIdentifier, expected bool) resource.TestCheckFunc {
	t.Helper()
	return func(_ *terraform.State) error {
		grants, err := testClient().Grant.ShowGrantsToAccountRole(t, parentRoleId)
		if err != nil {
			return err
		}
		return checkRoleGrantOptionInGrants(grants, sdk.ObjectTypeRole, roleId, expected)
	}
}

// checkRoleGrantOptionInGrants checks the grant option of the USAGE grant on a role in the output of SHOW GRANTS TO <grantee>.
func checkRoleGrantOptionInGrants(grants []sdk.Grant, grantedOn sdk.ObjectType, grantedId sdk.ObjectIdentifier, expected bool) error {
	for _, grant := range grants {
		if grant.Privilege == sdk.AccountObjectPrivilegeUsage.String() &&
			grant.GrantedOn == grantedOn &&
			grant.Name.FullyQualifiedName() == grantedId.FullyQualifiedName() {
			if grant.GrantOption != expected {
				return fmt.Errorf("expected grant option %t for %s %s, got %t", expected, grantedOn, grantedId.FullyQualifiedName(), grant.GrantOption)
			}
			return nil
		}
	}
	return fmt.Errorf("grant of %s %s not found", grantedOn, grantedId.FullyQualifiedName())
}
