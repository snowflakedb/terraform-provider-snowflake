//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

// dbtProjectState is what a test step expects: the values that Snowflake holds, and the configuration that the resource keeps in
// the state. A value that is not configured is empty, or "default" for a boolean string.
type dbtProjectState struct {
	id         sdk.SchemaObjectIdentifier
	source     dbtProjectTestSource
	comment    string
	dbtVersion string

	defaultTarget      string
	defaultEnvironment string
	integrations       []sdk.AccountObjectIdentifier
	autoCompile        bool
	defaultWriteback   bool

	// configured says which attributes the configuration of the step sets.
	configured dbtProjectConfigured
	// afterUnset says which optional strings were set earlier in the test. The state holds an empty string for them,
	// and it holds no value for a string that was never set.
	afterUnset dbtProjectUnset
}

type dbtProjectUnset struct {
	dbtVersion         bool
	defaultTarget      bool
	defaultEnvironment bool
}

func dbtProjectAllUnset() dbtProjectUnset {
	return dbtProjectUnset{true, true, true}
}

type dbtProjectConfigured struct {
	dbtVersion         bool
	defaultTarget      bool
	defaultEnvironment bool
	integrations       bool
	autoCompile        bool
	defaultWriteback   bool
	comment            bool
}

func dbtProjectAllConfigured() dbtProjectConfigured {
	return dbtProjectConfigured{true, true, true, true, true, true, true}
}

func dbtProjectLocationUri(id sdk.SchemaObjectIdentifier) string {
	return fmt.Sprintf("snow://dbt/%s.%s/versions/live/", id.SchemaId().FullyQualifiedName(), id.Name())
}

// dbtProjectTestSource is a source of a dbt project and what Snowflake returns for it: the location in SHOW and DESCRIBE, and whether
// last_deployed_from is filled, which it is after a deployment from a Git repository only.
type dbtProjectTestSource struct {
	source   sdk.DbtProjectSource
	location string
	git      bool
}

// dbtProjectStageTestSource puts a project in a new stage, in the path when there is one. Snowflake adds a trailing slash to a path.
func dbtProjectStageTestSource(t *testing.T, path string) dbtProjectTestSource {
	t.Helper()
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	testClient().DbtProjectPutSourceInPath(t, stage, path)
	source := sdk.NewDbtProjectStageSource(stage.ID(), path)
	return dbtProjectTestSource{source: source, location: dbtProjectTestLocation(source)}
}

// dbtProjectGitTestSource is a branch of a public repository. Snowflake does not read its content when the project is created
// without the compile.
func dbtProjectGitTestSource(t *testing.T, path string) dbtProjectTestSource {
	t.Helper()
	origin := testvars.ExampleGitRepositoryOrigin
	apiIntegrationId, apiIntegrationCleanup := testClient().ApiIntegration.CreateGitTokenWithAllowedOrigin(t, origin)
	t.Cleanup(apiIntegrationCleanup)
	repository, repositoryCleanup := testClient().GitRepository.Create(t, testClient().Ids.RandomSchemaObjectIdentifier(), origin, apiIntegrationId)
	t.Cleanup(repositoryCleanup)
	source := sdk.NewDbtProjectGitRepositorySource(repository.ID(), path)
	return dbtProjectTestSource{source: source, location: dbtProjectTestLocation(source), git: true}
}

// dbtProjectWorkspaceTestSource commits a project to a new workspace as version$2, because a new workspace has the empty version$1.
// The version of the returned source is the one given, and the location is the version that Snowflake resolves it to.
func dbtProjectWorkspaceTestSource(t *testing.T, version string, path string) (dbtProjectTestSource, sdk.SchemaObjectIdentifier) {
	t.Helper()
	workspaceId, workspaceCleanup := testClient().Workspace.Create(t)
	t.Cleanup(workspaceCleanup)
	testClient().DbtProjectCommitToWorkspace(t, workspaceId, "select 1 as id\n")
	return dbtProjectWorkspaceTestSourceOf(workspaceId, version, "version$2", path), workspaceId
}

func dbtProjectWorkspaceTestSourceOf(workspaceId sdk.SchemaObjectIdentifier, version string, resolvedVersion string, path string) dbtProjectTestSource {
	return dbtProjectTestSource{
		source:   sdk.NewDbtProjectWorkspaceSource(workspaceId, version, path),
		location: dbtProjectTestLocation(sdk.NewDbtProjectWorkspaceSource(workspaceId, resolvedVersion, path)),
	}
}

// dbtProjectExistingTestSource is the live version of a project that is deployed from a new stage.
func dbtProjectExistingTestSource(t *testing.T, path string) dbtProjectTestSource {
	t.Helper()
	stageSource := dbtProjectStageTestSource(t, "")
	project, cleanup := testClient().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequestFromSource(testClient().Ids.RandomSchemaObjectIdentifier(), stageSource.source).WithAutoCompile(false))
	t.Cleanup(cleanup)
	source := sdk.NewDbtProjectDbtProjectSource(project.ID(), "live", path)
	return dbtProjectTestSource{source: source, location: dbtProjectTestLocation(source)}
}

