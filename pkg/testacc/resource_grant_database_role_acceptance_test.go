//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_GrantDatabaseRole_BasicUseCase_DatabaseRole(t *testing.T) {
	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	databaseRoleName := databaseRoleId.Name()
	parentDatabaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	parentDatabaseRoleName := parentDatabaseRoleId.Name()

	m := func() map[string]config.Variable {
		return map[string]config.Variable{
			"database":                  config.StringVariable(databaseRoleId.DatabaseName()),
			"database_role_name":        config.StringVariable(databaseRoleName),
			"parent_database_role_name": config.StringVariable(parentDatabaseRoleName),
		}
	}

	resourceName := "snowflake_grant_database_role.g"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/database_role"),
				ConfigVariables: m(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "database_role_name", fmt.Sprintf(`"%v"."%v"`, TestDatabaseName, databaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "parent_database_role_name", fmt.Sprintf(`"%v"."%v"`, TestDatabaseName, parentDatabaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%[1]v"."%[2]v"|DATABASE ROLE|"%[1]v"."%[3]v"`, TestDatabaseName, databaseRoleName, parentDatabaseRoleName)),
				),
			},
			// test import
			{
				ConfigDirectory:   config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/database_role"),
				ConfigVariables:   m(),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_BasicUseCase_AccountRole(t *testing.T) {
	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	databaseRoleName := databaseRoleId.Name()
	parentRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	parentRoleName := parentRoleId.Name()

	m := func() map[string]config.Variable {
		return map[string]config.Variable{
			"database":           config.StringVariable(TestDatabaseName),
			"database_role_name": config.StringVariable(databaseRoleName),
			"parent_role_name":   config.StringVariable(parentRoleName),
		}
	}

	resourceName := "snowflake_grant_database_role.g"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/account_role"),
				ConfigVariables: m(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "database_role_name", fmt.Sprintf(`"%v"."%v"`, TestDatabaseName, databaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "parent_role_name", fmt.Sprintf("%v", parentRoleName)),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%v"."%v"|ROLE|"%v"`, TestDatabaseName, databaseRoleName, parentRoleName)),
				),
			},
			// test import
			{
				ConfigDirectory:   config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/account_role"),
				ConfigVariables:   m(),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// proves https://github.com/Snowflake-Labs/terraform-provider-snowflake/issues/2410 is fixed
func TestAcc_GrantDatabaseRole_BasicUseCase_Share(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)

	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifierInDatabase(database.ID())
	shareId := testClient().Ids.RandomAccountObjectIdentifier()

	configVariables := func() config.Variables {
		return config.Variables{
			"database":           config.StringVariable(database.ID().Name()),
			"database_role_name": config.StringVariable(databaseRoleId.Name()),
			"share_name":         config.StringVariable(shareId.Name()),
		}
	}

	resourceName := "snowflake_grant_database_role.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/share"),
				ConfigVariables: configVariables(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "database_role_name", databaseRoleId.FullyQualifiedName()),
					resource.TestCheckResourceAttr(resourceName, "share_name", shareId.Name()),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`%v|%v|%v`, databaseRoleId.FullyQualifiedName(), "SHARE", shareId.FullyQualifiedName())),
				),
			},
			// test import
			{
				ConfigDirectory:   config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/share"),
				ConfigVariables:   configVariables(),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_databaseRoleMixedQuoting(t *testing.T) {
	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	databaseRoleName := databaseRoleId.Name()
	parentDatabaseRoleId := testClient().Ids.NewDatabaseObjectIdentifier(strings.ToUpper(testClient().Ids.Alpha()))
	parentDatabaseRoleName := parentDatabaseRoleId.Name()

	m := func() map[string]config.Variable {
		return map[string]config.Variable{
			"database":                  config.StringVariable(TestDatabaseName),
			"database_role_name":        config.StringVariable(databaseRoleName),
			"parent_database_role_name": config.StringVariable(parentDatabaseRoleName),
		}
	}

	resourceName := "snowflake_grant_database_role.g"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/database_role"),
				ConfigVariables: m(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "database_role_name", fmt.Sprintf(`"%v"."%v"`, TestDatabaseName, databaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "parent_database_role_name", fmt.Sprintf(`"%v"."%v"`, TestDatabaseName, parentDatabaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%[1]v"."%[2]v"|DATABASE ROLE|"%[1]v"."%[3]v"`, TestDatabaseName, databaseRoleName, parentDatabaseRoleName)),
				),
			},
			// test import
			{
				ConfigDirectory:   config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/database_role"),
				ConfigVariables:   m(),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_issue2402(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)

	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifierInDatabase(database.ID())
	databaseRoleName := databaseRoleId.Name()
	parentDatabaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifierInDatabase(database.ID())
	parentDatabaseRoleName := parentDatabaseRoleId.Name()
	databaseName := database.ID().Name()

	m := func() map[string]config.Variable {
		return map[string]config.Variable{
			"database":                  config.StringVariable(databaseName),
			"database_role_name":        config.StringVariable(databaseRoleName),
			"parent_database_role_name": config.StringVariable(parentDatabaseRoleName),
		}
	}

	resourceName := "snowflake_grant_database_role.g"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: ConfigurationDirectory("TestAcc_GrantDatabaseRole/issue2402"),
				ConfigVariables: m(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "database_role_name", fmt.Sprintf(`"%v"."%v"`, databaseName, databaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "parent_database_role_name", fmt.Sprintf(`"%v"."%v"`, databaseName, parentDatabaseRoleName)),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`"%[1]v"."%[2]v"|DATABASE ROLE|"%[1]v"."%[3]v"`, databaseName, databaseRoleName, parentDatabaseRoleName)),
				),
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_shareWithDots(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)

	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifierInDatabase(database.ID())
	shareId := testClient().Ids.RandomAccountObjectIdentifierContaining(".")

	configVariables := func() config.Variables {
		return config.Variables{
			"database":           config.StringVariable(database.ID().Name()),
			"database_role_name": config.StringVariable(databaseRoleId.Name()),
			"share_name":         config.StringVariable(shareId.Name()),
		}
	}

	resourceName := "snowflake_grant_database_role.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/share"),
				ConfigVariables: configVariables(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "database_role_name", databaseRoleId.FullyQualifiedName()),
					resource.TestCheckResourceAttr(resourceName, "share_name", shareId.Name()),
					resource.TestCheckResourceAttr(resourceName, "id", fmt.Sprintf(`%v|%v|%v`, databaseRoleId.FullyQualifiedName(), "SHARE", shareId.FullyQualifiedName())),
				),
			},
			// test import
			{
				ConfigDirectory:   config.StaticDirectory("testdata/TestAcc_GrantDatabaseRole/share"),
				ConfigVariables:   configVariables(),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_shareNameContainingDots(t *testing.T) {
	// Granting a database role to a share requires USAGE on the database to be granted to
	// the share first. On 2.20.0 that privileges grant permadiffs when the share name
	// contains dots (same SHOW GRANTS grantee parsing as
	// TestAcc_GrantPrivilegesToShare_shareNameContainingDots). Upgrading to the current
	// provider makes Read match the grant, so both resources stay stable.
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)

	databaseRole, databaseRoleCleanup := testClient().DatabaseRole.CreateDatabaseRoleInDatabase(t, database.ID())
	t.Cleanup(databaseRoleCleanup)

	shareId := testClient().Ids.RandomAccountObjectIdentifierContaining(".foo.bar")
	_, shareCleanup := testClient().Share.CreateWithIdentifier(t, shareId)
	t.Cleanup(shareCleanup)

	privilegesModel := model.GrantPrivilegesToShare("test", []string{sdk.ObjectPrivilegeUsage.String()}, shareId.Name()).
		WithOnDatabase(database.ID().Name())
	grantModel := model.GrantDatabaseRole("test", databaseRole.ID().FullyQualifiedName()).
		WithShareName(shareId.Name()).
		WithDependsOn(privilegesModel.ResourceReference())
	expectedId := fmt.Sprintf(`%s|SHARE|%s`, databaseRole.ID().FullyQualifiedName(), shareId.FullyQualifiedName())

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ExternalProviders:  ExternalProviderWithExactVersion("2.20.0"),
				Config:             accconfig.FromModels(t, privilegesModel, grantModel),
				ExpectNonEmptyPlan: true,
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, privilegesModel, grantModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(
					t,
					resourceassert.GrantDatabaseRoleResource(t, grantModel.ResourceReference()).
						HasDatabaseRoleNameString(databaseRole.ID().FullyQualifiedName()).
						HasShareNameString(shareId.Name()),
					assert.Check(resource.TestCheckResourceAttr(grantModel.ResourceReference(), "id", expectedId)),
				),
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_migrateFromV0941_ensureSmoothUpgradeWithNewResourceId(t *testing.T) {
	// TODO(SNOW-4075545): unskip or rebase after cleaning up unstable old-version acceptance tests
	t.Skip("TODO(SNOW-4075545): Provider 0.94.1 panics on current SHOW GRANTS OF DATABASE ROLE output (index out of range)")
	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	parentRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.94.1"),
				Config:            providerConfig + grantDatabaseRoleBasicConfigQuoted(databaseRoleId, parentRoleId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "id", fmt.Sprintf(`%s|DATABASE ROLE|%s`, databaseRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   grantDatabaseRoleBasicConfigQuoted(databaseRoleId, parentRoleId),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_database_role.test", plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_database_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "id", fmt.Sprintf(`%s|DATABASE ROLE|%s`, databaseRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
		},
	})
}

