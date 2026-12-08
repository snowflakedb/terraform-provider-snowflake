package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func toNotificationIntegrationWebhookWebhookHeaders(value any) (sdk.WebhookHeaderRequest, error) {
	header, ok := value.(map[string]any)
	if !ok {
		return sdk.WebhookHeaderRequest{}, fmt.Errorf("webhook_headers entry: expected map, got %T", value)
	}
	return sdk.WebhookHeaderRequest{Header: header["header"].(string), Value: header["value"].(string)}, nil
}

// Snowflake returns an empty value for the properties that are not set, so they are always written from DESCRIBE.
func notificationIntegrationWebhookHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.NotificationIntegrationWebhookDetails, _ bool) diag.Diagnostics {
	webhookSecret := ""
	if details.WebhookSecret != nil {
		webhookSecret = details.WebhookSecret.FullyQualifiedName()
	}
	webhookHeaders := collections.Map(details.WebhookHeaders, func(header sdk.NotificationIntegrationWebhookHeaderDetails) map[string]any {
		return map[string]any{"header": header.Header, "value": header.Value}
	})
	return diag.FromErr(errors.Join(
		d.Set("webhook_secret", webhookSecret),
		d.Set("webhook_body_template", details.WebhookBodyTemplate),
		d.Set("webhook_headers", webhookHeaders),
	))
}

// =============================================================================
// SDK incision points
// =============================================================================

func notificationIntegrationWebhookCreateInSdkExt(ctx context.Context, meta any, _ sdk.AccountObjectIdentifier, req *sdk.CreateWebhookNotificationIntegrationRequest) diag.Diagnostics {
	if err := meta.(*provider.Context).Client.NotificationIntegrations.CreateWebhook(ctx, req); err != nil {
		return diag.FromErr(fmt.Errorf("error creating webhook notification integration, err = %w", err))
	}
	return nil
}

func notificationIntegrationWebhookDescribeInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationWebhookDetails, error) {
	details, err := meta.(*provider.Context).Client.NotificationIntegrations.DescribeWebhookDetails(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not describe webhook notification integration (%s), err = %w", id.FullyQualifiedName(), err)
	}
	return details, nil
}

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
func notificationIntegrationWebhookShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationWebhookDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "WEBHOOK" {
		return nil, fmt.Errorf("invalid notification integration type, expected WEBHOOK, got %s", integration.Type)
	}
	return notificationIntegrationWebhookDescribeInSdkExt(ctx, meta, id)
}

func notificationIntegrationWebhookAlterSetInSdkExt(ctx context.Context, _ *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier, reqs *notificationIntegrationWebhookAlterRequests) error {
	if reflect.DeepEqual(*reqs.set, *sdk.NewNotificationIntegrationWebhookSetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.NotificationIntegrations.AlterWebhook(ctx, sdk.NewAlterWebhookNotificationIntegrationRequest(id).WithSet(*reqs.set)); err != nil {
		return fmt.Errorf("error setting webhook notification integration properties: %w", err)
	}
	return nil
}

func notificationIntegrationWebhookAlterUnsetInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier, reqs *notificationIntegrationWebhookAlterRequests) error {
	if reflect.DeepEqual(*reqs.unset, *sdk.NewNotificationIntegrationWebhookUnsetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.NotificationIntegrations.AlterWebhook(ctx, sdk.NewAlterWebhookNotificationIntegrationRequest(id).WithUnset(*reqs.unset)); err != nil {
		return fmt.Errorf("error unsetting webhook notification integration properties: %w", err)
	}
	return nil
}
