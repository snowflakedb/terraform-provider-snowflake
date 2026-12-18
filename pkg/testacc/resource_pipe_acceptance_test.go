//go:build non_account_level_tests

package testacc

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_Pipe_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	currentRole := testClient().Context.CurrentRole(t).Name()

	basic := model.PipeWithId("test", id, statement)

	complete := model.PipeWithId("test", id, statement).
		WithComment("initial").
		WithAutoIngest(false)

	updated := model.PipeWithId("test", id, statement).
		WithComment("updated")

	ref := basic.ResourceReference()

	basicAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		resourceshowoutputassert.PipeShowOutput(t, ref).
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasDefinition(statement).
			HasOwner(currentRole).
			HasComment("").
			HasErrorIntegrationEmpty().
			HasNotificationChannel("").
			HasKind("STAGE"),
		resourceshowoutputassert.PipeDescribeOutput(t, ref).
			HasName(id.Name()).
			HasDefinition(statement).
			HasOwner(currentRole).
			HasKind("STAGE"),
		resourceparametersassert.PipeResourceParameters(t, ref).
			HasLogEventLevel(sdk.LogLevelOff).
			HasPipeExecutionPaused(false).
			HasLogEventLevelLevel("").
			HasPipeExecutionPausedLevel(""),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	initialCommentAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("initial").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("initial").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("initial").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	updatedCommentAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("updated").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("updated").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("updated").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			// Create - no options
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAssertions...),
			},
			// Import - no options
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update - set comment
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, initialCommentAssertions...),
			},
			// Import - with comment
			{
				Config:            config.FromModels(t, complete),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update - change comment
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, updated),
				Check:  assertThat(t, updatedCommentAssertions...),
			},
			// Update - unset comment
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAssertions...),
			},
			// Update - external comment change
			{
				PreConfig: func() {
					require.NoError(t, atc.defaultTestEnv.client.Pipes.Alter(
						context.Background(),
						sdk.NewAlterPipeRequest(id).WithSet(
							*sdk.NewPipeSetRequest().
								WithComment("external"),
						),
					))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAssertions...),
			},
			// Create - recreate dropped pipe
			{
				PreConfig: func() {
					require.NoError(t, atc.defaultTestEnv.client.Pipes.Drop(
						context.Background(),
						sdk.NewDropPipeRequest(id),
					))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAssertions...),
			},
			// No change
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, basic),
			},
			// Destroy
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroy),
					},
				},
				Config: config.FromModels(t, providermodel.SnowflakeProvider()),
			},
		},
	})
}

