package gen

import (
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// ParametersSchemaInput is the object a parameters schema is generated for: its name and the parameters of the schema, from
// the ssot catalog. AcrossVariants are the parameters of the object and of all its variants.
type ParametersSchemaInput struct {
	Name           string
	Parameters     []ssot.ParameterDef
	AcrossVariants []ssot.ParameterDef
}

func (i ParametersSchemaInput) ObjectName() string { return i.Name }

type ParametersSchemaModel struct {
	Name       string
	Parameters []ParameterModel
	// AcrossVariants are the parameters of the object and of all its variants. It is set only when they are more than the
	// parameters of the object, as for the base whose data source reports every variant.
	AcrossVariants []ParameterModel

	*genhelpers.PreambleModel
}

type ParameterModel struct {
	FieldName string
	SqlName   string
}

func (m ParametersSchemaModel) Prefix() string {
	return genhelpers.FirstLetterLowercase(m.Name)
}

// GetAllObjects are the objects of the legacy definitions, which are not ssot-defined yet, and the ssot objects that opt in
// with WithParametersSchema() and have parameters at their level.
func GetAllObjects() []ParametersSchemaInput {
	return mergeInputs(legacyInputs(), ssotInputs())
}

// mergeInputs fails when an object that moved to ssot is still in the legacy definitions.
func mergeInputs(legacy, adapted []ParametersSchemaInput) []ParametersSchemaInput {
	return ssot.MergeByName(legacy, adapted, ParametersSchemaInput.ObjectName, "parameters schema")
}

func ssotInputs() []ParametersSchemaInput {
	objects := defs.SelectObjects(
		func(g ssot.Generators) bool { return g.ParametersSchema.Enabled },
		func(obj ssot.Object) bool { return len(defs.ParameterDefsForLevel(obj.ParameterLevel())) > 0 },
	)
	return collections.Map(objects, func(obj ssot.Object) ParametersSchemaInput {
		return ParametersSchemaInput{
			Name:           obj.Name,
			Parameters:     defs.ParameterDefsForLevel(obj.ParameterLevel()),
			AcrossVariants: defs.ShowParameters(obj, defs.VariantsOf(obj)),
		}
	})
}

func ModelFromInput(input ParametersSchemaInput, preamble *genhelpers.PreambleModel, _ *log.Logger) ParametersSchemaModel {
	model := modelFromParameters(input.Name, input.Parameters, input.AcrossVariants)
	model.PreambleModel = preamble
	return model
}

func modelFromParameters(name string, own, acrossVariants []ssot.ParameterDef) ParametersSchemaModel {
	model := ParametersSchemaModel{Name: name, Parameters: parameterModels(own)}
	if len(acrossVariants) > len(own) {
		model.AcrossVariants = parameterModels(acrossVariants)
	}
	return model
}

func parameterModels(parameters []ssot.ParameterDef) []ParameterModel {
	return collections.Map(parameters, func(p ssot.ParameterDef) ParameterModel {
		return ParameterModel{FieldName: p.FieldName(), SqlName: p.SqlName}
	})
}
