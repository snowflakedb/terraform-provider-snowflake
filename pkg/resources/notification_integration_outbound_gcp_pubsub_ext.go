package resources

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

var (
	notificationIntegrationOutboundGcpPubsubRecreateWhenProviderChanged  = RecreateWhenResourceStringFieldChangedExternally("notification_provider", string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))
	notificationIntegrationOutboundGcpPubsubRecreateWhenDirectionChanged = RecreateWhenResourceTypeChangedExternally("direction", sdk.NotificationIntegrationDirectionOutbound, sdk.ToNotificationIntegrationDirection)
)

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// direction and notification_provider are fixed at creation, so they are only read, to detect a replacement made outside of Terraform.
// SHOW has the provider in its type (QUEUE - GCP_PUBSUB), while DESCRIBE of another variant may not have it at all.
func notificationIntegrationOutboundGcpPubsubSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("enabled", obj.Enabled),
		d.Set("comment", obj.Comment),
		d.Set("direction", string(obj.Direction)),
		d.Set("notification_provider", strings.TrimPrefix(obj.Type, "QUEUE - ")),
	)
}

// =============================================================================
// SDK incision points
// =============================================================================

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
// The inbound GCP Pub/Sub integration has the same provider, so the direction is checked too.
func notificationIntegrationOutboundGcpPubsubShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundGcpPubsubDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "QUEUE - GCP_PUBSUB" || integration.Direction != sdk.NotificationIntegrationDirectionOutbound {
		return nil, fmt.Errorf("invalid notification integration type, expected an outbound QUEUE - GCP_PUBSUB, got %s (%s)", integration.Type, integration.Direction)
	}
	return meta.(*provider.Context).Client.NotificationIntegrations.DescribeOutboundGcpPubsubDetails(ctx, id)
}
