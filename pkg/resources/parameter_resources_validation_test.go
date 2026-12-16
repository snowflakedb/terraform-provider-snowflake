package resources_test

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func validateField(t *testing.T, r *schema.Resource, field string, value string) bool {
	t.Helper()
	diags := r.Schema[field].ValidateDiagFunc(value, cty.GetAttrPath(field))
	return !diags.HasError()
}

func TestParameterResources_KeyAllowlistValidation(t *testing.T) {
	for name, r := range map[string]*schema.Resource{
		"snowflake_object_parameter":  resources.ObjectParameter(),
		"snowflake_account_parameter": resources.AccountParameter(),
	} {
		t.Run(name, func(t *testing.T) {
			for _, valid := range []string{"DATA_RETENTION_TIME_IN_DAYS", "data_retention_time_in_days", "S3_STAGE_VPCE_DNS_NAME", "SOME_FUTURE_PARAMETER"} {
				require.True(t, validateField(t, r, "key", valid), valid)
			}
			for _, invalid := range []string{"", "A B", "A;B", "A = 1; DROP DATABASE x; --", "A--", "1A"} {
				require.False(t, validateField(t, r, "key", invalid), invalid)
			}
		})
	}
}

func TestObjectParameter_ObjectTypeAllowlistValidation(t *testing.T) {
	r := resources.ObjectParameter()
	for _, valid := range []string{"DATABASE", "database", "COMPUTE POOL", "NEW OBJECT TYPE"} {
		require.True(t, validateField(t, r, "object_type", valid), valid)
	}
	for _, invalid := range []string{"", "TABLE; DROP DATABASE x", "TABLE--", "TABLE/*", `TABLE"`} {
		require.False(t, validateField(t, r, "object_type", invalid), invalid)
	}
}
