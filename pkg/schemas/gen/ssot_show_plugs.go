package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ssotShowResultSchemaDetails is the SHOW and DESCRIBE schemas of the ssot objects, then the DESCRIBE row schemas used as
// list entries.
func ssotShowResultSchemaDetails() []ShowResultSchemaDetails {
	objects := defs.All()
	details := ssot.AdaptOutputs(objects, emitsSchema, showResultSchemaDetailsFromSsot)
	listEntries := collections.Filter(objects, func(obj ssot.Object) bool { return ssot.ObjectGenerators(obj.Generators...).Schema.UsedAsListEntry })
	return append(details, collections.Map(listEntries, propertyRowSchemaDetailsFromSsot)...)
}

// emitsSchema is the switch and the filter of the schema generator for one output. SHOW needs SHOW output columns and is
// left out when the object reuses the SHOW schema of its base (SchemaShowFromBase). DESCRIBE needs DESCRIBE output columns.
func emitsSchema(obj ssot.Object, kind ssot.OutputKind) bool {
	g := ssot.ObjectGenerators(obj.Generators...).Schema
	if kind == ssot.DescribeOutput {
		return g.Describe && obj.HasDescribeOutput()
	}
	return g.Show && obj.HasShowOutput() && !obj.ReusesBaseSchemaShow()
}
