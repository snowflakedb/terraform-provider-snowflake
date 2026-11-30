package resources

import (
	"context"
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// roleGrantWithGrantOptionSchema is shared by the account, database and application role grant resources.
// It is updated in place: GRANT ... WITH GRANT OPTION adds the option to an existing grant and
// REVOKE GRANT OPTION FOR removes it while keeping the grant.
var roleGrantWithGrantOptionSchema = &schema.Schema{
	Type:        schema.TypeBool,
	Optional:    true,
	Default:     false,
	Description: "Specifies whether the grantee can grant the role to others. Can only be set to `true` when the grantee is a role.",
}

// findRoleGrantOption looks for the USAGE grant on the given role in the output of SHOW GRANTS TO <grantee>.
// SHOW GRANTS OF ROLE has no grant_option column, so the grant option can only be read from the grantee's side.
func findRoleGrantOption(grants []sdk.Grant, grantedOn sdk.ObjectType, grantedId sdk.ObjectIdentifier) (found bool, grantOption bool) {
	for _, grant := range grants {
		if grant.Privilege == sdk.AccountObjectPrivilegeUsage.String() &&
			grant.GrantedOn == grantedOn &&
			grant.Name.FullyQualifiedName() == grantedId.FullyQualifiedName() {
			return true, grant.GrantOption
		}
	}
	return false, false
}

// withGrantOptionRequiresRoleGrantee rejects with_grant_option at plan time for grantees that cannot hold
// the grant option (users, shares, applications), so that no failing GRANT is sent to Snowflake.
func withGrantOptionRequiresRoleGrantee(nonRoleGranteeKeys ...string) schema.CustomizeDiffFunc {
	return func(_ context.Context, d *schema.ResourceDiff, _ any) error {
		if !d.Get("with_grant_option").(bool) {
			return nil
		}
		for _, key := range nonRoleGranteeKeys {
			// A grantee that is unknown at plan time is still set, so it is rejected as well.
			if v, ok := d.GetOk(key); (ok && v.(string) != "") || !d.NewValueKnown(key) {
				return fmt.Errorf("with_grant_option can only be set to true when the grantee is a role; it is not supported with %s", key)
			}
		}
		return nil
	}
}

// showGrantsToRoleRequest and showGrantsToDatabaseRoleRequest build the requests that list the grant option of role grants.
// The role grant resources share them, so that grants to the same parent use the same SHOW GRANTS cache key.
func showGrantsToRoleRequest(roleId sdk.AccountObjectIdentifier) *sdk.ShowGrantsRequest {
	return sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithRole(roleId))
}

func showGrantsToDatabaseRoleRequest(databaseRoleId sdk.DatabaseObjectIdentifier) *sdk.ShowGrantsRequest {
	return sdk.NewShowGrantsRequest().WithTo(*sdk.NewShowGrantsToRequest().WithDatabaseRole(databaseRoleId))
}
