package resources

import (
	"context"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const functionAndProcedureSchemaVersion = 1

// functionAndProcedureStateUpgraders upgrades the state of all function and procedure resources from version 0.
// Setting type to cty.EmptyObject is a bit hacky, but it follows the other state upgraders in this package.
func functionAndProcedureStateUpgraders() []schema.StateUpgrader {
	return []schema.StateUpgrader{
		{
			Version: 0,
			Type:    cty.EmptyObject,
			Upgrade: functionAndProcedureShowOutputStateUpgrader,
		},
	}
}

// functionAndProcedureShowOutputStateUpgrader removes show_output from the state.
// Older versions stored show_output.external_access_integrations and show_output.secrets as strings,
// while they are lists now.
// show_output is computed only, so the next read fills it in again.
func functionAndProcedureShowOutputStateUpgrader(_ context.Context, rawState map[string]any, _ any) (map[string]any, error) {
	if rawState == nil {
		return rawState, nil
	}
	delete(rawState, ShowOutputAttributeName)
	return rawState, nil
}
