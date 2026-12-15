package ssot

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"

// DataSourceAttribute is one top-level attribute of the generated data source.
type DataSourceAttribute struct {
	Name string
	Type AttributeType
}

// DataSourceResultName is the attribute that holds the list of results.
func (obj Object) DataSourceResultName() string {
	return genhelpers.ToSnakeCase(obj.NamePlural)
}

// DataSourceFilterAttributes are the filter attributes of the generated data source, in the order of the schema.
func (obj Object) DataSourceFilterAttributes() []DataSourceAttribute {
	filters := obj.DataSourceFilters()
	var attributes []DataSourceAttribute
	add := func(name string, attributeType AttributeType) {
		attributes = append(attributes, DataSourceAttribute{Name: name, Type: attributeType})
	}
	if filters.Like {
		add("like", AttrString)
	}
	switch filters.In {
	case DataSourceInPlain, DataSourceInExtended, DataSourceInExtendedWithoutSchema:
		add("in", AttrList)
	case DataSourceInAccount:
		add("in_account", AttrString)
	}
	if filters.On != DataSourceOnNone {
		add("on", AttrList)
	}
	if filters.StartsWith {
		add("starts_with", AttrString)
	}
	if filters.Limit {
		add("limit", AttrList)
	}
	if filters.Terse {
		add("terse", AttrBool)
	}
	if filters.History {
		add("history", AttrBool)
	}
	return attributes
}

// DataSourceSwitchAttributes are the switches of the generated data source that add the DESCRIBE and SHOW PARAMETERS output.
// A switch exists when the SDK offers the output (a DESCRIBE with columns, SHOW PARAMETERS) and its step is not omitted.
func (obj Object) DataSourceSwitchAttributes() []DataSourceAttribute {
	hooks := obj.EffectiveDataSourceHooks()
	var attributes []DataSourceAttribute
	if obj.HasDataSourceDescribe() && hooks.DescribeInSdk.Present {
		attributes = append(attributes, DataSourceAttribute{Name: "with_describe", Type: AttrBool})
	}
	if obj.HasDataSourceParameters() && hooks.ShowParametersInSdk.Present {
		attributes = append(attributes, DataSourceAttribute{Name: "with_parameters", Type: AttrBool})
	}
	return attributes
}

// DataSourceTopLevelAttributes are all the top-level attributes of the generated data source: the filters, then the
// switches, then the list of results. The data source generator and the data source model builder both read them. An object
// whose filters or switches are hand-written, or that adds attributes, has attributes that are not known here, and
// WithDataSourceModel() rejects it.
func (obj Object) DataSourceTopLevelAttributes() []DataSourceAttribute {
	attributes := append(obj.DataSourceFilterAttributes(), obj.DataSourceSwitchAttributes()...)
	return append(attributes, DataSourceAttribute{Name: obj.DataSourceResultName(), Type: AttrList})
}
