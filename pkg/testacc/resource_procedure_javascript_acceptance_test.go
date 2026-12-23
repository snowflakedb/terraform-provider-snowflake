//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"slices"
	"testing"

	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_ProcedureJavascript_BasicUseCase(t *testing.T) {
	argName := "x"
	dataType := testdatatypes.DataTypeFloat
	id := testClient().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
	definition := testClient().Procedure.SampleJavascriptDefinition(t, argName)
	arguments := []sdk.NormalizedArgument{{Name: argName, DataType: dataType}}

	comment := random.Comment()
	optionalParameters := procedureJavascriptParameterValues{
		enableConsoleOutput: true,
		logLevel:            sdk.LogLevelWarn,
		logEventLevel:       sdk.LogLevelWarn,
		metricLevel:         sdk.MetricLevelAll,
		traceLevel:          sdk.TraceLevelAlways,
	}

	basic := model.ProcedureJavascriptBasicInline("t", id, dataType, definition).
		WithArguments(arguments...)

	withOptionals := model.ProcedureJavascriptBasicInline("t", id, dataType, definition).
		WithArguments(arguments...).
		WithComment(comment).
		WithExecuteAsEnum(sdk.ExecuteAsCaller).
		WithEnableConsoleOutput(optionalParameters.enableConsoleOutput).
		WithLogLevelEnum(optionalParameters.logLevel).
		WithLogEventLevelEnum(optionalParameters.logEventLevel).
		WithMetricLevelEnum(optionalParameters.metricLevel).
		WithTraceLevelEnum(optionalParameters.traceLevel)

	ref := basic.ResourceReference()
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	assertBasic := slices.Concat(
		[]assert.TestCheckFuncProvider{
			resourceassert.ProcedureJavascriptResource(t, ref).
				HasName(id.Name()).
				HasDatabase(id.DatabaseName()).
				HasSchema(id.SchemaName()).
				HasFullyQualifiedName(id.FullyQualifiedName()).
				HasSecure(r.BooleanDefault).
				HasNoNullInputBehavior().
				HasNoComment().
				HasNoExecuteAs().
				HasProcedureDefinition(definition).
				HasLanguage("JAVASCRIPT").
				HasArguments(arguments...).
				HasReturns(dataType.ToSql(), r.BooleanDefault),
		},
		procedureJavascriptSnowflakeAssertions(t, ref, id, arguments, dataType, definition, procedureJavascriptSnowflakeValues{
			comment:           sdk.DefaultProcedureComment,
			isSecure:          false,
			notNull:           false,
			nullInputBehavior: sdk.NullInputBehaviorCalledOnNullInput,
			executeAs:         sdk.ExecuteAsOwner,
		}),
		procedureJavascriptDefaultParametersAssertions(t, ref, id),
	)

	assertWithOptionals := slices.Concat(
		[]assert.TestCheckFuncProvider{
			resourceassert.ProcedureJavascriptResource(t, ref).
				HasName(id.Name()).
				HasDatabase(id.DatabaseName()).
				HasSchema(id.SchemaName()).
				HasFullyQualifiedName(id.FullyQualifiedName()).
				HasSecure(r.BooleanDefault).
				HasNoNullInputBehavior().
				HasComment(comment).
				HasExecuteAsEnum(sdk.ExecuteAsCaller).
				HasProcedureDefinition(definition).
				HasLanguage("JAVASCRIPT").
				HasArguments(arguments...).
				HasReturns(dataType.ToSql(), r.BooleanDefault),
		},
		procedureJavascriptSnowflakeAssertions(t, ref, id, arguments, dataType, definition, procedureJavascriptSnowflakeValues{
			comment:           comment,
			isSecure:          false,
			notNull:           false,
			nullInputBehavior: sdk.NullInputBehaviorCalledOnNullInput,
			executeAs:         sdk.ExecuteAsCaller,
		}),
		procedureJavascriptParametersAssertions(t, ref, optionalParameters),
	)

	assertAfterUnset := slices.Concat(
		[]assert.TestCheckFuncProvider{
			resourceassert.ProcedureJavascriptResource(t, ref).
				HasName(id.Name()).
				HasDatabase(id.DatabaseName()).
				HasSchema(id.SchemaName()).
				HasFullyQualifiedName(id.FullyQualifiedName()).
				HasSecure(r.BooleanDefault).
				HasNoNullInputBehavior().
				HasCommentEmpty().
				HasExecuteAsEmpty().
				HasProcedureDefinition(definition).
				HasLanguage("JAVASCRIPT").
				HasArguments(arguments...).
				HasReturns(dataType.ToSql(), r.BooleanDefault),
		},
		procedureJavascriptSnowflakeAssertions(t, ref, id, arguments, dataType, definition, procedureJavascriptSnowflakeValues{
			comment:           sdk.DefaultProcedureComment,
			isSecure:          false,
			notNull:           false,
			nullInputBehavior: sdk.NullInputBehaviorCalledOnNullInput,
			executeAs:         sdk.ExecuteAsOwner,
		}),
		procedureJavascriptDefaultParametersAssertions(t, ref, id),
	)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ProcedureJavascript),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// 2. Import - without optionals (permissive mode: the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// 3. Update - set optionals
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
						planchecks.ExpectChange(ref, "execute_as", tfjson.ActionUpdate, nil, sdk.String(string(sdk.ExecuteAsCaller))),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 4. Import - with optionals (permissive mode: the changes to the current Snowflake values are suppressed, so the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// 5. Update - unset optionals
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
						planchecks.ExpectChange(ref, "execute_as", tfjson.ActionUpdate, sdk.String(string(sdk.ExecuteAsCaller)), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertAfterUnset...),
			},
		},
	})
}

