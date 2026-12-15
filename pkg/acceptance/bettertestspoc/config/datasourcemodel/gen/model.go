package gen

import (
	"log"

	resourcemodelgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// DatasourceModelBuilderModels are the models of the ssot-defined data sources that opt in with WithDataSourceModel(), and of the
// legacy ones that are not ssot-defined yet. It fails when a data source is in both.
func DatasourceModelBuilderModels() []resourcemodelgen.ResourceConfigBuilderModel {
	legacy := collections.Map(GetDatasourceSchemaDetails(), func(details genhelpers.ResourceSchemaDetails) resourcemodelgen.ResourceConfigBuilderModel {
		return resourcemodelgen.ModelFromResourceSchemaDetails(details, nil, log.Default())
	})
	return mergeModels(legacy, ssotModels())
}

func mergeModels(legacy, adapted []resourcemodelgen.ResourceConfigBuilderModel) []resourcemodelgen.ResourceConfigBuilderModel {
	return ssot.MergeByName(legacy, adapted, resourcemodelgen.ResourceConfigBuilderModel.ObjectName, "data source model builder")
}

func ssotModels() []resourcemodelgen.ResourceConfigBuilderModel {
	objects := defs.SelectObjects(
		func(g ssot.Generators) bool { return g.DataSourceModel.Enabled && g.DataSource.Enabled },
		ssot.Object.SelectsForDataSource,
	)
	return collections.Map(objects, ModelFromSsotObject)
}

func WithPreamble(model resourcemodelgen.ResourceConfigBuilderModel, preamble *genhelpers.PreambleModel, _ *log.Logger) resourcemodelgen.ResourceConfigBuilderModel {
	model.PreambleModel = preamble
	return model
}