// dbtProjectTestLocation is the location that Snowflake returns for the source: the text as it was written, with a trailing slash
// after a path. A Git branch is not a path, and the location of a workspace and of a dbt project ends with the version.
func dbtProjectTestLocation(source sdk.DbtProjectSource) string {
	location := source.String()
	switch source.Kind {
	case sdk.DbtProjectSourceKindStage:
		if source.Path != "" {
			location += "/"
		}
	case sdk.DbtProjectSourceKindGitRepository:
		if strings.Count(source.Path, "/") > 1 {
			location += "/"
		}
	default:
		if source.Path != "" {
			location += "/"
		}
	}
	return location
}

func (s dbtProjectTestSource) create(t *testing.T, id sdk.SchemaObjectIdentifier) {
	t.Helper()
	_, cleanup := testClient().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequestFromSource(id, s.source).WithAutoCompile(false))
	t.Cleanup(cleanup)
}

func TestAcc_DbtProject_BasicUseCase(t *testing.T) {
	const (
		dbtVersion         = "1.10.15"
		defaultTarget      = "prod"
		defaultEnvironment = "dev"

		externalDbtVersion         = "1.9.4"
		externalDefaultTarget      = "dev"
		externalDefaultEnvironment = "prod"
	)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	renamedId := sdk.NewSchemaObjectIdentifier(id.DatabaseName(), id.SchemaName(), testClient().Ids.Alpha())
	comment := random.Comment()
	externalComment := random.Comment()

	source := dbtProjectStageTestSource(t, "")
	otherSource := dbtProjectStageTestSource(t, "")

	networkRule, networkRuleCleanup := testClient().NetworkRule.Create(t)
	t.Cleanup(networkRuleCleanup)
	integration1, integration1Cleanup := testClient().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integration1Cleanup)
	integration2, integration2Cleanup := testClient().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integration2Cleanup)
	integrations := []sdk.AccountObjectIdentifier{integration1, integration2}

	basic := model.DbtProjectFromId("t", id, source.source)
	withOptionals := model.DbtProjectFromId("t", id, source.source).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integrations...).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)
	deployedWithOptionals := model.DbtProjectFromId("t", id, otherSource.source).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integrations...).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)
	renamedWithOptionals := model.DbtProjectFromId("t", renamedId, otherSource.source).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integrations...).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)
	renamedBasic := model.DbtProjectFromId("t", renamedId, otherSource.source)
	renamedWithExplicitDefaults := model.DbtProjectFromId("t", renamedId, otherSource.source).
		WithAutoCompileBool(true).
		WithDefaultWritebackBool(true)
	ref := basic.ResourceReference()
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	optionals := func(id sdk.SchemaObjectIdentifier, from dbtProjectTestSource) dbtProjectState {
		return dbtProjectState{
			id:                 id,
			source:             from,
			comment:            comment,
			dbtVersion:         dbtVersion,
			defaultTarget:      defaultTarget,
			defaultEnvironment: defaultEnvironment,
			integrations:       integrations,
			autoCompile:        false,
			defaultWriteback:   false,
			configured:         dbtProjectAllConfigured(),
		}
	}
	defaults := func(id sdk.SchemaObjectIdentifier, from dbtProjectTestSource, afterUnset dbtProjectUnset) dbtProjectState {
		return dbtProjectState{id: id, source: from, autoCompile: true, defaultWriteback: true, afterUnset: afterUnset}
	}

	assertBasic := dbtProjectAssertions(t, ref, defaults(id, source, dbtProjectUnset{}))
	assertWithOptionals := dbtProjectAssertions(t, ref, optionals(id, source))
	assertDeployedWithOptionals := dbtProjectAssertions(t, ref, optionals(id, otherSource))
	assertRenamedWithOptionals := dbtProjectAssertions(t, ref, optionals(renamedId, otherSource))
	assertRenamedBasic := dbtProjectAssertions(t, ref, defaults(renamedId, otherSource, dbtProjectAllUnset()))
	// The difference to the value in show_output is suppressed, so the state keeps the default marker.
	assertRenamedWithExplicitDefaults := dbtProjectAssertions(t, ref, defaults(renamedId, otherSource, dbtProjectAllUnset()))

	externallyChanged := optionals(renamedId, otherSource)
	externallyChanged.comment = externalComment
	externallyChanged.dbtVersion = externalDbtVersion
	externallyChanged.defaultTarget = externalDefaultTarget
	externallyChanged.defaultEnvironment = externalDefaultEnvironment
	externallyChanged.integrations = integrations[:1]
	externallyChanged.autoCompile = true
	externallyChanged.defaultWriteback = true

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			// Create with only the required fields.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import with only the required fields configured in permissive mode. The plan after the import is empty.
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// Set the optional fields.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectChange(ref, "dbt_version", tfjson.ActionUpdate, nil, sdk.String(dbtVersion)),
						planchecks.ExpectChange(ref, "default_target", tfjson.ActionUpdate, nil, sdk.String(defaultTarget)),
						planchecks.ExpectChange(ref, "default_environment", tfjson.ActionUpdate, nil, sdk.String(defaultEnvironment)),
						planchecks.ExpectChange(ref, "auto_compile", tfjson.ActionUpdate, sdk.String("default"), sdk.String("false")),
						planchecks.ExpectChange(ref, "default_writeback", tfjson.ActionUpdate, sdk.String("default"), sdk.String("false")),
						planchecks.ExpectSetChange(ref, "external_access_integrations", tfjson.ActionUpdate, nil, collections.Map(integrations, sdk.AccountObjectIdentifier.Name)),
						planchecks.ExpectNoChangeOnField(ref, "from"),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import with the optional fields configured in enforcing mode. Import writes the Snowflake values.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedDbtProjectResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasFrom(source.source).
						HasCommentString(comment).
						HasDbtVersionString(dbtVersion).
						HasDefaultTargetString(defaultTarget).
						HasDefaultEnvironmentString(defaultEnvironment).
						HasAutoCompileBool(false).
						HasDefaultWritebackBool(false).
						HasExternalAccessIntegrations(collections.Map(integrations, sdk.AccountObjectIdentifier.Name)...),
					resourceshowoutputassert.ImportedDbtProjectShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment).
						HasDbtVersion(dbtVersion).
						HasDefaultTarget(defaultTarget).
						HasDefaultEnvironment(defaultEnvironment).
						HasDefaultWriteback(false).
						HasAutoCompile(false).
						HasExternalAccessIntegrations(integrations...),
				),
			},
			// Deploy the project from another source. The other fields are not changed.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "from.0.stage.0.id", tfjson.ActionUpdate, sdk.String(source.source.Id.FullyQualifiedName()), sdk.String(otherSource.source.Id.FullyQualifiedName())),
						planchecks.ExpectNoChangeOnField(ref, "comment"),
						planchecks.ExpectNoChangeOnField(ref, "dbt_version"),
					},
				},
				Config: config.FromModels(t, deployedWithOptionals),
				Check:  assertThat(t, assertDeployedWithOptionals...),
			},
			// Rename in place.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "name", tfjson.ActionUpdate, sdk.String(id.Name()), sdk.String(renamedId.Name())),
					},
				},
				Config: config.FromModels(t, renamedWithOptionals),
				Check:  assertThat(t, assertRenamedWithOptionals...),
			},
			// Unset the optional fields.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
						planchecks.ExpectChange(ref, "default_target", tfjson.ActionUpdate, sdk.String(defaultTarget), nil),
						planchecks.ExpectChange(ref, "auto_compile", tfjson.ActionUpdate, sdk.String("false"), sdk.String("default")),
						planchecks.ExpectSetChange(ref, "external_access_integrations", tfjson.ActionUpdate, collections.Map(integrations, sdk.AccountObjectIdentifier.Name), nil),
					},
				},
				Config: config.FromModels(t, renamedBasic),
				Check:  assertThat(t, assertRenamedBasic...),
			},
			// Set the booleans to their default values explicitly. The values in Snowflake are the same, so nothing is changed there.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, renamedWithExplicitDefaults),
				Check:  assertThat(t, assertRenamedWithExplicitDefaults...),
			},
			// Destroy.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, renamedBasic),
				Destroy:                  true,
			},
			// Verify the project is gone, then create it with all fields configured.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					_, err := testClient().DbtProject.Show(t, renamedId)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, renamedWithOptionals),
				Check:  assertThat(t, assertRenamedWithOptionals...),
			},
			// Import with the optional fields configured in permissive mode. The configured values equal the ones in Snowflake,
			// so the suppressors cancel the differences.
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, renamedWithOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// Apply the configured values after changing them outside Terraform.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().DbtProject.Alter(t, sdk.NewAlterDbtProjectRequest(renamedId).
						WithSet(*sdk.NewDbtProjectSetRequest().
							WithComment(externalComment).
							WithDbtVersion(externalDbtVersion).
							WithDefaultTarget(externalDefaultTarget).
							WithDefaultEnvironment(externalDefaultEnvironment).
							WithExternalAccessIntegrations(integrations[:1]).
							WithAutoCompile(true).
							WithDefaultWriteback(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectDrift(ref, "dbt_version", sdk.String(dbtVersion), sdk.String(externalDbtVersion)),
						planchecks.ExpectChange(ref, "dbt_version", tfjson.ActionUpdate, sdk.String(externalDbtVersion), sdk.String(dbtVersion)),
						planchecks.ExpectDrift(ref, "default_target", sdk.String(defaultTarget), sdk.String(externalDefaultTarget)),
						planchecks.ExpectChange(ref, "default_target", tfjson.ActionUpdate, sdk.String(externalDefaultTarget), sdk.String(defaultTarget)),
						planchecks.ExpectDrift(ref, "default_environment", sdk.String(defaultEnvironment), sdk.String(externalDefaultEnvironment)),
						planchecks.ExpectChange(ref, "default_environment", tfjson.ActionUpdate, sdk.String(externalDefaultEnvironment), sdk.String(defaultEnvironment)),
						planchecks.ExpectDrift(ref, "auto_compile", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectChange(ref, "auto_compile", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectDrift(ref, "default_writeback", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectChange(ref, "default_writeback", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectSetElementsDrift(ref, "external_access_integrations", nil, []string{integration2.Name()}),
						planchecks.ExpectSetElementsChange(ref, "external_access_integrations", tfjson.ActionUpdate, []string{integration2.Name()}, nil),
					},
				},
				Config: config.FromModels(t, renamedWithOptionals),
				Check:  assertThat(t, assertRenamedWithOptionals...),
			},
			// Apply the configured values after unsetting them outside Terraform.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().DbtProject.Alter(t, sdk.NewAlterDbtProjectRequest(renamedId).
						WithUnset(*sdk.NewDbtProjectUnsetRequest().
							WithComment(true).
							WithDbtVersion(true).
							WithDefaultTarget(true).
							WithDefaultEnvironment(true).
							WithExternalAccessIntegrations(true).
							WithAutoCompile(true).
							WithDefaultWriteback(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectSetDrift(ref, "external_access_integrations", collections.Map(integrations, sdk.AccountObjectIdentifier.Name), nil),
						planchecks.ExpectSetChange(ref, "external_access_integrations", tfjson.ActionUpdate, nil, collections.Map(integrations, sdk.AccountObjectIdentifier.Name)),
					},
				},
				Config: config.FromModels(t, renamedWithOptionals),
				Check:  assertThat(t, assertRenamedWithOptionals...),
			},
		},
	})
}

