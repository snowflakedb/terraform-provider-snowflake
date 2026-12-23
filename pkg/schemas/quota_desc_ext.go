package schemas

import (
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func quotaComputedValue(valueType schema.ValueType) *schema.Schema {
	return &schema.Schema{Type: valueType, Computed: true}
}

func quotaComputedStringList() *schema.Schema {
	return &schema.Schema{Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}}
}

func quotaComputedNestedList(nested map[string]*schema.Schema) *schema.Schema {
	return &schema.Schema{Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: nested}}
}

func (quotaDetailsToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"scope": quotaComputedNestedList(map[string]*schema.Schema{
			"shared_resources": quotaComputedNestedList(map[string]*schema.Schema{
				"domain": quotaComputedValue(schema.TypeString),
				"id":     quotaComputedValue(schema.TypeInt),
				"name":   quotaComputedValue(schema.TypeString),
			}),
			"included_users": quotaComputedStringList(),
			"excluded_users": quotaComputedStringList(),
			// ALL_USERS when the users are not selected by tags
			"user_tags_operator": quotaComputedValue(schema.TypeString),
			"user_tags": quotaComputedNestedList(map[string]*schema.Schema{
				"tag":    quotaComputedValue(schema.TypeString),
				"values": quotaComputedStringList(),
			}),
			"excluded_user_tags": quotaComputedNestedList(map[string]*schema.Schema{
				"tag":    quotaComputedValue(schema.TypeString),
				"values": quotaComputedStringList(),
			}),
		}),
		"config": quotaComputedNestedList(map[string]*schema.Schema{
			"per_user_limit":                       quotaComputedValue(schema.TypeInt),
			"per_user_limit_weekly":                quotaComputedValue(schema.TypeInt),
			"per_user_limit_daily":                 quotaComputedValue(schema.TypeInt),
			"block_enforcement_enabled":            quotaComputedValue(schema.TypeBool),
			"per_user_block_notifications_enabled": quotaComputedValue(schema.TypeBool),
			"admin_emails":                         quotaComputedStringList(),
			"refresh_tier":                         quotaComputedValue(schema.TypeString),
		}),
		"notification_thresholds": quotaComputedNestedList(map[string]*schema.Schema{
			"threshold":       quotaComputedValue(schema.TypeInt),
			"spend_strategy":  quotaComputedValue(schema.TypeString),
			"notify_user":     quotaComputedValue(schema.TypeBool),
			"cycle":           quotaComputedValue(schema.TypeString),
			"added_timestamp": quotaComputedValue(schema.TypeString),
		}),
		"notification_integrations": quotaComputedNestedList(map[string]*schema.Schema{
			"integration_name":       quotaComputedValue(schema.TypeString),
			"last_notification_time": quotaComputedValue(schema.TypeString),
			"added_timestamp":        quotaComputedValue(schema.TypeString),
		}),
		"custom_actions": quotaComputedNestedList(map[string]*schema.Schema{
			"action_id":                 quotaComputedValue(schema.TypeString),
			"procedure":                 quotaComputedValue(schema.TypeString),
			"procedure_arguments":       quotaComputedStringList(),
			"spend_strategy":            quotaComputedValue(schema.TypeString),
			"threshold":                 quotaComputedValue(schema.TypeInt),
			"last_trigger_attempt_time": quotaComputedValue(schema.TypeString),
			"added_timestamp":           quotaComputedValue(schema.TypeString),
		}),
		"cycle_start_action": quotaComputedNestedList(map[string]*schema.Schema{
			"action_id":                 quotaComputedValue(schema.TypeString),
			"procedure":                 quotaComputedValue(schema.TypeString),
			"procedure_arguments":       quotaComputedStringList(),
			"added_timestamp":           quotaComputedValue(schema.TypeString),
			"last_trigger_attempt_time": quotaComputedValue(schema.TypeString),
		}),
	}
}

// The nested values are mapped to []any with every key set, so that they equal the ones read back from the state and can be
// compared with them without conversions.
func (quotaDetailsToSchemaMapper) additionalToSchema(src *sdk.QuotaDetails, dst map[string]any) {
	dst["scope"] = []any{quotaScopeToSchema(src.Scope)}
	dst["config"] = []any{quotaConfigToSchema(src.Config)}
	dst["notification_thresholds"] = quotaNotificationThresholdsToDescribe(src.NotificationThresholds)
	dst["notification_integrations"] = quotaNotificationIntegrationsToDescribe(src.NotificationIntegrations)
	dst["custom_actions"] = quotaCustomActionsToDescribe(src.CustomActions)
	dst["cycle_start_action"] = quotaCycleStartActionToDescribe(src.CycleStartAction)
}

func quotaNotificationThresholdsToDescribe(thresholds []sdk.QuotaNotificationThreshold) []any {
	result := make([]any, len(thresholds))
	for i, threshold := range thresholds {
		result[i] = map[string]any{
			"threshold":       threshold.Threshold,
			"spend_strategy":  string(threshold.SpendStrategy),
			"notify_user":     threshold.NotifyUser,
			"cycle":           string(threshold.Cycle),
			"added_timestamp": threshold.AddedTimestamp.String(),
		}
	}
	return result
}

