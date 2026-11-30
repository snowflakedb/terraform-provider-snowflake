package resources

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	dataMovementRuleCreateExt      = PreviewFeatureCreateContextWrapper(string(previewfeatures.DataMovementRuleResource), TrackingCreateWrapper(resources.DataMovementRule, CreateDataMovementRule))
	dataMovementRuleReadExt        = PreviewFeatureReadContextWrapper(string(previewfeatures.DataMovementRuleResource), TrackingReadWrapper(resources.DataMovementRule, ReadDataMovementRuleFunc(true)))
	dataMovementRuleUpdateExt      = PreviewFeatureUpdateContextWrapper(string(previewfeatures.DataMovementRuleResource), TrackingUpdateWrapper(resources.DataMovementRule, UpdateDataMovementRule))
	dataMovementRuleDescriptionExt = docs.WithPreviewFeatureMark() + "Resource used to manage data movement rules. For more information, check [data movement rule documentation](https://docs.snowflake.com/en/sql-reference/sql/create-data-movement-rule)."
	dataMovementRuleImporterExt    = &schema.ResourceImporter{
		StateContext: TrackingImportWrapper(resources.DataMovementRule, ImportDataMovementRule),
	}
)
