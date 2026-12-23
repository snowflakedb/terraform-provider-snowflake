package gen

import (
	"embed"
	"strings"
	"text/template"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

//go:embed templates/sub_templates/*.tmpl
var subTemplatesFS embed.FS

var (
	//go:embed templates/integration_tests.tmpl
	integrationTestsTemplateContent string
	IntegrationTestsTemplate        *template.Template
)

func init() {
	subTemplates := template.New("subTemplates").Funcs(template.FuncMap{
		"Join":                 strings.Join,
		"FirstLetterLowercase": genhelpers.FirstLetterLowercase,
		"SnakeCase":            genhelpers.ToSnakeCase,
	})
	genhelpers.ParseSubTemplates(subTemplates, subTemplatesFS, "templates/sub_templates")
	IntegrationTestsTemplate = template.Must(subTemplates.New("integrationTests").Parse(integrationTestsTemplateContent))
}
