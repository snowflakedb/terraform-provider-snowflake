package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (n *NotificationIntegrationEmailModel) WithAllowedRecipients(emails ...string) *NotificationIntegrationEmailModel {
	return n.WithAllowedRecipientsValue(
		tfconfig.SetVariable(
			collections.Map(emails, func(email string) tfconfig.Variable { return tfconfig.StringVariable(email) })...,
		),
	)
}

func (n *NotificationIntegrationEmailModel) WithDefaultRecipients(emails ...string) *NotificationIntegrationEmailModel {
	return n.WithDefaultRecipientsValue(
		tfconfig.SetVariable(
			collections.Map(emails, func(email string) tfconfig.Variable { return tfconfig.StringVariable(email) })...,
		),
	)
}
