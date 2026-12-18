package resources

import (
	"context"
	"errors"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Snowflake returns an empty list for a recipient property that is not set, so both sets are always written from DESCRIBE.
// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform. SHOW has it in the type column.
var notificationIntegrationEmailRecreateWhenTypeChanged = RecreateWhenResourceStringFieldChangedExternally("type", "EMAIL")

func notificationIntegrationEmailHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.NotificationIntegrationEmailDetails, _ bool) diag.Diagnostics {
	return diag.FromErr(errors.Join(
		d.Set("allowed_recipients", details.AllowedRecipients),
		d.Set("default_recipients", details.DefaultRecipients),
	))
}

// =============================================================================
// SDK incision points
// =============================================================================

// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform.
func notificationIntegrationEmailAfterSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("type", obj.Type),
	)
}
