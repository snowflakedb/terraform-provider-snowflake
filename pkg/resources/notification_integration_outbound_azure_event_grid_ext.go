package resources

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

var (
	notificationIntegrationOutboundAzureEventGridRecreateWhenProviderChanged  = RecreateWhenResourceStringFieldChangedExternally("notification_provider", string(sdk.NotificationIntegrationNotificationProviderAzureEventGrid))
	notificationIntegrationOutboundAzureEventGridRecreateWhenDirectionChanged = RecreateWhenResourceTypeChangedExternally("direction", sdk.NotificationIntegrationDirectionOutbound, sdk.ToNotificationIntegrationDirection)
)

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// direction and notification_provider are fixed at creation, so they are only read, to detect a replacement made outside of Terraform.
// SHOW has the provider in its type (QUEUE - AZURE_EVENT_GRID), while DESCRIBE of another variant may not have it at all.
func notificationIntegrationOutboundAzureEventGridSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("enabled", obj.Enabled),
		d.Set("comment", obj.Comment),
		d.Set("direction", string(obj.Direction)),
		d.Set("notification_provider", strings.TrimPrefix(obj.Type, "QUEUE - ")),
	)
}

// DESCRIBE does not return azure_tenant_id, so it is read from the consent URL. When the URL cannot be read, the value in the state stays as it was.
func notificationIntegrationOutboundAzureEventGridHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.NotificationIntegrationOutboundAzureEventGridDetails, _ bool) diag.Diagnostics {
	tenantId, err := sdk.ParseNotificationIntegrationAzureTenantIdFromConsentUrl(details.AzureConsentUrl)
	if err != nil {
		log.Printf("[WARN] %v", err)
		return nil
	}
	return diag.FromErr(d.Set("azure_tenant_id", tenantId))
}

// =============================================================================
// SDK incision points
// =============================================================================

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
func notificationIntegrationOutboundAzureEventGridShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundAzureEventGridDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "QUEUE - AZURE_EVENT_GRID" || integration.Direction != sdk.NotificationIntegrationDirectionOutbound {
		return nil, fmt.Errorf("invalid notification integration type, expected an outbound QUEUE - AZURE_EVENT_GRID, got %s (%s)", integration.Type, integration.Direction)
	}
	return meta.(*provider.Context).Client.NotificationIntegrations.DescribeOutboundAzureEventGridDetails(ctx, id)
}