func grantDatabaseRoleBasicConfigQuoted(databaseRoleId sdk.DatabaseObjectIdentifier, parentRoleId sdk.DatabaseObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_database_role" "role" {
  database = "%[1]s"
  name = "%[2]s"
}

resource "snowflake_database_role" "parent_role" {
  database = "%[1]s"
  name = "%[3]s"
}

resource "snowflake_grant_database_role" "test" {
  database_role_name        = "\"%[1]s\".\"${snowflake_database_role.role.name}\""
  parent_database_role_name = "\"%[1]s\".\"${snowflake_database_role.parent_role.name}\""
}
`, databaseRoleId.DatabaseName(), databaseRoleId.Name(), parentRoleId.Name())
}

func TestAcc_GrantDatabaseRole_IdentifierQuotingDiffSuppression(t *testing.T) {
	// TODO(SNOW-4075545): unskip or rebase after cleaning up unstable old-version acceptance tests
	t.Skip("TODO(SNOW-4075545): Provider 0.94.1 panics on current SHOW GRANTS OF DATABASE ROLE output (index out of range)")
	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	parentRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.94.1"),
				Config:            providerConfig + grantDatabaseRoleBasicConfigUnquoted(databaseRoleId, parentRoleId),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "database_role_name", fmt.Sprintf("%s.%s", databaseRoleId.DatabaseName(), databaseRoleId.Name())),
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "parent_database_role_name", fmt.Sprintf("%s.%s", parentRoleId.DatabaseName(), parentRoleId.Name())),
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "id", fmt.Sprintf(`%s|DATABASE ROLE|%s`, databaseRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   grantDatabaseRoleBasicConfigUnquoted(databaseRoleId, parentRoleId),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_database_role.test", plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("snowflake_grant_database_role.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "database_role_name", fmt.Sprintf("%s.%s", databaseRoleId.DatabaseName(), databaseRoleId.Name())),
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "parent_database_role_name", fmt.Sprintf("%s.%s", parentRoleId.DatabaseName(), parentRoleId.Name())),
					resource.TestCheckResourceAttr("snowflake_grant_database_role.test", "id", fmt.Sprintf(`%s|DATABASE ROLE|%s`, databaseRoleId.FullyQualifiedName(), parentRoleId.FullyQualifiedName())),
				),
			},
		},
	})
}

func grantDatabaseRoleBasicConfigUnquoted(databaseRoleId sdk.DatabaseObjectIdentifier, parentRoleId sdk.DatabaseObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_database_role" "role" {
  database = "%[1]s"
  name = "%[2]s"
}

resource "snowflake_database_role" "parent_role" {
  database = "%[1]s"
  name = "%[3]s"
}

resource "snowflake_grant_database_role" "test" {
  database_role_name        = "%[1]s.${snowflake_database_role.role.name}"
  parent_database_role_name = "%[1]s.${snowflake_database_role.parent_role.name}"
}
`, databaseRoleId.DatabaseName(), databaseRoleId.Name(), parentRoleId.Name())
}

