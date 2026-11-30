package resources

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var grantDatabaseRoleSchema = map[string]*schema.Schema{
	"database_role_name": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      relatedResourceDescription("The fully qualified name of the database role which will be granted to share or parent role.", resources.DatabaseRole),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.DatabaseObjectIdentifier](),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
	"parent_role_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      relatedResourceDescription("The fully qualified name of the parent account role which will create a parent-child relationship between the roles.", resources.AccountRole),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		DiffSuppressFunc: suppressIdentifierQuoting,
		ExactlyOneOf: []string{
			"parent_role_name",
			"parent_database_role_name",
			"share_name",
		},
	},
	"parent_database_role_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      relatedResourceDescription("The fully qualified name of the parent database role which will create a parent-child relationship between the roles.", resources.DatabaseRole),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.DatabaseObjectIdentifier](),
		DiffSuppressFunc: suppressIdentifierQuoting,
		ExactlyOneOf: []string{
			"parent_role_name",
			"parent_database_role_name",
			"share_name",
		},
	},
	"share_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      relatedResourceDescription("The fully qualified name of the share on which privileges will be granted.", resources.Share),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		DiffSuppressFunc: suppressIdentifierQuoting,
		ExactlyOneOf: []string{
			"parent_role_name",
			"parent_database_role_name",
			"share_name",
		},
	},
	"with_grant_option": roleGrantWithGrantOptionSchema,
}

func GrantDatabaseRole() *schema.Resource {
	return &schema.Resource{
		CreateContext: TrackingCreateWrapper(resources.GrantDatabaseRole, CreateGrantDatabaseRole),
		ReadContext:   TrackingReadWrapper(resources.GrantDatabaseRole, ReadGrantDatabaseRole),
		UpdateContext: TrackingUpdateWrapper(resources.GrantDatabaseRole, UpdateGrantDatabaseRole),
		DeleteContext: TrackingDeleteWrapper(resources.GrantDatabaseRole, DeleteGrantDatabaseRole),
		CustomizeDiff: TrackingCustomDiffWrapper(resources.GrantDatabaseRole, withGrantOptionNotSupportedForShares),
		Schema:        grantDatabaseRoleSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.GrantDatabaseRole, func(ctx context.Context, d *schema.ResourceData, m any) ([]*schema.ResourceData, error) {
				parts := helpers.ParseResourceIdentifier(d.Id())
				if len(parts) != 3 {
					return nil, fmt.Errorf("invalid ID specified: %v, expected <database_role_name>|<object_type>|<target_identifier>", d.Id())
				}

				databaseRoleId, err := sdk.ParseDatabaseObjectIdentifier(parts[0])
				if err != nil {
					return nil, err
				}
				if err := d.Set("database_role_name", databaseRoleId.FullyQualifiedName()); err != nil {
					return nil, err
				}

				switch parts[1] {
				case "ROLE":
					accountRoleId, err := sdk.ParseAccountObjectIdentifier(parts[2])
					if err != nil {
						return nil, err
					}
					if err := d.Set("parent_role_name", accountRoleId.Name()); err != nil {
						return nil, err
					}
				case "DATABASE ROLE":
					parentDatabaseId, err := sdk.ParseDatabaseObjectIdentifier(parts[2])
					if err != nil {
						return nil, err
					}
					if err := d.Set("parent_database_role_name", parentDatabaseId.FullyQualifiedName()); err != nil {
						return nil, err
					}
				case "SHARE":
					shareId, err := sdk.ParseAccountObjectIdentifier(parts[2])
					if err != nil {
						return nil, err
					}
					if err := d.Set("share_name", shareId.Name()); err != nil {
						return nil, err
					}
				default:
					return nil, fmt.Errorf("invalid object type specified: %v, expected ROLE, DATABASE ROLE, or SHARE", parts[1])
				}

				return []*schema.ResourceData{d}, nil
			}),
		},
		Timeouts: defaultTimeouts,
	}
}

