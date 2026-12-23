package resourceshowoutputassert

import (
	"fmt"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// QuotaDescribeSharedResource is a row of describe_output.scope.shared_resources. The id is assigned by Snowflake, so it's not asserted.
type QuotaDescribeSharedResource struct {
	Domain sdk.QuotaSharedResourceDomain
	// Name is the name returned by Snowflake, e.g. [ALL-CORTEX AI FUNCTIONS] for a whole domain. It's not asserted when empty, as
	// Snowflake returns some names in their former form.
	Name string
}

// QuotaDescribeTag is a row of describe_output.scope.user_tags and describe_output.scope.excluded_user_tags.
type QuotaDescribeTag struct {
	Tag sdk.SchemaObjectIdentifier
	// Values are asserted in the order Snowflake returns them.
	Values []string
}

// HasScopeSharedResources asserts the exact list of shared resources, in any order. Calling it without arguments asserts that there
// are none.
func (q *QuotaDescribeOutputAssert) HasScopeSharedResources(resources ...QuotaDescribeSharedResource) *QuotaDescribeOutputAssert {
	const path = "scope.0.shared_resources"
	q.CollectionLength(path, len(resources))
	for _, resource := range resources {
		attributes := map[string]string{"domain": string(resource.Domain)}
		if resource.Name != "" {
			attributes["name"] = resource.Name
		}
		q.SetContainsElemNested(path, attributes)
	}
	return q
}

// HasScopeUserTagsOperator asserts the operator returned by Snowflake, which is ALL_USERS when the users aren't selected by tags.
func (q *QuotaDescribeOutputAssert) HasScopeUserTagsOperator(expected sdk.QuotaUserTagsOperator) *QuotaDescribeOutputAssert {
	q.StringValueSet("scope.0.user_tags_operator", string(expected))
	return q
}

// HasScopeUserTags asserts the exact list of the tags that select the users, in any order. Calling it without arguments asserts that
// there are none.
func (q *QuotaDescribeOutputAssert) HasScopeUserTags(tags ...QuotaDescribeTag) *QuotaDescribeOutputAssert {
	q.hasScopeTags("scope.0.user_tags", tags)
	return q
}

// HasScopeExcludedUserTags asserts the exact list of the excluded tags, in any order. Calling it without arguments asserts that there
// are none.
func (q *QuotaDescribeOutputAssert) HasScopeExcludedUserTags(tags ...QuotaDescribeTag) *QuotaDescribeOutputAssert {
	q.hasScopeTags("scope.0.excluded_user_tags", tags)
	return q
}

func (q *QuotaDescribeOutputAssert) hasScopeTags(path string, tags []QuotaDescribeTag) {
	q.CollectionLength(path, len(tags))
	for _, tag := range tags {
		attributes := map[string]string{
			"tag":      tag.Tag.FullyQualifiedName(),
			"values.#": strconv.Itoa(len(tag.Values)),
		}
		for i, value := range tag.Values {
			attributes[fmt.Sprintf("values.%d", i)] = value
		}
		q.SetContainsElemNested(path, attributes)
	}
}

func (q *QuotaDescribeOutputAssert) HasConfigPerUserLimit(expected int) *QuotaDescribeOutputAssert {
	q.IntValueSet("config.0.per_user_limit", expected)
	return q
}

func (q *QuotaDescribeOutputAssert) HasConfigBlockEnforcementEnabled(expected bool) *QuotaDescribeOutputAssert {
	q.BoolValueSet("config.0.block_enforcement_enabled", expected)
	return q
}

func (q *QuotaDescribeOutputAssert) HasConfigPerUserBlockNotificationsEnabled(expected bool) *QuotaDescribeOutputAssert {
	q.BoolValueSet("config.0.per_user_block_notifications_enabled", expected)
	return q
}

// HasNotificationThresholds asserts the exact list of notification thresholds, in any order. Calling it without arguments asserts that
// there are none.
func (q *QuotaDescribeOutputAssert) HasNotificationThresholds(thresholds ...model.QuotaNotificationThresholdModel) *QuotaDescribeOutputAssert {
	const path = "notification_thresholds"
	q.CollectionLength(path, len(thresholds))
	for _, threshold := range thresholds {
		q.SetContainsElemNested(path, map[string]string{
			"threshold":      strconv.Itoa(threshold.Threshold),
			"spend_strategy": string(threshold.SpendStrategy),
			"notify_user":    strconv.FormatBool(threshold.NotifyUser),
			"cycle":          string(threshold.Cycle),
		})
	}
	return q
}

// HasCustomActions asserts the exact list of custom actions, in any order. Calling it without arguments asserts that there are none.
func (q *QuotaDescribeOutputAssert) HasCustomActions(actions ...model.QuotaCustomActionModel) *QuotaDescribeOutputAssert {
	const path = "custom_actions"
	q.CollectionLength(path, len(actions))
	for _, action := range actions {
		attributes := map[string]string{
			"procedure":             action.Procedure.FullyQualifiedName(),
			"spend_strategy":        string(action.SpendStrategy),
			"threshold":             strconv.Itoa(action.Threshold),
			"procedure_arguments.#": strconv.Itoa(len(action.Arguments)),
		}
		for i, argument := range action.Arguments {
			attributes[fmt.Sprintf("procedure_arguments.%d", i)] = argument
		}
		q.SetContainsElemNested(path, attributes)
	}
	return q
}

// HasCycleStartAction asserts the cycle-start action. Calling it with a nil procedure asserts that there is none.
func (q *QuotaDescribeOutputAssert) HasCycleStartAction(procedure *sdk.SchemaObjectIdentifierWithArguments, arguments ...string) *QuotaDescribeOutputAssert {
	const path = "cycle_start_action"
	if procedure == nil {
		q.CollectionLength(path, 0)
		return q
	}
	q.CollectionLength(path, 1)
	attributes := map[string]string{
		"procedure":             procedure.FullyQualifiedName(),
		"procedure_arguments.#": strconv.Itoa(len(arguments)),
	}
	for i, argument := range arguments {
		attributes[fmt.Sprintf("procedure_arguments.%d", i)] = argument
	}
	q.SetContainsElemNested(path, attributes)
	return q
}
