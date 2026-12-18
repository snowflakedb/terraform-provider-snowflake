package resources

import (
	"context"
	"errors"
	"log"
	"strings"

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

// notification_provider is fixed at creation, so it is only read, to detect a replacement made outside of Terraform.
// SHOW has the provider in its type (QUEUE - AZURE_STORAGE_QUEUE), while DESCRIBE of another variant may not have it at all.
func notificationIntegrationInboundAzureStorageQueueAfterSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("notification_provider", strings.TrimPrefix(obj.Type, "QUEUE - ")),
	)
}

// DESCRIBE does not return azure_tenant_id, so it is read from the consent URL. When the URL cannot be read, the value in the state stays as it was.
func notificationIntegrationInboundAzureStorageQueueHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.NotificationIntegrationInboundAzureStorageQueueDetails, _ bool) diag.Diagnostics {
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