func TestAcc_DbtProject_BasicUseCase_Import(t *testing.T) {
	source := dbtProjectStageTestSource(t, "")

	// Only the required fields are set, so the project has the Snowflake values of every optional field.
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	project, cleanup := testClient().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequestFromSource(id, source.source))
	t.Cleanup(cleanup)
	resourceId := helpers.EncodeResourceIdentifier(id)

	basic := model.DbtProjectFromId("t", id, source.source)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			// Import - without optionals (enforcing mode: the Snowflake values are imported)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateId:            resourceId,
				ImportStatePersist:       true,
			},
			// The attributes with a Snowflake default are reset, because the configuration omits them. The default of the version
			// is the DEFAULT_DBT_VERSION account parameter, so it is the same after the reset.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "dbt_version", tfjson.ActionUpdate, sdk.String(project.DbtVersion), nil),
						planchecks.ExpectChange(ref, "auto_compile", tfjson.ActionUpdate, sdk.String("true"), sdk.String("default")),
						planchecks.ExpectChange(ref, "default_writeback", tfjson.ActionUpdate, sdk.String("true"), sdk.String("default")),
						planchecks.ExpectNoChangeOnField(ref, "from"),
						planchecks.ExpectNoChangeOnField(ref, "default_target"),
						planchecks.ExpectNoChangeOnField(ref, "default_environment"),
						planchecks.ExpectNoChangeOnField(ref, "external_access_integrations"),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t, dbtProjectAssertions(t, ref, dbtProjectState{
					id:               id,
					source:           source,
					autoCompile:      true,
					defaultWriteback: true,
					afterUnset:       dbtProjectUnset{dbtVersion: true},
				})...),
			},
		},
	})
}

