package resources

import (
	"context"
	"errors"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func featurePolicyDescribeInSdkExt(ctx context.Context, meta any, id sdk.SchemaObjectIdentifier) (*sdk.FeaturePolicyDetails, error) {
	return meta.(*provider.Context).Client.FeaturePolicies.DescribeDetails(ctx, id)
}

// SHOW does not return the blocked object types and the policy definition, so Read takes both from DESCRIBE.
func featurePolicySetDescribeOutputExt(d *schema.ResourceData, _ sdk.SchemaObjectIdentifier, details *sdk.FeaturePolicyDetails, describeErr error, _ bool) error {
	if describeErr != nil {
		return describeErr
	}
	return errors.Join(
		d.Set("blocked_object_types_for_creation", collections.Map(details.BlockedObjectTypesForCreation, func(v sdk.FeaturePolicyObjectType) string { return string(v) })),
		d.Set("policy_definition", details.PolicyDefinition),
	)
}

// ALTER ... SET rejects AS $$ <yaml-body> $$ without another property, so the policy definition is set with ALTER ... AS.
func featurePolicyBeforeAlterExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.SchemaObjectIdentifier) diag.Diagnostics {
	if !d.HasChange("policy_definition") {
		return nil
	}
	client := meta.(*provider.Context).Client
	request := sdk.NewAlterFeaturePolicyRequest(id)
	if policyDefinition := d.Get("policy_definition").(string); policyDefinition != "" {
		request.WithSetPolicyDefinition(*sdk.NewFeaturePolicyAlterPolicyDefinitionRequest(*sdk.NewFeaturePolicyPolicyDefinitionRequest(policyDefinition)))
	} else {
		request.WithUnset(*sdk.NewFeaturePolicyUnsetRequest().WithPolicyDefinition(true))
	}
	if err := client.FeaturePolicies.Alter(ctx, request); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func toFeaturePolicyBlockedObjectTypesForCreation(v any) (sdk.FeaturePolicyObjectTypeListItem, error) {
	objectType, err := sdk.ToFeaturePolicyObjectType(v.(string))
	if err != nil {
		return sdk.FeaturePolicyObjectTypeListItem{}, err
	}
	return sdk.FeaturePolicyObjectTypeListItem{Value: objectType}, nil
}

func toFeaturePolicyPolicyDefinition(v string) (sdk.FeaturePolicyPolicyDefinitionRequest, error) {
	return *sdk.NewFeaturePolicyPolicyDefinitionRequest(v), nil
}
