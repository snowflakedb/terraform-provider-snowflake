package resources

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_quotaOutputEqual(t *testing.T) {
	// as stored in the state: every attribute, with zero values for the ones Snowflake didn't return
	previous := []any{map[string]any{
		"per_user_limit":        1000,
		"per_user_limit_weekly": 0,
		"admin_emails":          []any{},
		"refresh_tier":          "",
		"shared_resources":      []any{map[string]any{"domain": "AI FUNCTION", "id": -1, "name": "[ALL]"}},
	}}
	// as built from Snowflake's output
	current := []map[string]any{{
		"per_user_limit":   1000,
		"shared_resources": []map[string]any{{"domain": "AI FUNCTION", "id": -1, "name": "[ALL]"}},
	}}
	assert.True(t, quotaOutputEqual(previous, current))

	changed := []map[string]any{{
		"per_user_limit":   2000,
		"shared_resources": []map[string]any{{"domain": "AI FUNCTION", "id": -1, "name": "[ALL]"}},
	}}
	assert.False(t, quotaOutputEqual(previous, changed))
	assert.False(t, quotaOutputEqual(previous, nil))
	assert.True(t, quotaOutputEqual(nil, []map[string]any{}))
}

func Test_quotaSetHashes(t *testing.T) {
	sharedResource := func(domain, instance string) map[string]any {
		return map[string]any{"domain": domain, "instance": instance}
	}
	testCases := []struct {
		name string
		hash schema.SchemaSetFunc
		a, b map[string]any
	}{
		{"domain case", quotaSharedResourceHash, sharedResource("ai function", ""), sharedResource("AI FUNCTION", "")},
		{"plain instance case", quotaSharedResourceHash, sharedResource("AI FUNCTION", "ai_classify"), sharedResource("AI FUNCTION", "AI_CLASSIFY")},
		{"quoted warehouse", quotaSharedResourceHash, sharedResource("WAREHOUSE", `"WH"`), sharedResource("WAREHOUSE", "WH")},
		{"quoted agent", quotaSharedResourceHash, sharedResource("CORTEX AGENT", `"DB"."SCH"."AGENT"`), sharedResource("CORTEX AGENT", "DB.SCH.AGENT")},
		{"former Snowflake CoCo instance name", quotaSharedResourceHash, sharedResource("SNOWFLAKE COCO", "CORTEX_CODE_CLI"), sharedResource("SNOWFLAKE COCO", "snowflake_coco_cli")},
		{"quoted tag", quotaTagValueHash, map[string]any{"tag": `"DB"."SCH"."TAG"`, "value": "a"}, map[string]any{"tag": "DB.SCH.TAG", "value": "a"}},
		{
			"threshold enum case", quotaNotificationThresholdHash,
			map[string]any{"threshold": 80, "spend_strategy": "projected", "notify_user": true, "cycle": "monthly"},
			map[string]any{"threshold": 80, "spend_strategy": "PROJECTED", "notify_user": true, "cycle": "MONTHLY"},
		},
		{
			"quoted procedure", quotaCustomActionHash,
			map[string]any{"procedure": `"DB"."SCH"."PROC"(VARCHAR)`, "arguments": []any{"a"}, "spend_strategy": "actual", "threshold": 100},
			map[string]any{"procedure": "DB.SCH.PROC(VARCHAR)", "arguments": []any{"a"}, "spend_strategy": "ACTUAL", "threshold": 100},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.hash(tc.a), tc.hash(tc.b))
		})
	}

	t.Run("different resources hash differently", func(t *testing.T) {
		assert.NotEqual(t, quotaSharedResourceHash(sharedResource("AI FUNCTION", "")), quotaSharedResourceHash(sharedResource("SNOWFLAKE COCO", "")))
		assert.NotEqual(t, quotaSharedResourceHash(sharedResource("WAREHOUSE", `"wh"`)), quotaSharedResourceHash(sharedResource("WAREHOUSE", `"WH"`)))
		assert.NotEqual(t, quotaTagValueHash(map[string]any{"tag": "DB.SCH.TAG", "value": "a"}), quotaTagValueHash(map[string]any{"tag": "DB.SCH.TAG", "value": "A"}))
	})
}

