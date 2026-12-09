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

var (
	toNotificationIntegrationEmailAllowedRecipients = stringListItem
	toNotificationIntegrationEmailDefaultRecipients = stringListItem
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

func notificationIntegrationEmailSetFieldsNotSetByReadExt(d *schema.ResourceData, id sdk.AccountObjectIdentifier, details *sdk.NotificationIntegrationEmailDetails, importPermissiveMode bool) error {
	return errors.Join(
		d.Set("name", id.Name()),
		importStringAttribute(d, "default_subject", importPermissiveMode, details.DefaultSubject),
	)
}

// =============================================================================
// SDK incision points
// =============================================================================

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
func notificationIntegrationEmailShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationEmailDetails, error) {
	client := meta.(*provider.Context).Client
	integration, err := client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "EMAIL" {
		return nil, fmt.Errorf("invalid notification integration type, expected EMAIL, got %s", integration.Type)
	}
	return meta.(*provider.Context).Client.NotificationIntegrations.DescribeEmailDetails(ctx, id)
}

// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform.
func notificationIntegrationEmailSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("enabled", obj.Enabled),
		d.Set("comment", obj.Comment),
		d.Set("type", obj.Type),
	)
}
