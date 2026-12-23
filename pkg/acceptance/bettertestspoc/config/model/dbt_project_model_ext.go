package model

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func DbtProjectFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
	from sdk.DbtProjectSource,
) *DbtProjectModel {
	return DbtProject(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), from)
}

// WithFrom writes the from block with the arm that matches the kind of the source.
func (d *DbtProjectModel) WithFrom(source sdk.DbtProjectSource) *DbtProjectModel {
	switch source.Kind {
	case sdk.DbtProjectSourceKindStage:
		return d.WithFromStage(source.Id, source.Path)
	case sdk.DbtProjectSourceKindGitRepository:
		return d.WithFromGitRepository(source.Id, source.Path)
	case sdk.DbtProjectSourceKindWorkspace:
		return d.WithFromWorkspace(source.Id, source.Version, source.Path)
	case sdk.DbtProjectSourceKindDbtProject:
		return d.WithFromDbtProject(source.Id, source.Version, source.Path)
	default:
		panic(fmt.Sprintf("unsupported dbt project source kind: %q", source.Kind))
	}
}
