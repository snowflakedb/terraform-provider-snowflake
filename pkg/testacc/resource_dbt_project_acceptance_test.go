//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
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
	from       string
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

	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	from := testClient().DbtProjectPutSource(t, stage)
	otherStage, otherStageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(otherStageCleanup)
	otherFrom := testClient().DbtProjectPutSource(t, otherStage)

	networkRule, networkRuleCleanup := testClient().NetworkRule.Create(t)
	t.Cleanup(networkRuleCleanup)
	integration1, integration1Cleanup := testClient().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integration1Cleanup)
	integration2, integration2Cleanup := testClient().ExternalAccessIntegration.CreateExternalAccessIntegration(t, networkRule.ID())
	t.Cleanup(integration2Cleanup)
	integrations := []sdk.AccountObjectIdentifier{integration1, integration2}

	basic := model.DbtProjectFromId("t", id, from)
	withOptionals := model.DbtProjectFromId("t", id, from).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integrations...).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)
	deployedWithOptionals := model.DbtProjectFromId("t", id, otherFrom).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integrations...).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)
	renamedWithOptionals := model.DbtProjectFromId("t", renamedId, otherFrom).
		WithDbtVersion(dbtVersion).
		WithDefaultTarget(defaultTarget).
		WithDefaultEnvironment(defaultEnvironment).
		WithExternalAccessIntegrations(integrations...).
		WithAutoCompileBool(false).
		WithDefaultWritebackBool(false).
		WithComment(comment)
	renamedBasic := model.DbtProjectFromId("t", renamedId, otherFrom)
	renamedWithExplicitDefaults := model.DbtProjectFromId("t", renamedId, otherFrom).
		WithAutoCompileBool(true).
		WithDefaultWritebackBool(true)
	ref := basic.ResourceReference()
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	optionals := func(id sdk.SchemaObjectIdentifier, from string) dbtProjectState {
		return dbtProjectState{
			id:                 id,
			from:               from,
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
	defaults := func(id sdk.SchemaObjectIdentifier, from string, afterUnset dbtProjectUnset) dbtProjectState {
		return dbtProjectState{id: id, from: from, autoCompile: true, defaultWriteback: true, afterUnset: afterUnset}
	}

	assertBasic := dbtProjectAssertions(t, ref, defaults(id, from, dbtProjectUnset{}))
	assertWithOptionals := dbtProjectAssertions(t, ref, optionals(id, from))
	assertDeployedWithOptionals := dbtProjectAssertions(t, ref, optionals(id, otherFrom))
	assertRenamedWithOptionals := dbtProjectAssertions(t, ref, optionals(renamedId, otherFrom))
	assertRenamedBasic := dbtProjectAssertions(t, ref, defaults(renamedId, otherFrom, dbtProjectAllUnset()))
	// The difference to the value in show_output is suppressed, so the state keeps the default marker.
	assertRenamedWithExplicitDefaults := dbtProjectAssertions(t, ref, defaults(renamedId, otherFrom, dbtProjectAllUnset()))

	externallyChanged := optionals(renamedId, otherFrom)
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
						HasFromString(from).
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
						planchecks.ExpectChange(ref, "from", tfjson.ActionUpdate, sdk.String(from), sdk.String(otherFrom)),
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
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	from := testClient().DbtProjectPutSource(t, stage)

	// Only the required fields are set, so the project has the Snowflake values of every optional field.
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	project, cleanup := testClient().DbtProject.CreateWithRequest(t, sdk.NewCreateDbtProjectRequest(id, from))
	t.Cleanup(cleanup)
	resourceId := helpers.EncodeResourceIdentifier(id)

	basic := model.DbtProjectFromId("t", id, from)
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
					from:             from,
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
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	from := testClient().DbtProjectPutSource(t, stage)

	invalidBoolean := model.DbtProject("t", id.DatabaseName(), id.SchemaName(), id.Name(), "@db.sch.stage").
		WithAutoCompile("invalid")
	// The validation of an account object identifier is skipped at plan time (SNOW-1495079), so the SDK validates it on apply.
	// Snowflake accepts names of integrations that do not exist.
	invalidIntegration := model.DbtProject("t", id.DatabaseName(), id.SchemaName(), id.Name(), from).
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
		HasFromString(s.from).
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
		HasLastDeployedFrom("").
		HasDefaultVersion("LIVE").
		HasDefaultVersionName("").
		HasDefaultVersionAlias("").
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.from)
	describeOutputAsserts := resourceshowoutputassert.DbtProjectDescribeOutput(t, ref).
		HasName(s.id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(s.comment).
		HasDefaultTarget(s.defaultTarget).
		HasDefaultEnvironment(s.defaultEnvironment).
		HasDefaultWriteback(s.defaultWriteback).
		HasAutoCompile(s.autoCompile).
		HasExternalAccessIntegrations(s.integrations...).
		HasLastDeployedFrom("").
		HasDefaultVersion("LIVE").
		HasDefaultVersionName("").
		HasDefaultVersionAlias("").
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.from)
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
		HasNoLastDeployedFrom().
		HasDefaultVersion("LIVE").
		HasNoDefaultVersionName().
		HasNoDefaultVersionAlias().
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.from)
	detailsAsserts := objectassert.DbtProjectDetails(t, s.id).
		HasName(s.id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasDbtSnowflakeVersionNotEmpty().
		HasDefaultWriteback(s.defaultWriteback).
		HasAutoCompile(s.autoCompile).
		HasNoLastDeployedFrom().
		HasDefaultVersion("LIVE").
		HasNoDefaultVersionName().
		HasNoDefaultVersionAlias().
		HasDefaultVersionLocationUri(dbtProjectLocationUri(s.id)).
		HasDefaultVersionSourceLocationUri(s.from)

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
	extraAsserts := []assert.TestCheckFuncProvider{}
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
		resourceAsserts.HasNoDefaultTarget()
	}
	switch {
	case c.defaultEnvironment:
		resourceAsserts.HasDefaultEnvironmentString(s.defaultEnvironment)
	case s.afterUnset.defaultEnvironment:
		resourceAsserts.HasDefaultEnvironmentEmpty()
	default:
		resourceAsserts.HasNoDefaultEnvironment()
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
