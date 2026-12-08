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
	notificationIntegrationOutboundAwsSnsRecreateWhenProviderChanged  = RecreateWhenResourceStringFieldChangedExternally("notification_provider", string(sdk.NotificationIntegrationNotificationProviderAwsSns))
	notificationIntegrationOutboundAwsSnsRecreateWhenDirectionChanged = RecreateWhenResourceTypeChangedExternally("direction", sdk.NotificationIntegrationDirectionOutbound, sdk.ToNotificationIntegrationDirection)
)

// direction and notification_provider are fixed at creation, so they are only read, to detect a replacement made outside of Terraform.
// SHOW has the provider in its type (QUEUE - AWS_SNS), while DESCRIBE of another variant may not have it at all.
func notificationIntegrationOutboundAwsSnsSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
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

func notificationIntegrationOutboundAwsSnsCreateInSdkExt(ctx context.Context, meta any, _ sdk.AccountObjectIdentifier, req *sdk.CreateOutboundAwsSnsNotificationIntegrationRequest) diag.Diagnostics {
	if err := meta.(*provider.Context).Client.NotificationIntegrations.CreateOutboundAwsSns(ctx, req); err != nil {
		return diag.FromErr(fmt.Errorf("error creating outbound AWS SNS notification integration, err = %w", err))
	}
	return nil
}

func notificationIntegrationOutboundAwsSnsDescribeInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundAwsSnsDetails, error) {
	details, err := meta.(*provider.Context).Client.NotificationIntegrations.DescribeOutboundAwsSnsDetails(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not describe outbound AWS SNS notification integration (%s), err = %w", id.FullyQualifiedName(), err)
	}
	return details, nil
}

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
func notificationIntegrationOutboundAwsSnsShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationOutboundAwsSnsDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "QUEUE - AWS_SNS" || integration.Direction != sdk.NotificationIntegrationDirectionOutbound {
		return nil, fmt.Errorf("invalid notification integration type, expected an outbound QUEUE - AWS_SNS, got %s (%s)", integration.Type, integration.Direction)
	}
	return notificationIntegrationOutboundAwsSnsDescribeInSdkExt(ctx, meta, id)
}

func notificationIntegrationOutboundAwsSnsAlterSetInSdkExt(ctx context.Context, _ *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier, reqs *notificationIntegrationOutboundAwsSnsAlterRequests) error {
	if reflect.DeepEqual(*reqs.set, *sdk.NewNotificationIntegrationOutboundAwsSnsSetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.NotificationIntegrations.AlterOutboundAwsSns(ctx, sdk.NewAlterOutboundAwsSnsNotificationIntegrationRequest(id).WithSet(*reqs.set)); err != nil {
		return fmt.Errorf("error setting outbound AWS SNS notification integration properties: %w", err)
	}
	return nil
}

// direction and notification_provider are fixed in the CREATE statement, so only the comment is optional.
func notificationIntegrationOutboundAwsSnsApplyCreateOptionalsExt(d *schema.ResourceData, request *sdk.CreateOutboundAwsSnsNotificationIntegrationRequest) error {
	return stringAttributeCreateBuilder(d, "comment", request.WithComment)
}
