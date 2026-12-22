//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testvars"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TODO [SNOW-1850370]: 'ExtendedIn' struct for procedures not support keyword "CLASS" now
func TestInt_Procedures(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	secretId := testClientHelper().Ids.RandomSchemaObjectIdentifier()

	networkRule, networkRuleCleanup := testClientHelper().NetworkRule.Create(t)
	t.Cleanup(networkRuleCleanup)

	secret, secretCleanup := testClientHelper().Secret.CreateWithGenericString(t, secretId, "test_secret_string")
	t.Cleanup(secretCleanup)

	externalAccessIntegration, externalAccessIntegrationCleanup := testClientHelper().ExternalAccessIntegration.CreateExternalAccessIntegrationWithNetworkRuleAndSecret(t, networkRule.ID(), secret.ID())
	t.Cleanup(externalAccessIntegrationCleanup)

	secretId2 := testClientHelper().Ids.RandomSchemaObjectIdentifier()
	secret2, secret2Cleanup := testClientHelper().Secret.CreateWithGenericString(t, secretId2, "test_secret_string_2")
	t.Cleanup(secret2Cleanup)

	externalAccessIntegration2, externalAccessIntegration2Cleanup := testClientHelper().ExternalAccessIntegration.CreateExternalAccessIntegrationWithNetworkRuleAndSecret(t, networkRule.ID(), secret2.ID())
	t.Cleanup(externalAccessIntegration2Cleanup)

	hasCommonFields := func(p *objectassert.ProcedureAssert, id sdk.SchemaObjectIdentifierWithArguments) *objectassert.ProcedureAssert {
		return p.
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasSchemaName(id.SchemaName()).
			HasCatalogName(id.DatabaseName()).
			HasIsBuiltin(false).
			HasIsAnsi(false).
			HasValidForClustering(false)
	}

	tmpJavaProcedure := testClientHelper().CreateSampleJavaProcedureAndJarOnUserStage(t)
	tmpJavaProcedure2 := testClientHelper().CreateSampleJavaProcedureAndJarOnUserStage(t)
	tmpPythonFunction := testClientHelper().CreateSamplePythonFunctionAndModuleOnUserStage(t)
	tmpPythonFunction2 := testClientHelper().CreateSamplePythonFunctionAndModuleOnUserStage(t)

	// TODO [SNOW-1850370]: AutoEventLogging is excluded - every value ends with invalid value [OFF] for parameter 'AUTO_EVENT_LOGGING'.
	assertProcedureParametersDetails := func(t *testing.T, id sdk.SchemaObjectIdentifierWithArguments, expectedEnableConsoleOutput bool, expectedLogLevel sdk.LogLevel, expectedLogEventLevel sdk.LogLevel, expectedMetricLevel sdk.MetricLevel, expectedTraceLevel sdk.TraceLevel) {
		t.Helper()

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasEnableConsoleOutput(expectedEnableConsoleOutput).
				HasLogLevel(expectedLogLevel).
				HasLogEventLevel(expectedLogEventLevel).
				HasMetricLevel(expectedMetricLevel).
				HasTraceLevel(expectedTraceLevel),
		)
	}

	t.Run("create procedure for Java - inline minimal", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		definition := testClientHelper().Procedure.SampleJavaDefinition(t, className, funcName, argName)
		packages := []string{"com.snowflake:snowpark:1.14.0"}

		request := sdk.NewCreateJavaProcedureRequest(id.SchemaObjectId(), *returns, "11", packages, handler).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreateJava(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("JAVA").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasHandler(handler).
				HasRuntimeVersion("11").
				HasEmptyPackages().
				HasSnowparkVersion("1.14.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Java - inline full", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		secondArgument := sdk.NewProcedureArgumentRequest(secondArgName, secondDataType)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).
			WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		definition := testClientHelper().Procedure.SampleJavaDefinition(t, className, funcName, argName, "secondArg")
		jarName := fmt.Sprintf("tf-%d-%s.jar", time.Now().Unix(), random.AlphaN(5))
		targetPath := fmt.Sprintf("@~/%s", jarName)
		packages := []string{
			"com.snowflake:snowpark:1.14.0",
			"com.snowflake:telemetry:0.1.0",
		}

		request := sdk.NewCreateJavaProcedureRequest(id.SchemaObjectId(), *returns, "11", packages, handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithComment("comment").
			WithImports([]string{tmpJavaProcedure.JarLocation(), tmpJavaProcedure2.JarLocation()}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithTargetPath(targetPath).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreateJava(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))
		t.Cleanup(testClientHelper().Stage.RemoveFromUserStageFunc(t, jarName))

		proc, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, proc), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}, sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, proc.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("JAVA").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("11").
				HasExactlyPackagesInAnyOrder("com.snowflake:telemetry:0.1.0").
				HasSnowparkVersion("1.14.0").
				HasTargetPath(sdk.ProcedureTargetPathDetails{StageLocation: "~", PathOnStage: jarName}).
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Java - staged minimal", func(t *testing.T) {
		dataType := tmpJavaProcedure.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaProcedure.JavaHandler()
		importPath := tmpJavaProcedure.JarLocation()
		packages := []string{
			"com.snowflake:snowpark:1.14.0",
			"com.snowflake:telemetry:0.1.0",
		}

		requestStaged := sdk.NewCreateJavaProcedureRequest(id.SchemaObjectId(), *returns, "11", packages, handler).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithImports([]string{importPath})

		err := client.Procedures.CreateJava(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("JAVA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasImports(sdk.NormalizedPath{
					StageLocation: "~", PathOnStage: tmpJavaProcedure.JarName,
				}).
				HasHandler(handler).
				HasRuntimeVersion("11").
				HasExactlyPackagesInAnyOrder("com.snowflake:telemetry:0.1.0").
				HasSnowparkVersion("1.14.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Java - staged full", func(t *testing.T) {
		dataType := tmpJavaProcedure.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).
			WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaProcedure.JavaHandler()
		packages := []string{
			"com.snowflake:snowpark:1.14.0",
			"com.snowflake:telemetry:0.1.0",
		}

		requestStaged := sdk.NewCreateJavaProcedureRequest(id.SchemaObjectId(), *returns, "11", packages, handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithComment("comment").
			WithImports([]string{tmpJavaProcedure.JarLocation(), tmpJavaProcedure2.JarLocation()}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}})

		err := client.Procedures.CreateJava(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("JAVA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("11").
				HasExactlyPackagesInAnyOrder("com.snowflake:telemetry:0.1.0").
				HasSnowparkVersion("1.14.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Java - different stage", func(t *testing.T) {
		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)

		tmpJavaProcedureDifferentStage := testClientHelper().CreateSampleJavaProcedureAndJarOnStage(t, stage)

		dataType := tmpJavaProcedureDifferentStage.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaProcedureDifferentStage.JavaHandler()
		importPath := tmpJavaProcedureDifferentStage.JarLocation()
		packages := []string{
			"com.snowflake:snowpark:1.14.0",
		}

		requestStaged := sdk.NewCreateJavaProcedureRequest(id.SchemaObjectId(), *returns, "11", packages, handler).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithImports([]string{importPath})

		err := client.Procedures.CreateJava(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasImports(sdk.NormalizedPath{
					StageLocation: stage.ID().FullyQualifiedName(), PathOnStage: tmpJavaProcedureDifferentStage.JarName,
				}).
				HasHandler(handler).
				HasNoTargetPath(),
		)
	})

	// proves that we don't get default argument values from SHOW and DESCRIBE
	t.Run("create procedure for Java - default argument value", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType).WithDefaultValue(`'abc'`)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		definition := testClientHelper().Procedure.SampleJavaDefinition(t, className, funcName, argName)
		packages := []string{"com.snowflake:snowpark:1.14.0"}

		request := sdk.NewCreateJavaProcedureRequest(id.SchemaObjectId(), *returns, "11", packages, handler).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreateJava(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.ProcedureFromObject(t, procedure).
				HasReturnTypeRaw(dataType.ToLegacyDataTypeSql()),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}),
		)
	})

	t.Run("create procedure for Javascript - inline minimal", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "d"
		definition := testClientHelper().Procedure.SampleJavascriptDefinition(t, argName)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)

		request := sdk.NewCreateJavascriptProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *sdk.NewProcedureJavascriptReturnsRequest(dataType), definition).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument})

		err := client.Procedures.CreateJavascript(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeFloat}).
				HasArgumentsRaw("FLOAT").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("JAVASCRIPT").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Javascript - inline full", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		// JavaScript argument names have to be valid identifiers (090217 (42601): Invalid argument name(s): 'weird Arg.name'), so the weird name cannot be used here.
		secondArgName := "secondArg"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		argName := "d"
		definition := testClientHelper().Procedure.SampleJavascriptDefinition(t, argName)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		secondArgument := sdk.NewProcedureArgumentRequest(secondArgName, secondDataType)
		request := sdk.NewCreateJavascriptProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *sdk.NewProcedureJavascriptReturnsRequest(dataType).WithNotNull(true), definition).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithExecuteAs(sdk.ExecuteAsCaller).
			WithComment("comment")

		err := client.Procedures.CreateJavascript(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeFloat}, sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("FLOAT", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("JAVASCRIPT").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Python - inline minimal", func(t *testing.T) {
		dataType := testdatatypes.DataTypeNumber_36_2
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "i"
		funcName := "dump"
		definition := testClientHelper().Procedure.SamplePythonDefinition(t, funcName, argName)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		packages := []string{
			"snowflake-snowpark-python==1.14.0",
		}
		request := sdk.NewCreatePythonProcedureRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, funcName).
			WithPackages(packages).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeNumber}).
				HasArgumentsRaw("NUMBER").
				HasReturnType(testdatatypes.DataTypeNumber).
				HasReturnTypeRaw("NUMBER").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("PYTHON").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasHandler(funcName).
				HasRuntimeVersion(testvars.PythonRuntime).
				HasEmptyPackages().
				HasSnowparkVersion("1.14.0").
				HasNoArtifactRepository().
				HasNoArtifactRepositoryPackages().
				HasNoArtifactRepositoryInstalledPackages().
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Python - inline full", func(t *testing.T) {
		dataType := testdatatypes.DataTypeNumber_36_2
		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)
		artifactRepositoryId := sdk.NewSchemaObjectIdentifier("SNOWFLAKE", "SNOWPARK", "PYPI_SHARED_REPOSITORY")

		argName := "i"
		funcName := "dump"
		definition := testClientHelper().Procedure.SamplePythonDefinition(t, funcName, argName, "secondArg")
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).
			WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		secondArgument := sdk.NewProcedureArgumentRequest(secondArgName, secondDataType)
		packages := []string{
			"snowflake-snowpark-python==1.14.0",
			"absl-py==0.12.0",
			"about-time==4.2.1",
		}

		request := sdk.NewCreatePythonProcedureRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, funcName).
			WithOrReplace(true).
			WithSecure(true).
			WithArtifactRepository(artifactRepositoryId).
			WithPackages(packages).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithComment("comment").
			WithImports([]string{tmpPythonFunction.PythonModuleLocation(), tmpPythonFunction2.PythonModuleLocation()}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithExecuteAs(sdk.ExecuteAsCaller).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeNumber}, sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("NUMBER", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeNumber).
				HasReturnTypeRaw("NUMBER").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("PYTHON").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction.PythonFileName()},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction2.PythonFileName()},
				).
				HasHandler(funcName).
				HasRuntimeVersion(testvars.PythonRuntime).
				// Once the artifact repository is used, Snowflake moves the packages from PACKAGES to ARTIFACT_REPOSITORY_PACKAGES.
				HasNoPackages().
				HasArtifactRepository(artifactRepositoryId).
				HasArtifactRepositoryPackages(packages...).
				HasArtifactRepositoryInstalledPackagesNotEmpty().
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Python - staged minimal", func(t *testing.T) {
		dataType := testdatatypes.DataTypeVarchar_100
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "i"
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		packages := []string{
			"snowflake-snowpark-python==1.14.0",
		}
		request := sdk.NewCreatePythonProcedureRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, tmpPythonFunction.PythonHandler()).
			WithPackages(packages).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithImports([]string{tmpPythonFunction.PythonModuleLocation()})

		err := client.Procedures.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("PYTHON").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasImports(sdk.NormalizedPath{
					StageLocation: "~", PathOnStage: tmpPythonFunction.PythonFileName(),
				}).
				HasHandler(tmpPythonFunction.PythonHandler()).
				HasRuntimeVersion(testvars.PythonRuntime).
				HasEmptyPackages().
				HasSnowparkVersion("1.14.0").
				HasNoArtifactRepository().
				HasNoArtifactRepositoryPackages().
				HasNoArtifactRepositoryInstalledPackages().
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Python - staged full", func(t *testing.T) {
		dataType := testdatatypes.DataTypeVarchar_100
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "i"
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).
			WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		packages := []string{
			"snowflake-snowpark-python==1.14.0",
			"absl-py==0.12.0",
			"about-time==4.2.1",
		}

		request := sdk.NewCreatePythonProcedureRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, tmpPythonFunction.PythonHandler()).
			WithOrReplace(true).
			WithSecure(true).
			WithPackages(packages).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithComment("comment").
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithImports([]string{tmpPythonFunction.PythonModuleLocation(), tmpPythonFunction2.PythonModuleLocation()}).
			WithExecuteAs(sdk.ExecuteAsCaller)

		err := client.Procedures.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("PYTHON").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction.PythonFileName()},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction2.PythonFileName()},
				).
				HasHandler(tmpPythonFunction.PythonHandler()).
				HasRuntimeVersion(testvars.PythonRuntime).
				HasExactlyPackagesInAnyOrder("about-time==4.2.1", "absl-py==0.12.0").
				HasSnowparkVersion("1.14.0").
				HasNoArtifactRepository().
				HasNoArtifactRepositoryPackages().
				HasNoArtifactRepositoryInstalledPackages().
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Scala - inline minimal", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		definition := testClientHelper().Procedure.SampleScalaDefinition(t, className, funcName, argName)
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		packages := []string{"com.snowflake:snowpark:1.14.0"}

		request := sdk.NewCreateScalaProcedureRequest(id.SchemaObjectId(), *returns, "2.12", packages, handler).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreateScala(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("SCALA").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasEmptyPackages().
				HasSnowparkVersion("1.14.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Scala - inline full", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).
			WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		definition := testClientHelper().Procedure.SampleScalaDefinition(t, className, funcName, argName, "secondArg")
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		secondArgument := sdk.NewProcedureArgumentRequest(secondArgName, secondDataType)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		jarName := fmt.Sprintf("tf-%d-%s.jar", time.Now().Unix(), random.AlphaN(5))
		targetPath := fmt.Sprintf("@~/%s", jarName)
		packages := []string{
			"com.snowflake:snowpark:1.14.0",
			"com.snowflake:telemetry:0.1.0",
		}

		request := sdk.NewCreateScalaProcedureRequest(id.SchemaObjectId(), *returns, "2.12", packages, handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithComment("comment").
			WithImports([]string{tmpJavaProcedure.JarLocation(), tmpJavaProcedure2.JarLocation()}).
			WithTargetPath(targetPath).
			WithExecuteAs(sdk.ExecuteAsCaller).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithProcedureDefinitionWrapped(definition)

		err := client.Procedures.CreateScala(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))
		t.Cleanup(testClientHelper().Stage.RemoveFromUserStageFunc(t, jarName))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}, sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("SCALA").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasExactlyPackagesInAnyOrder("com.snowflake:telemetry:0.1.0").
				HasSnowparkVersion("1.14.0").
				HasTargetPath(sdk.ProcedureTargetPathDetails{StageLocation: "~", PathOnStage: jarName}).
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Scala - staged minimal", func(t *testing.T) {
		dataType := tmpJavaProcedure.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaProcedure.JavaHandler()
		importPath := tmpJavaProcedure.JarLocation()
		packages := []string{"com.snowflake:snowpark:1.14.0"}

		requestStaged := sdk.NewCreateScalaProcedureRequest(id.SchemaObjectId(), *returns, "2.12", packages, handler).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithImports([]string{importPath})

		err := client.Procedures.CreateScala(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("SCALA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasImports(sdk.NormalizedPath{
					StageLocation: "~", PathOnStage: tmpJavaProcedure.JarName,
				}).
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasEmptyPackages().
				HasSnowparkVersion("1.14.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for Scala - staged full", func(t *testing.T) {
		dataType := tmpJavaProcedure.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewProcedureArgumentRequest(argName, dataType)
		handler := tmpJavaProcedure.JavaHandler()

		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).
			WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		packages := []string{
			"com.snowflake:snowpark:1.14.0",
			"com.snowflake:telemetry:0.1.0",
		}

		requestStaged := sdk.NewCreateScalaProcedureRequest(id.SchemaObjectId(), *returns, "2.12", packages, handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.ProcedureArgumentRequest{*argument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithComment("comment").
			WithExecuteAs(sdk.ExecuteAsCaller).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithImports([]string{tmpJavaProcedure.JarLocation(), tmpJavaProcedure2.JarLocation()})

		err := client.Procedures.CreateScala(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("SCALA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaProcedure2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasExactlyPackagesInAnyOrder("com.snowflake:telemetry:0.1.0").
				HasSnowparkVersion("1.14.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for SQL - inline minimal", func(t *testing.T) {
		argName := "x y"
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		definition := testClientHelper().Procedure.SampleSqlDefinition(t)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureSqlArgumentRequest(argName, dataType)
		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.ProcedureSqlArgumentRequest{*argument})

		err := client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArgumentsRaw("FLOAT").
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeFloat}).
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("SQL").
				HasBody(definition).
				HasNoNullHandling().
				HasNoVolatility().
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	// proves that we don't get default argument values from SHOW and DESCRIBE
	t.Run("create procedure for SQL - default argument value", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		definition := testClientHelper().Procedure.SampleSqlDefinition(t)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureSqlArgumentRequest(argName, dataType).WithDefaultValue("3.123")
		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.ProcedureSqlArgumentRequest{*argument})

		err := client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.ProcedureFromObject(t, procedure).
				HasReturnTypeRaw(dataType.ToLegacyDataTypeSql()),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}),
		)
	})

	t.Run("create procedure for SQL - inline full", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat
		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		definition := testClientHelper().Procedure.SampleSqlDefinition(t)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewProcedureSqlArgumentRequest(argName, dataType)
		secondArgument := sdk.NewProcedureSqlArgumentRequest(secondArgName, secondDataType)
		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.ProcedureSqlArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithExecuteAs(sdk.ExecuteAsCaller).
			WithComment("comment")

		err := client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(sdk.ShowArgument{DataType: testdatatypes.DataTypeFloat}, sdk.ShowArgument{DataType: testdatatypes.DataTypeVarchar}).
				HasArgumentsRaw("FLOAT", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("SQL").
				HasBody(definition).
				// TODO [SNOW-1348103]: null handling is not returned and is present in create syntax
				HasNoNullHandling().
				HasNoVolatility().
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for SQL - argument modes", func(t *testing.T) {
		returnDataType := testdatatypes.DataTypeFloat
		definition := testClientHelper().Procedure.SampleSqlDefinition(t)

		firstDataType := testdatatypes.DataTypeNumber
		secondDataType := testdatatypes.DataTypeVarchar
		thirdDataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(firstDataType, secondDataType, thirdDataType)

		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*sdk.NewProcedureReturnsResultDataTypeRequest(returnDataType))
		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.ProcedureSqlArgumentRequest{
				*sdk.NewProcedureSqlArgumentRequest("FIRST", firstDataType).WithArgMode(sdk.ProcedureArgumentModeIn),
				*sdk.NewProcedureSqlArgumentRequest("SECOND", secondDataType).WithArgMode(sdk.ProcedureArgumentModeOut),
				*sdk.NewProcedureSqlArgumentRequest("THIRD", thirdDataType),
			})

		err := client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		assertThatObject(
			t, hasCommonFields(objectassert.Procedure(t, id), id).
				HasMinNumArguments(3).
				HasMaxNumArguments(3).
				HasArgumentsRaw("NUMBER", "VARCHAR", "FLOAT").
				HasArguments(
					sdk.ShowArgument{DataType: firstDataType, Mode: new(sdk.ProcedureArgumentModeIn)},
					sdk.ShowArgument{DataType: secondDataType, Mode: new(sdk.ProcedureArgumentModeOut)},
					sdk.ShowArgument{DataType: thirdDataType},
				),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExactlySignature(
					sdk.NormalizedArgument{Name: "FIRST", DataType: firstDataType},
					sdk.NormalizedArgument{Name: "SECOND", DataType: secondDataType},
					sdk.NormalizedArgument{Name: "THIRD", DataType: thirdDataType},
				),
		)
	})

	t.Run("create procedure for SQL - no arguments", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments()

		definition := testClientHelper().Procedure.SampleSqlDefinition(t)
		dt := sdk.NewProcedureReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*dt)
		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition)

		err := client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		procedure, err := client.Procedures.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.ProcedureFromObject(t, procedure), id).
				HasIsAggregate(false).
				HasMinNumArguments(0).
				HasMaxNumArguments(0).
				HasNoArguments().
				HasNoArgumentsRaw().
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription(sdk.DefaultProcedureComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, procedure.ID()).
				HasNoSignature().
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("SQL").
				HasBody(definition).
				HasNoNullHandling().
				HasNoVolatility().
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for SQL - if not exists", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		argument := sdk.NewProcedureSqlArgumentRequest(argName, dataType)
		returns := sdk.NewProcedureReturnsRequest().WithResultDataType(*sdk.NewProcedureReturnsResultDataTypeRequest(dataType))
		definition := testClientHelper().Procedure.SampleSqlDefinition(t)

		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithIfNotExists(true).
			WithArguments([]sdk.ProcedureSqlArgumentRequest{*argument}).
			WithComment("original comment")

		err := client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasName(id.Name()).
				HasDescription("original comment"),
		)

		// the second statement is skipped, so the procedure stays unchanged
		err = client.Procedures.CreateSql(ctx, request.WithComment("other comment"))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasName(id.Name()).
				HasDescription("original comment"),
		)
	})

	t.Run("create procedure for SQL - or replace with name change and args change", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat
		otherDataType := testdatatypes.DataTypeVarchar
		definition := testClientHelper().Procedure.SampleSqlDefinition(t)

		createOrReplace := func(id sdk.SchemaObjectIdentifierWithArguments, argDataType datatypes.DataType, comment string) {
			t.Helper()
			request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(
				id.SchemaObjectId(),
				*sdk.NewProcedureReturnsRequest().WithResultDataType(*sdk.NewProcedureReturnsResultDataTypeRequest(dataType)),
				definition,
			).
				WithOrReplace(true).
				WithArguments([]sdk.ProcedureSqlArgumentRequest{*sdk.NewProcedureSqlArgumentRequest(argName, argDataType)}).
				WithComment(comment)
			require.NoError(t, client.Procedures.CreateSql(ctx, request))
			t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))
		}

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		createOrReplace(id, dataType, "original comment")
		assertThatObject(t, objectassert.Procedure(t, id).HasDescription("original comment"))

		// the same name and arguments: the procedure is replaced
		createOrReplace(id, dataType, "replaced comment")
		assertThatObject(t, objectassert.Procedure(t, id).HasDescription("replaced comment"))

		// a different name and the same arguments: a new procedure is created and the original one stays
		otherNameId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		createOrReplace(otherNameId, dataType, "other name comment")
		assertThatObject(t, objectassert.Procedure(t, id).HasDescription("replaced comment"))
		assertThatObject(t, objectassert.Procedure(t, otherNameId).HasDescription("other name comment"))

		// the same name and different arguments: a new overload is created and the original one stays
		otherArgsId := sdk.NewSchemaObjectIdentifierWithArguments(id.DatabaseName(), id.SchemaName(), id.Name(), otherDataType)
		createOrReplace(otherArgsId, otherDataType, "other args comment")
		assertThatObject(t, objectassert.Procedure(t, id).HasDescription("replaced comment"))
		assertThatObject(t, objectassert.Procedure(t, otherArgsId).HasDescription("other args comment"))
	})

	// Snowflake accepts the procedure parameters in CREATE PROCEDURE but ignores them (only ALTER PROCEDURE SET sets them),
	// that is why they are not a part of the create request.
	t.Run("create procedure for SQL - parameters in create are ignored", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(testdatatypes.DataTypeFloat)

		_, err := client.ExecForTests(ctx, fmt.Sprintf(
			`CREATE PROCEDURE %s(x FLOAT) RETURNS FLOAT LANGUAGE SQL ENABLE_CONSOLE_OUTPUT = true LOG_LEVEL = 'WARN' LOG_EVENT_LEVEL = 'WARN' METRIC_LEVEL = 'ALL' TRACE_LEVEL = 'ALWAYS' AS 'BEGIN RETURN x; END;'`,
			id.SchemaObjectId().FullyQualifiedName(),
		))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create procedure for SQL: returns table", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(testdatatypes.DataTypeVarchar)

		column1 := sdk.NewProcedureColumnRequest("id", testdatatypes.DataTypeInteger)
		column2 := sdk.NewProcedureColumnRequest("price", testdatatypes.DataTypeDouble)
		column3 := sdk.NewProcedureColumnRequest("third", testdatatypes.DataTypeGeometry)
		returnsTable := sdk.NewProcedureReturnsTableRequest().WithColumns([]sdk.ProcedureColumnRequest{*column1, *column2, *column3})
		expectedReturnDataType, err := datatypes.ParseDataType(fmt.Sprintf("TABLE(id %s, price %s, third %s)", datatypes.NumberLegacyDataType, datatypes.FloatLegacyDataType, datatypes.GeometryLegacyDataType))
		require.NoError(t, err)
		definition := `
		DECLARE
			res RESULTSET DEFAULT (SELECT * FROM invoices WHERE id = :id);
		BEGIN
			RETURN TABLE(res);
		END;`
		returns := sdk.NewProcedureReturnsRequest().WithTable(*returnsTable)
		argument := sdk.NewProcedureSqlArgumentRequest("id", testdatatypes.DataTypeVarchar)
		request := sdk.NewCreateSqlProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithOrReplace(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithArguments([]sdk.ProcedureSqlArgumentRequest{*argument})
		err = client.Procedures.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasCreatedOnNotEmpty().
				HasName(id.Name()).
				HasSchemaName(id.SchemaName()).
				HasReturnType(expectedReturnDataType),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasReturns(sdk.NormalizedReturns{DataType: expectedReturnDataType, NotNull: false}),
		)
	})

	t.Run("show parameters", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		param, err := client.Parameters.ShowObjectParameter(ctx, sdk.ObjectParameterLogLevel, sdk.Object{ObjectType: sdk.ObjectTypeProcedure, Name: id})
		require.NoError(t, err)
		assert.Equal(t, string(sdk.LogLevelOff), param.Value)

		parameters, err := client.Parameters.ShowParameters(ctx, &sdk.ShowParametersOptions{
			In: &sdk.ParametersIn{
				Procedure: id,
			},
		})
		require.NoError(t, err)

		assertThatObject(
			t, objectparametersassert.ProcedureParametersPrefetched(t, id, parameters).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		// check that ShowParameters on procedure level works too
		parameters, err = client.Procedures.ShowParameters(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectparametersassert.ProcedureParametersPrefetched(t, id, parameters).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		// NOTE [SNOW-4233370]: unlike other object types, Snowflake does not expose a CREATE PROCEDURE
		// clause for LOG_LEVEL/LOG_EVENT_LEVEL/METRIC_LEVEL/TRACE_LEVEL/ENABLE_CONSOLE_OUTPUT/AUTO_EVENT_LOGGING
		// (no CreateFor*ProcedureRequest exposes parameter fields), so a "create with all catalog params" test
		// isn't possible for this object; HasAllDefaultsExplicit() above is the closest equivalent, asserting
		// that a freshly created procedure reports catalog defaults for all of them. The SET/UNSET round trip
		// for all of these parameters is covered by the "alter procedure: set and unset all for Java/SQL" tests
		// below via assertProcedureParametersDetails.
	})

	// This covers the generic/catalog-driven parameter path (SetObjectParameterOnObjectRaw / UnsetObjectParameterOnObjectRaw),
	// distinct from the Procedure-specific hand-written Alter(...).WithSet/WithUnset(...) builder methods covered elsewhere
	// in this file. It targets MetricLevel and EnableConsoleOutput specifically because their catalog-level tagging
	// (pkg/sdk/generator/defs/parameters_def.go) was extended to include Function/Procedure as part of SNOW-4233370 -
	// this confirms SET/UNSET/read-back for the Procedure level actually works end to end against a live account, not
	// just that the catalog metadata compiles.
	t.Run("set and unset object parameter on procedure object - generic/catalog path", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup)
		id := p.ID()
		object := sdk.Object{ObjectType: sdk.ObjectTypeProcedure, Name: id}

		metricLevelParam, err := client.Parameters.ShowObjectParameter(ctx, sdk.ObjectParameterMetricLevel, object)
		require.NoError(t, err)
		assert.Equal(t, string(sdk.MetricLevelNone), metricLevelParam.Value)

		enableConsoleOutputParam, err := client.Parameters.ShowObjectParameter(ctx, sdk.ObjectParameterEnableConsoleOutput, object)
		require.NoError(t, err)
		assert.Equal(t, "false", enableConsoleOutputParam.Value)

		err = client.Parameters.SetObjectParameterOnObjectRaw(ctx, sdk.NewSetObjectParameterOnObjectRawParameterRequest(object.ObjectType, object.Name, string(sdk.ObjectParameterMetricLevel), string(sdk.MetricLevelAll)))
		require.NoError(t, err)
		t.Cleanup(func() {
			err := client.Parameters.UnsetObjectParameterOnObjectRaw(ctx, sdk.NewUnsetObjectParameterOnObjectRawParameterRequest(object.ObjectType, object.Name, string(sdk.ObjectParameterMetricLevel)))
			require.NoError(t, err)
		})

		err = client.Parameters.SetObjectParameterOnObjectRaw(ctx, sdk.NewSetObjectParameterOnObjectRawParameterRequest(object.ObjectType, object.Name, string(sdk.ObjectParameterEnableConsoleOutput), "true"))
		require.NoError(t, err)
		t.Cleanup(func() {
			err := client.Parameters.UnsetObjectParameterOnObjectRaw(ctx, sdk.NewUnsetObjectParameterOnObjectRawParameterRequest(object.ObjectType, object.Name, string(sdk.ObjectParameterEnableConsoleOutput)))
			require.NoError(t, err)
		})

		metricLevelParam, err = client.Parameters.ShowObjectParameter(ctx, sdk.ObjectParameterMetricLevel, object)
		require.NoError(t, err)
		assert.Equal(t, string(sdk.MetricLevelAll), metricLevelParam.Value)
		assert.Equal(t, sdk.ParameterTypeProcedure, metricLevelParam.Level)

		enableConsoleOutputParam, err = client.Parameters.ShowObjectParameter(ctx, sdk.ObjectParameterEnableConsoleOutput, object)
		require.NoError(t, err)
		assert.Equal(t, "true", enableConsoleOutputParam.Value)
		assert.Equal(t, sdk.ParameterTypeProcedure, enableConsoleOutputParam.Level)
	})

	t.Run("alter procedure: rename", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		nid := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(id.ArgumentDataTypes()...)

		err := client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithRenameTo(nid.SchemaObjectId()))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, nid))

		_, err = client.Procedures.ShowByID(ctx, id)
		assert.ErrorIs(t, err, collections.ErrObjectNotFound)

		e, err := client.Procedures.ShowByID(ctx, nid)
		require.NoError(t, err)
		require.Equal(t, nid.Name(), e.Name)
	})

	t.Run("alter procedure: set and unset all for Java", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateJava(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasName(id.Name()).
				HasDescription(sdk.DefaultProcedureComment),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		request := sdk.NewAlterProcedureRequest(id).WithSet(
			*sdk.NewProcedureSetRequest().
				WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration}).
				WithSecrets(sdk.SecretsList{SecretsList: []sdk.SecretReference{{VariableName: "abc", Name: secretId}}}).
				// TODO [SNOW-1850370]: every value end with invalid value [OFF] for parameter 'AUTO_EVENT_LOGGING'
				// WithAutoEventLogging(sdk.AutoEventLoggingAll).
				WithEnableConsoleOutput(true).
				WithLogLevel(sdk.LogLevelWarn).
				WithLogEventLevel(sdk.LogLevelWarn).
				WithMetricLevel(sdk.MetricLevelAll).
				WithTraceLevel(sdk.TraceLevelAlways).
				WithComment("new comment"),
		)

		err := client.Procedures.Alter(ctx, request)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasName(id.Name()).
				HasDescription("new comment"),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExternalAccessIntegrations(externalAccessIntegration).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		assertProcedureParametersDetails(t, id, true, sdk.LogLevelWarn, sdk.LogLevelWarn, sdk.MetricLevelAll, sdk.TraceLevelAlways)

		unsetRequest := sdk.NewAlterProcedureRequest(id).WithUnset(
			*sdk.NewProcedureUnsetRequest().
				WithExternalAccessIntegrations(true).
				// WithAutoEventLogging(true).
				WithEnableConsoleOutput(true).
				WithLogLevel(true).
				WithLogEventLevel(true).
				WithMetricLevel(true).
				WithTraceLevel(true).
				WithComment(true),
		)

		err = client.Procedures.Alter(ctx, unsetRequest)
		require.NoError(t, err)

		// Unexpected behavior: only the integration was removed, but DESCRIBE no longer reports the secrets.
		// They are still stored: SHOW keeps reporting them, and DESCRIBE reports them again once an integration is added back.
		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasName(id.Name()).
				HasDescription(sdk.DefaultProcedureComment).
				HasNoExternalAccessIntegrations().
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		setIntegrationRequest := sdk.NewAlterProcedureRequest(id).WithSet(
			*sdk.NewProcedureSetRequest().
				WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration}),
		)

		err = client.Procedures.Alter(ctx, setIntegrationRequest)
		require.NoError(t, err)

		// Only the integration was set, yet DESCRIBE reports the old secrets again.
		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExternalAccessIntegrations(externalAccessIntegration).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		clearSecretsRequest := sdk.NewAlterProcedureRequest(id).WithSet(
			*sdk.NewProcedureSetRequest().
				WithSecrets(sdk.SecretsList{}),
		)

		err = client.Procedures.Alter(ctx, clearSecretsRequest)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasNoSecrets(),
		)
	})

	t.Run("alter procedure: set and unset all for SQL", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		request := sdk.NewAlterProcedureRequest(id).WithSet(
			*sdk.NewProcedureSetRequest().
				// WithAutoEventLogging(sdk.AutoEventLoggingTracing).
				WithEnableConsoleOutput(true).
				WithLogLevel(sdk.LogLevelWarn).
				WithLogEventLevel(sdk.LogLevelWarn).
				WithMetricLevel(sdk.MetricLevelAll).
				WithTraceLevel(sdk.TraceLevelAlways).
				WithComment("new comment"),
		)

		err := client.Procedures.Alter(ctx, request)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasName(id.Name()).
				HasDescription("new comment"),
		)

		assertProcedureParametersDetails(t, id, true, sdk.LogLevelWarn, sdk.LogLevelWarn, sdk.MetricLevelAll, sdk.TraceLevelAlways)

		unsetRequest := sdk.NewAlterProcedureRequest(id).WithUnset(
			*sdk.NewProcedureUnsetRequest().
				// WithAutoEventLogging(true).
				WithEnableConsoleOutput(true).
				WithLogLevel(true).
				WithLogEventLevel(true).
				WithMetricLevel(true).
				WithTraceLevel(true).
				WithComment(true),
		)

		err = client.Procedures.Alter(ctx, unsetRequest)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Procedure(t, id).
				HasCreatedOnNotEmpty().
				HasName(id.Name()).
				HasDescription(sdk.DefaultProcedureComment),
		)

		assertThatObject(
			t, objectparametersassert.ProcedureParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("alter procedure: set execute as", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExecuteAs(sdk.ExecuteAsOwner),
		)

		err := client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithExecuteAs(sdk.ExecuteAsCaller))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExecuteAs(sdk.ExecuteAsCaller),
		)

		err = client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithExecuteAs(sdk.ExecuteAsRestrictedCaller))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExecuteAs(sdk.ExecuteAsRestrictedCaller),
		)

		err = client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithExecuteAs(sdk.ExecuteAsOwner))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExecuteAs(sdk.ExecuteAsOwner),
		)
	})

	t.Run("drop: existing", func(t *testing.T) {
		p, _ := testClientHelper().Procedure.CreateSql(t)
		id := p.ID()
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		err := client.Procedures.Drop(ctx, sdk.NewDropProcedureRequest(id))
		require.NoError(t, err)

		_, err = client.Procedures.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.Procedures.Drop(ctx, sdk.NewDropProcedureRequest(NonExistingSchemaObjectIdentifierWithArguments))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.Procedures.Drop(ctx, sdk.NewDropProcedureRequest(NonExistingSchemaObjectIdentifierWithArguments).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		p, _ := testClientHelper().Procedure.CreateSql(t)
		id := p.ID()
		t.Cleanup(testClientHelper().Procedure.DropProcedureFunc(t, id))

		err := client.Procedures.DropSafely(ctx, id)
		require.NoError(t, err)

		_, err = client.Procedures.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.Procedures.DropSafely(ctx, NonExistingSchemaObjectIdentifierWithArguments)
		require.NoError(t, err)
	})

	t.Run("show: like and in", func(t *testing.T) {
		p1, pCleanup1 := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup1)
		p2, pCleanup2 := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup2)

		withoutClauses, err := client.Procedures.Show(ctx, sdk.NewShowProcedureRequest())
		require.NoError(t, err)
		require.Contains(t, withoutClauses, *p1)
		require.Contains(t, withoutClauses, *p2)

		byLike, err := client.Procedures.Show(ctx, sdk.NewShowProcedureRequest().WithLike(sdk.Like{Pattern: &p1.Name}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		require.Contains(t, byLike, *p1)
		assertThatObject(t, objectassert.ProcedureFromObject(t, &byLike[0]).
			HasName(p1.Name).
			HasSchemaName(p1.SchemaName),
		)

		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(otherSchemaCleanup)
		otherId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArgumentsInSchema(otherSchema.ID(), testdatatypes.DataTypeFloat)
		p3, pCleanup3 := testClientHelper().Procedure.CreateSqlWithIdentifierAndArgument(t, otherId.SchemaObjectId(), testdatatypes.DataTypeFloat, testClientHelper().Procedure.SampleSqlDefinition(t))
		t.Cleanup(pCleanup3)

		inSchema, err := client.Procedures.Show(ctx, sdk.NewShowProcedureRequest().WithIn(sdk.ExtendedIn{In: sdk.In{Schema: testClientHelper().Ids.SchemaId()}}))
		require.NoError(t, err)
		require.Contains(t, inSchema, *p1)
		require.Contains(t, inSchema, *p2)
		require.NotContains(t, inSchema, *p3)

		inOtherSchema, err := client.Procedures.Show(ctx, sdk.NewShowProcedureRequest().WithIn(sdk.ExtendedIn{In: sdk.In{Schema: otherSchema.ID()}}))
		require.NoError(t, err)
		require.Len(t, inOtherSchema, 1)
		assertThatObject(t, objectassert.ProcedureFromObject(t, &inOtherSchema[0]).
			HasName(otherId.Name()).
			HasSchemaName(otherSchema.ID().Name()),
		)

		likeInOtherSchema, err := client.Procedures.Show(ctx, sdk.NewShowProcedureRequest().
			WithLike(sdk.Like{Pattern: &p1.Name}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: otherSchema.ID()}}))
		require.NoError(t, err)
		require.Empty(t, likeInOtherSchema)

		noMatches, err := client.Procedures.Show(ctx, sdk.NewShowProcedureRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: testClientHelper().Ids.SchemaId()}}).
			WithLike(sdk.Like{Pattern: sdk.String(NonExistingSchemaObjectIdentifier.Name())}))
		require.NoError(t, err)
		require.Empty(t, noMatches)
	})

	t.Run("describe procedure: for Java - minimal", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateJava(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExactlySignature(sdk.NormalizedArgument{Name: "x", DataType: testdatatypes.DataTypeVarchar_100}).
				HasReturns(sdk.NormalizedReturns{DataType: testdatatypes.DataTypeVarchar_100, NotNull: false}).
				HasLanguage("JAVA").
				HasBody(testClientHelper().Procedure.SampleJavaDefinition(t, "TestFunc", "echoVarchar", "x")).
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasHandler("TestFunc.echoVarchar").
				HasRuntimeVersion("11").
				HasSnowparkVersion("1.14.0").
				HasExecuteAs(sdk.ExecuteAsOwner),
		)
	})

	t.Run("describe procedure: for SQL - with arguments", func(t *testing.T) {
		p, pCleanup := testClientHelper().Procedure.CreateSql(t)
		t.Cleanup(pCleanup)
		id := p.ID()

		assertThatObject(
			t, objectassert.ProcedureDetails(t, id).
				HasExactlySignature(sdk.NormalizedArgument{Name: "x", DataType: testdatatypes.DataTypeFloat}).
				HasReturns(sdk.NormalizedReturns{DataType: testdatatypes.DataTypeFloat, NotNull: false}).
				HasLanguage("SQL").
				HasBody(testClientHelper().Procedure.SampleSqlDefinition(t)).
				HasNoNullHandling().
				HasNoVolatility().
				HasExecuteAs(sdk.ExecuteAsOwner),
		)
	})

	t.Run("show by id", func(t *testing.T) {
		procedure, err := client.Procedures.ShowByID(ctx, tmpJavaProcedure.FunctionId)
		assert.NotNil(t, procedure)
		assert.NoError(t, err)
	})

	t.Run("show by id - same name in different schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		dataType := testdatatypes.DataTypeFloat
		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierWithArgumentsInSchema(id1.Name(), schema.ID(), dataType)

		_, pCleanup1 := testClientHelper().Procedure.CreateSqlWithIdentifierAndArgument(t, id1.SchemaObjectId(), dataType, testClientHelper().Procedure.SampleSqlDefinition(t))
		t.Cleanup(pCleanup1)
		_, pCleanup2 := testClientHelper().Procedure.CreateSqlWithIdentifierAndArgument(t, id2.SchemaObjectId(), dataType, testClientHelper().Procedure.SampleSqlDefinition(t))
		t.Cleanup(pCleanup2)

		e1, err := client.Procedures.ShowByID(ctx, id1)
		require.NoError(t, err)
		require.Equal(t, id1, e1.ID())

		e2, err := client.Procedures.ShowByID(ctx, id2)
		require.NoError(t, err)
		require.Equal(t, id2, e2.ID())
	})

	t.Run("show procedure by id - same name, different arguments", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		name := testClientHelper().Ids.Alpha()

		id1 := testClientHelper().Ids.NewSchemaObjectIdentifierWithArguments(name, dataType)
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierWithArguments(name, testdatatypes.DataTypeNumber, testdatatypes.DataTypeVarchar)

		e, cleanupProcedure := testClientHelper().Procedure.CreateWithIdentifier(t, id1)
		t.Cleanup(cleanupProcedure)
		_, cleanupSecondProcedure := testClientHelper().Procedure.CreateWithIdentifier(t, id2)
		t.Cleanup(cleanupSecondProcedure)

		es, err := client.Procedures.ShowByID(ctx, id1)
		require.NoError(t, err)
		require.Equal(t, *e, *es)
	})

	t.Run("show by id - missing database", func(t *testing.T) {
		databaseId := testClientHelper().Ids.RandomAccountObjectIdentifier()
		schemaId := testClientHelper().Ids.RandomDatabaseObjectIdentifierInDatabase(databaseId)
		procedureId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArgumentsInSchema(schemaId)
		_, err := client.Procedures.ShowByID(ctx, procedureId)
		assert.Error(t, err)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("show by id - missing schema", func(t *testing.T) {
		schemaId := testClientHelper().Ids.RandomDatabaseObjectIdentifier()
		procedureId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArgumentsInSchema(schemaId)
		_, err := client.Procedures.ShowByID(ctx, procedureId)
		assert.Error(t, err)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("show by id safely", func(t *testing.T) {
		procedure, err := client.Procedures.ShowByIDSafely(ctx, tmpJavaProcedure.FunctionId)
		assert.NotNil(t, procedure)
		assert.NoError(t, err)
	})

	t.Run("show by id safely - missing database", func(t *testing.T) {
		databaseId := testClientHelper().Ids.RandomAccountObjectIdentifier()
		schemaId := testClientHelper().Ids.RandomDatabaseObjectIdentifierInDatabase(databaseId)
		procedureId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArgumentsInSchema(schemaId)
		_, err := client.Procedures.ShowByIDSafely(ctx, procedureId)
		assert.Error(t, err)
		assert.ErrorIs(t, err, sdk.ErrObjectNotFound)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
		assert.ErrorIs(t, err, sdk.ErrDoesNotExistOrOperationCannotBePerformed)
	})

	t.Run("show by id safely - missing schema", func(t *testing.T) {
		schemaId := testClientHelper().Ids.RandomDatabaseObjectIdentifier()
		procedureId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArgumentsInSchema(schemaId)
		_, err := client.Procedures.ShowByIDSafely(ctx, procedureId)
		assert.Error(t, err)
		assert.ErrorIs(t, err, sdk.ErrObjectNotFound)
		assert.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("show by id safely - missing procedure", func(t *testing.T) {
		procedureId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(testdatatypes.DataTypeNumber)
		_, err := client.Procedures.ShowByIDSafely(ctx, procedureId)
		assert.Error(t, err)
		assert.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	// This test shows behavior of detailed types (e.g. VARCHAR(20) and NUMBER(10, 0)) on Snowflake side for procedures.
	// NOTE: These changes has been rolled back from 2025_03 bundle and may be reintroduced in the future.
	// For SHOW, it changed after 2025_03 Bundle:
	//  - if defaults are not used:
	//    - it's not generalized for NUMBER, VARCHAR, BINARY, TIMESTAMP_LTZ, TIMESTAMP_NTZ, TIMESTAMP_TZ, and TIME.
	//    - it's generalized for other types.
	//  - if defaults are used it's generalized for all types.
	// FOR DESCRIBE, data type is generalized for argument and works weirdly for the return type: type is generalized to the canonical one, but we also get the attributes.
	// Note on defaults changed in 2025_03 Bundle: our logic still uses the hardcoded defaults, that's why in this test VARCHAR and BINARY return the type with sizes.
	for _, tc := range []struct {
		input             string
		expectedShowValue string
	}{
		{"NUMBER(36, 5)", "NUMBER"},
		{"NUMBER(36)", "NUMBER"},
		{"NUMBER", "NUMBER"},
		{"DECIMAL", "NUMBER"},
		{"INTEGER", "NUMBER"},
		{"FLOAT", "FLOAT"},
		{"DOUBLE", "FLOAT"},
		{"VARCHAR", "VARCHAR"},
		{fmt.Sprintf("VARCHAR(%d)", datatypes.MaxVarcharLength), "VARCHAR"},
		{"VARCHAR(20)", "VARCHAR"},
		{"TEXT", "VARCHAR"},
		{"CHAR", "VARCHAR"},
		{"CHAR(10)", "VARCHAR"},
		{"BINARY", "BINARY"},
		{fmt.Sprintf("BINARY(%d)", datatypes.MaxBinarySize), "BINARY"},
		{"BINARY(1000)", "BINARY"},
		{"VARBINARY", "BINARY"},
		{"BOOLEAN", "BOOLEAN"},
		{"DATE", "DATE"},
		{"DATETIME", "TIMESTAMP_NTZ"},
		{"TIME", "TIME"},
		{"TIMESTAMP_LTZ", "TIMESTAMP_LTZ"},
		{"TIMESTAMP_NTZ", "TIMESTAMP_NTZ"},
		{"TIMESTAMP_TZ", "TIMESTAMP_TZ"},
		{"VARIANT", "VARIANT"},
		{"OBJECT", "OBJECT"},
		{"ARRAY", "ARRAY"},
		{"GEOGRAPHY", "GEOGRAPHY"},
		{"GEOMETRY", "GEOMETRY"},
		{"VECTOR(INT, 16)", "VECTOR(INT, 16)"},
		{"VECTOR(FLOAT, 8)", "VECTOR(FLOAT, 8)"},
	} {
		t.Run(fmt.Sprintf("procedure returns non detailed data types of arguments for %s", tc.input), func(t *testing.T) {
			procName := "add"
			argName := "A"
			dataType, err := datatypes.ParseDataType(tc.input)
			require.NoError(t, err)
			args := []sdk.ProcedureArgumentRequest{
				*sdk.NewProcedureArgumentRequest(argName, dataType),
			}
			dataTypeWithoutAttrs := dataType.ToLegacyDataTypeSql()
			idWithArguments := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

			packages := []string{"snowflake-snowpark-python==1.14.0"}
			definition := fmt.Sprintf("def add(%[1]s): %[1]s", argName)

			err = client.Procedures.CreatePython(
				ctx, sdk.NewCreatePythonProcedureRequest(
					idWithArguments.SchemaObjectId(),
					*sdk.NewProcedureReturnsRequest().WithResultDataType(*sdk.NewProcedureReturnsResultDataTypeRequest(dataType)),
					testvars.PythonRuntime,
					procName,
				).
					WithPackages(packages).
					WithArguments(args).
					WithProcedureDefinitionWrapped(definition),
			)
			require.NoError(t, err)

			procedure, err := client.Procedures.ShowByID(ctx, idWithArguments)
			require.NoError(t, err)
			expectedShowDataType, err := datatypes.ParseDataType(tc.expectedShowValue)
			require.NoError(t, err)
			assertThatObject(t, objectassert.ProcedureFromObject(t, procedure).
				HasArguments(sdk.ShowArgument{DataType: expectedShowDataType}).
				HasArgumentsRaw(tc.expectedShowValue).
				HasReturnTypeRaw(tc.expectedShowValue),
			)

			details, err := client.Procedures.Describe(ctx, idWithArguments)
			require.NoError(t, err)
			pairs := make(map[string]string)
			for _, detail := range details {
				pairs[detail.Property] = detail.Value
			}
			assert.Equal(t, fmt.Sprintf("(%s %s)", argName, dataTypeWithoutAttrs), pairs["signature"])
			assert.Equal(t, dataType.Canonical(), pairs["returns"])

			procedureDetails, err := client.Procedures.DescribeDetails(ctx, idWithArguments)
			require.NoError(t, err)
			expectedArgDataType, err := datatypes.ParseDataType(dataTypeWithoutAttrs)
			require.NoError(t, err)
			require.Len(t, procedureDetails.Signature, 1)
			assert.Equal(t, argName, procedureDetails.Signature[0].Name)
			assert.True(t, datatypes.AreTheSame(expectedArgDataType, procedureDetails.Signature[0].DataType))
		})
	}
}
