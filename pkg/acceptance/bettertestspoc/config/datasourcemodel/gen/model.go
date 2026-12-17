package gen

import (
	"log"

	resourcemodelgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// DatasourceModel is the model builder of a data source with the helpers of its block filters.
type DatasourceModel struct {
	resourcemodelgen.ResourceConfigBuilderModel
	FilterHelpers []FilterHelper
}

func (m DatasourceModel) ObjectName() string { return m.Name }

// DatasourceModelBuilderModels are the models of the ssot-defined data sources that opt in with WithDataSourceModel(), and of the
// legacy ones that are not ssot-defined yet. It fails when a data source is in both.
func DatasourceModelBuilderModels() []DatasourceModel {
	legacy := collections.Map(GetDatasourceSchemaDetails(), func(details genhelpers.ResourceSchemaDetails) DatasourceModel {
		return DatasourceModel{ResourceConfigBuilderModel: resourcemodelgen.ModelFromResourceSchemaDetails(details, nil, log.Default())}
	})
	return mergeModels(legacy, ssotModels())
}

func mergeModels(legacy, adapted []DatasourceModel) []DatasourceModel {
	return ssot.MergeByName(legacy, adapted, DatasourceModel.ObjectName, "data source model builder")
}

func ssotModels() []DatasourceModel {
	objects := defs.SelectObjects(
		func(g ssot.Generators) bool { return g.DataSourceModel.Enabled && g.DataSource.Enabled },
		ssot.Object.SelectsForDataSource,
	)
	return collections.Map(objects, ModelFromSsotObject)
}

func WithPreamble(model DatasourceModel, preamble *genhelpers.PreambleModel, _ *log.Logger) DatasourceModel {
	model.PreambleModel = preamble
	return model
}