// CreateGrantDatabaseRole implements schema.CreateFunc.
func CreateGrantDatabaseRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client
	databaseRoleName := d.Get("database_role_name").(string)
	databaseRoleIdentifier, err := sdk.ParseDatabaseObjectIdentifier(databaseRoleName)
	if err != nil {
		return diag.FromErr(err)
	}
	withGrantOption := d.Get("with_grant_option").(bool)
	// format of snowflakeResourceID is <database_role_identifier>|<object type>|<parent_role_name>
	var snowflakeResourceID string
	if parentRoleName, ok := d.GetOk("parent_role_name"); ok && parentRoleName.(string) != "" {
		parentRoleIdentifier, err := sdk.ParseAccountObjectIdentifier(parentRoleName.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		snowflakeResourceID = helpers.EncodeResourceIdentifier(databaseRoleIdentifier.FullyQualifiedName(), sdk.ObjectTypeRole.String(), parentRoleIdentifier.FullyQualifiedName())
		req := sdk.NewGrantDatabaseRoleRequest(databaseRoleIdentifier, *sdk.NewDatabaseRoleKindOfRoleRequest().WithAccountRoleName(parentRoleIdentifier))
		if withGrantOption {
			req.WithWithGrantOption(true)
		}
		if err := client.DatabaseRoles.Grant(ctx, req); err != nil {
			return diag.FromErr(err)
		}
	} else if parentDatabaseRoleName, ok := d.GetOk("parent_database_role_name"); ok && parentDatabaseRoleName.(string) != "" {
		parentRoleIdentifier, err := sdk.ParseDatabaseObjectIdentifier(parentDatabaseRoleName.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		snowflakeResourceID = helpers.EncodeResourceIdentifier(databaseRoleIdentifier.FullyQualifiedName(), sdk.ObjectTypeDatabaseRole.String(), parentRoleIdentifier.FullyQualifiedName())
		req := sdk.NewGrantDatabaseRoleRequest(databaseRoleIdentifier, *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(parentRoleIdentifier))
		if withGrantOption {
			req.WithWithGrantOption(true)
		}
		if err := client.DatabaseRoles.Grant(ctx, req); err != nil {
			return diag.FromErr(err)
		}
	} else if shareName, ok := d.GetOk("share_name"); ok && shareName.(string) != "" {
		shareIdentifier, err := sdk.ParseAccountObjectIdentifier(shareName.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		snowflakeResourceID = helpers.EncodeResourceIdentifier(databaseRoleIdentifier.FullyQualifiedName(), sdk.ObjectTypeShare.String(), shareIdentifier.FullyQualifiedName())
		req := sdk.NewGrantToShareDatabaseRoleRequest(databaseRoleIdentifier, shareIdentifier)
		if err := client.DatabaseRoles.GrantToShare(ctx, req); err != nil {
			return diag.FromErr(err)
		}
	}
	d.SetId(snowflakeResourceID)
	invalidateDatabaseRoleGrantParentCache(providerCtx, d.Id())
	return ReadGrantDatabaseRole(ctx, d, meta)
}

// ReadGrantDatabaseRole implements schema.ReadFunc.
func ReadGrantDatabaseRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client
	parts := helpers.ParseResourceIdentifier(d.Id())
	databaseRoleName := parts[0]
	databaseRoleIdentifier, err := sdk.ParseDatabaseObjectIdentifier(databaseRoleName)
	if err != nil {
		return diag.FromErr(err)
	}
	objectType, err := sdk.ToObjectType(parts[1])
	if err != nil {
		return diag.FromErr(err)
	}
	targetIdentifier := parts[2]
	grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().
		WithOf(*sdk.NewShowGrantsOfRequest().WithDatabaseRole(databaseRoleIdentifier)))
	if err != nil {
		log.Printf("[DEBUG] database role (%s) not found: %v", databaseRoleIdentifier.FullyQualifiedName(), err)
		d.SetId("")
		return nil
	}

	var found bool
	for _, grant := range grants {
		if grant.GrantedTo == objectType &&
			grant.GranteeName.FullyQualifiedName() == targetIdentifier {
			found = true
			break
		}
	}
	if !found {
		log.Printf("[DEBUG] database role grant (%s) not found", d.Id())
		d.SetId("")
		return nil
	}

	withGrantOption := false
	showGrantsToParent, err := databaseRoleGrantParentShowGrantsRequest(objectType, targetIdentifier)
	if err != nil {
		return diag.FromErr(err)
	}
	if showGrantsToParent != nil {
		parentGrants, err := showGrantsCached(ctx, providerCtx, showGrantsToParent)
		if err != nil {
			return diag.FromErr(err)
		}
		_, withGrantOption = findRoleGrantOption(parentGrants, sdk.ObjectTypeDatabaseRole, databaseRoleIdentifier)
	}
	if err := d.Set("with_grant_option", withGrantOption); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// UpdateGrantDatabaseRole implements schema.UpdateFunc.
func UpdateGrantDatabaseRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client
	parts := helpers.ParseResourceIdentifier(d.Id())
	if len(parts) != 3 {
		return diag.FromErr(fmt.Errorf("invalid ID specified: %v, expected <database_role_name>|<object_type>|<target_identifier>", d.Id()))
	}
	databaseRoleIdentifier, err := sdk.ParseDatabaseObjectIdentifier(parts[0])
	if err != nil {
		return diag.FromErr(err)
	}

	if d.HasChange("with_grant_option") {
		parent := sdk.NewDatabaseRoleKindOfRoleRequest()
		switch parts[1] {
		case sdk.ObjectTypeRole.String():
			parentRoleIdentifier, err := sdk.ParseAccountObjectIdentifier(parts[2])
			if err != nil {
				return diag.FromErr(err)
			}
			parent.WithAccountRoleName(parentRoleIdentifier)
		case sdk.ObjectTypeDatabaseRole.String():
			parentDatabaseRoleIdentifier, err := sdk.ParseDatabaseObjectIdentifier(parts[2])
			if err != nil {
				return diag.FromErr(err)
			}
			parent.WithDatabaseRoleName(parentDatabaseRoleIdentifier)
		default:
			return diag.FromErr(fmt.Errorf("with_grant_option can only be changed when the grantee is a role or a database role, got %s", parts[1]))
		}

		if d.Get("with_grant_option").(bool) {
			err = client.DatabaseRoles.Grant(ctx, sdk.NewGrantDatabaseRoleRequest(databaseRoleIdentifier, *parent).WithWithGrantOption(true))
		} else {
			err = client.DatabaseRoles.Revoke(ctx, sdk.NewRevokeDatabaseRoleRequest(databaseRoleIdentifier, *parent).WithGrantOptionFor(true))
		}
		if err != nil {
			// Keep the previous value in state, so that the next plan shows the same change again.
			d.Partial(true)
			return diag.FromErr(err)
		}
		invalidateDatabaseRoleGrantParentCache(providerCtx, d.Id())
	}

	return ReadGrantDatabaseRole(ctx, d, meta)
}

