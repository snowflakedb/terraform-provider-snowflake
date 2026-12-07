package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"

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

func notificationIntegrationEmailCreateInSdkExt(ctx context.Context, meta any, _ sdk.AccountObjectIdentifier, req *sdk.CreateEmailNotificationIntegrationRequest) diag.Diagnostics {
	if err := meta.(*provider.Context).Client.NotificationIntegrations.CreateEmail(ctx, req); err != nil {
		return diag.FromErr(fmt.Errorf("error creating email notification integration, err = %w", err))
	}
	return nil
}

func notificationIntegrationEmailDescribeInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationEmailDetails, error) {
	details, err := meta.(*provider.Context).Client.NotificationIntegrations.DescribeEmailDetails(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("could not describe email notification integration (%s), err = %w", id.FullyQualifiedName(), err)
	}
	return details, nil
}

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
	return notificationIntegrationEmailDescribeInSdkExt(ctx, meta, id)
}

func notificationIntegrationEmailAlterSetInSdkExt(ctx context.Context, _ *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier, reqs *notificationIntegrationEmailAlterRequests) error {
	if reflect.DeepEqual(*reqs.set, *sdk.NewNotificationIntegrationEmailSetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(id).WithSet(*reqs.set)); err != nil {
		return fmt.Errorf("error setting email notification integration properties: %w", err)
	}
	return nil
}

func notificationIntegrationEmailAlterUnsetInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier, reqs *notificationIntegrationEmailAlterRequests) error {
	if reflect.DeepEqual(*reqs.unset, *sdk.NewNotificationIntegrationEmailUnsetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.NotificationIntegrations.AlterEmail(ctx, sdk.NewAlterEmailNotificationIntegrationRequest(id).WithUnset(*reqs.unset)); err != nil {
		return fmt.Errorf("error unsetting email notification integration properties: %w", err)
	}
	return nil
}
