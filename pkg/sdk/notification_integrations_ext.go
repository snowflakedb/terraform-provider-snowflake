package sdk

// NotificationIntegrationAllowedRecipient is the item of ALTER ... SET ALLOWED_RECIPIENTS until ALTER is generated from the definition.
type NotificationIntegrationAllowedRecipient struct {
	Email string `ddl:"keyword,single_quotes"`
}

func (r *CreateEmailNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateWebhookNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateInboundAzureStorageQueueNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateInboundGcpPubsubNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateInboundMultiQueueNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateOutboundAwsSnsNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateOutboundAzureEventGridNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}

func (r *CreateOutboundGcpPubsubNotificationIntegrationRequest) GetName() AccountObjectIdentifier {
	return r.name
}