// DeleteGrantDatabaseRole implements schema.DeleteFunc.
func DeleteGrantDatabaseRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client

	parts := helpers.ParseResourceIdentifier(d.Id())
	id, err := sdk.ParseDatabaseObjectIdentifier(parts[0])
	if err != nil {
		return diag.FromErr(err)
	}
	objectType := parts[1]
	granteeName := parts[2]
	revokeFunc := client.DatabaseRoles.RevokeSafely
	revokeFromShareFunc := client.DatabaseRoles.RevokeFromShareSafely
	switch objectType {
	case "ROLE":
		accountRoleId, err := sdk.ParseAccountObjectIdentifier(granteeName)
		if err != nil {
			return diag.FromErr(err)
		}
		if err = revokeFunc(ctx, sdk.NewRevokeDatabaseRoleRequest(id, *sdk.NewDatabaseRoleKindOfRoleRequest().WithAccountRoleName(accountRoleId))); err != nil {
			return diag.FromErr(err)
		}
	case "DATABASE ROLE":
		databaseRoleId, err := sdk.ParseDatabaseObjectIdentifier(granteeName)
		if err != nil {
			return diag.FromErr(err)
		}
		if err = revokeFunc(ctx, sdk.NewRevokeDatabaseRoleRequest(id, *sdk.NewDatabaseRoleKindOfRoleRequest().WithDatabaseRoleName(databaseRoleId))); err != nil {
			return diag.FromErr(err)
		}
	case "SHARE":
		sharedId, err := sdk.ParseAccountObjectIdentifier(granteeName)
		if err != nil {
			return diag.FromErr(err)
		}
		if err = revokeFromShareFunc(ctx, sdk.NewRevokeFromShareDatabaseRoleRequest(id, sharedId)); err != nil {
			return diag.FromErr(err)
		}
	}
	invalidateDatabaseRoleGrantParentCache(providerCtx, d.Id())
	d.SetId("")
	return nil
}

