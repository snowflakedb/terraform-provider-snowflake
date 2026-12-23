//go:build exclude

package main

import (
	"text/template"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/testint/gen"
)

const (
	name    = "sdk integration tests"
	version = "0.1.0"
)

func main() {
	genhelpers.NewGenerator(
		genhelpers.NewPreambleModel(name, version),
		gen.GetAllObjects,
		gen.ModelFromInputObject,
		integrationTestsFilename,
		[]*template.Template{gen.IntegrationTestsTemplate},
	).
		WithDescription("Generate SDK integration tests from the SSOT.").
		WithMakefileCommandPart("sdk-integration-tests").
		RunAndHandleOsReturn()
}

func integrationTestsFilename(_ ssot.Object, model gen.Model) string {
	return genhelpers.ToSnakeCase(model.NamePlural) + "_integration_gen_test.go"
}
