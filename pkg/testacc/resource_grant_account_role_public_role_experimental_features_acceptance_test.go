//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TestAcc_GrantAccountRole_SucceedsOnPublicRole verifies that granting
// the PUBLIC role to a parent role succeeds. Both create and refresh (plan) should succeed
// because Read skips the SHOW GRANTS check for PUBLIC.
func TestAcc_GrantAccountRole_SucceedsOnPublicRole(t *testing.T) {
	parentRole, parentRoleCleanup := testClient().Role.CreateRole(t)
	t.Cleanup(parentRoleCleanup)

	grantModel := model.GrantAccountRole("test", "PUBLIC").
		WithParentRoleName(parentRole.ID().Name())
	grantWithGrantOptionModel := model.GrantAccountRole("test", "PUBLIC").
		WithParentRoleName(parentRole.ID().Name()).
		WithWithGrantOption(true)

	resourceName := "snowflake_grant_account_role.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "role_name", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceName, "parent_role_name", parentRole.ID().Name()),
				),
			},
			{
				Config:            config.FromModels(t, grantModel),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     fmt.Sprintf(`"PUBLIC"|%s|"%s"`, sdk.ObjectTypeRole, parentRole.ID().Name()),
			},
			// Update - like Create and Delete, Update sends no GRANT or REVOKE for PUBLIC
			{
				Config: config.FromModels(t, grantWithGrantOptionModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "with_grant_option", "true"),
					checkNoPublicRoleGrantStatements(t, parentRole.ID()),
				),
			},
			{
				Config: config.FromModels(t, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "with_grant_option", "false"),
					checkNoPublicRoleGrantStatements(t, parentRole.ID()),
				),
			},
		},
	})
}

// TestAcc_GrantAccountRole_SucceedsOnPublicRoleToUser verifies that granting
// the PUBLIC role to a user succeeds.
func TestAcc_GrantAccountRole_SucceedsOnPublicRoleToUser(t *testing.T) {
	user, userCleanup := testClient().User.CreateUser(t)
	t.Cleanup(userCleanup)

	grantModel := model.GrantAccountRole("test", "PUBLIC").
		WithUserName(user.ID().Name())

	resourceName := "snowflake_grant_account_role.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckGrantAccountRoleDestroy(t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, grantModel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "role_name", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceName, "user_name", user.ID().Name()),
				),
			},
			{
				Config:            config.FromModels(t, grantModel),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     fmt.Sprintf(`"PUBLIC"|%s|"%s"`, sdk.ObjectTypeUser, user.ID().Name()),
			},
		},
	})
}

// checkNoPublicRoleGrantStatements checks the query history for GRANT or REVOKE statements on PUBLIC for the given parent role.
func checkNoPublicRoleGrantStatements(t *testing.T, parentRoleId sdk.AccountObjectIdentifier) resource.TestCheckFunc {
	t.Helper()
	return func(_ *terraform.State) error {
		for _, needle := range []string{
			fmt.Sprintf(`ROLE "PUBLIC" TO ROLE %s`, parentRoleId.FullyQualifiedName()),
			fmt.Sprintf(`ROLE "PUBLIC" FROM ROLE %s`, parentRoleId.FullyQualifiedName()),
		} {
			if count := countShowQueries(t, needle); count != 0 {
				return fmt.Errorf("expected no statements containing %q, got %d", needle, count)
			}
		}
		return nil
	}
}
