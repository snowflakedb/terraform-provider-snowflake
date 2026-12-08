package resources

import (
	"context"
	"errors"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// The attributes that Read writes only through the external changes are imported with the Snowflake value in enforcing mode and
// with the unset value in permissive mode. FROM is required, so both modes import the source location of the live version.
func dbtProjectSetFieldsNotSetByReadExt(d *schema.ResourceData, id sdk.SchemaObjectIdentifier, dbtProject *sdk.DbtProject, importPermissiveMode bool) error {
	errs := errors.Join(
		d.Set("name", id.Name()),
		d.Set("database", id.DatabaseName()),
		d.Set("schema", id.SchemaName()),
		importStringAttribute(d, "dbt_version", importPermissiveMode, dbtProject.DbtVersion),
		importOptionalStringAttribute(d, "default_target", importPermissiveMode, dbtProject.DefaultTarget),
		importOptionalStringAttribute(d, "default_environment", importPermissiveMode, dbtProject.DefaultEnvironment),
		importBooleanStringAttribute(d, "auto_compile", importPermissiveMode, dbtProject.AutoCompile),
		importBooleanStringAttribute(d, "default_writeback", importPermissiveMode, dbtProject.DefaultWriteback),
	)
	if dbtProject.DefaultVersionSourceLocationUri != nil {
		errs = errors.Join(errs, d.Set("from", *dbtProject.DefaultVersionSourceLocationUri))
	}
	return errs
}

func toDbtProjectExternalAccessIntegrations(value any) (sdk.AccountObjectIdentifier, error) {
	return sdk.ParseAccountObjectIdentifier(value.(string))
}

// ALTER ... SET has no FROM, so a changed source location is deployed with ALTER ... DEPLOY FROM.
func dbtProjectBeforeAlterExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.SchemaObjectIdentifier) diag.Diagnostics {
	if !d.HasChange("from") {
		return nil
	}
	if err := meta.(*provider.Context).Client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequest(id, d.Get("from").(string))); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

// The attributes that Snowflake defaults are compared with show_output, and the integrations are read from SHOW,
// because the generated external changes do not handle a set.
func dbtProjectHandleExternalChangesExt(d *schema.ResourceData, dbtProject *sdk.DbtProject, withExternalChangesMarking bool) error {
	if !withExternalChangesMarking {
		return nil
	}
	_, defaultTarget := optionalStringOutputMapping(dbtProject.DefaultTarget)
	_, defaultEnvironment := optionalStringOutputMapping(dbtProject.DefaultEnvironment)
	return errors.Join(
		handleExternalChangesToObjectInShow(d,
			outputMapping{"dbt_version", "dbt_version", dbtProject.DbtVersion, dbtProject.DbtVersion, nil},
			outputMapping{"default_target", "default_target", defaultTarget, defaultTarget, nil},
			outputMapping{"default_environment", "default_environment", defaultEnvironment, defaultEnvironment, nil},
			outputMapping{"default_writeback", "default_writeback", dbtProject.DefaultWriteback, booleanStringFromBool(dbtProject.DefaultWriteback), nil},
			outputMapping{"auto_compile", "auto_compile", dbtProject.AutoCompile, booleanStringFromBool(dbtProject.AutoCompile), nil},
		),
		d.Set("external_access_integrations", collections.Map(dbtProject.ExternalAccessIntegrations, sdk.AccountObjectIdentifier.Name)),
	)
}
