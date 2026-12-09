package resources

import (
	"context"
	"errors"
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform. SHOW has it in the type column.
var notificationIntegrationWebhookRecreateWhenTypeChanged = RecreateWhenResourceStringFieldChangedExternally("type", "WEBHOOK")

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

// Describe plus the type guard, so that an integration of another variant cannot be imported. Import does not call ShowByID.
func notificationIntegrationWebhookShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationWebhookDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "WEBHOOK" {
		return nil, fmt.Errorf("invalid notification integration type, expected WEBHOOK, got %s", integration.Type)
	}
	return meta.(*provider.Context).Client.NotificationIntegrations.DescribeWebhookDetails(ctx, id)
}

// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform.
func notificationIntegrationWebhookSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("enabled", obj.Enabled),
		d.Set("comment", obj.Comment),
		d.Set("type", obj.Type),
	)
}
