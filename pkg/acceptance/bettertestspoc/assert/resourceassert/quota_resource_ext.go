package resourceassert

import (
	"fmt"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasSharedResources asserts the exact list of shared resources (the same models that configure them can be passed in).
// Calling it without arguments asserts that there are none.
func (q *QuotaResourceAssert) HasSharedResources(resources ...model.QuotaSharedResourceModel) *QuotaResourceAssert {
	q.AddAssertion(assert.ValueSet("shared_resources.#", strconv.Itoa(len(resources))))
	for _, resource := range resources {
		q.AddAssertion(assert.SetElemNested("shared_resources", map[string]string{"domain": string(resource.Domain), "instance": resource.Instance}))
	}
	return q
}

// HasUserTags asserts the operator and the exact list of tags that select the users.
func (q *QuotaResourceAssert) HasUserTags(operator sdk.QuotaUserTagsOperator, tags ...model.QuotaTagValueModel) *QuotaResourceAssert {
	q.AddAssertion(assert.ValueSet("user_tags.#", "1"))
	q.AddAssertion(assert.ValueSet("user_tags.0.operator", string(operator)))
	q.AddAssertion(assert.ValueSet("user_tags.0.tag.#", strconv.Itoa(len(tags))))
	for _, tag := range tags {
		q.AddAssertion(assert.SetElemNested("user_tags.0.tag", quotaTagValueAttributes(tag)))
	}
	return q
}

// HasExcludedUserTags asserts the exact list of excluded tags. Calling it without arguments asserts that there are none.
func (q *QuotaResourceAssert) HasExcludedUserTags(tags ...model.QuotaTagValueModel) *QuotaResourceAssert {
	q.AddAssertion(assert.ValueSet("excluded_user_tags.#", strconv.Itoa(len(tags))))
	for _, tag := range tags {
		q.AddAssertion(assert.SetElemNested("excluded_user_tags", quotaTagValueAttributes(tag)))
	}
	return q
}

func quotaTagValueAttributes(tag model.QuotaTagValueModel) map[string]string {
	return map[string]string{"tag": tag.Tag.FullyQualifiedName(), "value": tag.Value}
}

// HasNotificationThresholds asserts the exact list of notification thresholds (the same models that configure them can be passed in).
// Calling it without arguments asserts that there are none.
func (q *QuotaResourceAssert) HasNotificationThresholds(thresholds ...model.QuotaNotificationThresholdModel) *QuotaResourceAssert {
	q.AddAssertion(assert.ValueSet("notification_threshold.#", strconv.Itoa(len(thresholds))))
	for _, threshold := range thresholds {
		q.AddAssertion(assert.SetElemNested("notification_threshold", map[string]string{
			"threshold":      strconv.Itoa(threshold.Threshold),
			"spend_strategy": string(threshold.SpendStrategy),
			"notify_user":    strconv.FormatBool(threshold.NotifyUser),
			"cycle":          string(threshold.Cycle),
		}))
	}
	return q
}

// HasCustomActions asserts the exact list of custom actions (the same models that configure them can be passed in).
// Calling it without arguments asserts that there are none.
func (q *QuotaResourceAssert) HasCustomActions(actions ...model.QuotaCustomActionModel) *QuotaResourceAssert {
	q.AddAssertion(assert.ValueSet("custom_action.#", strconv.Itoa(len(actions))))
	for _, action := range actions {
		attributes := map[string]string{
			"procedure":      action.Procedure.FullyQualifiedName(),
			"spend_strategy": string(action.SpendStrategy),
			"threshold":      strconv.Itoa(action.Threshold),
			"arguments.#":    strconv.Itoa(len(action.Arguments)),
		}
		for i, argument := range action.Arguments {
			attributes[fmt.Sprintf("arguments.%d", i)] = argument
		}
		q.AddAssertion(assert.SetElemNested("custom_action", attributes))
	}
	return q
}

func (q *QuotaResourceAssert) HasCycleStartAction(procedure sdk.SchemaObjectIdentifierWithArguments, arguments ...string) *QuotaResourceAssert {
	q.AddAssertion(assert.ValueSet("cycle_start_action.#", "1"))
	q.AddAssertion(assert.ValueSet("cycle_start_action.0.procedure", procedure.FullyQualifiedName()))
	q.AddAssertion(assert.ValueSet("cycle_start_action.0.arguments.#", strconv.Itoa(len(arguments))))
	for i, argument := range arguments {
		q.AddAssertion(assert.ValueSet(fmt.Sprintf("cycle_start_action.0.arguments.%d", i), argument))
	}
	return q
}
