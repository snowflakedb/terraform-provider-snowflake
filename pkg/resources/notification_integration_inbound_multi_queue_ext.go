package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// =============================================================================
// Constructor
// =============================================================================

// A queue has the fields of exactly one provider, and the tenant only with the Azure queue URI. Terraform cannot express it
// for the elements of a set, so the queues are checked here. They are checked only when they are known at plan time.
// The active queue has to be one of the queues, including the case. Changing the queues replaces the integration (it is destroyed first),
// so a mismatch that Snowflake rejects on create would leave no integration at all.
func notificationIntegrationInboundMultiQueueValidateQueues(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if !diff.NewValueKnown("queues") {
		return nil
	}
	queues, ok := diff.Get("queues").(*schema.Set)
	if !ok {
		return nil
	}
	var errs []error
	names := make([]string, 0, queues.Len())
	for _, raw := range queues.List() {
		queue := raw.(map[string]any)
		name := queue["name"].(string)
		names = append(names, name)
		providers := make([]string, 0, 3)
		for _, field := range []string{"aws_sns_topic_arn", "gcp_pubsub_subscription_name", "azure_storage_queue_primary_uri"} {
			if queue[field].(string) != "" {
				providers = append(providers, field)
			}
		}
		if len(providers) != 1 {
			errs = append(errs, fmt.Errorf("queue %q must set exactly one of aws_sns_topic_arn, gcp_pubsub_subscription_name, azure_storage_queue_primary_uri, got %d", name, len(providers)))
			continue
		}
		hasTenant := queue["azure_tenant_id"].(string) != ""
		isAzure := providers[0] == "azure_storage_queue_primary_uri"
		if isAzure && !hasTenant {
			errs = append(errs, fmt.Errorf("queue %q: azure_tenant_id is required with azure_storage_queue_primary_uri", name))
		}
		if !isAzure && hasTenant {
			errs = append(errs, fmt.Errorf("queue %q: azure_tenant_id can be set only with azure_storage_queue_primary_uri", name))
		}
	}
	if diff.NewValueKnown("active") {
		if active := diff.Get("active").(string); !slices.Contains(names, active) {
			slices.Sort(names)
			errs = append(errs, fmt.Errorf("active %q must be the name of one of the queues, including the case: %s", active, strings.Join(names, ", ")))
		}
	}
	return errors.Join(errs...)
}

// =============================================================================
// Request / mapping / Read-Update-Import helpers
// =============================================================================

// direction is fixed at creation, so it is only read. The queues are read from DESCRIBE, so an integration replaced outside of Terraform is recreated.
func notificationIntegrationInboundMultiQueueSetConfigFieldsExt(_ context.Context, d *schema.ResourceData, _ any, obj *sdk.NotificationIntegration) error {
	return errors.Join(
		d.Set("enabled", obj.Enabled),
		d.Set("comment", obj.Comment),
		d.Set("direction", string(obj.Direction)),
	)
}