func TestAcc_ProcedureJavascript_BasicUseCase_Import(t *testing.T) {
	argName := "x"
	dataType := testdatatypes.DataTypeFloat
	id := testClient().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
	definition := testClient().Procedure.SampleJavascriptDefinition(t, argName)

	createRequest := sdk.NewCreateJavascriptProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *sdk.NewProcedureJavascriptReturnsRequest(dataType), definition).
		WithArguments([]sdk.ProcedureArgumentRequest{*sdk.NewProcedureArgumentRequest(argName, dataType)})
	testClient().Procedure.CreateJavascriptWithRequest(t, id, createRequest)
	resourceId := helpers.EncodeResourceIdentifier(id)

	basic := model.ProcedureJavascriptBasicInline("t", id, dataType, definition).
		WithArguments(sdk.NormalizedArgument{Name: argName, DataType: dataType})
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ProcedureJavascript),
		Steps: []resource.TestStep{
			// Import - without optionals (enforcing mode: the Snowflake values are imported)
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				Config:                   config.FromModels(t, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateId:            resourceId,
				ImportStatePersist:       true,
			},
			// The Snowflake values differ from the unset ones, so the plan removes them. Secure and null_input_behavior recreate the procedure.
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "secure", tfjson.ActionDelete, sdk.String(r.BooleanFalse), sdk.String(r.BooleanDefault)),
						planchecks.ExpectChange(ref, "null_input_behavior", tfjson.ActionDelete, sdk.String(string(sdk.NullInputBehaviorCalledOnNullInput)), nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionDelete, sdk.String(sdk.DefaultProcedureComment), nil),
						planchecks.ExpectChange(ref, "execute_as", tfjson.ActionDelete, sdk.String(string(sdk.ExecuteAsOwner)), nil),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.ProcedureJavascriptResource(t, ref).
						HasName(id.Name()).
						HasDatabase(id.DatabaseName()).
						HasSchema(id.SchemaName()).
						HasFullyQualifiedName(id.FullyQualifiedName()).
						HasSecure(r.BooleanDefault).
						HasNoNullInputBehavior().
						HasNoComment().
						HasNoExecuteAs().
						HasProcedureDefinition(definition).
						HasLanguage("JAVASCRIPT"),
				),
			},
		},
	})
}