func TestAcc_Pipe_CompleteUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	integration1, integration1Cleanup := testClient().NotificationIntegration.CreateWithAmazonPush(t)
	t.Cleanup(integration1Cleanup)
	integration2, integration2Cleanup := testClient().NotificationIntegration.CreateWithAmazonPush(t)
	t.Cleanup(integration2Cleanup)

	currentRole := testClient().Context.CurrentRole(t).Name()

	complete := model.PipeWithId("test", id, statement).
		WithComment("complete").
		WithAutoIngest(false).
		WithErrorIntegration(integration1.Name)

	commentUpdated := model.PipeWithId("test", id, statement).
		WithComment("updated").
		WithErrorIntegration(integration1.Name)

	updated := model.PipeWithId("test", id, statement).
		WithComment("updated").
		WithErrorIntegration(integration2.Name)

	basic := model.PipeWithId("test", id, statement)

	setIntegration := model.PipeWithId("test", id, statement).
		WithErrorIntegration(integration1.Name)

	ref := basic.ResourceReference()

	completeAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("complete").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationString(integration1.Name),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("complete").
			HasErrorIntegration(integration1.ID()).
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("complete").
			HasErrorIntegration(integration1.ID()).
			HasNotificationChannel(""),
	}

	commentUpdatedAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("updated").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationString(integration1.Name),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("updated").
			HasErrorIntegration(integration1.ID()).
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("updated").
			HasErrorIntegration(integration1.ID()).
			HasNotificationChannel(""),
	}

	updatedAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("updated").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationString(integration2.Name),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("updated").
			HasErrorIntegration(integration2.ID()).
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("updated").
			HasErrorIntegration(integration2.ID()).
			HasNotificationChannel(""),
	}

	// Unsetting error_integration leaves an empty string in the state, while a pipe created without it has no value at all.
	basicAfterUnsetAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationString(""),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	setIntegrationAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationString(integration1.Name),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasErrorIntegration(integration1.ID()).
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasErrorIntegration(integration1.ID()).
			HasNotificationChannel(""),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			// Create - with comment and error integration
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, completeAssertions...),
			},
			// Import - with comment and error integration
			{
				Config:            config.FromModels(t, complete),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update - change comment
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, commentUpdated),
				Check:  assertThat(t, commentUpdatedAssertions...),
			},
			// Update - replace error integration
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, updated),
				Check:  assertThat(t, updatedAssertions...),
			},
			// Import - with replaced error integration
			{
				Config:            config.FromModels(t, updated),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update - unset comment and error integration
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAfterUnsetAssertions...),
			},
			// Update - set error integration
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, setIntegration),
				Check:  assertThat(t, setIntegrationAssertions...),
			},
			// Update - unset error integration
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAfterUnsetAssertions...),
			},
			// Update - external comment and error integration
			{
				PreConfig: func() {
					require.NoError(t, atc.defaultTestEnv.client.Pipes.Alter(
						context.Background(),
						sdk.NewAlterPipeRequest(id).WithSet(
							*sdk.NewPipeSetRequest().
								WithComment("external").
								WithErrorIntegration(integration2.ID()),
						),
					))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, completeAssertions...),
			},
			// Create - recreate dropped pipe
			{
				PreConfig: func() {
					require.NoError(t, atc.defaultTestEnv.client.Pipes.Drop(
						context.Background(),
						sdk.NewDropPipeRequest(id),
					))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, complete),
				Check:  assertThat(t, completeAssertions...),
			},
			// No change
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, complete),
			},
			// Destroy
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroy),
					},
				},
				Config: config.FromModels(t, providermodel.SnowflakeProvider()),
			},
		},
	})
}

func TestAcc_Pipe_Replacement(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	renamedId := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStageWithURL(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())
	changedStatement := statement + " ON_ERROR = CONTINUE"

	currentRole := testClient().Context.CurrentRole(t).Name()

	basic := model.PipeWithId("test", id, statement)

	renamed := model.PipeWithId("test", renamedId, statement)

	changed := model.PipeWithId("test", renamedId, changedStatement)

	automatic := model.PipeWithId("test", id, statement).
		WithAutoIngest(true).
		WithComment("auto ingest")

	replacedAutomatic := model.PipeWithId("test", renamedId, changedStatement).
		WithAutoIngest(true).
		WithComment("auto ingest")

	ref := basic.ResourceReference()

	renamedAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, renamedId, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		newPipeObjectAssertions(t, renamedId).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, renamedId).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	changedAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, renamedId, currentRole).
			HasCopyStatementString(changedStatement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		newPipeObjectAssertions(t, renamedId).
			HasDefinition(changedStatement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, renamedId).
			HasDefinition(changedStatement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	automaticAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasAutoIngest(true).
			HasNotificationChannelNotEmpty().
			HasCommentString("auto ingest"),
		newPipeObjectAssertions(t, id).
			HasNotificationChannelNotEmpty().
			HasComment("auto ingest"),
	}

	manualAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	replacedAutomaticAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, renamedId, currentRole).
			HasAutoIngest(true).
			HasNotificationChannelNotEmpty(),
		newPipeObjectAssertions(t, renamedId).
			HasNotificationChannelNotEmpty(),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			// Create - with auto ingest
			{
				Config: config.FromModels(t, automatic),
				Check:  assertThat(t, automaticAssertions...),
			},
			// Import - with auto ingest
			{
				Config:            config.FromModels(t, automatic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Replace - unset auto ingest
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, manualAssertions...),
			},
			// Replace - rename
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, renamed),
				Check:  assertThat(t, renamedAssertions...),
			},
			// Replace - change copy statement
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, changed),
				Check:  assertThat(t, changedAssertions...),
			},
			// Replace - set auto ingest
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: config.FromModels(t, replacedAutomatic),
				Check:  assertThat(t, replacedAutomaticAssertions...),
			},
		},
	})
}

