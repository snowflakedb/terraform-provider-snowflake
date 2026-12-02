package gen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// schemaManualAndListFields are the schema options of one output: the columns that keep a hand-written mapping, and the
// set columns that stay TypeList.
func schemaManualAndListFields(g ssot.SchemaGenerator, kind ssot.OutputKind) (manual, list []*ssot.Attribute) {
	if kind == ssot.DescribeOutput {
		return g.DescribeManualFields, g.DescribeListFields
	}
	return g.ShowManualFields, g.ShowListFields
}

func showResultSchemaDetailsFromSsot(obj ssot.Object, kind ssot.OutputKind) ShowResultSchemaDetails {
	manual, list := schemaManualAndListFields(ssot.ObjectGenerators(obj.Generators...).Schema, kind)
	columns := obj.OutputColumns(kind)
	fields := make([]genhelpers.Field, 0, len(columns))
	var skip []string
	var overrides map[string]schema.ValueType
	for _, col := range columns {
		fields = append(fields, col.Field(obj))
		// TODO [next PRs]: skip a column marked Sensitive too. The SDK ignores Sensitive on a field of show_output and describe_output.
		if col.Attr.SkipInSchema {
			skip = append(skip, col.OutputKey())
			continue
		}
		// The mapper sees only the SDK slice, so a set column needs an explicit override.
		// Manual and list-kept columns are left to the mapper.
		if col.View().Type == ssot.AttrSet && !slices.Contains(list, col.Attr) && !slices.Contains(manual, col.Attr) {
			if overrides == nil {
				overrides = make(map[string]schema.ValueType)
			}
			overrides[col.OutputKey()] = schema.TypeSet
		}
	}
	return ShowResultSchemaDetails{
		IsDescribe:    kind == ssot.DescribeOutput,
		SkipFields:    skip,
		ManualFields:  outputKeys(manual),
		TypeOverrides: overrides,
		StructDetails: genhelpers.StructDetails{Name: obj.OutputStruct(kind), Fields: fields},
	}
}

// outputKeys are the show_output or describe_output keys of the columns of a schema option. Empty is nil.
func outputKeys(columns []*ssot.Attribute) []string {
	if len(columns) == 0 {
		return nil
	}
	return collections.Map(columns, (*ssot.Attribute).EffectiveOutputSchemaKey)
}

// propertyRowSchemaDetailsFromSsot is the DescribeRows schema used as a list element.
// The name is the plain DESCRIBE row, such as sdk.AuthenticationPolicyProperty. ValidateObject requires the rows.
func propertyRowSchemaDetailsFromSsot(obj ssot.Object) ShowResultSchemaDetails {
	fields := collections.Map(obj.PairedDescribeColumns(), func(attr *ssot.Attribute) genhelpers.Field {
		return ssot.Column{Attr: attr, Kind: ssot.DescribeOutput}.Field(obj)
	})
	return ShowResultSchemaDetails{
		UsedAsListEntry: true,
		StructDetails:   genhelpers.StructDetails{Name: "sdk." + obj.DescribePlainName(), Fields: fields},
	}
}

// stampSchemaNames copies SchemaName onto reflected fields. The index key is the SDK type name.
// A SchemaName whose Go field is missing from the struct panics.
func stampSchemaNames(details genhelpers.StructDetails, index map[string]map[string]string) genhelpers.StructDetails {
	byField := index[details.Name]
	if len(byField) == 0 {
		return details
	}
	found := make(map[string]struct{}, len(byField))
	for i := range details.Fields {
		schemaName, ok := byField[details.Fields[i].Name]
		if !ok {
			continue
		}
		details.Fields[i].SchemaName = schemaName
		found[details.Fields[i].Name] = struct{}{}
	}
	missing := make([]string, 0)
	for goName := range byField {
		if _, ok := found[goName]; !ok {
			missing = append(missing, goName)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		panic(fmt.Sprintf("%s: schema name for %s is not on the struct", details.Name, strings.Join(missing, ", ")))
	}
	return details
}
