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
	model := modelFromParameters(obj.Name, defs.ParameterDefsForLevel(obj.ParameterLevel()))
	model.PreambleModel = preamble
	return model
}

func modelFromParameters(name string, parameters []ssot.ParameterDef) ParametersSchemaModel {
	return ParametersSchemaModel{
		Name: name,
		Parameters: collections.Map(parameters, func(p ssot.ParameterDef) ParameterModel {
			return ParameterModel{FieldName: p.FieldName(), SqlName: p.SqlName}
		}),
	}
}
