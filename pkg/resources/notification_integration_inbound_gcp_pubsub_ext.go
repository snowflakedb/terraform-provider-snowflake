package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"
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
	notificationIntegrationInboundGcpPubsubRecreateWhenProviderChanged  = RecreateWhenResourceStringFieldChangedExternally("notification_provider", string(sdk.NotificationIntegrationNotificationProviderGcpPubsub))
	notificationIntegrationInboundGcpPubsubRecreateWhenDirectionChanged = RecreateWhenResourceTypeChangedExternally("direction", sdk.NotificationIntegrationDirectionInbound, sdk.ToNotificationIntegrationDirection)
)

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// direction and notification_provider are fixed at creation, so they are only read, to detect a replacement made outside of Terraform.
// SHOW has the provider in its type (QUEUE - GCP_PUBSUB), while DESCRIBE of another variant may not have it at all.
func notificationIntegrationInboundGcpPubsubSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("enabled", obj.Enabled),
		d.Set("comment", obj.Comment),
		d.Set("direction", string(obj.Direction)),
		d.Set("notification_provider", strings.TrimPrefix(obj.Type, "QUEUE - ")),
	)
}

// TODO [next PRs]: generate ApplyCreateOptionals, CreateInSdk and DescribeInSdk. The generator skips neither the fixed attributes in the create mapping
// nor uses the SDK method names of the variant (CreateInboundGcpPubsub, DescribeInboundGcpPubsubDetails), so the three hooks stay here.
// direction and notification_provider are fixed, so only the comment is optional.
func notificationIntegrationInboundGcpPubsubApplyCreateOptionalsExt(d *schema.ResourceData, request *sdk.CreateInboundGcpPubsubNotificationIntegrationRequest) error {
	return stringAttributeCreateBuilder(d, "comment", request.WithComment)
}

// =============================================================================
// SDK incision points
// =============================================================================

func notificationIntegrationInboundGcpPubsubCreateInSdkExt(ctx context.Context, meta any, _ sdk.AccountObjectIdentifier, req *sdk.CreateInboundGcpPubsubNotificationIntegrationRequest) diag.Diagnostics {
	if err := meta.(*provider.Context).Client.NotificationIntegrations.CreateInboundGcpPubsub(ctx, req); err != nil {
		return diag.FromErr(fmt.Errorf("error creating inbound GCP Pub/Sub notification integration, err = %w", err))
	}
	return nil
}

func notificationIntegrationInboundGcpPubsubDescribeInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationInboundGcpPubsubDetails, error) {
	details, err := meta.(*provider.Context).Client.NotificationIntegrations.DescribeInboundGcpPubsubDetails(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not describe inbound GCP Pub/Sub notification integration (%s), err = %w", id.FullyQualifiedName(), err)
	}
	return details, nil
}

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
// The outbound GCP Pub/Sub integration has the same provider, so the direction is checked too.
func notificationIntegrationInboundGcpPubsubShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationInboundGcpPubsubDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "QUEUE - GCP_PUBSUB" || integration.Direction != sdk.NotificationIntegrationDirectionInbound {
		return nil, fmt.Errorf("invalid notification integration type, expected an inbound QUEUE - GCP_PUBSUB, got %s (%s)", integration.Type, integration.Direction)
	}
	return notificationIntegrationInboundGcpPubsubDescribeInSdkExt(ctx, meta, id)
}

func notificationIntegrationInboundGcpPubsubAlterSetInSdkExt(ctx context.Context, _ *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier, reqs *notificationIntegrationInboundGcpPubsubAlterRequests) error {
	if reflect.DeepEqual(*reqs.set, *sdk.NewNotificationIntegrationInboundGcpPubsubSetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.NotificationIntegrations.AlterInboundGcpPubsub(ctx, sdk.NewAlterInboundGcpPubsubNotificationIntegrationRequest(id).WithSet(*reqs.set)); err != nil {
		return fmt.Errorf("error setting inbound GCP Pub/Sub notification integration properties: %w", err)
	}
	return nil
}