func TestAcc_Pipe_CopyStatementFormattingAndEmptyComment(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	currentRole := testClient().Context.CurrentRole(t).Name()

	basic := model.PipeWithId("test", id, statement)

	formatted := model.PipeWithId("test", id, statement).
		WithCopyStatementMultiline("\n" + statement + ";\n").
		WithComment("").
		WithAutoIngest(false)

	ref := basic.ResourceReference()

	basicAssertions := []assert.TestCheckFuncProvider{
		newPipeResourceAssertions(t, ref, id, currentRole).
			HasCopyStatementString(statement).
			HasCommentString("").
			HasAutoIngest(false).
			HasNotificationChannelEmpty().
			HasErrorIntegrationEmpty(),
		newPipeObjectAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
		newPipeDetailsAssertions(t, id).
			HasDefinition(statement).
			HasComment("").
			HasNoErrorIntegration().
			HasNotificationChannel(""),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			// Create - no options
			{
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, basicAssertions...),
			},
			// No change - formatted copy statement and empty comment
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, formatted),
			},
			// Import - formatted copy statement
			{
				Config:            config.FromModels(t, formatted),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// Each call returns a new assert. Chain step-specific checks on the returned value.
func newPipeResourceAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, currentRole string) *resourceassert.PipeResourceAssert {
	t.Helper()
	return resourceassert.PipeResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasFullyQualifiedNameString(id.FullyQualifiedName()).
		HasOwnerString(currentRole)
}

