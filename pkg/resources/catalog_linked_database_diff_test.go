package resources_test

import (
	"context"
	"maps"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// catalogLinkedDatabaseState is the state of a catalog-linked database whose optional attributes hold the Snowflake-chosen values.
func catalogLinkedDatabaseState(overrides map[string]string) *terraform.InstanceState {
	attributes := map[string]string{
		"id":                                    "my_database",
		"name":                                  "my_database",
		"kind":                                  "CATALOG-LINKED DATABASE",
		"linked_catalog.#":                      "1",
		"linked_catalog.0.catalog":              "my_catalog_integration",
		"linked_catalog.0.allowed_namespaces.#": "0",
		"linked_catalog.0.blocked_namespaces.#": "0",
		"linked_catalog.0.allowed_write_operations": "ALL",
		"linked_catalog.0.namespace_mode":           "IGNORE_NESTED_NAMESPACE",
		"linked_catalog.0.sync_interval_seconds":    "30",
		"catalog_case_sensitivity":                  "CASE_INSENSITIVE",
	}
	maps.Copy(attributes, overrides)
	return &terraform.InstanceState{ID: "my_database", Attributes: attributes}
}

func planCatalogLinkedDatabase(t *testing.T, state *terraform.InstanceState, config map[string]any) *terraform.InstanceDiff {
	t.Helper()
	diff, err := resources.CatalogLinkedDatabase().Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
	require.NoError(t, err)
	return diff
}

func baseCatalogLinkedDatabaseConfig(linkedCatalog map[string]any) map[string]any {
	lc := map[string]any{"catalog": "my_catalog_integration"}
	maps.Copy(lc, linkedCatalog)
	return map[string]any{"name": "my_database", "linked_catalog": []any{lc}}
}

func Test_CatalogLinkedDatabase_Diff(t *testing.T) {
	t.Run("values chosen by Snowflake do not cause a diff when not configured", func(t *testing.T) {
		diff := planCatalogLinkedDatabaseWithoutComputed(t, catalogLinkedDatabaseState(nil), baseCatalogLinkedDatabaseConfig(nil))
		assert.Empty(t, diff)
	})

	t.Run("removing the values without an unset restores the defaults", func(t *testing.T) {
		state := catalogLinkedDatabaseState(map[string]string{
			"linked_catalog.0.allowed_write_operations": "NONE",
			"linked_catalog.0.sync_interval_seconds":    "60",
		})
		diff := planCatalogLinkedDatabaseWithoutComputed(t, state, baseCatalogLinkedDatabaseConfig(nil))
		assert.Contains(t, diff, "linked_catalog.0.allowed_write_operations")
		assert.Contains(t, diff, "linked_catalog.0.sync_interval_seconds")
		assert.False(t, diffRequiresNew(diff))
	})

	t.Run("changing the write operations and the sync interval is an update in place", func(t *testing.T) {
		diff := planCatalogLinkedDatabaseWithoutComputed(t, catalogLinkedDatabaseState(nil), baseCatalogLinkedDatabaseConfig(map[string]any{
			"allowed_write_operations": "NONE",
			"sync_interval_seconds":    60,
		}))
		assert.Contains(t, diff, "linked_catalog.0.allowed_write_operations")
		assert.Contains(t, diff, "linked_catalog.0.sync_interval_seconds")
		assert.False(t, diffRequiresNew(diff))
	})

	t.Run("setting the same values as chosen by Snowflake does not cause a diff", func(t *testing.T) {
		diff := planCatalogLinkedDatabaseWithoutComputed(t, catalogLinkedDatabaseState(nil), baseCatalogLinkedDatabaseConfig(map[string]any{
			"allowed_write_operations": "all",
			"namespace_mode":           "ignore_nested_namespace",
			"sync_interval_seconds":    30,
		}))
		assert.Empty(t, diff)
	})

	t.Run("removing a ForceNew value from the configuration does not recreate the database", func(t *testing.T) {
		state := catalogLinkedDatabaseState(map[string]string{
			"linked_catalog.0.namespace_mode": "FLATTEN_NESTED_NAMESPACE",
			"external_volume":                 "my_external_volume",
		})
		diff := planCatalogLinkedDatabaseWithoutComputed(t, state, baseCatalogLinkedDatabaseConfig(nil))
		assert.NotContains(t, diff, "linked_catalog.0.namespace_mode")
		assert.NotContains(t, diff, "external_volume")
		assert.False(t, diffRequiresNew(diff))
	})

	t.Run("changing a ForceNew value recreates the database", func(t *testing.T) {
		diff := planCatalogLinkedDatabaseWithoutComputed(t, catalogLinkedDatabaseState(nil), baseCatalogLinkedDatabaseConfig(map[string]any{
			"namespace_mode": "FLATTEN_NESTED_NAMESPACE",
		}))
		require.Contains(t, diff, "linked_catalog.0.namespace_mode")
		assert.True(t, diff["linked_catalog.0.namespace_mode"].RequiresNew)
	})

	t.Run("a different kind recreates the database", func(t *testing.T) {
		state := catalogLinkedDatabaseState(map[string]string{"kind": "STANDARD"})
		diff := planCatalogLinkedDatabase(t, state, baseCatalogLinkedDatabaseConfig(nil))
		require.NotNil(t, diff)
		assert.True(t, diff.RequiresNew())
	})
}

// planCatalogLinkedDatabaseWithoutComputed returns the planned attribute diffs without the attributes that are only marked as computed.
func planCatalogLinkedDatabaseWithoutComputed(t *testing.T, state *terraform.InstanceState, config map[string]any) map[string]*terraform.ResourceAttrDiff {
	t.Helper()
	diff := planCatalogLinkedDatabase(t, state, config)
	result := map[string]*terraform.ResourceAttrDiff{}
	if diff == nil {
		return result
	}
	for k, v := range diff.Attributes {
		if v.NewComputed {
			continue
		}
		result[k] = v
	}
	return result
}

func diffRequiresNew(diff map[string]*terraform.ResourceAttrDiff) bool {
	for _, v := range diff {
		if v.RequiresNew {
			return true
		}
	}
	return false
}
