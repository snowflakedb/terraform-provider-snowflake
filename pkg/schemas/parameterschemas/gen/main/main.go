//go:build exclude

package main

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas/parameterschemas/gen"
)

const (
	name    = "parameter schemas"
	version = "0.1.0"
)

func main() {
	genhelpers.NewGenerator(
		genhelpers.NewPreambleModel(name, version).
			WithImport("slices").
			WithImport("strings").
			WithImport("github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider").
			WithImport("github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas").
			WithImport("github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk").
			WithImport("github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"),
		gen.GetAllObjects,
		gen.ModelFromObject,
		getFilename,
		gen.AllTemplates,
	).
		WithDescription("Generate the schemas of the parameters blocks and their mappers.").
		WithMakefileCommandPart("parameter-schemas").
		RunAndHandleOsReturn()
}

func getFilename(_ ssot.Object, model gen.ParametersSchemaModel) string {
	return genhelpers.ToSnakeCase(model.Name) + "_gen.go"
}
