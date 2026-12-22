package resources

import (
	"context"
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

// The direction is not part of the resource: Snowflake rejects it in CREATE of this variant, and the provider identifies the variant.
var notificationIntegrationInboundAzureStorageQueueRecreateWhenProviderChanged = RecreateWhenResourceStringFieldChangedExternally("notification_provider", string(sdk.NotificationIntegrationNotificationProviderAzureStorageQueue))

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// DESCRIBE does not return azure_tenant_id, so it is read from the consent URL. When the URL cannot be read, the value in the state stays as it was.
func notificationIntegrationInboundAzureStorageQueueAfterHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.NotificationIntegrationInboundAzureStorageQueueDetails, _ bool) diag.Diagnostics {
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
