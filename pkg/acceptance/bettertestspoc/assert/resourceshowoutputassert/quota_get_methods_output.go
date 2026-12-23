package resourceshowoutputassert

// The quota get-methods assertions are written by hand: the quota output isn't called describe_output, which the generated
// describe assertions hardcode.

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

type QuotaGetMethodsOutputAssert struct {
	*assert.ResourceAssert
}

func QuotaGetMethodsOutput(t *testing.T, name string) *QuotaGetMethodsOutputAssert {
	t.Helper()

	quotaAssert := QuotaGetMethodsOutputAssert{
		ResourceAssert: assert.NewResourceOutputAssert(name, resources.GetMethodsOutputAttributeName),
	}
	return &quotaAssert
}

func ImportedQuotaGetMethodsOutput(t *testing.T, id string) *QuotaGetMethodsOutputAssert {
	t.Helper()

	quotaAssert := QuotaGetMethodsOutputAssert{
		ResourceAssert: assert.NewImportedResourceOutputAssert(id, resources.GetMethodsOutputAttributeName),
	}
	return &quotaAssert
}

func QuotasDatasourceGetMethodsOutput(t *testing.T, name string) *QuotaGetMethodsOutputAssert {
	t.Helper()

	return QuotasDatasourceGetMethodsOutputOnIdx(t, name, 0)
}

func QuotasDatasourceGetMethodsOutputOnIdx(t *testing.T, name string, idx int) *QuotaGetMethodsOutputAssert {
	t.Helper()

	quotaAssert := QuotaGetMethodsOutputAssert{
		ResourceAssert: assert.NewDatasourceOutputAssert(name, "quotas", resources.GetMethodsOutputAttributeName, idx),
	}
	return &quotaAssert
}

// QuotasDatasourceNoGetMethodsOutput asserts that the get_methods_output of the first quota is empty (with_get_methods = false).
func QuotasDatasourceNoGetMethodsOutput(t *testing.T, name string) *QuotaGetMethodsOutputAssert {
	t.Helper()

	quotaAssert := QuotaGetMethodsOutputAssert{
		ResourceAssert: assert.NewDatasourceNoOutputAssert(name, "quotas", resources.GetMethodsOutputAttributeName, 0),
	}
	return &quotaAssert
}

func QuotasDatasourceGetMethodsOutputWithCount(t *testing.T, name string, count int) *QuotaGetMethodsOutputAssert {
	t.Helper()

	return QuotasDatasourceGetMethodsOutputOnIdxWithCount(t, name, 0, count)
}

func QuotasDatasourceGetMethodsOutputOnIdxWithCount(t *testing.T, name string, idx int, count int) *QuotaGetMethodsOutputAssert {
	t.Helper()

	quotaAssert := QuotaGetMethodsOutputAssert{
		ResourceAssert: assert.NewDatasourceOutputAssertWithCount(name, "quotas", resources.GetMethodsOutputAttributeName, idx, count),
	}
	return &quotaAssert
}

func (q *QuotaGetMethodsOutputAssert) HasNoNotificationThresholds() *QuotaGetMethodsOutputAssert {
	q.ValueSet("notification_thresholds.#", "0")
	return q
}

func (q *QuotaGetMethodsOutputAssert) HasNoNotificationIntegrations() *QuotaGetMethodsOutputAssert {
	q.ValueSet("notification_integrations.#", "0")
	return q
}

func (q *QuotaGetMethodsOutputAssert) HasNoCustomActions() *QuotaGetMethodsOutputAssert {
	q.ValueSet("custom_actions.#", "0")
	return q
}

func (q *QuotaGetMethodsOutputAssert) HasNoCycleStartAction() *QuotaGetMethodsOutputAssert {
	q.ValueSet("cycle_start_action.#", "0")
	return q
}

// QuotaGetMethodsSharedResource is a row of get_methods_output.scope.shared_resources. The id is assigned by Snowflake, so it's not asserted.
type QuotaGetMethodsSharedResource struct {
	Domain sdk.QuotaSharedResourceDomain
	// Name is the name returned by Snowflake, e.g. [ALL-CORTEX AI FUNCTIONS] for a whole domain. It's not asserted when empty, as
	// Snowflake returns some names in their former form.
	Name string
}

// QuotaGetMethodsTag is a row of get_methods_output.scope.user_tags and get_methods_output.scope.excluded_user_tags.
type QuotaGetMethodsTag struct {
	Tag sdk.SchemaObjectIdentifier
	// Values are asserted in the order Snowflake returns them.
	Values []string
}

// HasScopeSharedResources asserts the exact list of shared resources, in any order. Calling it without arguments asserts that there
// are none.
func (q *QuotaGetMethodsOutputAssert) HasScopeSharedResources(sharedResources ...QuotaGetMethodsSharedResource) *QuotaGetMethodsOutputAssert {
	const path = "scope.0.shared_resources"
	q.CollectionLength(path, len(sharedResources))
	for _, resource := range sharedResources {
		attributes := map[string]string{"domain": string(resource.Domain)}
		if resource.Name != "" {
			attributes["name"] = resource.Name
		}
		q.SetContainsElemNested(path, attributes)
	}
	return q
}