func TestAcc_GrantDatabaseRole_handleGrantsToApplication(t *testing.T) {
	databaseRole, databaseRoleCleanup := testClient().DatabaseRole.CreateDatabaseRole(t)
	t.Cleanup(databaseRoleCleanup)

	parentRole, parentRoleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(parentRoleCleanup)

	testClient().Grant.GrantDatabaseRoleToApplication(t, databaseRole.ID(), testClient().Ids.SnowflakeApplicationId())

	basic := model.GrantDatabaseRole("test", databaseRole.ID().FullyQualifiedName()).
		WithParentRoleName(parentRole.ID().Name())

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.11.0"),
				Config:            accconfig.FromModels(t, basic),
				ExpectError:       regexp.MustCompile("Error: Provider produced inconsistent result after apply"),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, basic),
				Check: assertThat(
					t,
					resourceassert.GrantDatabaseRoleResource(t, basic.ResourceReference()).
						HasDatabaseRoleNameString(databaseRole.ID().FullyQualifiedName()).
						HasParentRoleNameString(parentRole.ID().Name()),
					assert.Check(resource.TestCheckResourceAttr(basic.ResourceReference(), "id", fmt.Sprintf(`%v|ROLE|%v`, databaseRole.ID().FullyQualifiedName(), parentRole.ID().FullyQualifiedName()))),
				),
			},
		},
	})
}