func TestAcc_DbtProject_Validations(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	source := dbtProjectStageTestSource(t, "")

	invalidBoolean := model.DbtProject("t", id.DatabaseName(), id.SchemaName(), id.Name(), dbtProjectSource(t, "@db.sch.stage")).
		WithAutoCompile("invalid")
	// The validation of an account object identifier is skipped at plan time (SNOW-1495079), so the SDK validates it on apply.
	// Snowflake accepts names of integrations that do not exist.
	invalidIntegration := model.DbtProject("t", id.DatabaseName(), id.SchemaName(), id.Name(), source.source).
		WithAutoCompileBool(false).
		WithExternalAccessIntegrationsValue(tfconfig.SetVariable(tfconfig.StringVariable("")))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			{
				Config:      config.FromModels(t, invalidBoolean),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`to be one of`),
			},
			{
				Config:      config.FromModels(t, invalidIntegration),
				ExpectError: regexp.MustCompile(`invalid object identifier of CreateDbtProjectOptions\.ExternalAccessIntegrations\[0\]`),
			},
		},
	})
}

// dbtProjectAssertions checks the state, the outputs, and the real object.
func dbtProjectAssertions(t *testing.T, ref string, s dbtProjectState) []assert.TestCheckFuncProvider {
	t.Helper()

	resourceAsserts := resourceassert.DbtProjectResource(t, ref).
		HasNameString(s.id.Name()).
		HasDatabaseString(s.id.DatabaseName()).
		HasSchemaString(s.id.SchemaName()).
		HasFrom(s.source.source).
		HasFullyQualifiedNameString(s.id.FullyQualifiedName())
	showOutputAsserts := resourceshowoutputassert.DbtProjectShowOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasUpdatedOnNotEmpty().
		HasName(s.id.Name()).
		HasDatabaseName(s.id.DatabaseName()).
		HasSchemaName(s.id.SchemaName()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(s.comment).
		HasDefaultTarget(s.defaultTarget).
		HasDefaultEnvironment(s.defaultEnvironment).
		HasDefaultWriteback(s.defaultWriteback).
		HasAutoCompile(s.autoCompile).
		HasExternalAccessIntegrations(s.integrations...).
		HasDefaultVersion("LIVE").
		HasDefaultVersionName("").
		HasDefaultVersionAlias("").
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.source.location)
	describeOutputAsserts := resourceshowoutputassert.DbtProjectDescribeOutput(t, ref).
		HasName(s.id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(s.comment).
		HasDefaultTarget(s.defaultTarget).
		HasDefaultEnvironment(s.defaultEnvironment).
		HasDefaultWriteback(s.defaultWriteback).
		HasAutoCompile(s.autoCompile).
		HasExternalAccessIntegrations(s.integrations...).
		HasDefaultVersion("LIVE").
		HasDefaultVersionName("").
		HasDefaultVersionAlias("").
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.source.location)
	objectAsserts := objectassert.DbtProject(t, s.id).
		HasCreatedOnNotEmpty().
		HasUpdatedOnNotEmpty().
		HasName(s.id.Name()).
		HasDatabaseName(s.id.DatabaseName()).
		HasSchemaName(s.id.SchemaName()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasDbtSnowflakeVersionNotEmpty().
		HasDefaultWriteback(s.defaultWriteback).
		HasAutoCompile(s.autoCompile).
		HasDefaultVersion("LIVE").
		HasNoDefaultVersionName().
		HasNoDefaultVersionAlias().
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.source.location)
	detailsAsserts := objectassert.DbtProjectDetails(t, s.id).
		HasName(s.id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasDbtSnowflakeVersionNotEmpty().
		HasDefaultWriteback(s.defaultWriteback).
		HasAutoCompile(s.autoCompile).
		HasDefaultVersion("LIVE").
		HasNoDefaultVersionName().
		HasNoDefaultVersionAlias().
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.source.location)

	// last_deployed_from is a JSON object after a deployment from a Git repository, and it is empty otherwise.
	extraAsserts := []assert.TestCheckFuncProvider{}
	if s.source.git {
		extraAsserts = append(extraAsserts,
			assert.Check(resource.TestCheckResourceAttrSet(ref, "show_output.0.last_deployed_from")),
			assert.Check(resource.TestCheckResourceAttrSet(ref, "describe_output.0.last_deployed_from")),
		)
	} else {
		showOutputAsserts.HasLastDeployedFrom("")
		describeOutputAsserts.HasLastDeployedFrom("")
		objectAsserts.HasNoLastDeployedFrom()
		detailsAsserts.HasNoLastDeployedFrom()
	}

	if s.comment == "" {
		objectAsserts.HasNoComment()
		detailsAsserts.HasNoComment()
	} else {
		objectAsserts.HasComment(s.comment)
		detailsAsserts.HasComment(s.comment)
	}
	if s.defaultTarget == "" {
		objectAsserts.HasNoDefaultTarget()
		detailsAsserts.HasNoDefaultTarget()
	} else {
		objectAsserts.HasDefaultTarget(s.defaultTarget)
		detailsAsserts.HasDefaultTarget(s.defaultTarget)
	}
	if s.defaultEnvironment == "" {
		objectAsserts.HasNoDefaultEnvironment()
		detailsAsserts.HasNoDefaultEnvironment()
	} else {
		objectAsserts.HasDefaultEnvironment(s.defaultEnvironment)
		detailsAsserts.HasDefaultEnvironment(s.defaultEnvironment)
	}
	if len(s.integrations) == 0 {
		objectAsserts.HasNoExternalAccessIntegrations()
		detailsAsserts.HasNoExternalAccessIntegrations()
	} else {
		objectAsserts.HasExternalAccessIntegrationsInAnyOrder(s.integrations...)
		detailsAsserts.HasExternalAccessIntegrationsInAnyOrder(s.integrations...)
	}
	// Without a configured version, Snowflake uses the DEFAULT_DBT_VERSION account parameter.
	if s.dbtVersion == "" {
		objectAsserts.HasDbtVersionNotEmpty()
		detailsAsserts.HasDbtVersionNotEmpty()
		extraAsserts = append(extraAsserts,
			assert.Check(resource.TestCheckResourceAttrSet(ref, "show_output.0.dbt_version")),
			assert.Check(resource.TestCheckResourceAttrSet(ref, "describe_output.0.dbt_version")),
		)
	} else {
		showOutputAsserts.HasDbtVersion(s.dbtVersion)
		describeOutputAsserts.HasDbtVersion(s.dbtVersion)
		objectAsserts.HasDbtVersion(s.dbtVersion)
		detailsAsserts.HasDbtVersion(s.dbtVersion)
	}

	c := s.configured
	switch {
	case c.dbtVersion:
		resourceAsserts.HasDbtVersionString(s.dbtVersion)
	case s.afterUnset.dbtVersion:
		resourceAsserts.HasDbtVersionEmpty()
	default:
		resourceAsserts.HasNoDbtVersion()
	}
	switch {
	case c.defaultTarget:
		resourceAsserts.HasDefaultTargetString(s.defaultTarget)
	case s.afterUnset.defaultTarget:
		resourceAsserts.HasDefaultTargetEmpty()
	default:
		resourceAsserts.HasDefaultTargetEmpty()
	}
	switch {
	case c.defaultEnvironment:
		resourceAsserts.HasDefaultEnvironmentString(s.defaultEnvironment)
	case s.afterUnset.defaultEnvironment:
		resourceAsserts.HasDefaultEnvironmentEmpty()
	default:
		resourceAsserts.HasDefaultEnvironmentEmpty()
	}
	if c.integrations {
		resourceAsserts.HasExternalAccessIntegrations(collections.Map(s.integrations, sdk.AccountObjectIdentifier.Name)...)
	} else {
		resourceAsserts.HasExternalAccessIntegrationsEmpty()
	}
	if c.autoCompile {
		resourceAsserts.HasAutoCompileBool(s.autoCompile)
	} else {
		resourceAsserts.HasAutoCompileString("default")
	}
	if c.defaultWriteback {
		resourceAsserts.HasDefaultWritebackBool(s.defaultWriteback)
	} else {
		resourceAsserts.HasDefaultWritebackString("default")
	}
	if c.comment {
		resourceAsserts.HasCommentString(s.comment)
	} else {
		resourceAsserts.HasCommentEmpty()
	}

	return append([]assert.TestCheckFuncProvider{
		resourceAsserts,
		showOutputAsserts,
		describeOutputAsserts,
		objectAsserts,
		detailsAsserts,
	}, extraAsserts...)
}