func quotaNotificationIntegrationsToDescribe(integrations []sdk.QuotaNotificationIntegration) []any {
	result := make([]any, len(integrations))
	for i, integration := range integrations {
		lastNotificationTime := ""
		if integration.LastNotificationTime != nil {
			lastNotificationTime = *integration.LastNotificationTime
		}
		result[i] = map[string]any{
			"integration_name":       integration.IntegrationName,
			"last_notification_time": lastNotificationTime,
			"added_timestamp":        integration.AddedTimestamp.String(),
		}
	}
	return result
}

func quotaTimeToDescribe(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.String()
}

func quotaCustomActionsToDescribe(actions []sdk.QuotaCustomAction) []any {
	result := make([]any, len(actions))
	for i, action := range actions {
		result[i] = map[string]any{
			"action_id":                 action.ActionId,
			"procedure":                 action.ProcedureId.FullyQualifiedName(),
			"procedure_arguments":       collections.ToAnySlice(action.ProcedureArgs),
			"spend_strategy":            string(action.SpendStrategy),
			"threshold":                 action.Threshold,
			"last_trigger_attempt_time": quotaTimeToDescribe(action.LastTriggerAttemptTime),
			"added_timestamp":           action.AddedTimestamp.String(),
		}
	}
	return result
}

func quotaCycleStartActionToDescribe(action *sdk.QuotaCycleStartAction) []any {
	if action == nil {
		return []any{}
	}
	stringOrEmpty := func(value *string) string {
		if value == nil {
			return ""
		}
		return *value
	}
	procedure := stringOrEmpty(action.ProcedureFqn)
	if id, err := action.ProcedureId(); err == nil {
		procedure = id.FullyQualifiedName()
	}
	return []any{map[string]any{
		"action_id":                 stringOrEmpty(action.ActionId),
		"procedure":                 procedure,
		"procedure_arguments":       collections.ToAnySlice(action.ProcedureArgs),
		"added_timestamp":           quotaTimeToDescribe(action.AddedTimestamp),
		"last_trigger_attempt_time": quotaTimeToDescribe(action.LastTriggerAttemptTime),
	}}
}

func quotaScopeToSchema(scope sdk.QuotaScope) map[string]any {
	sharedResources := make([]any, len(scope.SharedResources))
	for i, resource := range scope.SharedResources {
		// GET_QUOTA_SCOPE returns domains with underscores (e.g. AI_FUNCTION); they're shown in the form used by the configuration.
		domain := resource.Domain
		if normalized, err := resource.NormalizedDomain(); err == nil {
			domain = string(normalized)
		}
		sharedResources[i] = map[string]any{
			"domain": domain,
			"id":     resource.Id,
			"name":   resource.Name,
		}
	}
	userNames := func(users []sdk.QuotaScopeUser) []any {
		names := make([]any, len(users))
		for i, user := range users {
			names[i] = user.UserName
		}
		return names
	}
	userTagsOperator := ""
	if scope.UserTags != nil {
		userTagsOperator = string(scope.UserTags.Operator)
	}
	return map[string]any{
		"shared_resources":   sharedResources,
		"included_users":     userNames(scope.IncludedUsers),
		"excluded_users":     userNames(scope.ExcludedUsers),
		"user_tags_operator": userTagsOperator,
		"user_tags":          quotaScopeTagsToSchema(scope.SelectionTags()),
		"excluded_user_tags": quotaScopeTagsToSchema(scope.ExclusionTags()),
	}
}

func quotaScopeTagsToSchema(tags []sdk.QuotaScopeTag) []any {
	result := make([]any, len(tags))
	for i, tag := range tags {
		values := make([]any, len(tag.TagValues))
		for j, value := range tag.TagValues {
			values[j] = value
		}
		result[i] = map[string]any{
			"tag":    tag.TagId().FullyQualifiedName(),
			"values": values,
		}
	}
	return result
}

func quotaConfigToSchema(config sdk.QuotaConfig) map[string]any {
	limit := func(value *int) int {
		if value == nil {
			return 0
		}
		return *value
	}
	adminEmails := make([]any, len(config.AdminEmails))
	for i, email := range config.AdminEmails {
		adminEmails[i] = email
	}
	refreshTier := ""
	if config.RefreshTier != nil {
		refreshTier = *config.RefreshTier
	}
	return map[string]any{
		"per_user_limit":                       limit(config.PerUserLimit),
		"per_user_limit_weekly":                limit(config.PerUserLimitWeekly),
		"per_user_limit_daily":                 limit(config.PerUserLimitDaily),
		"block_enforcement_enabled":            config.BlockEnforcementEnabled,
		"per_user_block_notifications_enabled": config.PerUserBlockNotificationsEnabled,
		"admin_emails":                         adminEmails,
		"refresh_tier":                         refreshTier,
	}
}