// proves https://github.com/snowflakedb/terraform-provider-snowflake/issues/5323 is fixed
func TestAcc_GrantDatabaseRole_issue5323(t *testing.T) {
	// Since BCR-2437, SNOWFLAKE.CORTEX_USER is also granted to the Snowflake-managed SNOWFLAKE.APP_PUBLIC application role.
	// A test cannot create such a grantee (GRANT DATABASE ROLE has no TO APPLICATION ROLE variant), so the test relies on this one.
	cortexUserId := sdk.NewDatabaseObjectIdentifier("SNOWFLAKE", "CORTEX_USER")
	grants, err := testClient().Grant.ShowGrantsOfDatabaseRole(t, cortexUserId)
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(grants, func(grant sdk.Grant) bool { return grant.GrantedTo == sdk.ObjectTypeApplicationRole }),
		"expected an APPLICATION ROLE grantee of %s (BCR-2437)", cortexUserId.FullyQualifiedName())

	role, roleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(roleCleanup)

	grantModel := model.GrantDatabaseRole("test", cortexUserId.FullyQualifiedName()).
		WithParentRoleName(role.ID().Name())

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckGrantDatabaseRoleDestroy(t),
		Steps: []resource.TestStep{
			// Provider before the fix (v2.19.0): the APPLICATION ROLE grantee aborts Grants.Show, so the resource is dropped right after apply.
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.19.0"),
				Config:            accconfig.FromModels(t, grantModel),
				ExpectError:       regexp.MustCompile("Error: Provider produced inconsistent result after apply"),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, grantModel),
				Check: assertThat(
					t,
					resourceassert.GrantDatabaseRoleResource(t, grantModel.ResourceReference()).
						HasDatabaseRoleNameString(cortexUserId.FullyQualifiedName()).
						HasParentRoleNameString(role.ID().Name()),
					assert.Check(resource.TestCheckResourceAttr(grantModel.ResourceReference(), "id", fmt.Sprintf(`%v|ROLE|%v`, cortexUserId.FullyQualifiedName(), role.ID().FullyQualifiedName()))),
				),
			},
			// test import
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, grantModel),
				ResourceName:             grantModel.ResourceReference(),
				ImportState:              true,
				ImportStateVerify:        true,
			},
		},
	})
}