// databaseRoleGrantParentShowGrantsRequest returns the SHOW GRANTS TO request that lists the grant option of a grant
// to a role or a database role, and nil for grantees that can't hold the grant option.
func databaseRoleGrantParentShowGrantsRequest(granteeObjectType sdk.ObjectType, granteeIdentifier string) (*sdk.ShowGrantsRequest, error) {
	switch granteeObjectType {
	case sdk.ObjectTypeRole:
		parentRoleIdentifier, err := sdk.ParseAccountObjectIdentifier(granteeIdentifier)
		if err != nil {
			return nil, err
		}
		return showGrantsToRoleRequest(parentRoleIdentifier), nil
	case sdk.ObjectTypeDatabaseRole:
		parentDatabaseRoleIdentifier, err := sdk.ParseDatabaseObjectIdentifier(granteeIdentifier)
		if err != nil {
			return nil, err
		}
		return showGrantsToDatabaseRoleRequest(parentDatabaseRoleIdentifier), nil
	default:
		return nil, nil
	}
}

// invalidateDatabaseRoleGrantParentCache drops the cached SHOW GRANTS TO result of the grant's parent, so that the next Read sees the change.
func invalidateDatabaseRoleGrantParentCache(providerCtx *provider.Context, id string) {
	parts := helpers.ParseResourceIdentifier(id)
	if len(parts) != 3 {
		return
	}
	objectType, err := sdk.ToObjectType(parts[1])
	if err != nil {
		return
	}
	req, err := databaseRoleGrantParentShowGrantsRequest(objectType, parts[2])
	if err != nil {
		log.Printf("[WARN] failed to build SHOW GRANTS TO request for cache invalidation (%s): %s", id, err)
		return
	}
	invalidateGrantsShowCache(providerCtx, req)
}

// withGrantOptionNotSupportedForShares rejects with_grant_option = true with share_name at plan time.
// Snowflake validates the other grantees, but GRANT DATABASE ROLE ... TO SHARE has no WITH GRANT OPTION clause,
// so there is no statement that could carry it.
func withGrantOptionNotSupportedForShares(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if !d.Get("with_grant_option").(bool) {
		return nil
	}
	// A share that is unknown at plan time is still set, so it is rejected as well.
	if v, ok := d.GetOk("share_name"); (ok && v.(string) != "") || !d.NewValueKnown("share_name") {
		return fmt.Errorf("with_grant_option can't be set to true with share_name, because GRANT DATABASE ROLE ... TO SHARE has no WITH GRANT OPTION clause")
	}
	return nil
}