func newPipeObjectAssertions(t *testing.T, id sdk.SchemaObjectIdentifier) *objectassert.PipeAssert {
	t.Helper()
	return objectassert.Pipe(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasIntegration("").
		HasOwnerRoleType("ROLE").
		HasInvalidReason("").
		HasKind("STAGE")
}

func newPipeDetailsAssertions(t *testing.T, id sdk.SchemaObjectIdentifier) *objectassert.PipeDetailsAssert {
	t.Helper()
	return objectassert.PipeDetails(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasIntegration("").
		HasOwnerRoleType("ROLE").
		HasInvalidReason("").
		HasKind("STAGE")
}

func TestAcc_Pipe_Parameters(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	basic := model.PipeWithId("test", id, statement)
	withParameters := model.PipeWithId("test", id, statement).
		WithLogEventLevelEnum(sdk.LogLevelInfo).
		WithPipeExecutionPaused(true)
	updatedParameters := model.PipeWithId("test", id, statement).
		WithLogEventLevelEnum(sdk.LogLevelWarn).
		WithPipeExecutionPaused(false)
	withPipeExecutionPausedFalse := model.PipeWithId("test", id, statement).
		WithPipeExecutionPaused(false)

	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			// Create - with parameters
			{
				Config: config.FromModels(t, withParameters),
				Check: assertThat(t,
					resourceparametersassert.PipeResourceParameters(t, ref).
						HasLogEventLevel(sdk.LogLevelInfo).
						HasLogEventLevelLevel(sdk.ParameterTypePipe).
						HasPipeExecutionPaused(true).
						HasPipeExecutionPausedLevel(sdk.ParameterTypePipe),
					objectparametersassert.PipeParameters(t, id).
						HasLogEventLevel(sdk.LogLevelInfo).
						HasLogEventLevelLevel(sdk.ParameterTypePipe).
						HasPipeExecutionPaused(true).
						HasPipeExecutionPausedLevel(sdk.ParameterTypePipe),
				),
			},
			// Import
			{
				Config:            config.FromModels(t, withParameters),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update - change parameters
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, updatedParameters),
				Check: assertThat(t,
					resourceparametersassert.PipeResourceParameters(t, ref).
						HasLogEventLevel(sdk.LogLevelWarn).
						HasPipeExecutionPaused(false),
					objectparametersassert.PipeParameters(t, id).
						HasLogEventLevel(sdk.LogLevelWarn).
						HasPipeExecutionPaused(false),
				),
			},
			// Update - unset parameters
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceparametersassert.PipeResourceParameters(t, ref).
						HasLogEventLevel(sdk.LogLevelOff).
						HasLogEventLevelLevel("").
						HasPipeExecutionPaused(false).
						HasPipeExecutionPausedLevel(""),
					objectparametersassert.PipeParameters(t, id).
						HasDefaultLogEventLevelValue().
						HasDefaultPipeExecutionPausedValue(),
				),
			},
			// Destroy
			{
				Destroy: true,
				Config:  config.FromModels(t, basic),
			},
			// Create - with pipe_execution_paused set to false, which is the zero value
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, withPipeExecutionPausedFalse),
				Check: assertThat(t,
					resourceparametersassert.PipeResourceParameters(t, ref).
						HasPipeExecutionPaused(false).
						HasPipeExecutionPausedLevel(sdk.ParameterTypePipe),
					objectparametersassert.PipeParameters(t, id).
						HasPipeExecutionPaused(false).
						HasPipeExecutionPausedLevel(sdk.ParameterTypePipe),
				),
			},
		},
	})
}

func TestAcc_Pipe_migrateFromV2_22_1_ensureSmoothUpgradeWithNewResourceId(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	pipeModel := model.PipeWithId("test", id, statement).WithComment("comment")
	ref := pipeModel.ResourceReference()
	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.PipeResource))

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.22.1"),
				Config:            config.FromModels(t, providerModel, pipeModel),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(ref, "id", helpers.EncodeSnowflakeIDLegacy(id)),
				),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, pipeModel),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(ref, "id", id.FullyQualifiedName())),
					resourceassert.PipeResource(t, ref).
						HasCommentString("comment"),
					resourceshowoutputassert.PipeShowOutput(t, ref).
						HasName(id.Name()),
				),
			},
		},
	})
}

func TestAcc_Pipe_ExternalRecreateWithDifferentErrorIntegration(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	integration1, integration1Cleanup := testClient().NotificationIntegration.CreateWithAmazonPush(t)
	t.Cleanup(integration1Cleanup)
	integration2, integration2Cleanup := testClient().NotificationIntegration.CreateWithAmazonPush(t)
	t.Cleanup(integration2Cleanup)

	withIntegration1 := model.PipeWithId("test", id, statement).WithErrorIntegration(integration1.Name)
	withIntegration2 := model.PipeWithId("test", id, statement).WithErrorIntegration(integration2.Name)
	ref := withIntegration1.ResourceReference()

	recreateWithErrorIntegration := func(errorIntegration sdk.AccountObjectIdentifier) func() {
		return func() {
			require.NoError(t, atc.defaultTestEnv.client.Pipes.Drop(context.Background(), sdk.NewDropPipeRequest(id)))
			require.NoError(t, atc.defaultTestEnv.client.Pipes.Create(
				context.Background(),
				sdk.NewCreatePipeRequest(id, statement).WithErrorIntegration(errorIntegration),
			))
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, withIntegration1),
				Check:  assertThat(t, objectassert.Pipe(t, id).HasErrorIntegration(integration1.ID())),
			},
			// The pipe is recreated outside of Terraform with a different error integration: the configuration is restored in place.
			{
				PreConfig: recreateWithErrorIntegration(integration2.ID()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, withIntegration1),
				Check:  assertThat(t, objectassert.Pipe(t, id).HasErrorIntegration(integration1.ID())),
			},
			// The pipe is recreated outside of Terraform again, and the configuration is adjusted to match: no changes.
			{
				PreConfig: recreateWithErrorIntegration(integration2.ID()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, withIntegration2),
				Check:  assertThat(t, objectassert.Pipe(t, id).HasErrorIntegration(integration2.ID())),
			},
		},
	})
}

