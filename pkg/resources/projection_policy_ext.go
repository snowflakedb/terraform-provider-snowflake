package resources

import (
	"context"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// SHOW does not return body. Import reads it from DESCRIBE after the generated show import.
func importProjectionPolicy(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	data, err := ImportProjectionPolicy(ctx, d, meta)
	if err != nil {
		return nil, err
	}
	id, err := sdk.ParseSchemaObjectIdentifier(d.Id())
	if err != nil {
		return nil, err
	}
	details, err := meta.(*provider.Context).Client.ProjectionPolicies.Describe(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := d.Set("body", details.Body); err != nil {
		return nil, err
	}
	return data, nil
}

func projectionPolicySetDescribeOutputExt(d *schema.ResourceData, _ sdk.SchemaObjectIdentifier, details *sdk.ProjectionPolicyDetails, describeErr error, _ bool) error {
	if describeErr != nil {
		return describeErr
	}
	return d.Set("body", details.Body)
}

func projectionPolicyAfterSetFieldsNotSetByReadExt(_ context.Context, d *schema.ResourceData, _ any, _ sdk.SchemaObjectIdentifier, projectionPolicy *sdk.ProjectionPolicy, _ bool) error {
	return d.Set("comment", projectionPolicy.Comment)
}
