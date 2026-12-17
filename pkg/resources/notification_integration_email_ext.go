package resources

import (
	"context"
	"errors"
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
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

// The type guard, so that an integration of another variant cannot be imported.
func notificationIntegrationEmailShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegration, error) {
	client := meta.(*provider.Context).Client
	integration, err := client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "EMAIL" {
		return nil, fmt.Errorf("invalid notification integration type, expected EMAIL, got %s", integration.Type)
	}
	return integration, nil
}

// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform.
func notificationIntegrationEmailAfterSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("type", obj.Type),
	)
}
