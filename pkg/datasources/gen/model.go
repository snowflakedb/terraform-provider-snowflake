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
	// FilterAttributes and SwitchAttributes are the top-level attributes that the filters and the switches schemas hold.
	FilterAttributes []ssot.DataSourceAttribute
	SwitchAttributes []ssot.DataSourceAttribute
	Filters          ssot.DataSourceFilters
	Describe         ssot.DataSourceDescribe
	Hooks            ssot.DataSourceHooks
	Additional       ssot.DataSourceGenerator
	// ProviderRegistration is registration.Production or registration.Acceptance. Empty leaves the constructor unregistered.
	ProviderRegistration string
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

// ParametersSchemaExpr is the schema of the parameters block. Across levels it is the union of all of them.
func (m DataSourceModel) ParametersSchemaExpr() string {
	if m.ParametersAcrossLevels {
		return "parameterschemas.ShowAll" + m.Name + "ParametersSchema()"
	}
	return "parameterschemas.Show" + m.Name + "ParametersSchema"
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
	return len(m.FilterAttributes) > 0
}

// FilterSchemaExpr is the Go expression of the schema of a filter attribute. The attribute names come from ssot.
func (m DataSourceModel) FilterSchemaExpr(name string) string {
	switch name {
	case "like":
		return "likeSchema"
	case "in":
		switch m.Filters.In {
		case ssot.DataSourceInPlain:
			return "inSchema"
		case ssot.DataSourceInExtended:
			return "extendedInSchema"
		case ssot.DataSourceInExtendedWithoutSchema:
			return "extendedInWithoutSchemaSchema"
		}
	case "on":
		switch m.Filters.On {
		case ssot.DataSourceOnPlain:
			return "onSchema"
		case ssot.DataSourceOnWithApplication:
			return "onWithApplicationSchema"
		}
	case "starts_with":
		return "startsWithSchema"
	case "limit":
		return "limitFromSchema"
	case "terse":
		return "terseSchema"
	case "history":
		return "historySchema"
	}
	panic("data source " + m.Name + " has no schema for the filter " + name)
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
		Filters:                input.DataSourceFilters(),
		FilterAttributes:       input.DataSourceFilterAttributes(),
		SwitchAttributes:       input.DataSourceSwitchAttributes(),
		Describe:               input.DataSourceDescribe(),
		Hooks:                  input.EffectiveDataSourceHooks(),
		Additional:             ssot.ObjectGenerators(input.Generators...).DataSource,
		ProviderRegistration:   ssot.ObjectGenerators(input.Generators...).DataSource.ProviderRegistration.RegistrationIdent(),
		PreambleModel:          preamble,
	}
}
