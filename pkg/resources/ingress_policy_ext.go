package resources

import (
	"context"
	"errors"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ingressPolicyDescribeInSdkExt(ctx context.Context, meta any, id sdk.SchemaObjectIdentifier) (*sdk.IngressPolicyDetails, error) {
	return meta.(*provider.Context).Client.IngressPolicies.DescribeDetails(ctx, id)
}

// SHOW does not return the policy definition, so Read takes it from DESCRIBE.
func ingressPolicySetDescribeOutputExt(d *schema.ResourceData, _ sdk.SchemaObjectIdentifier, details *sdk.IngressPolicyDetails, describeErr error, _ bool) error {
	if describeErr != nil {
		return describeErr
	}
	return errors.Join(
		d.Set("policy_definition", details.PolicyDefinition),
	)
}

// ALTER ... SET does not accept the policy definition, so it is set with ALTER ... AS.
func ingressPolicyBeforeAlterExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.SchemaObjectIdentifier) diag.Diagnostics {
	if !d.HasChange("policy_definition") {
		return nil
	}
	request := sdk.NewAlterIngressPolicyRequest(id).
		WithSetPolicyDefinition(*sdk.NewIngressPolicyAlterPolicyDefinitionRequest(d.Get("policy_definition").(string)))
	if err := meta.(*provider.Context).Client.IngressPolicies.Alter(ctx, request); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
