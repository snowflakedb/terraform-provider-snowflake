package resources

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var grantAccountRoleSchema = map[string]*schema.Schema{
	"role_name": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      relatedResourceDescription("The fully qualified name of the role which will be granted to the user or parent role.", resources.AccountRole),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
	},
	"user_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      relatedResourceDescription("The fully qualified name of the user on which specified role will be granted.", resources.User),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		ExactlyOneOf: []string{
			"user_name",
			"parent_role_name",
		},
	},
	"parent_role_name": {
		Type:             schema.TypeString,
		Optional:         true,
		Description:      relatedResourceDescription("The fully qualified name of the parent role which will create a parent-child relationship between the roles.", resources.AccountRole),
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		ExactlyOneOf: []string{
			"user_name",
			"parent_role_name",
		},
	},
	"with_grant_option": roleGrantWithGrantOptionSchema,
}

func GrantAccountRole() *schema.Resource {
	return &schema.Resource{
		CreateContext: TrackingCreateWrapper(resources.GrantAccountRole, CreateGrantAccountRole),
		ReadContext:   TrackingReadWrapper(resources.GrantAccountRole, ReadGrantAccountRole),
		UpdateContext: TrackingUpdateWrapper(resources.GrantAccountRole, UpdateGrantAccountRole),
		DeleteContext: TrackingDeleteWrapper(resources.GrantAccountRole, DeleteGrantAccountRole),
		Schema:        grantAccountRoleSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.GrantAccountRole, func(ctx context.Context, d *schema.ResourceData, m any) ([]*schema.ResourceData, error) {
				parts := strings.Split(d.Id(), helpers.IDDelimiter)
				if len(parts) != 3 {
					return nil, fmt.Errorf("invalid ID specified: %v, expected <role_name>|<grantee_object_type>|<grantee_identifier>", d.Id())
				}
				if err := d.Set("role_name", strings.Trim(parts[0], "\"")); err != nil {
					return nil, err
				}
				switch parts[1] {
				case "ROLE":
					if err := d.Set("parent_role_name", strings.Trim(parts[2], "\"")); err != nil {
						return nil, err
					}
				case "USER":
					if err := d.Set("user_name", strings.Trim(parts[2], "\"")); err != nil {
						return nil, err
					}
				default:
					return nil, fmt.Errorf("invalid object type specified: %v, expected ROLE or USER", parts[1])
				}

				return []*schema.ResourceData{d}, nil
			}),
		},
		Timeouts: defaultTimeouts,
	}
}