func TestAcc_ProcedureJavascript_CompleteUseCase(t *testing.T) {
	argName := "x"
	dataType := testdatatypes.DataTypeFloat
	id := testClient().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
	definition := testClient().Procedure.SampleJavascriptDefinition(t, argName)
	arguments := []sdk.NormalizedArgument{{Name: argName, DataType: dataType}}

	// Every attribute differs in state B. The procedure is recreated, because B has an additional argument, so its identifier differs.
	otherArgName := "y"
	idB := sdk.NewSchemaObjectIdentifierWithArguments(id.DatabaseName(), id.SchemaName(), id.Name(), dataType, dataType)
	argumentsB := []sdk.NormalizedArgument{{Name: argName, DataType: dataType}, {Name: otherArgName, DataType: dataType}}
	otherDefinition := testClient().Procedure.SampleJavascriptDefinition(t, otherArgName)

	comment := random.Comment()
	otherComment := random.Comment()
	externalComment := random.Comment()
	parametersA := procedureJavascriptParameterValues{
		enableConsoleOutput: true,
		logLevel:            sdk.LogLevelWarn,
		logEventLevel:       sdk.LogLevelWarn,
		metricLevel:         sdk.MetricLevelAll,
		traceLevel:          sdk.TraceLevelAlways,
	}
	parametersB := procedureJavascriptParameterValues{
		enableConsoleOutput: false,
		logLevel:            sdk.LogLevelInfo,
		logEventLevel:       sdk.LogLevelError,
		metricLevel:         sdk.MetricLevelNone,
		traceLevel:          sdk.TraceLevelOnEvent,
	}

	completeA := model.ProcedureJavascriptBasicInline("t", id, dataType, definition).
		WithArguments(arguments...).
		WithReturns(*sdk.NewProcedureJavascriptReturnsRequest(dataType).WithNotNull(true)).
		WithSecureBool(true).
		WithNullInputBehaviorEnum(sdk.NullInputBehaviorReturnsNullInput).
		WithComment(comment).
		WithExecuteAsEnum(sdk.ExecuteAsCaller).
		WithEnableConsoleOutput(parametersA.enableConsoleOutput).
		WithLogLevelEnum(parametersA.logLevel).
		WithLogEventLevelEnum(parametersA.logEventLevel).
		WithMetricLevelEnum(parametersA.metricLevel).
		WithTraceLevelEnum(parametersA.traceLevel)

	completeB := model.ProcedureJavascriptBasicInline("t", idB, dataType, otherDefinition).
		WithArguments(argumentsB...).
		WithReturns(*sdk.NewProcedureJavascriptReturnsRequest(dataType).WithNotNull(false)).
		WithSecureBool(false).
		WithNullInputBehaviorEnum(sdk.NullInputBehaviorCalledOnNullInput).
		WithComment(otherComment).
		WithExecuteAsEnum(sdk.ExecuteAsRestrictedCaller).
		WithEnableConsoleOutput(parametersB.enableConsoleOutput).
		WithLogLevelEnum(parametersB.logLevel).
		WithLogEventLevelEnum(parametersB.logEventLevel).
		WithMetricLevelEnum(parametersB.metricLevel).
		WithTraceLevelEnum(parametersB.traceLevel)

	ref := completeA.ResourceReference()

	assertCompleteA := slices.Concat(
		[]assert.TestCheckFuncProvider{
			resourceassert.ProcedureJavascriptResource(t, ref).
				HasName(id.Name()).
				HasDatabase(id.DatabaseName()).
				HasSchema(id.SchemaName()).
				HasFullyQualifiedName(id.FullyQualifiedName()).
				HasSecureBool(true).
				HasNullInputBehaviorEnum(sdk.NullInputBehaviorReturnsNullInput).
				HasComment(comment).
				HasExecuteAsEnum(sdk.ExecuteAsCaller).
				HasProcedureDefinition(definition).
				HasLanguage("JAVASCRIPT").
				HasArguments(arguments...).
				HasReturns(dataType.ToSql(), r.BooleanTrue),
		},
		procedureJavascriptSnowflakeAssertions(t, ref, id, arguments, dataType, definition, procedureJavascriptSnowflakeValues{
			comment:           comment,
			isSecure:          true,
			notNull:           true,
			nullInputBehavior: sdk.NullInputBehaviorReturnsNullInput,
			executeAs:         sdk.ExecuteAsCaller,
		}),
		procedureJavascriptParametersAssertions(t, ref, parametersA),
	)

	assertCompleteB := slices.Concat(
		[]assert.TestCheckFuncProvider{
			resourceassert.ProcedureJavascriptResource(t, ref).
				HasName(idB.Name()).
				HasDatabase(idB.DatabaseName()).
				HasSchema(idB.SchemaName()).
				HasFullyQualifiedName(idB.FullyQualifiedName()).
				HasSecureBool(false).
				HasNullInputBehaviorEnum(sdk.NullInputBehaviorCalledOnNullInput).
				HasComment(otherComment).
				HasExecuteAsEnum(sdk.ExecuteAsRestrictedCaller).
				HasProcedureDefinition(otherDefinition).
				HasLanguage("JAVASCRIPT").
				HasArguments(argumentsB...).
				HasReturns(dataType.ToSql(), r.BooleanFalse),
		},
		procedureJavascriptSnowflakeAssertions(t, ref, idB, argumentsB, dataType, otherDefinition, procedureJavascriptSnowflakeValues{
			comment:           otherComment,
			isSecure:          false,
			notNull:           false,
			nullInputBehavior: sdk.NullInputBehaviorCalledOnNullInput,
			executeAs:         sdk.ExecuteAsRestrictedCaller,
		}),
		procedureJavascriptParametersAssertions(t, ref, parametersB),
	)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ProcedureJavascript),
		Steps: []resource.TestStep{
			// 1. Create - complete state A
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, completeA),
				Check:  assertThat(t, assertCompleteA...),
			},
			// 2. Import - enforcing mode: the imported state equals the state after the create
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				Config:                   config.FromModels(t, completeA),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
			},
			// 3. Update - complete state B (every attribute changes, so the procedure is recreated)
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "secure", tfjson.ActionDelete, sdk.String(r.BooleanTrue), sdk.String(r.BooleanFalse)),
						planchecks.ExpectChange(ref, "null_input_behavior", tfjson.ActionDelete, sdk.String(string(sdk.NullInputBehaviorReturnsNullInput)), sdk.String(string(sdk.NullInputBehaviorCalledOnNullInput))),
						planchecks.ExpectChange(ref, "procedure_definition", tfjson.ActionDelete, sdk.String(definition), sdk.String(otherDefinition)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionDelete, sdk.String(comment), sdk.String(otherComment)),
						planchecks.ExpectChange(ref, "execute_as", tfjson.ActionDelete, sdk.String(string(sdk.ExecuteAsCaller)), sdk.String(string(sdk.ExecuteAsRestrictedCaller))),
						planchecks.ExpectChange(ref, "log_level", tfjson.ActionDelete, sdk.String(string(sdk.LogLevelWarn)), sdk.String(string(sdk.LogLevelInfo))),
					},
				},
				Config: config.FromModels(t, completeB),
				Check:  assertThat(t, assertCompleteB...),
			},
			// 4. Update - external changes
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				PreConfig: func() {
					testClient().Procedure.Alter(t, sdk.NewAlterProcedureRequest(idB).
						WithSet(*sdk.NewProcedureSetRequest().
							WithComment(externalComment).
							WithLogLevel(sdk.LogLevelWarn)))
					testClient().Procedure.Alter(t, sdk.NewAlterProcedureRequest(idB).WithExecuteAs(sdk.ExecuteAsCaller))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(otherComment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "execute_as", sdk.String(string(sdk.ExecuteAsRestrictedCaller)), sdk.String(string(sdk.ExecuteAsCaller))),
						planchecks.ExpectDrift(ref, "log_level", sdk.String(string(parametersB.logLevel)), sdk.String(string(sdk.LogLevelWarn))),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(otherComment)),
						planchecks.ExpectChange(ref, "execute_as", tfjson.ActionUpdate, sdk.String(string(sdk.ExecuteAsCaller)), sdk.String(string(sdk.ExecuteAsRestrictedCaller))),
						planchecks.ExpectChange(ref, "log_level", tfjson.ActionUpdate, sdk.String(string(sdk.LogLevelWarn)), sdk.String(string(parametersB.logLevel))),
					},
				},
				Config: config.FromModels(t, completeB),
				Check:  assertThat(t, assertCompleteB...),
			},
			// 5. Update - the procedure is replaced outside of Terraform with one in another language, so it is recreated
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				PreConfig: func() {
					// Replaces the procedure with a SQL one of the same name and argument data types.
					testClient().Procedure.DropProcedureFunc(t, idB)()
					testClient().Procedure.CreateWithIdentifier(t, idB)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "language", sdk.String("JAVASCRIPT"), sdk.String("SQL")),
					},
				},
				Config: config.FromModels(t, completeB),
				Check:  assertThat(t, assertCompleteB...),
			},
		},
	})
}

