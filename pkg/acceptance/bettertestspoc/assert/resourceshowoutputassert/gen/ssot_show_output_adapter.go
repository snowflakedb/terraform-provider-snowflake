package gen

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ShowOutputAssertionsFromSsot builds the SHOW or DESCRIBE output assertion model for one object.
// Columns become genhelpers.Field values, then MapToResourceShowOutputAssertion, the same mapper the reflected path uses.
func ShowOutputAssertionsFromSsot(obj ssot.Object, kind ssot.OutputKind) ResourceShowOutputAssertionsModel {
	return ModelFromSdkObjectDetails(showOutputDetailsFromSsot(obj, kind), nil, nil)
}

// showOutputSkipFields are the columns of one output that get no Has* assertion.
func showOutputSkipFields(g ssot.ShowOutputAssertGenerator, kind ssot.OutputKind) []*ssot.Attribute {
	if kind == ssot.DescribeOutput {
		return g.DescribeSkipFields
	}
	return g.ShowSkipFields
}

func showOutputDetailsFromSsot(obj ssot.Object, kind ssot.OutputKind) SdkObjectShowOutputDetails {
	skipped := showOutputSkipFields(ssot.ObjectGenerators(obj.Generators...).ShowOutputAssert, kind)
	fields := collections.Map(obj.OutputColumns(kind), func(col ssot.Column) genhelpers.Field {
		// A skipped column may have no Go type the generator can derive, such as a hand-written struct of the details.
		if slices.Contains(skipped, col.Attr) {
			return genhelpers.Field{Name: col.GoName()}
		}
		return col.Field(obj)
	})
	name := obj.OutputStruct(kind)
	dataSource := dataSourceMappingNormalized[name]
	if plural := obj.DataSourceAssertName(); plural != "" {
		dataSource = dataSourceDef{pluralName: plural}
	}
	reusedBase := ""
	if kind == ssot.ShowOutput && obj.ReusesBaseShowOutputAssertShow() {
		reusedBase = obj.ShowOutputAssertShowOwnerName()
	}
	return SdkObjectShowOutputDetails{
		dataSourceDef:   &dataSource,
		reusedBase:      reusedBase,
		enumCollections: enumCollections(obj, kind, skipped),
		SdkObjectDetails: genhelpers.SdkObjectDetails{
			IsDataSourceOutput: kind == ssot.DescribeOutput,
			SkipFields:         ssot.ColumnFieldNames(skipped),
			StructDetails:      genhelpers.StructDetails{Name: name, Fields: fields},
		},
	}
}

// enumCollections returns the lists and sets of enums among the columns, by Go field name.
func enumCollections(obj ssot.Object, kind ssot.OutputKind, skipped []*ssot.Attribute) map[string]enumCollection {
	var colls map[string]enumCollection
	for _, col := range obj.OutputColumns(kind) {
		if slices.Contains(skipped, col.Attr) {
			continue
		}
		view := col.View()
		if !view.IsEnumCollection() {
			continue
		}
		classified := ssot.ClassifyAttribute(obj, view)
		if classified.SdkKind != "enum" {
			continue
		}
		if colls == nil {
			colls = make(map[string]enumCollection)
		}
		colls[col.GoName()] = enumCollection{sdkType: classified.SdkType, ordered: view.Type == ssot.AttrList}
	}
	return colls
}