// The queues are sorted by name, because the order of a set is not defined.
func notificationIntegrationInboundMultiQueueNewCreateRequestExt(d *schema.ResourceData, id sdk.AccountObjectIdentifier) (*sdk.CreateInboundMultiQueueNotificationIntegrationRequest, error) {
	rawQueues := d.Get("queues").(*schema.Set).List()
	queueMaps := make([]map[string]any, 0, len(rawQueues))
	for _, raw := range rawQueues {
		queueMaps = append(queueMaps, raw.(map[string]any))
	}
	slices.SortFunc(queueMaps, func(a, b map[string]any) int {
		return strings.Compare(a["name"].(string), b["name"].(string))
	})
	queues := make([]sdk.NotificationIntegrationInboundMultiQueueQueuesItemRequest, 0, len(queueMaps))
	for _, queue := range queueMaps {
		queueRequest := sdk.NewNotificationIntegrationInboundMultiQueueQueuesRequest(queue["name"].(string))
		switch {
		case queue["aws_sns_topic_arn"].(string) != "":
			queueRequest.WithAwsSnsQueuesParams(*sdk.NewAwsSnsQueuesParamsRequest(queue["aws_sns_topic_arn"].(string)))
		case queue["gcp_pubsub_subscription_name"].(string) != "":
			queueRequest.WithGcpPubsubQueuesParams(*sdk.NewGcpPubsubQueuesParamsRequest(queue["gcp_pubsub_subscription_name"].(string)))
		case queue["azure_storage_queue_primary_uri"].(string) != "":
			queueRequest.WithAzureStorageQueueQueuesParams(*sdk.NewAzureStorageQueueQueuesParamsRequest(queue["azure_storage_queue_primary_uri"].(string), queue["azure_tenant_id"].(string)))
		default:
			return nil, fmt.Errorf("queue %q has no provider fields", queue["name"])
		}
		queues = append(queues, *sdk.NewNotificationIntegrationInboundMultiQueueQueuesItemRequest(*queueRequest))
	}
	return sdk.NewCreateInboundMultiQueueNotificationIntegrationRequest(id, d.Get("enabled").(bool), queues, d.Get("active").(string)), nil
}

// DescribeOutputSetExt sets describe_output and the queues. The queue fields that Snowflake generates (the service account, the consent URL) are only in describe_output.
func notificationIntegrationInboundMultiQueueDescribeOutputSetExt(d *schema.ResourceData, details *sdk.NotificationIntegrationInboundMultiQueueDetails) error {
	queues := make([]any, 0, len(details.Queues))
	for _, queue := range details.Queues {
		queues = append(queues, map[string]any{
			"name":                            queue.Name,
			"aws_sns_topic_arn":               queue.AwsSnsTopicArn,
			"gcp_pubsub_subscription_name":    queue.GcpPubsubSubscriptionName,
			"azure_storage_queue_primary_uri": queue.AzureStorageQueuePrimaryUri,
			"azure_tenant_id":                 queue.AzureTenantId,
		})
	}
	return errors.Join(
		d.Set(DescribeOutputAttributeName, []map[string]any{schemas.NotificationIntegrationInboundMultiQueueDetailsToSchema(details)}),
		d.Set("queues", queues),
	)
}

// =============================================================================
// SDK incision points
// =============================================================================

// Describe plus the type guard, so that an integration of another type cannot be imported. Import does not call ShowByID.
func notificationIntegrationInboundMultiQueueShowByIdInSdkExt(ctx context.Context, meta any, id sdk.AccountObjectIdentifier) (*sdk.NotificationIntegrationInboundMultiQueueDetails, error) {
	integration, err := meta.(*provider.Context).Client.NotificationIntegrations.ShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if integration.Type != "MULTI_QUEUE" {
		return nil, fmt.Errorf("invalid notification integration type, expected MULTI_QUEUE, got %s", integration.Type)
	}
	return meta.(*provider.Context).Client.NotificationIntegrations.DescribeInboundMultiQueueDetails(ctx, id)
}

// Snowflake rejects every SET without ACTIVE, even one with only the comment, so the current value is sent with every SET.
// TODO(SNOW-4663124): send ACTIVE only when it changes once Snowflake accepts a SET without it.
func notificationIntegrationInboundMultiQueueAlterSetInSdkExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier, setUnset *notificationIntegrationInboundMultiQueueAlterRequests) error {
	if reflect.DeepEqual(*setUnset.set, *sdk.NewNotificationIntegrationInboundMultiQueueSetRequest()) {
		return nil
	}
	setUnset.set.WithActive(d.Get("active").(string))
	return meta.(*provider.Context).Client.NotificationIntegrations.AlterInboundMultiQueue(ctx, sdk.NewAlterInboundMultiQueueNotificationIntegrationRequest(id).WithSet(*setUnset.set))
}
