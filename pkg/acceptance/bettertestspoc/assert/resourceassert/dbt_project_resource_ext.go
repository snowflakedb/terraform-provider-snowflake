package resourceassert

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasFrom asserts the from block: the arm of the source kind holds the source, and the other arms are empty.
func (d *DbtProjectResourceAssert) HasFrom(source sdk.DbtProjectSource) *DbtProjectResourceAssert {
	switch source.Kind {
	case sdk.DbtProjectSourceKindStage:
		return d.HasFromStage(source.Id, source.Path)
	case sdk.DbtProjectSourceKindGitRepository:
		return d.HasFromGitRepository(source.Id, source.Path)
	case sdk.DbtProjectSourceKindWorkspace:
		return d.HasFromWorkspace(source.Id, source.Version, source.Path)
	case sdk.DbtProjectSourceKindDbtProject:
		return d.HasFromDbtProject(source.Id, source.Version, source.Path)
	default:
		panic(fmt.Sprintf("unsupported dbt project source kind: %q", source.Kind))
	}
}