// CreateGrantAccountRole implements schema.CreateFunc.
func CreateGrantAccountRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client
	roleName := d.Get("role_name").(string)
	roleIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(roleName)

	safePublicRole := roleIdentifier.Name() == snowflakeroles.Public.Name()

	// format of snowflakeResourceID is <role_identifier>|<object type>|<target_identifier>
	var snowflakeResourceID string
	if parentRoleName, ok := d.GetOk("parent_role_name"); ok && parentRoleName.(string) != "" {
		parentRoleIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(parentRoleName.(string))
		snowflakeResourceID = helpers.EncodeResourceIdentifier(roleIdentifier.FullyQualifiedName(), sdk.ObjectTypeRole.String(), parentRoleIdentifier.FullyQualifiedName())
		if !safePublicRole {
			req := sdk.NewGrantRoleRequest(roleIdentifier, *sdk.NewGrantRoleToRequest().WithRole(parentRoleIdentifier))
			if d.Get("with_grant_option").(bool) {
				req.WithWithGrantOption(true)
			}
			if err := client.Roles.Grant(ctx, req); err != nil {
				return diag.FromErr(err)
			}
			invalidateGrantsShowCacheFor(providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, showGrantsToRoleRequest(parentRoleIdentifier))
		}
	} else if userName, ok := d.GetOk("user_name"); ok && userName.(string) != "" {
		userIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(userName.(string))
		snowflakeResourceID = helpers.EncodeResourceIdentifier(roleIdentifier.FullyQualifiedName(), sdk.ObjectTypeUser.String(), userIdentifier.FullyQualifiedName())
		if !safePublicRole {
			req := sdk.NewGrantRoleRequest(roleIdentifier, *sdk.NewGrantRoleToRequest().WithUser(userIdentifier))
			if d.Get("with_grant_option").(bool) {
				req.WithWithGrantOption(true)
			}
			if err := client.Roles.Grant(ctx, req); err != nil {
				return diag.FromErr(err)
			}
		}
	} else {
		return diag.FromErr(fmt.Errorf("invalid role grant specified: both parent_role_name and user_name are empty"))
	}
	d.SetId(snowflakeResourceID)
	if safePublicRole {
		log.Printf("[DEBUG] skipping SHOW GRANTS for PUBLIC role grant (%s)", snowflakeResourceID)
		return nil
	}
	if providerCtx.Experiments.IsEnabled(experimentalfeatures.GrantAccountRoleShowCaching) {
		// The trailing Read only re-confirms the grant we just created; this resource has no
		// computed/server-default fields to populate, so the Read is redundant here. With caching
		// enabled we skip it to avoid an extra SHOW GRANTS during apply. We still invalidate so any
		// later Read for this role in the same plan observes the new grant.
		invalidateGrantsShowCacheFor(providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, sdk.NewShowGrantsRequest().
			WithOf(*sdk.NewShowGrantsOfRequest().WithRole(roleIdentifier)))
		log.Printf("[DEBUG] skipping trailing SHOW GRANTS read after create (%s) — experiment %s enabled", snowflakeResourceID, experimentalfeatures.GrantAccountRoleShowCaching)
		return nil
	}
	return ReadGrantAccountRole(ctx, d, meta)
}

func ReadGrantAccountRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	parts := strings.Split(d.Id(), helpers.IDDelimiter)
	if len(parts) != 3 {
		return diag.FromErr(fmt.Errorf("invalid ID specified: %v, expected <role_name>|<grantee_object_type>|<grantee_identifier>", d.Id()))
	}
	roleName := parts[0]
	roleIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(roleName)

	// PUBLIC is always implicitly granted; SHOW GRANTS won't list it as an explicit grant.
	if roleIdentifier.Name() == snowflakeroles.Public.Name() {
		log.Printf("[DEBUG] skipping SHOW GRANTS for PUBLIC role grant (%s)", d.Id())
		// Nothing is read from Snowflake, so keep the current value; on import this sets the default.
		if err := d.Set("with_grant_option", d.Get("with_grant_option").(bool)); err != nil {
			return diag.FromErr(err)
		}
		return nil
	}

	objectType, err := sdk.ToObjectType(parts[1])
	if err != nil {
		return diag.FromErr(err)
	}
	targetIdentifier := parts[2]

	showOpts := sdk.NewShowGrantsRequest().
		WithOf(*sdk.NewShowGrantsOfRequest().WithRole(roleIdentifier))
	grants, err := showGrantsCachedFor(ctx, providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, showOpts)
	if err != nil {
		log.Printf("[DEBUG] role (%s) not found", roleIdentifier.FullyQualifiedName())
		d.SetId("")
		return nil
	}

	var found bool
	for _, grant := range grants {
		if grant.GrantedTo == objectType {
			if grant.GranteeName.FullyQualifiedName() == targetIdentifier {
				found = true
				break
			}
		}
	}
	if !found {
		log.Printf("[DEBUG] role grant (%s) not found", d.Id())
		d.SetId("")
		return nil
	}

	withGrantOption := false
	if objectType == sdk.ObjectTypeRole {
		parentRoleIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(targetIdentifier)
		parentGrants, err := showGrantsCachedFor(ctx, providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, showGrantsToRoleRequest(parentRoleIdentifier))
		if err != nil {
			return diag.FromErr(err)
		}
		_, withGrantOption = findRoleGrantOption(parentGrants, sdk.ObjectTypeRole, roleIdentifier)
	}
	if err := d.Set("with_grant_option", withGrantOption); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func UpdateGrantAccountRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client
	parts := strings.Split(d.Id(), helpers.IDDelimiter)
	if len(parts) != 3 {
		return diag.FromErr(fmt.Errorf("invalid ID specified: %v, expected <role_name>|<grantee_object_type>|<grantee_identifier>", d.Id()))
	}
	roleIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(parts[0])

	// Like Create and Delete, send nothing for PUBLIC: it is always implicitly granted.
	safePublicRole := roleIdentifier.Name() == snowflakeroles.Public.Name()

	if d.HasChange("with_grant_option") && !safePublicRole {
		// Snowflake validates the grantee: it supports the grant option for role grantees only and rejects it for users.
		granteeIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(parts[2])
		grantTo, revokeFrom := sdk.NewGrantRoleToRequest(), sdk.NewRevokeRoleFromRequest()
		switch parts[1] {
		case sdk.ObjectTypeRole.String():
			grantTo.WithRole(granteeIdentifier)
			revokeFrom.WithRole(granteeIdentifier)
		case sdk.ObjectTypeUser.String():
			grantTo.WithUser(granteeIdentifier)
			revokeFrom.WithUser(granteeIdentifier)
		default:
			return diag.FromErr(fmt.Errorf("invalid grantee object type in ID: %s", parts[1]))
		}
		var err error
		if d.Get("with_grant_option").(bool) {
			err = client.Roles.Grant(ctx, sdk.NewGrantRoleRequest(roleIdentifier, *grantTo).WithWithGrantOption(true))
		} else {
			err = client.Roles.Revoke(ctx, sdk.NewRevokeRoleRequest(roleIdentifier, *revokeFrom).WithGrantOptionFor(true))
		}
		if err != nil {
			// Keep the previous value in state, so that the next plan shows the same change again.
			d.Partial(true)
			return diag.FromErr(err)
		}
		if parts[1] == sdk.ObjectTypeRole.String() {
			invalidateGrantsShowCacheFor(providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, showGrantsToRoleRequest(granteeIdentifier))
		}
	}

	return ReadGrantAccountRole(ctx, d, meta)
}

