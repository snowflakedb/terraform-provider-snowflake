package model

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func DbtProjectFromId(
	resourceName string,
	id sdk.SchemaObjectIdentifier,
	from sdk.DbtProjectSource,
) *DbtProjectModel {
	return DbtProject(resourceName, id.DatabaseName(), id.SchemaName(), id.Name(), from)
}

func (d *DbtProjectModel) WithExternalAccessIntegrations(integrations ...sdk.AccountObjectIdentifier) *DbtProjectModel {
	return d.WithExternalAccessIntegrationsValue(
		tfconfig.SetVariable(
			collections.Map(integrations, func(integration sdk.AccountObjectIdentifier) tfconfig.Variable {
				return tfconfig.StringVariable(integration.Name())
			})...,
		),
	)
}

// WithFrom writes the from block with the one option that matches the kind of the source.
func (d *DbtProjectModel) WithFrom(source sdk.DbtProjectSource) *DbtProjectModel {
	option := map[string]tfconfig.Variable{}
	var name string
	switch source.Kind {
	case sdk.DbtProjectSourceKindStage:
		name = "stage"
		option["id"] = tfconfig.StringVariable(source.Id.FullyQualifiedName())
	case sdk.DbtProjectSourceKindGitRepository:
		name = "git_repository"
		option["id"] = tfconfig.StringVariable(source.Id.FullyQualifiedName())
	case sdk.DbtProjectSourceKindWorkspace:
		name = "workspace"
		option["id"] = tfconfig.StringVariable(source.Id.FullyQualifiedName())
		option["version"] = tfconfig.StringVariable(source.Version)
	case sdk.DbtProjectSourceKindDbtProject:
		name = "dbt_project"
		option["id"] = tfconfig.StringVariable(source.Id.FullyQualifiedName())
		option["version"] = tfconfig.StringVariable(source.Version)
	default:
		panic(fmt.Sprintf("unsupported dbt project source kind: %q", source.Kind))
	}
	if source.Path != "" {
		option["path"] = tfconfig.StringVariable(source.Path)
	}
	return d.WithFromValue(tfconfig.ListVariable(tfconfig.MapVariable(map[string]tfconfig.Variable{
		name: tfconfig.ListVariable(tfconfig.MapVariable(option)),
	})))
}
