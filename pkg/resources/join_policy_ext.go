package resources

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	joinPolicyCreateExt      = PreviewFeatureCreateContextWrapper(string(previewfeatures.JoinPolicyResource), TrackingCreateWrapper(resources.JoinPolicy, CreateJoinPolicy))
	joinPolicyReadExt        = PreviewFeatureReadContextWrapper(string(previewfeatures.JoinPolicyResource), TrackingReadWrapper(resources.JoinPolicy, ReadJoinPolicyFunc(true)))
	joinPolicyUpdateExt      = PreviewFeatureUpdateContextWrapper(string(previewfeatures.JoinPolicyResource), TrackingUpdateWrapper(resources.JoinPolicy, UpdateJoinPolicy))
	joinPolicyDescriptionExt = docs.WithPreviewFeatureMark() + "Resource used to manage join policies. For more information, check [join policy documentation](https://docs.snowflake.com/en/sql-reference/sql/create-join-policy)."
	joinPolicyImporterExt    = &schema.ResourceImporter{
		StateContext: TrackingImportWrapper(resources.JoinPolicy, ImportJoinPolicy),
	}
)
