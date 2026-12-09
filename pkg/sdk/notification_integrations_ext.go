package sdk

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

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

// additionalValidations for NotificationIntegrationInboundMultiQueueSet. Snowflake rejects a SET without ACTIVE.
func (s *NotificationIntegrationInboundMultiQueueSet) additionalValidations() error {
	if s.Active == nil {
		return errNotSet("NotificationIntegrationInboundMultiQueueSet", "Active")
	}
	return nil
}

func (d *NotificationIntegrationDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationEmailDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationWebhookDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationInboundAzureStorageQueueDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationInboundGcpPubsubDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationInboundMultiQueueDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationOutboundAwsSnsDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationOutboundAzureEventGridDetails) ID() AccountObjectIdentifier {
	return d.Id
}

func (d *NotificationIntegrationOutboundGcpPubsubDetails) ID() AccountObjectIdentifier {
	return d.Id
}

// NotificationIntegrationWebhookHeaderDetails is one entry of the WEBHOOK_HEADERS map of DESCRIBE.
type NotificationIntegrationWebhookHeaderDetails struct {
	Header string
	Value  string
}

// NotificationIntegrationWebhookWebhookHeaderDetails is the element type of the details of the webhook variant.
type NotificationIntegrationWebhookWebhookHeaderDetails = NotificationIntegrationWebhookHeaderDetails

// NotificationIntegrationQueueDetails is one queue of the QUEUES list of DESCRIBE. The fields that a provider does not have are empty.
type NotificationIntegrationQueueDetails struct {
	Name                        string
	NotificationProvider        NotificationIntegrationNotificationProvider
	AwsSnsTopicArn              string
	GcpPubsubSubscriptionName   string
	GcpPubsubServiceAccount     string
	AzureStorageQueuePrimaryUri string
	AzureTenantId               string
	UsePrivatelinkEndpoint      bool
	AzureConsentUrl             string
	AzureMultiTenantAppName     string
}

// NotificationIntegrationInboundMultiQueueQueueDetails is the element type of the details of the multi-queue variant.
type NotificationIntegrationInboundMultiQueueQueueDetails = NotificationIntegrationQueueDetails

// validateNotificationIntegrationDescribed has nothing to check: the details of one variant have only the fields the variant has.
func validateNotificationIntegrationDescribed(NotificationIntegrationDetails) error {
	return nil
}

func ParseNotificationIntegrationEnabledDescribed(value string) (bool, error) {
	return strconv.ParseBool(value)
}

func ParseNotificationIntegrationDirectionDescribed(value string) (NotificationIntegrationDirection, error) {
	return ToNotificationIntegrationDirection(value)
}

func ParseNotificationIntegrationNotificationProviderDescribed(value string) (NotificationIntegrationNotificationProvider, error) {
	return ToNotificationIntegrationNotificationProvider(value)
}

