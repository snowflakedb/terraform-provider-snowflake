package gen

import (
	"fmt"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// withStringCollectionSetters marks the attributes of the resource that are listed in stringCollectionSetters.
func withStringCollectionSetters(model ResourceConfigBuilderModel, resource string) ResourceConfigBuilderModel {
	listed := stringCollectionSetters[resource]
	for i := range model.Attributes {
		model.Attributes[i].StringElem = slices.Contains(listed, model.Attributes[i].JsonName)
	}
	return model
}

// validateStringCollectionSetters rejects an entry that is not a list or set of plain strings of a resource schema, because the
// generated setter would not match it.
func validateStringCollectionSetters(schemas []genhelpers.ResourceSchemaDetails) {
	resources := make([]string, 0, len(stringCollectionSetters))
	for resource := range stringCollectionSetters {
		resources = append(resources, resource)
	}
	slices.Sort(resources)
	for _, resource := range resources {
		index := slices.IndexFunc(schemas, func(details genhelpers.ResourceSchemaDetails) bool { return details.Name == resource })
		if index < 0 {
			panic(fmt.Sprintf("string collection setters name the unknown resource %q", resource))
		}
		for _, name := range stringCollectionSetters[resource] {
			attrIndex := slices.IndexFunc(schemas[index].Attributes, func(attr genhelpers.SchemaAttribute) bool { return attr.Name == name })
			if attrIndex < 0 {
				panic(fmt.Sprintf("string collection setters of %q name the unknown attribute %q", resource, name))
			}
			attr := schemas[index].Attributes[attrIndex]
			isCollection := attr.AttributeType == schema.TypeList || attr.AttributeType == schema.TypeSet
			if !isCollection || attr.AttributeSubType != schema.TypeString || legacySdkTypes.For(resource, name).SdkType != "" {
				panic(fmt.Sprintf("string collection setters of %q name %q, which is not a list or set of plain strings", resource, name))
			}
		}
	}
}
