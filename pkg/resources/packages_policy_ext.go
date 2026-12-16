package resources

import (
	"context"
	"errors"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// packagesPolicyDescribeOutputComputedIfSpecsChanged refreshes describe_output when a package spec list changes.
// The generated computed-if skips sets (SNOW-1648997), and a set nested in describe_output keeps its planned value otherwise.
// Other resources do not hit this, because their tests change a scalar together with a set.
var packagesPolicyDescribeOutputComputedIfSpecsChanged = ComputedIfAnyAttributeChanged(packagesPolicySchema, DescribeOutputAttributeName, "allowlist", "blocklist", "additional_creation_blocklist")

// DESCRIBE returns an empty list for a blocklist that is not set, so both blocklists are always written from DESCRIBE.
// An allowlist that is not set is reported as ['*']. It is not written while the state allowlist is empty, so an omitted allowlist stays empty.
func packagesPolicyHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.PackagesPolicyDetails, _ bool) diag.Diagnostics {
	errs := errors.Join(
		d.Set("blocklist", details.Blocklist),
		d.Set("additional_creation_blocklist", details.AdditionalCreationBlocklist),
	)
	if d.Get("allowlist").(*schema.Set).Len() > 0 || !slices.Equal(details.Allowlist, packagesPolicyDefaultAllowlist) {
		errs = errors.Join(errs, d.Set("allowlist", details.Allowlist))
	}
	return diag.FromErr(errs)
}

// packagesPolicyDefaultAllowlist is what DESCRIBE returns for an allowlist that is not set.
var packagesPolicyDefaultAllowlist = []string{"*"}

// Import does not SHOW. This returns the DESCRIBE details that the package spec lists are imported from.
func packagesPolicyShowByIdInSdkExt(ctx context.Context, meta any, id sdk.SchemaObjectIdentifier) (*sdk.PackagesPolicyDetails, error) {
	return meta.(*provider.Context).Client.PackagesPolicies.Describe(ctx, id)
}

func packagesPolicySetFieldsNotSetByReadExt(d *schema.ResourceData, id sdk.SchemaObjectIdentifier, details *sdk.PackagesPolicyDetails, importPermissiveMode bool) error {
	return errors.Join(
		d.Set("name", id.Name()),
		d.Set("database", id.DatabaseName()),
		d.Set("schema", id.SchemaName()),
		importSetAttribute(d, "allowlist", importPermissiveMode, details.Allowlist),
	)
}
