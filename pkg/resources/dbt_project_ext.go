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
		source, err := sdk.ParseDbtProjectSource(*dbtProject.DefaultVersionSourceLocationUri, dbtProject.LastDeployedFrom)
		errs = errors.Join(errs, err)
		if err == nil {
			errs = errors.Join(errs, d.Set("from", dbtProjectFromToState(source)))
		}
	}
	return errs
}

func toDbtProjectExternalAccessIntegrations(value any) (sdk.AccountObjectIdentifier, error) {
	return sdk.ParseAccountObjectIdentifier(value.(string))
}

// ALTER ... SET has no FROM, so a changed source is deployed with ALTER ... DEPLOY FROM.
func dbtProjectBeforeAlterExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.SchemaObjectIdentifier) diag.Diagnostics {
	if !d.HasChange("from") {
		return nil
	}
	source, err := dbtProjectSourceFromConfig(d.Get("from").([]any))
	if err != nil {
		return diag.FromErr(err)
	}
	if err := meta.(*provider.Context).Client.DbtProjects.AlterDeploy(ctx, sdk.NewAlterDeployDbtProjectRequestFromSource(id, source)); err != nil {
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
	if err := dbtProjectHandleExternalChangesToFrom(d, dbtProject); err != nil {
		return err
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

// toDbtProjectFrom turns the from block into the location for FROM and DEPLOY FROM.
func toDbtProjectFrom(blocks []any) (string, error) {
	source, err := dbtProjectSourceFromConfig(blocks)
	if err != nil {
		return "", err
	}
	return source.String(), nil
}

// dbtProjectSourceFromConfig reads the one option that is set in the from block.
func dbtProjectSourceFromConfig(blocks []any) (sdk.DbtProjectSource, error) {
	if len(blocks) == 0 || blocks[0] == nil {
		return sdk.DbtProjectSource{}, errors.New("from has to be set")
	}
	from := blocks[0].(map[string]any)
	option := func(name string) map[string]any {
		if options, ok := from[name].([]any); ok && len(options) > 0 && options[0] != nil {
			return options[0].(map[string]any)
		}
		return nil
	}
	identifier := func(option map[string]any) (sdk.SchemaObjectIdentifier, error) {
		return sdk.ParseSchemaObjectIdentifier(option["id"].(string))
	}

	switch {
	case option("stage") != nil:
		stage := option("stage")
		id, err := identifier(stage)
		return sdk.NewDbtProjectStageSource(id, stage["path"].(string)), err
	case option("git_repository") != nil:
		repository := option("git_repository")
		id, err := identifier(repository)
		return sdk.NewDbtProjectGitRepositorySource(id, repository["path"].(string)), err
	case option("workspace") != nil:
		workspace := option("workspace")
		id, err := identifier(workspace)
		return sdk.NewDbtProjectWorkspaceSource(id, workspace["version"].(string), workspace["path"].(string)), err
	case option("dbt_project") != nil:
		dbtProject := option("dbt_project")
		id, err := identifier(dbtProject)
		return sdk.NewDbtProjectDbtProjectSource(id, dbtProject["version"].(string), dbtProject["path"].(string)), err
	default:
		return sdk.DbtProjectSource{}, errors.New("one of stage, git_repository, workspace, or dbt_project has to be set in from")
	}
}

// dbtProjectHandleExternalChangesToFrom writes the source that Snowflake reports to from when it differs from the one in the
// state, so a deployment made outside Terraform is planned back to the configured source.
func dbtProjectHandleExternalChangesToFrom(d *schema.ResourceData, dbtProject *sdk.DbtProject) error {
	if dbtProject.DefaultVersionSourceLocationUri == nil {
		return nil
	}
	actual, err := sdk.ParseDbtProjectSource(*dbtProject.DefaultVersionSourceLocationUri, dbtProject.LastDeployedFrom)
	if err != nil {
		return err
	}
	if configured, err := dbtProjectSourceFromConfig(d.Get("from").([]any)); err == nil && dbtProjectSourceMatches(configured, actual) {
		return nil
	}
	return d.Set("from", dbtProjectFromToState(actual))
}

// dbtProjectSourceMatches compares the kind, the identifier, and the path. Snowflake replaces the head and the last version of
// a workspace and of a dbt project with the version it resolves, and a project does not follow later versions, so a configured
// head or last matches any version. Any other version has to be the same.
func dbtProjectSourceMatches(configured sdk.DbtProjectSource, actual sdk.DbtProjectSource) bool {
	if configured.Kind != actual.Kind || configured.Id != actual.Id || configured.Path != actual.Path {
		return false
	}
	return configured.Version == actual.Version || configured.Version == "head" || configured.Version == "last"
}

// dbtProjectFromToState turns the source into the from block: the option of its kind is set and the other options are empty.
func dbtProjectFromToState(source sdk.DbtProjectSource) []any {
	option := map[string]any{"path": source.Path}
	var name string
	switch source.Kind {
	case sdk.DbtProjectSourceKindStage:
		name = "stage"
		option["id"] = source.Id.FullyQualifiedName()
	case sdk.DbtProjectSourceKindGitRepository:
		name = "git_repository"
		option["id"] = source.Id.FullyQualifiedName()
	case sdk.DbtProjectSourceKindWorkspace:
		name = "workspace"
		option["id"] = source.Id.FullyQualifiedName()
		option["version"] = source.Version
	case sdk.DbtProjectSourceKindDbtProject:
		name = "dbt_project"
		option["id"] = source.Id.FullyQualifiedName()
		option["version"] = source.Version
	}
	block := map[string]any{"stage": []any{}, "git_repository": []any{}, "workspace": []any{}, "dbt_project": []any{}}
	block[name] = []any{option}
	return []any{block}
}