func Test_quotaSharedResourcesToSchema(t *testing.T) {
	agentId := sdk.NewSchemaObjectIdentifier("DB", "SCH", "AGENT")
	scope := sdk.QuotaScope{SharedResources: []sdk.QuotaScopeSharedResource{
		{Domain: "AI_FUNCTION", Id: -1, Name: "[ALL-CORTEX AI FUNCTIONS]"},
		{Domain: "CORTEX_CODE", Id: 3, Name: "CORTEX_CODE_CLI"},
		{Domain: "SNOWFLAKE_INTELLIGENCE", Id: -1, Name: "[ALL-SNOWFLAKE INTELLIGENCES]"},
		{Domain: "CORTEX_AGENT", Id: 42, Name: "AGENT", CortexAgentId: &agentId},
		{Domain: "WAREHOUSE", Id: 7, Name: "WH"},
		{Domain: "WAREHOUSE", Id: 9, Name: "with.dot"},
		{Domain: "NEW_DOMAIN", Id: -1, Name: "[ALL]"},
		{Domain: "NEW_DOMAIN", Id: 5, Name: "INSTANCE"},
	}}

	sharedResources, unsupported := quotaSharedResourcesToSchema(scope)
	assert.Equal(t, []map[string]any{
		{"domain": "AI FUNCTION", "instance": ""},
		// GET_QUOTA_SCOPE returns the former names of SNOWFLAKE COCO, its instances, and SNOWFLAKE COWORK
		{"domain": "SNOWFLAKE COCO", "instance": "SNOWFLAKE_COCO_CLI"},
		{"domain": "SNOWFLAKE COWORK", "instance": ""},
		{"domain": "CORTEX AGENT", "instance": agentId.FullyQualifiedName()},
		{"domain": "WAREHOUSE", "instance": "WH"},
		{"domain": "WAREHOUSE", "instance": `"with.dot"`},
	}, sharedResources)
	assert.Equal(t, []string{"NEW_DOMAIN", "NEW_DOMAIN (INSTANCE)"}, unsupported)
}

func Test_quotaTagValuesToSchema(t *testing.T) {
	tags := []sdk.QuotaScopeTag{{TagDatabase: "DB", TagSchema: "SCH", TagName: "TAG", TagValues: []string{"a", "B"}}}

	assert.Equal(t, []map[string]any{
		{"tag": `"DB"."SCH"."TAG"`, "value": "a"},
		{"tag": `"DB"."SCH"."TAG"`, "value": "B"},
	}, quotaTagValuesToSchema(tags))
}

func Test_quotaSetChange_sharedResources(t *testing.T) {
	sharedResource := func(domain, instance string) map[string]any {
		return map[string]any{"domain": domain, "instance": instance}
	}
	change := func(t *testing.T, oldResources []any, newResources []any) ([]any, []any) {
		t.Helper()
		config := func(sharedResources []any) map[string]any {
			return map[string]any{"database": "DB", "schema": "SCH", "name": "QUOTA", "shared_resource": sharedResources}
		}
		stateData := schema.TestResourceDataRaw(t, quotaSchema, config(oldResources))
		stateData.SetId("id")
		state := stateData.State()
		diff, err := schema.InternalMap(quotaSchema).Diff(context.Background(), state, terraform.NewResourceConfigRaw(config(newResources)), nil, nil, true)
		require.NoError(t, err)
		d, err := schema.InternalMap(quotaSchema).Data(state, diff)
		require.NoError(t, err)
		return quotaSetChange(d, "shared_resource")
	}

	t.Run("replacing a whole domain with one of its instances", func(t *testing.T) {
		removed, added := change(t, []any{sharedResource("AI FUNCTION", "")}, []any{sharedResource("AI FUNCTION", "AI_CLASSIFY")})
		assert.Equal(t, []any{sharedResource("AI FUNCTION", "")}, removed)
		assert.Equal(t, []any{sharedResource("AI FUNCTION", "AI_CLASSIFY")}, added)
	})

	t.Run("removing a domain", func(t *testing.T) {
		removed, added := change(t, []any{sharedResource("AI FUNCTION", ""), sharedResource("SNOWFLAKE COCO", "")}, []any{sharedResource("SNOWFLAKE COCO", "")})
		assert.Equal(t, []any{sharedResource("AI FUNCTION", "")}, removed)
		assert.Empty(t, added)
	})

	t.Run("removing every domain", func(t *testing.T) {
		removed, added := change(t, []any{sharedResource("AI FUNCTION", "")}, []any{})
		assert.Equal(t, []any{sharedResource("AI FUNCTION", "")}, removed)
		assert.Empty(t, added)
	})

	t.Run("an equivalent spelling changes nothing", func(t *testing.T) {
		removed, added := change(t, []any{sharedResource("WAREHOUSE", "WH")}, []any{sharedResource("warehouse", `"WH"`)})
		assert.Empty(t, removed)
		assert.Empty(t, added)
	})
}
