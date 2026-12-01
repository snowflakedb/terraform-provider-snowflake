package gen

import (
	"fmt"
	"log"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ResourceObject is an ssot object plus this generator's per-object part settings.
type ResourceObject struct {
	ssot.Object
	*genhelpers.ObjectGenerationSettings
}

// generationSettings enables the optional parameters file of an object whose parameters hooks it renders: the parameters
// schema, field names, create, changes, custom diff, or fields set from SHOW PARAMETERS. Every other object keeps the
// default parts.
func generationSettings(obj ssot.Object) *genhelpers.ObjectGenerationSettings {
	hooks := ssot.DefaultResourceExtHooks(obj.ResourceHooks...)
	parametersFile := []ssot.ResourceHook{
		hooks.ParametersAttributesSchema,
		hooks.ParametersOutputSchema,
		hooks.ParametersFieldNames,
		hooks.ApplyParametersCreate,
		hooks.ApplyParametersChanges,
		hooks.ParametersCustomDiff,
		hooks.SetParametersFields,
	}
	if !slices.ContainsFunc(parametersFile, func(hook ssot.ResourceHook) bool { return hook.Present }) {
		return nil
	}
	return &genhelpers.ObjectGenerationSettings{EnabledGenerationParts: []genhelpers.GenerationPartNamer{PartParameters}}
}

func GetAllObjects() []ResourceObject {
	if len(defs.All()) == 0 {
		log.Fatal("no object definitions registered")
	}
	fmt.Println("resource object definitions:")
	objects := defs.SelectObjects(func(g ssot.Generators) bool { return g.Resource.Enabled }, selectsForResource)
	out := make([]ResourceObject, 0, len(objects))
	for _, def := range objects {
		fmt.Printf(" - %s\n", def.Name)
		out = append(out, ResourceObject{
			Object:                   def,
			ObjectGenerationSettings: generationSettings(def),
		})
	}
	return out
}

// selectsForResource is the one filter of the resource generator: the object is a resource and has attributes.
func selectsForResource(obj ssot.Object) bool {
	return !obj.IsVariantBaseOnly() && len(obj.Attributes) > 0
}
