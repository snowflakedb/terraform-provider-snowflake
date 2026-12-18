package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func Test_canUpdateViewWithCreateOrAlter(t *testing.T) {
	base := func() map[string]any {
		return map[string]any{
			"database":            "db",
			"schema":              "sch",
			"name":                "v",
			"statement":           "SELECT 1 AS a",
			"use_create_or_alter": true,
		}
	}

	testCases := []struct {
		name        string
		modify      func(raw map[string]any)
		changedKeys []string
		expected    bool
	}{
		{
			name:        "statement change with use_create_or_alter",
			changedKeys: []string{"statement"},
			expected:    true,
		},
		{
			name: "statement and column change with column comments",
			modify: func(raw map[string]any) {
				raw["column"] = []any{
					map[string]any{"column_name": "a", "comment": "c"},
				}
			},
			changedKeys: []string{"statement", "column"},
			expected:    true,
		},
		{
			name: "use_create_or_alter not set",
			modify: func(raw map[string]any) {
				delete(raw, "use_create_or_alter")
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
		{
			name: "use_create_or_alter false",
			modify: func(raw map[string]any) {
				raw["use_create_or_alter"] = false
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
		{
			name:        "is_temporary changed",
			changedKeys: []string{"statement", "is_temporary"},
			expected:    false,
		},
		{
			name:        "is_recursive changed",
			changedKeys: []string{"is_recursive"},
			expected:    false,
		},
		{
			name: "temporary view",
			modify: func(raw map[string]any) {
				raw["is_temporary"] = BooleanTrue
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
		{
			name: "recursive view",
			modify: func(raw map[string]any) {
				raw["is_recursive"] = BooleanTrue
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
		{
			name: "column with masking policy",
			modify: func(raw map[string]any) {
				raw["column"] = []any{
					map[string]any{
						"column_name":    "a",
						"masking_policy": []any{map[string]any{"policy_name": "db.sch.mp"}},
					},
				}
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
		{
			name: "column with projection policy",
			modify: func(raw map[string]any) {
				raw["column"] = []any{
					map[string]any{
						"column_name":       "a",
						"projection_policy": []any{map[string]any{"policy_name": "db.sch.pp"}},
					},
				}
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
		{
			name: "data metric schedule set",
			modify: func(raw map[string]any) {
				raw["data_metric_schedule"] = []any{map[string]any{"minutes": 5}}
			},
			changedKeys: []string{"statement"},
			expected:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			raw := base()
			if tc.modify != nil {
				tc.modify(raw)
			}
			d := schema.TestResourceDataRaw(t, viewSchema, raw)

			assert.Equal(t, tc.expected, canUpdateViewWithCreateOrAlter(d, tc.changedKeys))
		})
	}
}
