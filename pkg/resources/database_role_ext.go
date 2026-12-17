package resources

import (
	"context"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

var (
	databaseRoleCreateExt        = TrackingCreateWrapper(resources.DatabaseRole, CreateDatabaseRole)
	databaseRoleReadExt          = TrackingReadWrapper(resources.DatabaseRole, ReadDatabaseRoleFunc(false))
	databaseRoleUpdateExt        = TrackingUpdateWrapper(resources.DatabaseRole, UpdateDatabaseRole)
	databaseRoleDescriptionExt   = "Resource used to manage database roles. For more information, check [database roles documentation](https://docs.snowflake.com/en/sql-reference/sql/create-database-role)."
	databaseRoleCustomizeDiffExt = TrackingCustomDiffWrapper(resources.DatabaseRole, customdiff.All(
		ComputedIfAnyAttributeChanged(databaseRoleSchema, ShowOutputAttributeName, "comment", "name"),
		ComputedIfAnyAttributeChanged(databaseRoleSchema, FullyQualifiedNameAttributeName, "name"),
	))
	databaseRoleImporterExt = &schema.ResourceImporter{
		StateContext: TrackingImportWrapper(resources.DatabaseRole, ImportName[sdk.DatabaseObjectIdentifier]),
	}
)

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

func databaseRoleHierarchyRenameExt(ctx context.Context, d *schema.ResourceData, meta any, id *sdk.DatabaseObjectIdentifier) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	if d.HasChange("name") {
		newId := sdk.NewDatabaseObjectIdentifier(id.DatabaseName(), d.Get("name").(string))

		err := client.DatabaseRoles.Alter(ctx, sdk.NewAlterDatabaseRoleRequest(*id).WithRenameTo(newId))
		if err != nil {
			return diag.FromErr(err)
		}

		d.SetId(helpers.EncodeResourceIdentifier(newId))
		*id = newId
	}

	return nil
}
