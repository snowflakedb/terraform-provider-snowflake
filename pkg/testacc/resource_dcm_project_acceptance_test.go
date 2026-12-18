//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_DcmProject_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	renamedId := sdk.NewSchemaObjectIdentifier(id.DatabaseName(), id.SchemaName(), testClient().Ids.Alpha())
	comment := random.Comment()
	externalComment := random.Comment()

	const (
		logLevel         = sdk.LogLevelDebug
		externalLogLevel = sdk.LogLevelWarn
	)

	basic := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), id.Name())
	withOptionals := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithComment(comment).
		WithLogLevelEnum(logLevel)
	renamedWithOptionals := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), renamedId.Name()).
		WithComment(comment).
		WithLogLevelEnum(logLevel)
	renamedBasic := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), renamedId.Name())
	renamedWithExplicitDefaultLogLevel := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), renamedId.Name()).
		WithLogLevelEnum(sdk.LogLevelOff)
	ref := basic.ResourceReference()

	assertBasic := dcmProjectAssertions(t, ref, id, "", sdk.LogLevelOff, "")
	assertWithOptionals := dcmProjectAssertions(t, ref, id, comment, logLevel, sdk.ParameterTypeDcmProject)
	assertRenamedWithOptionals := dcmProjectAssertions(t, ref, renamedId, comment, logLevel, sdk.ParameterTypeDcmProject)
	assertRenamedBasic := dcmProjectAssertions(t, ref, renamedId, "", sdk.LogLevelOff, "")
	assertRenamedWithExplicitDefaultLogLevel := dcmProjectAssertions(t, ref, renamedId, "", sdk.LogLevelOff, sdk.ParameterTypeDcmProject)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DcmProject),
		Steps: []resource.TestStep{
			// Create with only the required fields.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import with only the required fields configured.
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedDcmProjectResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasCommentEmpty(),
					resourceshowoutputassert.ImportedDcmProjectShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(""),
					resourceshowoutputassert.ImportedDcmProjectDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(""),
				),
			},
			// Set the optional fields.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import with the optional fields configured.
			{
				Config:            config.FromModels(t, withOptionals),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedDcmProjectResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasCommentString(comment).
						HasLogLevelString(string(logLevel)),
					resourceshowoutputassert.ImportedDcmProjectShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceparametersassert.ImportedDcmProjectResourceParameters(t, helpers.EncodeResourceIdentifier(id)).
						HasLogLevel(logLevel).
						HasLogLevelLevel(sdk.ParameterTypeDcmProject),
				),
			},
			// Rename in place.
			{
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
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, renamedBasic),
				Check:  assertThat(t, assertRenamedBasic...),
			},
			// Set the log level to its default value explicitly. The value stays the same, and the level becomes the object.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, renamedWithExplicitDefaultLogLevel),
				Check:  assertThat(t, assertRenamedWithExplicitDefaultLogLevel...),
			},
			// Destroy.
			{
				Config:  config.FromModels(t, renamedBasic),
				Destroy: true,
			},
			// Verify the project is gone, then create it with all fields configured.
			{
				PreConfig: func() {
					_, err := testClient().DcmProject.Show(t, renamedId)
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
			// Apply the configured comment and log level after changing both outside Terraform.
			{
				PreConfig: func() {
					testClient().DcmProject.Alter(t, sdk.NewAlterDcmProjectRequest(renamedId).
						WithSet(*sdk.NewDcmProjectSetRequest().
							WithComment(externalComment).
							WithLogLevel(externalLogLevel)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, renamedWithOptionals),
				Check:  assertThat(t, assertRenamedWithOptionals...),
			},
			// Apply the configured comment and log level after unsetting both outside Terraform.
			{
				PreConfig: func() {
					testClient().DcmProject.Alter(t, sdk.NewAlterDcmProjectRequest(renamedId).
						WithUnset(*sdk.NewDcmProjectUnsetRequest().
							WithComment(true).
							WithLogLevel(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, renamedWithOptionals),
				Check:  assertThat(t, assertRenamedWithOptionals...),
			},
		},
	})
}

func TestAcc_DcmProject_Validations(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	invalidLogLevel := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), id.Name()).
		WithLogLevel("invalid")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DcmProject),
		Steps: []resource.TestStep{
			{
				Config:      config.FromModels(t, invalidLogLevel),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("unknown log level: invalid"),
			},
		},
	})
}

