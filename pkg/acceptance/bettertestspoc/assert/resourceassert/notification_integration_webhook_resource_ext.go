package resourceassert

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"

func (n *NotificationIntegrationWebhookResourceAssert) HasWebhookHeaders(expected ...sdk.WebhookHeaderRequest) *NotificationIntegrationWebhookResourceAssert {
	n.CollectionLength("webhook_headers", len(expected))
	for _, header := range expected {
		n.SetContainsElemNested("webhook_headers", map[string]string{"header": header.Header, "value": header.Value})
	}
	return n
}
