//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TODO [SNOW-1431726]: Move to helpers
func createApp(t *testing.T) *sdk.Application {
	t.Helper()

	application, _ := createAppReturnApplicationPackage(t)
	return application
}

// TODO [SNOW-1431726]: Move to helpers
func createAppReturnApplicationPackage(t *testing.T) (*sdk.Application, *sdk.ApplicationPackage) {
	t.Helper()

	stage, cleanupStage := testClient().Stage.CreateStage(t)
	t.Cleanup(cleanupStage)

	testClient().Stage.PutOnStage(t, stage.ID(), "TestAcc_GrantApplicationRole/manifest.yml")
	testClient().Stage.PutOnStage(t, stage.ID(), "TestAcc_GrantApplicationRole/setup.sql")

	applicationPackage, cleanupApplicationPackage := testClient().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(cleanupApplicationPackage)

	testClient().ApplicationPackage.RegisterVersion(t, applicationPackage.ID(), stage.ID(), "v1")

	application, cleanupApplication := testClient().Application.CreateApplication(t, applicationPackage.ID(), "v1")
	t.Cleanup(cleanupApplication)
	return application, applicationPackage
}

func TestAcc_GrantApplicationRole_BasicUseCase_AccountRole(t *testing.T) {
	parentRole, cleanupParentRole := testClient().Role.CreateRole(t)
	t.Cleanup(cleanupParentRole)

	app := createApp(t)
	applicationRoleName := testvars.ApplicationRole1
	applicationRoleNameFullyQualified := sdk.NewDatabaseObjectIdentifier(app.Name, applicationRoleName).FullyQualifiedName()

	grantModel := model.GrantApplicationRole("g", applicationRoleNameFullyQualified).
		WithParentAccountRoleName(parentRole.ID().FullyQualifiedName())

	resourceName := "snowflake_grant_application_role.g"
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantApplicationRoleDestroy,
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "application_role_name", applicationRoleNameFullyQualified),
					resource.TestCheckResourceAttr(resourceName, "parent_account_role_name", parentRole.ID().FullyQualifiedName()),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%v"."%v"|ACCOUNT_ROLE|"%v"`, app.Name, applicationRoleName, parentRole.ID().Name())),
				),
			},
			// test import
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, grantModel),
				ResourceName:             resourceName,
				ImportState:              true,
				ImportStateVerify:        true,
			},
		},
	})
}

func TestAcc_GrantApplicationRole_BasicUseCase_MultipleApplications(t *testing.T) {
	app := createApp(t)
	app2 := createApp(t)
	applicationRoleName := testvars.ApplicationRole1
	applicationRoleNameFullyQualified := sdk.NewDatabaseObjectIdentifier(app.Name, applicationRoleName).FullyQualifiedName()

	grantModel := model.GrantApplicationRole("g", applicationRoleNameFullyQualified).
		WithApplicationName(fmt.Sprintf("\"%s\"", app2.Name))

	resourceName := "snowflake_grant_application_role.g"
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantApplicationRoleDestroy,
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "application_role_name", applicationRoleNameFullyQualified),
					resource.TestCheckResourceAttr(resourceName, "application_name", fmt.Sprintf("\"%s\"", app2.Name)),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%v"."%v"|APPLICATION|"%v"`, app.Name, applicationRoleName, app2.Name)),
				),
			},
			// test import
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, grantModel),
				ResourceName:             resourceName,
				ImportState:              true,
				ImportStateVerify:        true,
			},
		},
	})
}

func TestAcc_GrantApplicationRole_migrateFromV0941_ensureSmoothUpgradeWithNewResourceId(t *testing.T) {
	app := createApp(t)
	applicationRoleName := testvars.ApplicationRole1
	appRoleId := sdk.NewDatabaseObjectIdentifier(app.ID().Name(), applicationRoleName)
	parentRoleId := testClient().Ids.RandomAccountObjectIdentifier()
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	quotedApplicationRoleId := fmt.Sprintf(`"%s"."%s"`, appRoleId.DatabaseName(), appRoleId.Name())
	parentRoleModel := model.AccountRole("test", parentRoleId.Name())
	grantModel := model.GrantApplicationRole("test", quotedApplicationRoleId).
		WithParentAccountRoleNameValue(accconfig.UnquotedWrapperVariable(fmt.Sprintf("%s.name", parentRoleModel.ResourceReference())))

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.94.1"),
				Config:            providerConfig + accconfig.FromModels(t, parentRoleModel, grantModel),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_application_role.test", "id", fmt.Sprintf(`%s|ACCOUNT_ROLE|%s`, appRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, parentRoleModel, grantModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_application_role.test", plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_application_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_application_role.test", "id", fmt.Sprintf(`%s|ACCOUNT_ROLE|%s`, appRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
		},
	})
}

