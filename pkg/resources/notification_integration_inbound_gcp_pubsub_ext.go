package resources

import (
	"context"
	"errors"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

var (
	notificationIntegrationInboundGcpPubsubRecreateWhenProviderChanged  = RecreateWhenResourceStringFieldChangedExternally("notification_provider", string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))
	notificationIntegrationInboundGcpPubsubRecreateWhenDirectionChanged = RecreateWhenResourceTypeChangedExternally("direction", sdk.NotificationIntegrationDirectionInbound, sdk.ToNotificationIntegrationDirection)
)

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// direction and notification_provider are fixed at creation, so they are only read, to detect a replacement made outside of Terraform.
// SHOW has the provider in its type (QUEUE - GCP_PUBSUB), while DESCRIBE of another variant may not have it at all.
func notificationIntegrationInboundGcpPubsubAfterSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("direction", string(obj.Direction)),
		d.Set("notification_provider", strings.TrimPrefix(obj.Type, "QUEUE - ")),
	)
}

// =============================================================================
// SDK incision points
// =============================================================================
