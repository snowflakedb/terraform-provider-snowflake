package resourceshowoutputassert

func (n *NotificationIntegrationEmailDescribeOutputAssert) HasAllowedRecipients(expected ...string) *NotificationIntegrationEmailDescribeOutputAssert {
	n.SetContainsExactlyStringValues("allowed_recipients", expected...)
	return n
}

func (n *NotificationIntegrationEmailDescribeOutputAssert) HasDefaultRecipients(expected ...string) *NotificationIntegrationEmailDescribeOutputAssert {
	n.SetContainsExactlyStringValues("default_recipients", expected...)
	return n
}