func dbtProjectSource(t *testing.T, location string) sdk.DbtProjectSource {
	t.Helper()
	source, err := sdk.ParseDbtProjectSource(location, nil)
	require.NoError(t, err)
	return source
}

// dbtProjectSourceState is the state after a step of the tests that move the project between the sources: the project is created
// without the compile, and nothing else is configured.
func dbtProjectSourceState(id sdk.SchemaObjectIdentifier, source dbtProjectTestSource) dbtProjectState {
	return dbtProjectState{
		id:               id,
		source:           source,
		autoCompile:      false,
		defaultWriteback: true,
		configured:       dbtProjectConfigured{autoCompile: true},
	}
}

func dbtProjectSourceStep(t *testing.T, id sdk.SchemaObjectIdentifier, source dbtProjectTestSource, action plancheck.ResourceActionType, preConfig func()) resource.TestStep {
	t.Helper()
	configured := model.DbtProjectFromId("t", id, source.source).WithAutoCompileBool(false)
	ref := configured.ResourceReference()
	return resource.TestStep{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		PreConfig:                preConfig,
		ConfigPlanChecks: resource.ConfigPlanChecks{
			PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(ref, action),
			},
			PostApplyPostRefresh: []plancheck.PlanCheck{
				plancheck.ExpectEmptyPlan(),
			},
		},
		Config: config.FromModels(t, configured),
		Check:  assertThat(t, dbtProjectAssertions(t, ref, dbtProjectSourceState(id, source))...),
	}
}

