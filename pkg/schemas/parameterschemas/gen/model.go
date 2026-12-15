package gen

import (
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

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

// GetAllObjects are the objects that opt in with WithParametersSchema() and have parameters at their level.
func GetAllObjects() []ssot.Object {
	return defs.SelectObjects(
		func(g ssot.Generators) bool { return g.ParametersSchema.Enabled },
		func(obj ssot.Object) bool { return len(defs.ParameterDefsForLevel(obj.ParameterLevel())) > 0 },
	)
}

func ModelFromObject(obj ssot.Object, preamble *genhelpers.PreambleModel, _ *log.Logger) ParametersSchemaModel {
	model := modelFromParameters(obj.Name, defs.ParameterDefsForLevel(obj.ParameterLevel()), defs.ShowParameters(obj, defs.VariantsOf(obj)))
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