func TestAcc_GrantApplicationRole_IdentifierQuotingDiffSuppression(t *testing.T) {
	app := createApp(t)
	applicationRoleName := testvars.ApplicationRole1
	appRoleId := sdk.NewDatabaseObjectIdentifier(app.ID().Name(), applicationRoleName)
	parentRoleId := testClient().Ids.RandomAccountObjectIdentifier()

	unquotedApplicationRoleId := fmt.Sprintf(`%s.%s`, appRoleId.DatabaseName(), appRoleId.Name())
	quotedParentRoleId := fmt.Sprintf(`"%s"`, parentRoleId.Name())
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	parentRoleModel := model.AccountRole("test", quotedParentRoleId)
	grantModel := model.GrantApplicationRole("test", unquotedApplicationRoleId).
		WithParentAccountRoleNameValue(accconfig.UnquotedWrapperVariable(fmt.Sprintf("%s.name", parentRoleModel.ResourceReference())))

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.94.1"),
				ExpectError:       regexp.MustCompile("Error: Provider produced inconsistent final plan"),
				Config:            providerConfig + accconfig.FromModels(t, parentRoleModel, grantModel),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, parentRoleModel, grantModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_application_role.test", plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_application_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_application_role.test", "application_role_name", unquotedApplicationRoleId),
					resource.TestCheckResourceAttr("snowflake_grant_application_role.test", "parent_account_role_name", parentRoleId.Name()),
					resource.TestCheckResourceAttr("snowflake_grant_application_role.test", "id", fmt.Sprintf(`%s|ACCOUNT_ROLE|%s`, appRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
		},
	})
}

func TestAcc_GrantApplicationRole_withGrantOption(t *testing.T) {
	parentRole, cleanupParentRole := testClient().Role.CreateRole(t)
	t.Cleanup(cleanupParentRole)

	app := createApp(t)
	applicationRoleId := sdk.NewDatabaseObjectIdentifier(app.Name, testvars.ApplicationRole1)

	withGrantOptionModel := model.GrantApplicationRole("g", applicationRoleId.FullyQualifiedName()).
		WithParentAccountRoleName(parentRole.ID().FullyQualifiedName()).
		WithWithGrantOption(true)
	withoutGrantOptionModel := model.GrantApplicationRole("g", applicationRoleId.FullyQualifiedName()).
		WithParentAccountRoleName(parentRole.ID().FullyQualifiedName())

	checkGrantOptionInSnowflake := func(expected bool) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			grants, err := testClient().Grant.ShowGrantsToAccountRole(t, parentRole.ID())
			if err != nil {
				return err
			}
			return checkRoleGrantOptionInGrants(grants, sdk.ObjectTypeApplicationRole, applicationRoleId, expected)
		}
	}

	resourceName := withGrantOptionModel.ResourceReference()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantApplicationRoleDestroy,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Create - with grant option
			{
				Config: accconfig.FromModels(t, withGrantOptionModel),
				Check: assertThat(t,
					resourceassert.GrantApplicationRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkGrantOptionInSnowflake(true)),
				),
			},
			// Update - unset grant option
			{
				Config: accconfig.FromModels(t, withoutGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantApplicationRoleResource(t, resourceName).
						HasWithGrantOption(false),
					assert.Check(checkGrantOptionInSnowflake(false)),
				),
			},
			// Update - set grant option
			{
				Config: accconfig.FromModels(t, withGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantApplicationRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkGrantOptionInSnowflake(true)),
				),
			},
			// External change - grant option revoked outside Terraform
			{
				PreConfig: func() {
					testClient().Role.RevokeGrantOptionForApplicationRoleFromRole(t, applicationRoleId, parentRole.ID())
				},
				Config: accconfig.FromModels(t, withGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantApplicationRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkGrantOptionInSnowflake(true)),
				),
			},
			// Import
			{
				Config:            accconfig.FromModels(t, withGrantOptionModel),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantApplicationRole_withGrantOption_applicationGrantee(t *testing.T) {
	app := createApp(t)
	app2 := createApp(t)
	applicationRoleId := sdk.NewDatabaseObjectIdentifier(app.Name, testvars.ApplicationRole1)

	withoutGrantOptionModel := model.GrantApplicationRole("g", applicationRoleId.FullyQualifiedName()).
		WithApplicationName(app2.ID().FullyQualifiedName())
	withGrantOptionModel := model.GrantApplicationRole("g", applicationRoleId.FullyQualifiedName()).
		WithApplicationName(app2.ID().FullyQualifiedName()).
		WithWithGrantOption(true)

	// The provider doesn't validate the grantee: Snowflake rejects the grant option for applications.
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantApplicationRoleDestroy,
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
					resourceassert.GrantApplicationRoleResource(t, withoutGrantOptionModel.ResourceReference()).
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