// HasScopeUserTagsOperator asserts the operator returned by Snowflake, which is ALL_USERS when the users aren't selected by tags.
func (q *QuotaGetMethodsOutputAssert) HasScopeUserTagsOperator(expected sdk.QuotaUserTagsOperator) *QuotaGetMethodsOutputAssert {
	q.StringValueSet("scope.0.user_tags_operator", string(expected))
	return q
}

// HasScopeUserTags asserts the exact list of the tags that select the users, in any order. Calling it without arguments asserts that
// there are none.
func (q *QuotaGetMethodsOutputAssert) HasScopeUserTags(tags ...QuotaGetMethodsTag) *QuotaGetMethodsOutputAssert {
	q.hasScopeTags("scope.0.user_tags", tags)
	return q
}

// HasScopeExcludedUserTags asserts the exact list of the excluded tags, in any order. Calling it without arguments asserts that there
// are none.
func (q *QuotaGetMethodsOutputAssert) HasScopeExcludedUserTags(tags ...QuotaGetMethodsTag) *QuotaGetMethodsOutputAssert {
	q.hasScopeTags("scope.0.excluded_user_tags", tags)
	return q
}

// HasScopeIncludedUsers asserts the exact list of the included user names, in any order.
func (q *QuotaGetMethodsOutputAssert) HasScopeIncludedUsers(userNames ...string) *QuotaGetMethodsOutputAssert {
	q.SetContainsExactlyStringValues("scope.0.included_users", userNames...)
	return q
}

// HasScopeExcludedUsers asserts the exact list of the excluded user names, in any order.
func (q *QuotaGetMethodsOutputAssert) HasScopeExcludedUsers(userNames ...string) *QuotaGetMethodsOutputAssert {
	q.SetContainsExactlyStringValues("scope.0.excluded_users", userNames...)
	return q
}

func (q *QuotaGetMethodsOutputAssert) hasScopeTags(path string, tags []QuotaGetMethodsTag) {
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

func (q *QuotaGetMethodsOutputAssert) HasConfigPerUserLimit(expected int) *QuotaGetMethodsOutputAssert {
	q.IntValueSet("config.0.per_user_limit", expected)
	return q
}

// HasConfigPerUserLimitWeekly asserts the weekly limit; 0 means that it isn't set.
func (q *QuotaGetMethodsOutputAssert) HasConfigPerUserLimitWeekly(expected int) *QuotaGetMethodsOutputAssert {
	q.IntValueSet("config.0.per_user_limit_weekly", expected)
	return q
}

// HasConfigPerUserLimitDaily asserts the daily limit; 0 means that it isn't set.
func (q *QuotaGetMethodsOutputAssert) HasConfigPerUserLimitDaily(expected int) *QuotaGetMethodsOutputAssert {
	q.IntValueSet("config.0.per_user_limit_daily", expected)
	return q
}

// HasConfigAdminEmails asserts the exact list of the admin emails, in any order.
func (q *QuotaGetMethodsOutputAssert) HasConfigAdminEmails(emails ...string) *QuotaGetMethodsOutputAssert {
	q.SetContainsExactlyStringValues("config.0.admin_emails", emails...)
	return q
}

func (q *QuotaGetMethodsOutputAssert) HasConfigRefreshTier(expected string) *QuotaGetMethodsOutputAssert {
	q.StringValueSet("config.0.refresh_tier", expected)
	return q
}

func (q *QuotaGetMethodsOutputAssert) HasConfigBlockEnforcementEnabled(expected bool) *QuotaGetMethodsOutputAssert {
	q.BoolValueSet("config.0.block_enforcement_enabled", expected)
	return q
}

func (q *QuotaGetMethodsOutputAssert) HasConfigPerUserBlockNotificationsEnabled(expected bool) *QuotaGetMethodsOutputAssert {
	q.BoolValueSet("config.0.per_user_block_notifications_enabled", expected)
	return q
}

// HasNotificationThresholds asserts the exact list of notification thresholds, in any order. Calling it without arguments asserts that
// there are none.
func (q *QuotaGetMethodsOutputAssert) HasNotificationThresholds(thresholds ...model.QuotaNotificationThresholdModel) *QuotaGetMethodsOutputAssert {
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
func (q *QuotaGetMethodsOutputAssert) HasCustomActions(actions ...model.QuotaCustomActionModel) *QuotaGetMethodsOutputAssert {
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
func (q *QuotaGetMethodsOutputAssert) HasCycleStartAction(procedure *sdk.SchemaObjectIdentifierWithArguments, arguments ...string) *QuotaGetMethodsOutputAssert {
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