func TestAcc_ProcedureJavascript_Rename(t *testing.T) {
	argName := "x"
	dataType := testdatatypes.DataTypeFloat
	id := testClient().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
	renamedId := testClient().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
	definition := testClient().Procedure.SampleJavascriptDefinition(t, argName)

	basic := model.ProcedureJavascriptBasicInline("t", id, dataType, definition).
		WithArguments(sdk.NormalizedArgument{Name: argName, DataType: dataType})
	renamed := model.ProcedureJavascriptBasicInline("t", renamedId, dataType, definition).
		WithArguments(sdk.NormalizedArgument{Name: argName, DataType: dataType})
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ProcedureJavascript),
		Steps: []resource.TestStep{
			// 1. Create
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				Config:                   config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.ProcedureJavascriptResource(t, ref).
						HasName(id.Name()).
						HasFullyQualifiedName(id.FullyQualifiedName()),
				),
			},
			// 2. Rename
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, renamed),
				Check: assertThat(t,
					resourceassert.ProcedureJavascriptResource(t, ref).
						HasName(renamedId.Name()).
						HasFullyQualifiedName(renamedId.FullyQualifiedName()),
					resourceshowoutputassert.ProcedureShowOutput(t, ref).
						HasName(renamedId.Name()),
				),
			},
		},
	})
}

