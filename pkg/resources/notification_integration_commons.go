package resources

import "strings"

// notificationIntegrationProviderFromType is the derived notification_provider of the queue notification integrations: SHOW
// reports it in the type, such as QUEUE - AWS_SNS, while DESCRIBE of some variants does not return it at all.
func notificationIntegrationProviderFromType(integrationType string) string {
	return strings.TrimPrefix(integrationType, "QUEUE - ")
}