// dcmProjectAssertions checks the state, the outputs, and the real object. An empty comment means it is unset, and an
// empty logLevelType means the log level has its default value.
func dcmProjectAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, comment string, logLevel sdk.LogLevel, logLevelType sdk.ParameterType) []assert.TestCheckFuncProvider {
	t.Helper()

	resourceAsserts := resourceassert.DcmProjectResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasFullyQualifiedNameString(id.FullyQualifiedName())
	showOutputAsserts := resourceshowoutputassert.DcmProjectShowOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasKind("DCM Project")
	describeOutputAsserts := resourceshowoutputassert.DcmProjectDescribeOutput(t, ref).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasLastExecutedDeploymentName("").
		HasLastExecutedDeploymentAlias("").
		HasLastExecutedDeploymentPath("").
		HasLastExecutedSourcePath("")
	objectAsserts := objectassert.DcmProject(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasKind("DCM Project")
	detailsAsserts := objectassert.DcmProjectDetails(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasNoLastExecutedDeploymentName().
		HasNoLastExecutedDeploymentAlias().
		HasNoLastExecutedDeploymentPath().
		HasNoLastExecutedSourcePath()
	objectParametersAsserts := objectparametersassert.DcmProjectParameters(t, id).
		HasLogLevel(logLevel)

	if comment == "" {
		resourceAsserts.HasCommentEmpty()
		showOutputAsserts.HasComment("")
		describeOutputAsserts.HasComment("")
		objectAsserts.HasNoComment()
		detailsAsserts.HasNoComment()
	} else {
		resourceAsserts.HasCommentString(comment)
		showOutputAsserts.HasComment(comment)
		describeOutputAsserts.HasComment(comment)
		objectAsserts.HasComment(comment)
		detailsAsserts.HasComment(comment)
	}
	if logLevelType == "" {
		objectParametersAsserts.HasDefaultLogLevelValue()
	} else {
		objectParametersAsserts.HasLogLevelLevel(logLevelType)
	}
	resourceAsserts.HasLogLevelString(string(logLevel))

	return []assert.TestCheckFuncProvider{
		resourceAsserts,
		showOutputAsserts,
		describeOutputAsserts,
		objectAsserts,
		detailsAsserts,
		resourceparametersassert.DcmProjectResourceParameters(t, ref).
			HasLogLevel(logLevel).
			HasLogLevelLevel(logLevelType),
		objectParametersAsserts,
	}
}

func TestAcc_DcmProject_ExternalDeployment(t *testing.T) {
	schema, schemaCleanup := testClient().Schema.CreateSchema(t)
	t.Cleanup(schemaCleanup)
	stage, stageCleanup := testClient().Stage.CreateStageInSchema(t, schema.ID())
	t.Cleanup(stageCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	tableId := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	const alias = "my_update"

	basic := model.DcmProject("t", id.DatabaseName(), id.SchemaName(), id.Name())
	ref := basic.ResourceReference()

	from := testClient().DcmProjectPutSource(t, stage.ID(), fmt.Sprintf("DEFINE TABLE %s (ID INT);\n", tableId.FullyQualifiedName()))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.DcmProject),
		Steps: []resource.TestStep{
			// Create a project that has no deployment.
			{
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceshowoutputassert.DcmProjectDescribeOutput(t, ref).
						HasLastExecutedDeploymentName("").
						HasLastExecutedDeploymentAlias("").
						HasLastExecutedDeploymentPath("").
						HasLastExecutedSourcePath(""),
				),
			},
			// Read the deployment that was made outside Terraform.
			{
				PreConfig: func() {
					testClient().DcmProject.Deploy(t, sdk.NewExecuteDeployDcmProjectRequest(id, from).WithAlias(alias))
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttrSet(ref, "show_output.0.last_executed_deployment_time")),
					assert.Check(resource.TestCheckResourceAttrSet(ref, "describe_output.0.last_executed_deployment_time")),
					resourceshowoutputassert.DcmProjectDescribeOutput(t, ref).
						HasLastExecutedDeploymentName("DEPLOYMENT$1").
						HasLastExecutedDeploymentAlias(alias),
					objectassert.DcmProject(t, id).
						HasLastExecutedDeploymentTimeNotEmpty(),
					objectassert.DcmProjectDetails(t, id).
						HasLastExecutedDeploymentName("DEPLOYMENT$1").
						HasLastExecutedDeploymentAlias(alias).
						HasLastExecutedSourcePath(from).
						HasLastExecutedDeploymentTimeNotEmpty(),
				),
			},
			// Destroy the project. The deployed table is dropped with the schema.
			{
				Config:  config.FromModels(t, basic),
				Destroy: true,
			},
		},
	})
}
