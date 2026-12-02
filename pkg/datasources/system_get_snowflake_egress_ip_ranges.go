package datasources

import (
	"context"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/datasources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var systemGetSnowflakeEgressIpRangesSchema = map[string]*schema.Schema{
	"ip_ranges": {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Holds the output of SYSTEM$GET_SNOWFLAKE_EGRESS_IP_RANGES. Add the ranges to the allowlists of external endpoints that Snowflake connects to. Timestamps are in RFC 3339; `effective` is the time before which a range should be allowlisted. `published` and `usage` are returned with the extended output (Azure by default).",
		Elem: &schema.Resource{
			Schema: schemas.SnowflakeEgressIpRangeSchema,
		},
	},
}

func SystemGetSnowflakeEgressIpRanges() *schema.Resource {
	return &schema.Resource{
		ReadContext: PreviewFeatureReadWrapper(string(previewfeatures.SystemGetSnowflakeEgressIpRangesDatasource), TrackingReadWrapper(datasources.SystemGetSnowflakeEgressIpRanges, ReadSystemGetSnowflakeEgressIpRanges)),
		Schema:      systemGetSnowflakeEgressIpRangesSchema,
		Description: docs.WithPreviewFeatureMark() +
			"Data source used to get the Snowflake egress IP ranges with [`SYSTEM$GET_SNOWFLAKE_EGRESS_IP_RANGES`](https://docs.snowflake.com/en/sql-reference/functions/system_get_snowflake_egress_ip_ranges). " +
			"Use the ranges to allowlist Snowflake on external endpoints, such as firewalls, Git servers, and cloud storage. The ranges are regional, shared between accounts, and expire.",
	}
}

func ReadSystemGetSnowflakeEgressIpRanges(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	ranges, err := client.SystemFunctions.GetSnowflakeEgressIpRanges(ctx)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId("system_get_snowflake_egress_ip_ranges_read")

	flattened := collections.Map(ranges.Ranges, func(r sdk.SnowflakeEgressIpRange) map[string]any {
		return schemas.SnowflakeEgressIpRangeToSchema(&r)
	})
	if err := d.Set("ip_ranges", flattened); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