func DeleteGrantAccountRole(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	client := providerCtx.Client
	parts := strings.Split(d.Id(), helpers.IDDelimiter)
	if len(parts) != 3 {
		return diag.FromErr(fmt.Errorf("invalid ID specified: %v, expected <role_name>|<grantee_object_type>|<grantee_identifier>", d.Id()))
	}
	id := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(parts[0])
	objectType := parts[1]
	granteeName := parts[2]
	granteeIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(granteeName)

	// PUBLIC is always implicitly granted and cannot be explicitly revoked.
	if id.Name() == snowflakeroles.Public.Name() {
		log.Printf("[DEBUG] skipping REVOKE for PUBLIC role grant (%s)", d.Id())
		d.SetId("")
		return nil
	}

	revokeFunc := client.Roles.RevokeSafely
	var err error
	switch objectType {
	case "ROLE":
		err = revokeFunc(ctx, sdk.NewRevokeRoleRequest(id, *sdk.NewRevokeRoleFromRequest().WithRole(granteeIdentifier)))
	case "USER":
		err = revokeFunc(ctx, sdk.NewRevokeRoleRequest(id, *sdk.NewRevokeRoleFromRequest().WithUser(granteeIdentifier)))
	default:
		return diag.FromErr(fmt.Errorf("invalid object type specified: %v, expected ROLE or USER", objectType))
	}
	if err != nil {
		return diag.FromErr(err)
	}
	invalidateGrantsShowCacheFor(providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, sdk.NewShowGrantsRequest().
		WithOf(*sdk.NewShowGrantsOfRequest().WithRole(id)))
	if objectType == sdk.ObjectTypeRole.String() {
		invalidateGrantsShowCacheFor(providerCtx, experimentalfeatures.GrantAccountRoleShowCaching, showGrantsToRoleRequest(granteeIdentifier))
	}
	d.SetId("")
	return nil
}