// The project is moved between every kind of source in place, and the plan after each apply is empty.
func TestAcc_DbtProject_Sources_Transitions(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	stage := dbtProjectStageTestSource(t, "")
	stageWithPath := dbtProjectStageTestSource(t, "project")
	git := dbtProjectGitTestSource(t, "branches/master")
	gitWithPath := dbtProjectTestSource{source: sdk.NewDbtProjectGitRepositorySource(git.source.Id, "branches/master/models"), git: true}
	gitWithPath.location = dbtProjectTestLocation(gitWithPath.source)
	workspaceHead, workspaceId := dbtProjectWorkspaceTestSource(t, "head", "")
	workspaceVersion := dbtProjectWorkspaceTestSourceOf(workspaceId, "version$2", "version$2", "inner")
	existing := dbtProjectExistingTestSource(t, "")

	ref := model.DbtProjectFromId("t", id, stage.source).ResourceReference()
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			dbtProjectSourceStep(t, id, stage, plancheck.ResourceActionCreate, nil),
			dbtProjectSourceStep(t, id, git, plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, gitWithPath, plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, workspaceHead, plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, workspaceVersion, plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, existing, plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, stageWithPath, plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, stage, plancheck.ResourceActionUpdate, nil),
			// The same source again changes nothing.
			dbtProjectSourceStep(t, id, stage, plancheck.ResourceActionNoop, nil),
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, model.DbtProjectFromId("t", id, stage.source).WithAutoCompileBool(false)),
				ResourceName:             ref,
				Destroy:                  true,
			},
		},
	})
}

