package gen

import (
	"fmt"
	"slices"
	"strings"

	resourcemodelgen "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model/gen"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ModelFromSsotObject builds the model of one data source from the top-level attributes that ssot derives for it, the same ones
// that the data source generator reads, in alphabetical order like the reflected models.
func ModelFromSsotObject(obj ssot.Object) resourcemodelgen.ResourceConfigBuilderModel {
	attributes := collections.Map(obj.DataSourceTopLevelAttributes(), attributeModel)
	slices.SortFunc(attributes, func(a, b resourcemodelgen.ResourceConfigBuilderAttributeModel) int {
		return strings.Compare(a.JsonName, b.JsonName)
	})
	return resourcemodelgen.ResourceConfigBuilderModel{Name: obj.NamePlural, Attributes: attributes}
}

func attributeModel(attribute ssot.DataSourceAttribute) resourcemodelgen.ResourceConfigBuilderAttributeModel {
	model := resourcemodelgen.ResourceConfigBuilderAttributeModel{
		Name:         genhelpers.SanitizeAttributeName(attribute.Name),
		JsonName:     attribute.Name,
		MethodImport: "tfconfig",
	}
	switch attribute.Type {
	case ssot.AttrString:
		model.AttributeType, model.VariableMethod, model.OriginalType = "string", "StringVariable", schema.TypeString
	case ssot.AttrBool:
		model.AttributeType, model.VariableMethod, model.OriginalType = "bool", "BoolVariable", schema.TypeBool
	case ssot.AttrList:
		// The With method of a block is hand-written in the ext file.
		model.OriginalType = schema.TypeList
	default:
		panic(fmt.Sprintf("data source attribute %q has unsupported type %q", attribute.Name, attribute.Type))
	}
	return model
}