func TestAcc_ProcedureJavascript_Import_AnotherType(t *testing.T) {
	procedure, cleanup := testClient().Procedure.CreateSql(t)
	t.Cleanup(cleanup)
	id := procedure.ID()

	argName := "x"
	dataType := testdatatypes.DataTypeFloat
	definition := testClient().Procedure.SampleJavascriptDefinition(t, argName)
	basic := model.ProcedureJavascriptBasicInline("t", id, dataType, definition).
		WithArguments(sdk.NormalizedArgument{Name: argName, DataType: dataType})

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: functionsAndProceduresProviderFactory,
				Config:                   config.FromModels(t, basic),
				ResourceName:             basic.ResourceReference(),
				ImportState:              true,
				ImportStateId:            helpers.EncodeResourceIdentifier(id),
				ExpectError:              regexp.MustCompile(`invalid language, expected JAVASCRIPT, got SQL`),
			},
		},
	})
}

type procedureJavascriptSnowflakeValues struct {
	comment           string
	isSecure          bool
	notNull           bool
	nullInputBehavior sdk.NullInputBehavior
	executeAs         sdk.ExecuteAs
}

type procedureJavascriptParameterValues struct {
	enableConsoleOutput bool
	logLevel            sdk.LogLevel
	logEventLevel       sdk.LogLevel
	metricLevel         sdk.MetricLevel
	traceLevel          sdk.TraceLevel
}

func procedureJavascriptSnowflakeAssertions(
	t *testing.T,
	ref string,
	id sdk.SchemaObjectIdentifierWithArguments,
	arguments []sdk.NormalizedArgument,
	returnType datatypes.DataType,
	definition string,
	expected procedureJavascriptSnowflakeValues,
) []assert.TestCheckFuncProvider {
	t.Helper()
	return []assert.TestCheckFuncProvider{
		resourceshowoutputassert.ProcedureShowOutput(t, ref).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasSchemaName(id.SchemaName()).
			HasCatalogName(id.DatabaseName()).
			HasIsBuiltin(false).
			HasIsAggregate(false).
			HasIsAnsi(false).
			HasMinNumArguments(len(arguments)).
			HasMaxNumArguments(len(arguments)).
			HasArguments(arguments...).
			HasReturnType(returnType.ToSql()).
			HasDescription(expected.comment).
			HasIsTableFunction(false).
			HasValidForClustering(false).
			HasIsSecure(expected.isSecure).
			HasNoSecrets().
			HasNoExternalAccessIntegrations(),
		resourceshowoutputassert.ProcedureDescribeOutput(t, ref).
			HasSignature(arguments...).
			HasReturns(returnType, expected.notNull).
			HasLanguage("JAVASCRIPT").
			HasNullHandling(expected.nullInputBehavior).
			HasVolatility(sdk.ReturnResultsBehaviorVolatile).
			HasBody(definition).
			HasNoExternalAccessIntegrations().
			HasNoSecrets().
			HasNoImports().
			HasEmptyHandler().
			HasEmptyRuntimeVersion().
			HasNoPackages().
			HasEmptyTargetPath().
			HasNoInstalledPackages().
			HasEmptyArtifactRepository().
			HasNoArtifactRepositoryPackages().
			HasNoArtifactRepositoryInstalledPackages().
			HasExecuteAs(expected.executeAs),
	}
}

func procedureJavascriptDefaultParametersAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifierWithArguments) []assert.TestCheckFuncProvider {
	t.Helper()
	return []assert.TestCheckFuncProvider{
		objectparametersassert.ProcedureParameters(t, id).
			HasAllDefaults().
			HasAllDefaultsExplicit(),
		resourceparametersassert.ProcedureResourceParameters(t, ref).
			HasAllDefaults(),
	}
}

func procedureJavascriptParametersAssertions(t *testing.T, ref string, expected procedureJavascriptParameterValues) []assert.TestCheckFuncProvider {
	t.Helper()
	return []assert.TestCheckFuncProvider{
		resourceassert.ProcedureJavascriptResource(t, ref).
			HasEnableConsoleOutput(expected.enableConsoleOutput).
			HasLogLevelEnum(expected.logLevel).
			HasLogEventLevelEnum(expected.logEventLevel).
			HasMetricLevelEnum(expected.metricLevel).
			HasTraceLevelEnum(expected.traceLevel),
		resourceparametersassert.ProcedureResourceParameters(t, ref).
			HasEnableConsoleOutput(expected.enableConsoleOutput).
			HasLogLevel(expected.logLevel).
			HasLogEventLevel(expected.logEventLevel).
			HasMetricLevel(expected.metricLevel).
			HasTraceLevel(expected.traceLevel),
	}
}