// ParseNotificationIntegrationWebhookSecretDescribed parses the fully qualified name of the secret. An empty value means no secret.
func ParseNotificationIntegrationWebhookSecretDescribed(value string) (*SchemaObjectIdentifier, error) {
	if value == "" {
		return nil, nil //nolint:nilnil // no secret is set
	}
	id, err := ParseSchemaObjectIdentifier(value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func ParseNotificationIntegrationAllowedRecipientsDescribed(value string) ([]string, error) {
	return parseNotificationIntegrationRecipients(value), nil
}

func ParseNotificationIntegrationDefaultRecipientsDescribed(value string) ([]string, error) {
	return parseNotificationIntegrationRecipients(value), nil
}

func ParseNotificationIntegrationWebhookHeadersDescribed(value string) ([]NotificationIntegrationWebhookHeaderDetails, error) {
	entries := parseNotificationIntegrationEntries(value, "{", "}", ", ")
	headers := make([]NotificationIntegrationWebhookHeaderDetails, 0, len(entries))
	for _, entry := range entries {
		header, headerValue, _ := strings.Cut(entry, "=")
		headers = append(headers, NotificationIntegrationWebhookHeaderDetails{Header: header, Value: headerValue})
	}
	return headers, nil
}

func ParseNotificationIntegrationUsePrivatelinkEndpointDescribed(value string) (bool, error) {
	return strconv.ParseBool(value)
}

// DESCRIBE does not return the Azure tenant, but the consent URL has it as the first segment of its path: https://login.microsoftonline.com/<tenant>/oauth2/authorize?...
func ParseNotificationIntegrationAzureTenantIdFromConsentUrl(consentUrl string) (string, error) {
	parsed, err := url.Parse(consentUrl)
	if err != nil {
		return "", fmt.Errorf("invalid azure consent url: %w", err)
	}
	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(segments) != 3 || segments[0] == "" || segments[1] != "oauth2" || segments[2] != "authorize" {
		return "", fmt.Errorf("unexpected format of the azure consent url, cannot read the tenant: %s", consentUrl)
	}
	return segments[0], nil
}

func ParseNotificationIntegrationQueuesDescribed(value string) ([]NotificationIntegrationQueueDetails, error) {
	entries := parseNotificationIntegrationEntries(value, "[", "]", "}, {")
	queues := make([]NotificationIntegrationQueueDetails, 0, len(entries))
	var errs []error
	for _, entry := range entries {
		queue := NotificationIntegrationQueueDetails{}
		for field := range strings.SplitSeq(strings.TrimSuffix(strings.TrimPrefix(entry, "{"), "}"), ", ") {
			key, fieldValue, _ := strings.Cut(field, "=")
			switch key {
			case "NAME":
				queue.Name = fieldValue
			case "NOTIFICATION_PROVIDER":
				if provider, err := ToNotificationIntegrationNotificationProvider(fieldValue); err != nil {
					errs = append(errs, err)
				} else {
					queue.NotificationProvider = provider
				}
			case "AWS_SNS_TOPIC_ARN":
				queue.AwsSnsTopicArn = fieldValue
			case "GCP_PUBSUB_SUBSCRIPTION_NAME":
				queue.GcpPubsubSubscriptionName = fieldValue
			case "GCP_PUBSUB_SERVICE_ACCOUNT":
				queue.GcpPubsubServiceAccount = fieldValue
			case "AZURE_STORAGE_QUEUE_PRIMARY_URI":
				queue.AzureStorageQueuePrimaryUri = fieldValue
			case "AZURE_TENANT_ID":
				queue.AzureTenantId = fieldValue
			case "USE_PRIVATELINK_ENDPOINT":
				if usePrivatelinkEndpoint, err := strconv.ParseBool(fieldValue); err != nil {
					errs = append(errs, err)
				} else {
					queue.UsePrivatelinkEndpoint = usePrivatelinkEndpoint
				}
			case "AZURE_CONSENT_URL":
				queue.AzureConsentUrl = fieldValue
			case "AZURE_MULTI_TENANT_APP_NAME":
				queue.AzureMultiTenantAppName = fieldValue
			}
		}
		queues = append(queues, queue)
	}
	return queues, errors.Join(errs...)
}

// parseNotificationIntegrationRecipients splits the comma-separated email addresses of a DESCRIBE property.
func parseNotificationIntegrationRecipients(value string) []string {
	var recipients []string
	for recipient := range strings.SplitSeq(value, ",") {
		if recipient = strings.TrimSpace(recipient); recipient != "" {
			recipients = append(recipients, recipient)
		}
	}
	return recipients
}

// parseNotificationIntegrationEntries splits the entries of a DESCRIBE property written as <open>entry<separator>entry<close>,
// such as the {name=value, name=value} map of webhook headers and the [{...}, {...}] list of queues.
// An entry that is a map keeps its braces when the separator cuts them off.
func parseNotificationIntegrationEntries(value, open, closing, separator string) []string {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(strings.TrimPrefix(value, open), closing)
	if value == "" {
		return nil
	}
	entries := strings.Split(value, separator)
	if separator == "}, {" {
		for i := range entries {
			entries[i] = "{" + strings.TrimSuffix(strings.TrimPrefix(entries[i], "{"), "}") + "}"
		}
	}
	return entries
}

func ParseNotificationIntegrationEmailDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationEmailDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationEmailDetails{
		Enabled:           all.Enabled,
		Direction:         all.Direction,
		Comment:           all.Comment,
		AllowedRecipients: all.AllowedRecipients,
		DefaultRecipients: all.DefaultRecipients,
		DefaultSubject:    all.DefaultSubject,
	}, err
}

func ParseNotificationIntegrationWebhookDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationWebhookDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationWebhookDetails{
		Enabled:             all.Enabled,
		Direction:           all.Direction,
		Comment:             all.Comment,
		WebhookUrl:          all.WebhookUrl,
		WebhookSecret:       all.WebhookSecret,
		WebhookBodyTemplate: all.WebhookBodyTemplate,
		WebhookHeaders:      all.WebhookHeaders,
	}, err
}