// error_integration is an identifier like the other ones: the state holds the name that Snowflake reports, and a configured name
// in double quotes is the same name.
func TestAcc_Pipe_ErrorIntegrationQuoting(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	stage, stageCleanup := testClient().Stage.CreateStage(t)
	t.Cleanup(stageCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM @%s", table.ID().FullyQualifiedName(), stage.ID().FullyQualifiedName())

	integration, integrationCleanup := testClient().NotificationIntegration.CreateWithAmazonPush(t)
	t.Cleanup(integrationCleanup)

	unquoted := model.PipeWithId("test", id, statement).WithErrorIntegration(integration.Name)
	quoted := model.PipeWithId("test", id, statement).WithErrorIntegration(integration.ID().FullyQualifiedName())
	ref := unquoted.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, unquoted),
				Check: assertThat(t,
					resourceassert.PipeResource(t, ref).HasErrorIntegrationString(integration.Name),
					objectassert.Pipe(t, id).HasErrorIntegration(integration.ID()),
				),
			},
			{
				Config: config.FromModels(t, quoted),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop)},
				},
			},
		},
	})
}

// A Snowpipe Streaming (high-performance architecture) pipe reads from DATA_SOURCE(TYPE => 'STREAMING') instead of a stage.
// The resource manages it like any other pipe; SHOW PIPES reports its kind as STREAMING.
func TestAcc_Pipe_Streaming(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	table, tableCleanup := testClient().Table.Create(t)
	t.Cleanup(tableCleanup)
	statement := fmt.Sprintf("COPY INTO %s FROM (SELECT $1:id FROM TABLE(DATA_SOURCE(TYPE => 'STREAMING')))", table.ID().FullyQualifiedName())

	currentRole := testClient().Context.CurrentRole(t).Name()

	basic := model.PipeWithId("test", id, statement)
	complete := model.PipeWithId("test", id, statement).
		WithComment("streaming").
		WithLogEventLevelEnum(sdk.LogLevelInfo).
		WithPipeExecutionPaused(true)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		CheckDestroy:             CheckDestroy(t, resources.Pipe),
		Steps: []resource.TestStep{
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.PipeResource(t, ref).
						HasNameString(id.Name()).
						HasCopyStatementString(statement).
						HasAutoIngest(false),
					resourceshowoutputassert.PipeShowOutput(t, ref).
						HasName(id.Name()).
						HasDefinition(statement).
						HasOwner(currentRole).
						HasErrorIntegrationEmpty().
						HasNotificationChannel("").
						HasIntegration("").
						HasKind("STREAMING"),
					resourceshowoutputassert.PipeDescribeOutput(t, ref).
						HasKind("STREAMING"),
					objectassert.Pipe(t, id).
						HasDefinition(statement).
						HasKind("STREAMING"),
				),
			},
			{
				Config:            config.FromModels(t, basic),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, complete),
				Check: assertThat(t,
					resourceshowoutputassert.PipeShowOutput(t, ref).
						HasComment("streaming").
						HasKind("STREAMING"),
					resourceparametersassert.PipeResourceParameters(t, ref).
						HasLogEventLevel(sdk.LogLevelInfo).
						HasPipeExecutionPaused(true),
				),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, complete),
			},
		},
	})
}
