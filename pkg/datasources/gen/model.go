package gen

import (
	"log"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

type DataSourceModel struct {
	Name       string
	NamePlural string
	// ObjectType is the object words of SHOW PARAMETERS FOR. ShowSql, ShowDoc and DescribeSql come from the SDK config.
	ObjectType          string
	ShowSql             string
	ShowDoc             string
	DescribeSql         string
	DescribeDetailsName string
	PreviewFeature      bool
	// ParametersAcrossLevels is set when the parameters of the data source cover the levels of more than one variant.
	ParametersAcrossLevels bool
	// ParametersPackage is the package of the parameters schema and mapper of the object, see ssot.Object.ParametersSchemaPackage.
	ParametersPackage string
	Filters           ssot.DataSourceFilters
	Describe          ssot.DataSourceDescribe
	Hooks             ssot.DataSourceHooks
	Additional        ssot.DataSourceGenerator
	*genhelpers.PreambleModel
}

func (m DataSourceModel) Prefix() string {
	return genhelpers.FirstLetterLowercase(m.NamePlural)
}

// ResultName is the attribute that holds the list of results.
func (m DataSourceModel) ResultName() string {
	return genhelpers.ToSnakeCase(m.NamePlural)
}

func (m DataSourceModel) DescribeSchemaName() string {
	if m.Describe.ResultName != "" {
		return m.Describe.ResultName
	}
	if m.DescribeDetailsName != "" {
		return m.DescribeDetailsName
	}
	return m.Name + "Details"
}

// ResultSources lists the commands whose output the result holds, for the description.
func (m DataSourceModel) ResultSources() string {
	sources := []string{"SHOW"}
	if m.Hooks.DescribeOutputSchema.Present {
		sources = append(sources, "DESCRIBE")
	}
	if m.Hooks.ParametersOutputSchema.Present {
		sources = append(sources, "SHOW PARAMETERS")
	}
	switch len(sources) {
	case 1:
		return sources[0]
	case 2:
		return sources[0] + " and " + sources[1]
	default:
		return strings.Join(sources[:len(sources)-1], ", ") + ", and " + sources[len(sources)-1]
	}
}

// ResultDescription is the description of the result list. A list that holds only SHOW output has no details to aggregate.
func (m DataSourceModel) ResultDescription() string {
	if !m.Hooks.DescribeOutputSchema.Present && !m.Hooks.ParametersOutputSchema.Present {
		return "Holds the output of SHOW " + m.ShowSql + "."
	}
	return "Holds the aggregated output of all " + genhelpers.CamelToWords(m.Name) + " details queries."
}

// ParametersSchemaPackage is the package of the parameters schema and mapper. The union across levels is hand-written in schemas.
func (m DataSourceModel) ParametersSchemaPackage() string {
	if m.ParametersAcrossLevels || m.ParametersPackage == "" {
		return "schemas"
	}
	return m.ParametersPackage
}

// ParametersSchemaExpr is the schema of the parameters block. Across levels it is the hand-written union of all of them.
func (m DataSourceModel) ParametersSchemaExpr() string {
	if m.ParametersAcrossLevels {
		return m.ParametersSchemaPackage() + ".ShowAll" + m.Name + "ParametersSchema()"
	}
	return m.ParametersSchemaPackage() + ".Show" + m.Name + "ParametersSchema"
}

func (m DataSourceModel) ParametersMapperName() string {
	if m.ParametersAcrossLevels {
		return "All" + m.Name + "ParametersToSchema"
	}
	return m.Name + "ParametersToSchema"
}

func additionalDescriptionArg(additional string) string {
	if additional == "" {
		return ""
	}
	return ", " + strconv.Quote(additional)
}

func (m DataSourceModel) AdditionalShowOutputArg() string {
	return additionalDescriptionArg(m.Additional.AdditionalShowOutputDescription)
}

func (m DataSourceModel) AdditionalDescribeOutputArg() string {
	return additionalDescriptionArg(m.Additional.AdditionalDescribeOutputDescription)
}

func (m DataSourceModel) AdditionalParametersOutputArg() string {
	return additionalDescriptionArg(m.Additional.AdditionalParametersOutputDescription)
}

// UsesDiagnostics is true when a hand-written step can report warnings through the diagnostics of the read.
func (m DataSourceModel) UsesDiagnostics() bool {
	for _, hook := range []ssot.DataSourceHook{m.Hooks.ShowInSdk, m.Hooks.DescribeInSdk, m.Hooks.ShowParametersInSdk, m.Hooks.ItemExtra} {
		if hook.Present && !hook.Generate {
			return true
		}
	}
	return false
}

func (m DataSourceModel) HasFilters() bool {
	f := m.Filters
	return f.Like || f.StartsWith || f.Limit || f.On != ssot.DataSourceOnNone || f.Terse || f.History || f.In != ssot.DataSourceInNone
}

func ModelFromInputObject(input DataSourceObject, preamble *genhelpers.PreambleModel, _ *log.Logger) DataSourceModel {
	sdkConfig := input.SdkConfig()
	// An ext describe has no SDK DESCRIBE config, and the with_describe description still names the object.
	if sdkConfig.DescribeSql == "" {
		sdkConfig.DescribeSql = input.ObjectType()
	}
	return DataSourceModel{
		Name:                   input.Name,
		NamePlural:             input.NamePlural,
		ObjectType:             input.ObjectType(),
		ShowSql:                sdkConfig.ShowSql,
		ShowDoc:                sdkConfig.ShowDoc,
		DescribeSql:            sdkConfig.DescribeSql,
		DescribeDetailsName:    input.DescribeDetailsName,
		PreviewFeature:         input.PreviewFeature,
		ParametersAcrossLevels: input.ParametersAcrossLevels(),
		ParametersPackage:      input.ParametersSchemaPackage(),
		Filters:                input.DataSourceFilters(),
		Describe:               input.DataSourceDescribe(),
		Hooks:                  input.EffectiveDataSourceHooks(),
		Additional:             ssot.ObjectGenerators(input.Generators...).DataSource,
		PreambleModel:          preamble,
	}
}