func TestAcc_GrantDatabaseRole_withGrantOption_accountRoleGrantee(t *testing.T) {
	databaseRole, databaseRoleCleanup := testClient().DatabaseRole.CreateDatabaseRole(t)
	t.Cleanup(databaseRoleCleanup)
	parentRole, parentRoleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(parentRoleCleanup)

	grantModel := func() *model.GrantDatabaseRoleModel {
		return model.GrantDatabaseRole("g", databaseRole.ID().FullyQualifiedName()).
			WithParentRoleName(parentRole.ID().Name())
	}
	testGrantDatabaseRoleWithGrantOption(t, grantModel,
		func(expected bool) resource.TestCheckFunc {
			return func(_ *terraform.State) error {
				grants, err := testClient().Grant.ShowGrantsToAccountRole(t, parentRole.ID())
				if err != nil {
					return err
				}
				return checkRoleGrantOptionInGrants(grants, sdk.ObjectTypeDatabaseRole, databaseRole.ID(), expected)
			}
		},
		func() {
			testClient().DatabaseRole.RevokeGrantOptionForDatabaseRole(t, databaseRole.ID(), parentRole.ID())
		},
	)
}

func TestAcc_GrantDatabaseRole_withGrantOption_databaseRoleGrantee(t *testing.T) {
	databaseRole, databaseRoleCleanup := testClient().DatabaseRole.CreateDatabaseRole(t)
	t.Cleanup(databaseRoleCleanup)
	parentDatabaseRole, parentDatabaseRoleCleanup := testClient().DatabaseRole.CreateDatabaseRole(t)
	t.Cleanup(parentDatabaseRoleCleanup)

	grantModel := func() *model.GrantDatabaseRoleModel {
		return model.GrantDatabaseRole("g", databaseRole.ID().FullyQualifiedName()).
			WithParentDatabaseRoleName(parentDatabaseRole.ID().FullyQualifiedName())
	}
	testGrantDatabaseRoleWithGrantOption(t, grantModel,
		func(expected bool) resource.TestCheckFunc {
			return func(_ *terraform.State) error {
				grants, err := testClient().Grant.ShowGrantsToDatabaseRole(t, parentDatabaseRole.ID())
				if err != nil {
					return err
				}
				return checkRoleGrantOptionInGrants(grants, sdk.ObjectTypeDatabaseRole, databaseRole.ID(), expected)
			}
		},
		func() {
			testClient().DatabaseRole.RevokeGrantOptionForDatabaseRole(t, databaseRole.ID(), parentDatabaseRole.ID())
		},
	)
}

// testGrantDatabaseRoleWithGrantOption runs the create, update, external change and import steps for with_grant_option.
// grantModel must return a new model for a role grantee without with_grant_option set.
func testGrantDatabaseRoleWithGrantOption(
	t *testing.T,
	grantModel func() *model.GrantDatabaseRoleModel,
	checkGrantOptionInSnowflake func(expected bool) resource.TestCheckFunc,
	revokeGrantOptionExternally func(),
) {
	t.Helper()
	withGrantOptionModel := grantModel().WithWithGrantOption(true)
	withoutGrantOptionModel := grantModel()
	resourceName := withGrantOptionModel.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantDatabaseRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Create - with grant option
			{
				Config: accconfig.FromModels(t, withGrantOptionModel),
				Check: assertThat(t,
					resourceassert.GrantDatabaseRoleResource(t, resourceName).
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
					resourceassert.GrantDatabaseRoleResource(t, resourceName).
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
					resourceassert.GrantDatabaseRoleResource(t, resourceName).
						HasWithGrantOption(true),
					assert.Check(checkGrantOptionInSnowflake(true)),
				),
			},
			// External change - grant option revoked outside Terraform
			{
				PreConfig: revokeGrantOptionExternally,
				Config:    accconfig.FromModels(t, withGrantOptionModel),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(resourceName, "with_grant_option", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
					},
				},
				Check: assertThat(t,
					resourceassert.GrantDatabaseRoleResource(t, resourceName).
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

func TestAcc_GrantDatabaseRole_withGrantOption_shareGrantee(t *testing.T) {
	databaseRoleId := testClient().Ids.RandomDatabaseObjectIdentifier()
	shareId := testClient().Ids.RandomAccountObjectIdentifier()

	grantModel := model.GrantDatabaseRole("g", databaseRoleId.FullyQualifiedName()).
		WithShareName(shareId.Name()).
		WithWithGrantOption(true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, grantModel),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("with_grant_option can only be set to true when the grantee is a role; it is not supported with share_name"),
			},
		},
	})
}
