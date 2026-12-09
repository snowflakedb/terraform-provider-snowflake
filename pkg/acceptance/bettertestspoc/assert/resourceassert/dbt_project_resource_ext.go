package resourceassert

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasFrom asserts the from block: the option of the source kind holds the source, and the other three options are empty.
func (d *DbtProjectResourceAssert) HasFrom(source sdk.DbtProjectSource) *DbtProjectResourceAssert {
	options := map[sdk.DbtProjectSourceKind]string{
		sdk.DbtProjectSourceKindStage:         "stage",
		sdk.DbtProjectSourceKindGitRepository: "git_repository",
		sdk.DbtProjectSourceKindWorkspace:     "workspace",
		sdk.DbtProjectSourceKindDbtProject:    "dbt_project",
	}
	option, ok := options[source.Kind]
	if !ok {
		panic(fmt.Sprintf("unsupported dbt project source kind: %q", source.Kind))
	}

	d.ValueSet("from.#", "1")
	for kind, name := range options {
		if kind != source.Kind {
			d.ValueSet(fmt.Sprintf("from.0.%s.#", name), "0")
		}
	}
	prefix := fmt.Sprintf("from.0.%s.0.", option)
	d.ValueSet(fmt.Sprintf("from.0.%s.#", option), "1")
	d.ValueSet(prefix+"id", source.Id.FullyQualifiedName())
	if source.Kind == sdk.DbtProjectSourceKindWorkspace || source.Kind == sdk.DbtProjectSourceKindDbtProject {
		d.ValueSet(prefix+"version", source.Version)
	}
	d.ValueSet(prefix+"path", source.Path)
	return d
}
