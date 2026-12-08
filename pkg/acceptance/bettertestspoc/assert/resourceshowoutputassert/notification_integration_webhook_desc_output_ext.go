package resourceshowoutputassert

// DESCRIBE returns an empty secret when none is set, and the mapper writes it as an empty string.
func (n *NotificationIntegrationWebhookDescribeOutputAssert) HasWebhookSecretEmpty() *NotificationIntegrationWebhookDescribeOutputAssert {
	n.StringValueSet("webhook_secret", "")
	return n
}