// The queue variants of DESCRIBE do not always return NOTIFICATION_PROVIDER, so the variant gives it when it is missing.

func ParseNotificationIntegrationInboundAzureStorageQueueDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationInboundAzureStorageQueueDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationInboundAzureStorageQueueDetails{
		Enabled:                     all.Enabled,
		Direction:                   all.Direction,
		NotificationProvider:        notificationProviderOrDefault(all.NotificationProvider, NotificationIntegrationNotificationProviderAzureStorageQueue),
		Comment:                     all.Comment,
		AzureStorageQueuePrimaryUri: all.AzureStorageQueuePrimaryUri,
		UsePrivatelinkEndpoint:      all.UsePrivatelinkEndpoint,
		AzureConsentUrl:             all.AzureConsentUrl,
		AzureMultiTenantAppName:     all.AzureMultiTenantAppName,
	}, err
}

func ParseNotificationIntegrationInboundGcpPubsubDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationInboundGcpPubsubDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationInboundGcpPubsubDetails{
		Enabled:                   all.Enabled,
		Direction:                 all.Direction,
		NotificationProvider:      notificationProviderOrDefault(all.NotificationProvider, NotificationIntegrationNotificationProviderGcpPubsub),
		Comment:                   all.Comment,
		GcpPubsubSubscriptionName: all.GcpPubsubSubscriptionName,
		GcpPubsubServiceAccount:   all.GcpPubsubServiceAccount,
	}, err
}

func ParseNotificationIntegrationInboundMultiQueueDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationInboundMultiQueueDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationInboundMultiQueueDetails{
		Enabled:   all.Enabled,
		Direction: all.Direction,
		Comment:   all.Comment,
		Queues:    all.Queues,
		Active:    all.Active,
	}, err
}

func ParseNotificationIntegrationOutboundAwsSnsDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationOutboundAwsSnsDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationOutboundAwsSnsDetails{
		Enabled:              all.Enabled,
		Direction:            all.Direction,
		NotificationProvider: notificationProviderOrDefault(all.NotificationProvider, NotificationIntegrationNotificationProviderAwsSns),
		Comment:              all.Comment,
		AwsSnsTopicArn:       all.AwsSnsTopicArn,
		AwsSnsRoleArn:        all.AwsSnsRoleArn,
		AwsSnsIamUserArn:     all.AwsSnsIamUserArn,
		AwsSnsExternalId:     all.AwsSnsExternalId,
	}, err
}

func ParseNotificationIntegrationOutboundAzureEventGridDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationOutboundAzureEventGridDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationOutboundAzureEventGridDetails{
		Enabled:                     all.Enabled,
		Direction:                   all.Direction,
		NotificationProvider:        notificationProviderOrDefault(all.NotificationProvider, NotificationIntegrationNotificationProviderAzureEventGrid),
		Comment:                     all.Comment,
		AzureEventGridTopicEndpoint: all.AzureEventGridTopicEndpoint,
		AzureConsentUrl:             all.AzureConsentUrl,
		AzureMultiTenantAppName:     all.AzureMultiTenantAppName,
	}, err
}

func ParseNotificationIntegrationOutboundGcpPubsubDescribed(properties []NotificationIntegrationProperty) (NotificationIntegrationOutboundGcpPubsubDetails, error) {
	all, err := ParseNotificationIntegrationDescribed(properties)
	return NotificationIntegrationOutboundGcpPubsubDetails{
		Enabled:                 all.Enabled,
		Direction:               all.Direction,
		NotificationProvider:    notificationProviderOrDefault(all.NotificationProvider, NotificationIntegrationNotificationProviderGcpPubsub),
		Comment:                 all.Comment,
		GcpPubsubTopicName:      all.GcpPubsubTopicName,
		GcpPubsubServiceAccount: all.GcpPubsubServiceAccount,
	}, err
}

func notificationProviderOrDefault(provider, fallback NotificationIntegrationNotificationProvider) NotificationIntegrationNotificationProvider {
	if provider == "" {
		return fallback
	}
	return provider
}
