package gen

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// FilterField is one entry of the object that a block filter helper sets.
type FilterField struct {
	Key      string
	Variable string
	Value    string
}

// FilterHelper is a generated With method that sets a block filter (in, on, limit) of a data source model.
type FilterHelper struct {
	Name      string
	Attribute string
	Params    string
	Fields    []FilterField
}

const (
	filterIn    = "In"
	filterOn    = "On"
	filterLimit = "Limit"

	accountObjectParam  = "sdk.AccountObjectIdentifier"
	databaseObjectParam = "sdk.DatabaseObjectIdentifier"
)

var (
	FilterEmptyIn              = FilterHelper{Name: "EmptyIn", Attribute: filterIn}
	FilterInDatabase           = identifierFilter("InDatabase", filterIn, "database", "databaseId", accountObjectParam, "Name()")
	FilterInSchema             = identifierFilter("InSchema", filterIn, "schema", "schemaId", databaseObjectParam, "FullyQualifiedName()")
	FilterInAccount            = accountFilter("InAccount", filterIn)
	FilterInApplication        = identifierFilter("InApplication", filterIn, "application", "applicationId", accountObjectParam, "Name()")
	FilterInApplicationPackage = identifierFilter("InApplicationPackage", filterIn, "application_package", "applicationPackageId", accountObjectParam, "Name()")

	FilterEmptyOn       = FilterHelper{Name: "EmptyOn", Attribute: filterOn}
	FilterOnAccount     = accountFilter("OnAccount", filterOn)
	FilterOnUser        = identifierFilter("OnUser", filterOn, "user", "userId", accountObjectParam, "Name()")
	FilterOnApplication = identifierFilter("OnApplication", filterOn, "application", "applicationId", accountObjectParam, "Name()")

	FilterLimit = FilterHelper{
		Name:      "Limit",
		Attribute: filterLimit,
		Params:    "rows int",
		Fields:    []FilterField{{Key: "rows", Variable: "IntegerVariable", Value: "rows"}},
	}
	FilterRowsAndFrom = FilterHelper{
		Name:      "RowsAndFrom",
		Attribute: filterLimit,
		Params:    "rows int, from string",
		Fields: []FilterField{
			{Key: "rows", Variable: "IntegerVariable", Value: "rows"},
			{Key: "from", Variable: "StringVariable", Value: "from"},
		},
	}
)

func identifierFilter(name, attribute, key, param, paramType, accessor string) FilterHelper {
	return FilterHelper{
		Name:      name,
		Attribute: attribute,
		Params:    param + " " + paramType,
		Fields:    []FilterField{{Key: key, Variable: "StringVariable", Value: param + "." + accessor}},
	}
}

func accountFilter(name, attribute string) FilterHelper {
	return FilterHelper{
		Name:      name,
		Attribute: attribute,
		Fields:    []FilterField{{Key: "account", Variable: "BoolVariable", Value: "true"}},
	}
}

// FilterHelpersFor are the helpers of the block filters that ssot derives for a data source.
// The InAccount kind is a plain attribute, so its setter comes with the attributes.
func FilterHelpersFor(filters ssot.DataSourceFilters) []FilterHelper {
	var helpers []FilterHelper
	switch filters.In {
	case ssot.DataSourceInPlain:
		helpers = append(helpers, FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterInAccount)
	case ssot.DataSourceInExtended:
		helpers = append(helpers, FilterEmptyIn, FilterInDatabase, FilterInSchema, FilterInAccount, FilterInApplication, FilterInApplicationPackage)
	case ssot.DataSourceInExtendedWithoutSchema:
		helpers = append(helpers, FilterEmptyIn, FilterInDatabase, FilterInAccount, FilterInApplication, FilterInApplicationPackage)
	}
	switch filters.On {
	case ssot.DataSourceOnPlain:
		helpers = append(helpers, FilterEmptyOn, FilterOnAccount, FilterOnUser)
	case ssot.DataSourceOnWithApplication:
		helpers = append(helpers, FilterEmptyOn, FilterOnAccount, FilterOnApplication)
	}
	if filters.Limit {
		helpers = append(helpers, FilterLimit, FilterRowsAndFrom)
	}
	return helpers
}