// A deployment made outside Terraform is a drift of from, also to another kind of source, and the apply deploys the configured source.
// A configured head matches any version it can resolve to, so a version committed later is not a drift.
func TestAcc_DbtProject_Sources_ExternalDeployment(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	stage := dbtProjectStageTestSource(t, "")
	otherStage := dbtProjectStageTestSource(t, "")
	git := dbtProjectGitTestSource(t, "branches/master")
	workspaceHead, workspaceId := dbtProjectWorkspaceTestSource(t, "head", "")

	deployFrom := func(source dbtProjectTestSource) func() {
		return func() {
			testClient().DbtProject.Deploy(t, sdk.NewAlterDeployDbtProjectRequestFromSource(id, source.source))
		}
	}
	driftStep := func(source dbtProjectTestSource, drift plancheck.PlanCheck) resource.TestStep {
		step := dbtProjectSourceStep(t, id, source, plancheck.ResourceActionUpdate, nil)
		step.ConfigPlanChecks.PreApply = append(step.ConfigPlanChecks.PreApply, drift)
		return step
	}

	steps := make([]resource.TestStep, 0, 5)
	steps = append(steps, dbtProjectSourceStep(t, id, stage, plancheck.ResourceActionCreate, nil))
	// Another stage.
	step := driftStep(stage, planchecks.ExpectDrift(model.DbtProjectFromId("t", id, stage.source).ResourceReference(), "from.0.stage.0.id", sdk.String(stage.source.Id.FullyQualifiedName()), sdk.String(otherStage.source.Id.FullyQualifiedName())))
	step.PreConfig = deployFrom(otherStage)
	steps = append(steps, step)
	// Another kind of source.
	step = driftStep(stage, planchecks.ExpectDrift(model.DbtProjectFromId("t", id, stage.source).ResourceReference(), "from.0.git_repository.0.id", nil, sdk.String(git.source.Id.FullyQualifiedName())))
	step.PreConfig = deployFrom(git)
	steps = append(steps, step)
	// Move to a workspace with head, then commit a new version to it outside Terraform. The project keeps the version it was deployed from.
	steps = append(steps, dbtProjectSourceStep(t, id, workspaceHead, plancheck.ResourceActionUpdate, nil))
	step = dbtProjectSourceStep(t, id, workspaceHead, plancheck.ResourceActionNoop, func() {
		testClient().DbtProjectCommitToWorkspace(t, workspaceId, "select 2 as id\n")
	})
	steps = append(steps, step)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps:        steps,
	})
}

func testAccDbtProjectImport(t *testing.T, source dbtProjectTestSource) {
	t.Helper()
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	// Import in enforcing mode writes the option of the kind of the source that Snowflake reports.
	t.Run("enforcing", func(t *testing.T) {
		id := testClient().Ids.RandomSchemaObjectIdentifier()
		source.create(t, id)
		resourceId := helpers.EncodeResourceIdentifier(id)
		configured := model.DbtProjectFromId("t", id, source.source).WithAutoCompileBool(false)

		resource.Test(t, resource.TestCase{
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.RequireAbove(tfversion.Version1_5_0),
			},
			CheckDestroy: CheckDestroy(t, resources.DbtProject),
			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
					Config:                   config.FromModels(t, configured),
					ResourceName:             configured.ResourceReference(),
					ImportState:              true,
					ImportStateId:            resourceId,
					ImportStateCheck: assertThatImport(t,
						resourceassert.ImportedDbtProjectResource(t, resourceId).
							HasNameString(id.Name()).
							HasFrom(source.source),
					),
				},
			},
		})
	})

	// Import in permissive mode leaves the plan empty, because the path has no slashes at the ends.
	t.Run("permissive", func(t *testing.T) {
		id := testClient().Ids.RandomSchemaObjectIdentifier()
		source.create(t, id)
		configured := model.DbtProjectFromId("t", id, source.source).WithAutoCompileBool(false)

		resource.Test(t, resource.TestCase{
			TerraformVersionChecks: []tfversion.TerraformVersionCheck{
				tfversion.RequireAbove(tfversion.Version1_5_0),
			},
			CheckDestroy: CheckDestroy(t, resources.DbtProject),
			Steps: []resource.TestStep{
				{
					ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
					Config:                   config.FromModels(t, providerModelImportPermissiveMode, configured),
					ResourceName:             configured.ResourceReference(),
					ImportState:              true,
					ImportStateKind:          resource.ImportBlockWithID,
					ImportStateId:            helpers.EncodeResourceIdentifier(id),
				},
			},
		})
	})
}

func TestAcc_DbtProject_Import_Stage(t *testing.T) {
	testAccDbtProjectImport(t, dbtProjectStageTestSource(t, ""))
}

func TestAcc_DbtProject_Import_StageWithPath(t *testing.T) {
	testAccDbtProjectImport(t, dbtProjectStageTestSource(t, "project"))
}

func TestAcc_DbtProject_Import_GitRepository(t *testing.T) {
	testAccDbtProjectImport(t, dbtProjectGitTestSource(t, "branches/master"))
}

func TestAcc_DbtProject_Import_GitRepositoryWithPath(t *testing.T) {
	testAccDbtProjectImport(t, dbtProjectGitTestSource(t, "branches/master/models"))
}

func TestAcc_DbtProject_Import_Workspace(t *testing.T) {
	source, _ := dbtProjectWorkspaceTestSource(t, "version$2", "inner")
	testAccDbtProjectImport(t, source)
}

func TestAcc_DbtProject_Import_DbtProject(t *testing.T) {
	testAccDbtProjectImport(t, dbtProjectExistingTestSource(t, "models"))
}

