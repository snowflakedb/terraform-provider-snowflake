package resources

import (
	"context"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func maintenancePolicyDescribeInSdkExt(ctx context.Context, meta any, id sdk.SchemaObjectIdentifier) (*sdk.MaintenancePolicyDetails, error) {
	return meta.(*provider.Context).Client.MaintenancePolicies.DescribeDetails(ctx, id)
}
