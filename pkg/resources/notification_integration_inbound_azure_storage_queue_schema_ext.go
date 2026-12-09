package resources

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// An imported integration has no azure_tenant_id in the state when it cannot be read from the consent URL.
// The diff against the configured value would otherwise change the integration. It is suppressed only for an existing integration, because the create request reads the value of a new one.
func notificationIntegrationInboundAzureStorageQueueAttributesModificationExt(s map[string]*schema.Schema) map[string]*schema.Schema {
	s["azure_tenant_id"].DiffSuppressFunc = func(_, oldValue, _ string, d *schema.ResourceData) bool {
		return d.Id() != "" && oldValue == ""
	}
	return s
}