func TestAcc_DbtProject_Validations_From(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	stageId := testClient().Ids.RandomSchemaObjectIdentifier().FullyQualifiedName()
	option := func(fields map[string]string) tfconfig.Variable {
		variables := make(map[string]tfconfig.Variable, len(fields))
		for key, value := range fields {
			variables[key] = tfconfig.StringVariable(value)
		}
		return tfconfig.ListVariable(tfconfig.MapVariable(variables))
	}
	withFrom := func(options map[string]tfconfig.Variable) *model.DbtProjectModel {
		return model.DbtProject("t", id.DatabaseName(), id.SchemaName(), id.Name(), sdk.NewDbtProjectStageSource(id, "")).
			WithAutoCompileBool(false).
			WithFromValue(tfconfig.ListVariable(tfconfig.MapVariable(options)))
	}

	noOption := withFrom(map[string]tfconfig.Variable{})
	twoOptions := withFrom(map[string]tfconfig.Variable{
		"stage":     option(map[string]string{"id": stageId}),
		"workspace": option(map[string]string{"id": stageId, "version": "head"}),
	})
	gitWithoutPath := withFrom(map[string]tfconfig.Variable{
		"git_repository": option(map[string]string{"id": stageId}),
	})
	workspaceWithoutVersion := withFrom(map[string]tfconfig.Variable{
		"workspace": option(map[string]string{"id": stageId}),
	})
	dbtProjectWithoutVersion := withFrom(map[string]tfconfig.Variable{
		"dbt_project": option(map[string]string{"id": stageId}),
	})
	notAnIdentifier := withFrom(map[string]tfconfig.Variable{
		"stage": option(map[string]string{"id": "not_an_identifier"}),
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			{
				Config:      config.FromModels(t, noOption),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)must\s+be\s+specified`),
			},
			{
				Config:      config.FromModels(t, twoOptions),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)only\s+one\s+of`),
			},
			{
				Config:      config.FromModels(t, gitWithoutPath),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)"path"\s+is\s+required`),
			},
			{
				Config:      config.FromModels(t, workspaceWithoutVersion),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)"version"\s+is\s+required`),
			},
			{
				Config:      config.FromModels(t, dbtProjectWithoutVersion),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)"version"\s+is\s+required`),
			},
			// The identifier is parsed when the create request is built.
			{
				Config:      config.FromModels(t, notAnIdentifier),
				ExpectError: regexp.MustCompile(`identifier`),
			},
		},
	})
}

// The project keeps the version it was deployed from, and a configured head or last matches any version, so a version that is committed
// later changes nothing until the configuration changes. Changing head to last, or the other way, deploys the project again from
// the version that Snowflake resolves at that time. The live version has no number: the project keeps the location live after the live
// version is aborted or committed.
func TestAcc_DbtProject_Sources_WorkspaceVersions(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	_, workspaceId := dbtProjectWorkspaceTestSource(t, "head", "")
	workspace := testClient().Workspace
	version := func(version string, resolved string) dbtProjectTestSource {
		return dbtProjectWorkspaceTestSourceOf(workspaceId, version, resolved, "")
	}
	commit := func() {
		testClient().DbtProjectCommitToWorkspace(t, workspaceId, "select 2 as id\n")
	}
	addLiveVersion := func() {
		workspace.AddLiveVersion(t, workspaceId)
		workspace.Put(t, workspaceId, "models", "DBT_MODEL.sql", "select 3 as id\n")
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			// last is stored as the version it resolves to, and the state keeps last.
			dbtProjectSourceStep(t, id, version("last", "version$2"), plancheck.ResourceActionCreate, nil),
			// A version committed later is not a drift, and the project is not deployed again.
			dbtProjectSourceStep(t, id, version("last", "version$2"), plancheck.ResourceActionNoop, commit),
			// Another spelling of the latest version deploys the project again from the version committed later.
			dbtProjectSourceStep(t, id, version("head", "version$3"), plancheck.ResourceActionUpdate, nil),
			// With a live version, head and live are the live version, and the location is live.
			dbtProjectSourceStep(t, id, version("live", "live"), plancheck.ResourceActionUpdate, addLiveVersion),
			// The live version is gone, and the project still has the location live.
			dbtProjectSourceStep(t, id, version("live", "live"), plancheck.ResourceActionNoop, func() {
				workspace.Abort(t, workspaceId)
			}),
			// An explicit version is deployed and returned as it is.
			dbtProjectSourceStep(t, id, version("version$3", "version$3"), plancheck.ResourceActionUpdate, nil),
			// An older version can be deployed too.
			dbtProjectSourceStep(t, id, version("version$2", "version$2"), plancheck.ResourceActionUpdate, nil),
		},
	})
}

// A dbt project replaces head with live and last with the last version, which is version$1 after one deployment.
func TestAcc_DbtProject_Sources_DbtProjectVersions(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	existing := dbtProjectExistingTestSource(t, "")
	version := func(version string, resolved string) dbtProjectTestSource {
		return dbtProjectTestSource{
			source:   sdk.NewDbtProjectDbtProjectSource(existing.source.Id, version, ""),
			location: sdk.NewDbtProjectDbtProjectSource(existing.source.Id, resolved, "").String(),
		}
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DbtProject),
		Steps: []resource.TestStep{
			dbtProjectSourceStep(t, id, version("head", "live"), plancheck.ResourceActionCreate, nil),
			dbtProjectSourceStep(t, id, version("last", "version$1"), plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, version("live", "live"), plancheck.ResourceActionUpdate, nil),
			dbtProjectSourceStep(t, id, version("version$1", "version$1"), plancheck.ResourceActionUpdate, nil),
		},
	})
}
