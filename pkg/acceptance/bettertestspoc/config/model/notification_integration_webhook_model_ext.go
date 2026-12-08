package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (n *NotificationIntegrationWebhookModel) WithWebhookHeaders(headers ...sdk.WebhookHeaderRequest) *NotificationIntegrationWebhookModel {
	return n.WithWebhookHeadersValue(
		tfconfig.SetVariable(
			collections.Map(headers, func(header sdk.WebhookHeaderRequest) tfconfig.Variable {
				return tfconfig.ObjectVariable(map[string]tfconfig.Variable{
					"header": tfconfig.StringVariable(header.Header),
					"value":  tfconfig.StringVariable(header.Value),
				})
			})...,
		),
	)
}
