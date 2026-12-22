//go:build non_account_level_tests

package testint

import (
	"context"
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
	"github.com/stretchr/testify/require"
)

func TestInt_Functions(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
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

	hasCommonFields := func(f *objectassert.FunctionAssert, id sdk.SchemaObjectIdentifierWithArguments) *objectassert.FunctionAssert {
		return f.
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasSchemaName(id.SchemaName()).
			HasCatalogName(id.DatabaseName()).
			HasIsBuiltin(false).
			HasIsAnsi(false).
			HasValidForClustering(false).
			HasIsExternalFunction(false).
			HasIsDataMetric(false)
	}

	tmpJavaFunction := testClientHelper().CreateSampleJavaFunctionAndJarOnUserStage(t)
	tmpJavaFunction2 := testClientHelper().CreateSampleJavaFunctionAndJarOnUserStage(t)
	tmpPythonFunction := testClientHelper().CreateSamplePythonFunctionAndModuleOnUserStage(t)
	tmpPythonFunction2 := testClientHelper().CreateSamplePythonFunctionAndModuleOnUserStage(t)

	assertParametersSet := func(t *testing.T, id sdk.SchemaObjectIdentifierWithArguments) {
		t.Helper()

		details, err := client.Functions.ShowParametersDetails(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasBoolParameterValue(sdk.FunctionParameterEnableConsoleOutput, details.EnableConsoleOutput.Value).
				HasStringParameterValue(sdk.FunctionParameterLogLevel, string(details.LogLevel.Value)).
				HasStringParameterValue(sdk.FunctionParameterLogEventLevel, string(details.LogEventLevel.Value)).
				HasStringParameterValue(sdk.FunctionParameterMetricLevel, string(details.MetricLevel.Value)).
				HasStringParameterValue(sdk.FunctionParameterTraceLevel, string(details.TraceLevel.Value)),
		)
	}

	t.Run("create function for Java - inline minimal", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		definition := testClientHelper().Function.SampleJavaDefinition(t, className, funcName, argName)

		request := sdk.NewCreateJavaFunctionRequest(id.SchemaObjectId(), *returns, handler).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreateJava(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("JAVA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Java - inline full", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		secondArgument := sdk.NewFunctionArgumentRequest(secondArgName, secondDataType)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		definition := testClientHelper().Function.SampleJavaDefinition(t, className, funcName, argName, "secondArg")
		jarName := fmt.Sprintf("tf-%d-%s.jar", time.Now().Unix(), random.AlphaN(5))
		targetPath := fmt.Sprintf("@~/%s", jarName)

		request := sdk.NewCreateJavaFunctionRequest(id.SchemaObjectId(), *returns, handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithRuntimeVersion("11").
			WithComment("comment").
			WithImports([]string{tmpJavaFunction.JarLocation(), tmpJavaFunction2.JarLocation()}).
			WithPackages([]string{
				"com.snowflake:snowpark:1.14.0",
				"com.snowflake:telemetry:0.1.0",
			}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithTargetPath(targetPath).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreateJava(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))
		t.Cleanup(testClientHelper().Stage.RemoveFromUserStageFunc(t, jarName))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(testdatatypes.DataTypeVarchar, testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasLanguage("JAVA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("JAVA").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("11").
				HasExactlyPackagesInAnyOrder("com.snowflake:snowpark:1.14.0", "com.snowflake:telemetry:0.1.0").
				HasTargetPath(sdk.FunctionTargetPathDetails{StageLocation: "~", PathOnStage: jarName}).
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Java - staged minimal", func(t *testing.T) {
		dataType := tmpJavaFunction.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaFunction.JavaHandler()
		importPath := tmpJavaFunction.JarLocation()

		requestStaged := sdk.NewCreateJavaFunctionRequest(id.SchemaObjectId(), *returns, handler).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithImports([]string{importPath})

		err := client.Functions.CreateJava(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("JAVA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("JAVA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasImports(sdk.NormalizedPath{
					StageLocation: "~", PathOnStage: tmpJavaFunction.JarName,
				}).
				HasHandler(handler).
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Java - staged full", func(t *testing.T) {
		dataType := tmpJavaFunction.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaFunction.JavaHandler()

		requestStaged := sdk.NewCreateJavaFunctionRequest(id.SchemaObjectId(), *returns, handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithRuntimeVersion("11").
			WithComment("comment").
			WithImports([]string{tmpJavaFunction.JarLocation(), tmpJavaFunction2.JarLocation()}).
			WithPackages([]string{
				"com.snowflake:snowpark:1.14.0",
				"com.snowflake:telemetry:0.1.0",
			}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}})

		err := client.Functions.CreateJava(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasLanguage("JAVA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("JAVA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("11").
				HasExactlyPackagesInAnyOrder("com.snowflake:snowpark:1.14.0", "com.snowflake:telemetry:0.1.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Java - different stage", func(t *testing.T) {
		stage, stageCleanup := testClientHelper().Stage.CreateStage(t)
		t.Cleanup(stageCleanup)

		tmpJavaFunctionDifferentStage := testClientHelper().CreateSampleJavaFunctionAndJarOnStage(t, stage)

		dataType := tmpJavaFunctionDifferentStage.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		handler := tmpJavaFunctionDifferentStage.JavaHandler()
		importPath := tmpJavaFunctionDifferentStage.JarLocation()

		requestStaged := sdk.NewCreateJavaFunctionRequest(id.SchemaObjectId(), *returns, handler).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithImports([]string{importPath})

		err := client.Functions.CreateJava(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasImports(sdk.NormalizedPath{
					StageLocation: stage.ID().FullyQualifiedName(), PathOnStage: tmpJavaFunctionDifferentStage.JarName,
				}).
				HasHandler(handler).
				HasNoTargetPath(),
		)
	})

	// proves that we don't get default argument values from SHOW and DESCRIBE
	t.Run("create function for Java - default argument value", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType).WithDefaultValue(`'abc'`)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		definition := testClientHelper().Function.SampleJavaDefinition(t, className, funcName, argName)

		request := sdk.NewCreateJavaFunctionRequest(id.SchemaObjectId(), *returns, handler).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreateJava(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.FunctionFromObject(t, function).
				HasArgumentsRaw(dataType.ToLegacyDataTypeSql()),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}),
		)
	})

	t.Run("create function for Javascript - inline minimal", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "d"
		definition := testClientHelper().Function.SampleJavascriptDefinition(t, argName)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)

		request := sdk.NewCreateJavascriptFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.FunctionArgumentRequest{*argument})

		err := client.Functions.CreateJavascript(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeFloat).
				HasArgumentsRaw("FLOAT").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("JAVASCRIPT").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Javascript - inline full", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		// JavaScript argument names have to be valid identifiers (090217 (42601): Invalid argument name(s): 'weird Arg.name'), so the weird name cannot be used here.
		secondArgName := "secondArg"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		argName := "d"
		definition := testClientHelper().Function.SampleJavascriptDefinition(t, argName)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		secondArgument := sdk.NewFunctionArgumentRequest(secondArgName, secondDataType)
		request := sdk.NewCreateJavascriptFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithComment("comment")

		err := client.Functions.CreateJavascript(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(testdatatypes.DataTypeFloat, testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("FLOAT", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("JAVASCRIPT").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("JAVASCRIPT").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Python - inline minimal", func(t *testing.T) {
		dataType := testdatatypes.DataTypeNumber_36_2
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "i"
		funcName := "dump"
		definition := testClientHelper().Function.SamplePythonDefinition(t, funcName, argName)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		request := sdk.NewCreatePythonFunctionRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, funcName).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeNumber).
				HasArgumentsRaw("NUMBER").
				HasReturnType(testdatatypes.DataTypeNumber).
				HasReturnTypeRaw("NUMBER").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("PYTHON").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasNoPackages().
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Python - inline full", func(t *testing.T) {
		dataType := testdatatypes.DataTypeNumber_36_2
		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		argName := "i"
		className := "PythonSum"
		definition := testClientHelper().Function.SamplePythonAggregateDefinition(t, className, argName, "secondArg")
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		secondArgument := sdk.NewFunctionArgumentRequest(secondArgName, secondDataType)
		request := sdk.NewCreatePythonFunctionRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, className).
			WithOrReplace(true).
			WithAggregate(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithComment("comment").
			WithImports([]string{tmpPythonFunction.PythonModuleLocation(), tmpPythonFunction2.PythonModuleLocation()}).
			WithPackages([]string{
				"absl-py==0.12.0",
				"about-time==4.2.1",
			}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(testdatatypes.DataTypeNumber, testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("NUMBER", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeNumber).
				HasReturnTypeRaw("NUMBER").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasLanguage("PYTHON").
				HasIsAggregate(true).
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("PYTHON").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction.PythonFileName()},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction2.PythonFileName()},
				).
				HasHandler(className).
				HasRuntimeVersion(testvars.PythonRuntime).
				HasExactlyPackagesInAnyOrder("absl-py==0.12.0", "about-time==4.2.1").
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasIsAggregate(true),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Python - staged minimal", func(t *testing.T) {
		dataType := testdatatypes.DataTypeVarchar_100
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "i"
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		request := sdk.NewCreatePythonFunctionRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, tmpPythonFunction.PythonHandler()).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithImports([]string{tmpPythonFunction.PythonModuleLocation()})

		err := client.Functions.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("PYTHON").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasNoPackages().
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Python - staged full", func(t *testing.T) {
		dataType := testdatatypes.DataTypeVarchar_100
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "i"
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		request := sdk.NewCreatePythonFunctionRequest(id.SchemaObjectId(), *returns, testvars.PythonRuntime, tmpPythonFunction.PythonHandler()).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithComment("comment").
			WithPackages([]string{
				"absl-py==0.12.0",
				"about-time==4.2.1",
			}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithImports([]string{tmpPythonFunction.PythonModuleLocation(), tmpPythonFunction2.PythonModuleLocation()})

		err := client.Functions.CreatePython(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasLanguage("PYTHON").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("PYTHON").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction.PythonFileName()},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpPythonFunction2.PythonFileName()},
				).
				HasHandler(tmpPythonFunction.PythonHandler()).
				HasRuntimeVersion(testvars.PythonRuntime).
				HasExactlyPackagesInAnyOrder("about-time==4.2.1", "absl-py==0.12.0").
				HasNoTargetPath().
				HasInstalledPackagesNotEmpty().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Scala - inline minimal", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		definition := testClientHelper().Function.SampleScalaDefinition(t, className, funcName, argName)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		request := sdk.NewCreateScalaFunctionRequest(id.SchemaObjectId(), *sdk.NewFunctionScalaReturnsRequest(dataType), "2.12", handler).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreateScala(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("SCALA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Scala - inline full", func(t *testing.T) {
		className := "TestFunc"
		funcName := "echoVarchar"
		argName := "x"
		dataType := testdatatypes.DataTypeVarchar_100

		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVarchar
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		definition := testClientHelper().Function.SampleScalaDefinition(t, className, funcName, argName, "secondArg")
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		secondArgument := sdk.NewFunctionArgumentRequest(secondArgName, secondDataType)
		handler := fmt.Sprintf("%s.%s", className, funcName)
		jarName := fmt.Sprintf("tf-%d-%s.jar", time.Now().Unix(), random.AlphaN(5))
		targetPath := fmt.Sprintf("@~/%s", jarName)
		request := sdk.NewCreateScalaFunctionRequest(id.SchemaObjectId(), *sdk.NewFunctionScalaReturnsRequest(dataType).WithNotNull(true), "2.12", handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithComment("comment").
			WithImports([]string{tmpJavaFunction.JarLocation(), tmpJavaFunction2.JarLocation()}).
			WithPackages([]string{
				"com.snowflake:snowpark:1.14.0",
				"com.snowflake:telemetry:0.1.0",
			}).
			WithTargetPath(targetPath).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithFunctionDefinitionWrapped(definition)

		err := client.Functions.CreateScala(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))
		t.Cleanup(testClientHelper().Stage.RemoveFromUserStageFunc(t, jarName))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(testdatatypes.DataTypeVarchar, testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR", "VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasLanguage("SCALA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("SCALA").
				HasBody(definition).
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasExactlyPackagesInAnyOrder("com.snowflake:snowpark:1.14.0", "com.snowflake:telemetry:0.1.0").
				HasTargetPath(sdk.FunctionTargetPathDetails{StageLocation: "~", PathOnStage: jarName}).
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Scala - staged minimal", func(t *testing.T) {
		dataType := tmpJavaFunction.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		handler := tmpJavaFunction.JavaHandler()
		importPath := tmpJavaFunction.JarLocation()

		requestStaged := sdk.NewCreateScalaFunctionRequest(id.SchemaObjectId(), *sdk.NewFunctionScalaReturnsRequest(dataType), "2.12", handler).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithImports([]string{importPath})

		err := client.Functions.CreateScala(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("SCALA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: false}).
				HasLanguage("SCALA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasImports(sdk.NormalizedPath{
					StageLocation: "~", PathOnStage: tmpJavaFunction.JarName,
				}).
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for Scala - staged full", func(t *testing.T) {
		dataType := tmpJavaFunction.ArgType
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		argName := "x"
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		handler := tmpJavaFunction.JavaHandler()

		requestStaged := sdk.NewCreateScalaFunctionRequest(id.SchemaObjectId(), *sdk.NewFunctionScalaReturnsRequest(dataType).WithNotNull(true), "2.12", handler).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithCopyGrants(true).
			WithNullInputBehavior(sdk.NullInputBehaviorReturnsNullInput).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithComment("comment").
			WithPackages([]string{
				"com.snowflake:snowpark:1.14.0",
				"com.snowflake:telemetry:0.1.0",
			}).
			WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration, externalAccessIntegration2}).
			WithSecrets([]sdk.SecretReference{{VariableName: "abc", Name: secretId}, {VariableName: "def", Name: secretId2}}).
			WithImports([]string{tmpJavaFunction.JarLocation(), tmpJavaFunction2.JarLocation()})

		err := client.Functions.CreateScala(ctx, requestStaged)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeVarchar).
				HasArgumentsRaw("VARCHAR").
				HasReturnType(testdatatypes.DataTypeVarchar).
				HasReturnTypeRaw("VARCHAR").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasLanguage("SCALA").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("SCALA").
				HasNoBody().
				HasNullHandling(sdk.NullInputBehaviorReturnsNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasExternalAccessIntegrationsInAnyOrder(externalAccessIntegration, externalAccessIntegration2).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}, sdk.SecretReference{VariableName: "def", Name: secretId2}).
				HasImportsInAnyOrder(
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction.JarName},
					sdk.NormalizedPath{StageLocation: "~", PathOnStage: tmpJavaFunction2.JarName},
				).
				HasHandler(handler).
				HasRuntimeVersion("2.12").
				HasExactlyPackagesInAnyOrder("com.snowflake:snowpark:1.14.0", "com.snowflake:telemetry:0.1.0").
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for SQL - inline minimal", func(t *testing.T) {
		argName := "x y"
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		definition := testClientHelper().Function.SampleSqlDefinition(t)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.FunctionArgumentRequest{*argument})

		err := client.Functions.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(testdatatypes.DataTypeFloat).
				HasArgumentsRaw("FLOAT").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("SQL").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	// proves that we don't get default argument values from SHOW and DESCRIBE
	t.Run("create function for SQL - default argument value", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)

		definition := testClientHelper().Function.SampleSqlDefinition(t)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType).WithDefaultValue("3.123")
		request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.FunctionArgumentRequest{*argument})

		err := client.Functions.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.FunctionFromObject(t, function).
				HasArgumentsRaw(dataType.ToLegacyDataTypeSql()),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}),
		)
	})

	t.Run("create function for SQL - inline full", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat
		secondArgName := "weird Arg.name"
		secondDataType := testdatatypes.DataTypeVectorFloat_768
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType, secondDataType)

		definition := testClientHelper().Function.SampleSqlDefinition(t)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType).WithNotNull(true)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		secondArgument := sdk.NewFunctionArgumentRequest(secondArgName, secondDataType)
		request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithOrReplace(true).
			WithSecure(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument, *secondArgument}).
			WithCopyGrants(true).
			WithReturnResultsBehavior(sdk.ReturnResultsBehaviorImmutable).
			WithMemoizable(true).
			WithComment("comment")

		err := client.Functions.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(2).
				HasMaxNumArguments(2).
				HasArguments(testdatatypes.DataTypeFloat, testdatatypes.DataTypeVectorFloat_768).
				HasArgumentsRaw("FLOAT", "VECTOR(FLOAT, 768)").
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription("comment").
				HasIsTableFunction(false).
				HasIsSecure(true).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("SQL").
				HasIsMemoizable(true),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: dataType}, sdk.NormalizedArgument{Name: secondArgName, DataType: secondDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: dataType, NotNull: true}).
				HasLanguage("SQL").
				HasBody(definition).
				HasNoNullHandling().
				// TODO [SNOW-1348103]: volatility is not returned and is present in create syntax
				// HasVolatility(sdk.ReturnResultsBehaviorImmutable).
				HasNoVolatility().
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasNoHandler().
				HasNoRuntimeVersion().
				HasNoPackages().
				HasNoTargetPath().
				HasNoInstalledPackages().
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for SQL - if not exists", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		argument := sdk.NewFunctionArgumentRequest(argName, dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*sdk.NewFunctionReturnsResultDataTypeRequest(dataType))
		definition := testClientHelper().Function.SampleSqlDefinition(t)

		request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithIfNotExists(true).
			WithArguments([]sdk.FunctionArgumentRequest{*argument}).
			WithComment("original comment")

		err := client.Functions.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		assertThatObject(
			t, objectassert.Function(t, id).
				HasName(id.Name()).
				HasDescription("original comment"),
		)

		// the second statement is skipped, so the function stays unchanged
		err = client.Functions.CreateSql(ctx, request.WithComment("other comment"))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasName(id.Name()).
				HasDescription("original comment"),
		)
	})

	t.Run("create function for SQL - or replace with name change and args change", func(t *testing.T) {
		argName := "x"
		dataType := testdatatypes.DataTypeFloat
		otherDataType := testdatatypes.DataTypeVarchar
		definition := testClientHelper().Function.SampleSqlDefinition(t)

		createOrReplace := func(id sdk.SchemaObjectIdentifierWithArguments, argDataType datatypes.DataType, comment string) {
			t.Helper()
			request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(
				id.SchemaObjectId(),
				*sdk.NewFunctionReturnsRequest().WithResultDataType(*sdk.NewFunctionReturnsResultDataTypeRequest(dataType)),
				definition,
			).
				WithOrReplace(true).
				WithArguments([]sdk.FunctionArgumentRequest{*sdk.NewFunctionArgumentRequest(argName, argDataType)}).
				WithComment(comment)
			require.NoError(t, client.Functions.CreateSql(ctx, request))
			t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))
		}

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		createOrReplace(id, dataType, "original comment")
		assertThatObject(t, objectassert.Function(t, id).HasDescription("original comment"))

		// the same name and arguments: the function is replaced
		createOrReplace(id, dataType, "replaced comment")
		assertThatObject(t, objectassert.Function(t, id).HasDescription("replaced comment"))

		// a different name and the same arguments: a new function is created and the original one stays
		otherNameId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		createOrReplace(otherNameId, dataType, "other name comment")
		assertThatObject(t, objectassert.Function(t, id).HasDescription("replaced comment"))
		assertThatObject(t, objectassert.Function(t, otherNameId).HasDescription("other name comment"))

		// the same name and different arguments: a new overload is created and the original one stays
		otherArgsId := sdk.NewSchemaObjectIdentifierWithArguments(id.DatabaseName(), id.SchemaName(), id.Name(), otherDataType)
		createOrReplace(otherArgsId, otherDataType, "other args comment")
		assertThatObject(t, objectassert.Function(t, id).HasDescription("replaced comment"))
		assertThatObject(t, objectassert.Function(t, otherArgsId).HasDescription("other args comment"))
	})

	// Snowflake accepts the function parameters in CREATE FUNCTION but ignores them (only ALTER FUNCTION SET sets them),
	// that is why they are not a part of the create request.
	t.Run("create function for SQL - parameters in create are ignored", func(t *testing.T) {
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(testdatatypes.DataTypeFloat)

		_, err := client.ExecForTests(ctx, fmt.Sprintf(
			`CREATE FUNCTION %s(x FLOAT) RETURNS FLOAT LANGUAGE SQL ENABLE_CONSOLE_OUTPUT = true LOG_LEVEL = 'WARN' LOG_EVENT_LEVEL = 'WARN' METRIC_LEVEL = 'ALL' TRACE_LEVEL = 'ALWAYS' AS 'x'`,
			id.SchemaObjectId().FullyQualifiedName(),
		))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("create function for SQL - no arguments", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments()

		definition := testClientHelper().Function.SampleSqlDefinition(t)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(dataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition)

		err := client.Functions.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasIsAggregate(false).
				HasMinNumArguments(0).
				HasMaxNumArguments(0).
				HasNoArguments().
				HasNoArgumentsRaw().
				HasReturnType(testdatatypes.DataTypeFloat).
				HasReturnTypeRaw("FLOAT").
				HasDescription(sdk.DefaultFunctionComment).
				HasIsTableFunction(false).
				HasIsSecure(false).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasLanguage("SQL").
				HasIsMemoizable(false),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, function.ID()).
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
				HasIsAggregate(false),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("show parameters", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		parameters, err := client.Parameters.ShowParameters(ctx, &sdk.ShowParametersOptions{
			In: &sdk.ParametersIn{
				Function: id,
			},
		})
		require.NoError(t, err)

		assertThatObject(
			t, objectparametersassert.FunctionParametersPrefetched(t, id, parameters).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		// check that ShowParameters on function level works too
		parameters, err = client.Functions.ShowParameters(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectparametersassert.FunctionParametersPrefetched(t, id, parameters).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("alter function: rename", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		nid := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(id.ArgumentDataTypes()...)
		err := client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithRenameTo(nid.SchemaObjectId()))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, nid))

		_, err = client.Functions.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)

		assertThatObject(
			t, objectassert.Function(t, nid).
				HasName(nid.Name()).
				HasSchemaName(nid.SchemaName()),
		)
	})

	t.Run("alter function: set and unset all for Java", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateJava(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		assertThatObject(
			t, objectassert.Function(t, id).
				HasName(id.Name()).
				HasDescription(sdk.DefaultFunctionComment),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		request := sdk.NewAlterFunctionRequest(id).WithSet(
			*sdk.NewFunctionSetRequest().
				WithEnableConsoleOutput(true).
				WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration}).
				WithSecrets(sdk.SecretsList{SecretsList: []sdk.SecretReference{{VariableName: "abc", Name: secretId}}}).
				WithLogLevel(sdk.LogLevelWarn).
				WithLogEventLevel(sdk.LogLevelWarn).
				WithMetricLevel(sdk.MetricLevelAll).
				WithTraceLevel(sdk.TraceLevelAlways).
				WithComment("new comment"),
		)

		err := client.Functions.Alter(ctx, request)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasName(id.Name()).
				HasDescription("new comment"),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasExternalAccessIntegrations(externalAccessIntegration).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		assertParametersSet(t, id)

		// The SDK does not support UNSET SECRETS, so the statement is run directly. It succeeds, but does nothing.
		_, err = client.ExecForTests(ctx, fmt.Sprintf("ALTER FUNCTION %s UNSET SECRETS", id.FullyQualifiedName()))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasExternalAccessIntegrations(externalAccessIntegration).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		unsetRequest := sdk.NewAlterFunctionRequest(id).WithUnset(
			*sdk.NewFunctionUnsetRequest().
				WithEnableConsoleOutput(true).
				WithExternalAccessIntegrations(true).
				WithEnableConsoleOutput(true).
				WithLogLevel(true).
				WithLogEventLevel(true).
				WithMetricLevel(true).
				WithTraceLevel(true).
				WithComment(true),
		)

		err = client.Functions.Alter(ctx, unsetRequest)
		require.NoError(t, err)

		// Unexpected behavior: only the integration was removed, but DESCRIBE no longer reports the secrets.
		// They are still stored: SHOW keeps reporting them, and DESCRIBE reports them again once an integration is added back.
		assertThatObject(
			t, objectassert.Function(t, id).
				HasName(id.Name()).
				HasDescription(sdk.DefaultFunctionComment).
				HasNoExternalAccessIntegrations().
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasNoExternalAccessIntegrations().
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		setIntegrationRequest := sdk.NewAlterFunctionRequest(id).WithSet(
			*sdk.NewFunctionSetRequest().
				WithExternalAccessIntegrations([]sdk.AccountObjectIdentifier{externalAccessIntegration}),
		)

		err = client.Functions.Alter(ctx, setIntegrationRequest)
		require.NoError(t, err)

		// Only the integration was set, yet DESCRIBE reports the old secrets again.
		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasExternalAccessIntegrations(externalAccessIntegration).
				HasSecrets(sdk.SecretReference{VariableName: "abc", Name: secretId}),
		)

		clearSecretsRequest := sdk.NewAlterFunctionRequest(id).WithSet(
			*sdk.NewFunctionSetRequest().
				WithSecrets(sdk.SecretsList{}),
		)

		err = client.Functions.Alter(ctx, clearSecretsRequest)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasNoSecrets(),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasNoSecrets(),
		)
	})

	t.Run("alter function: set and unset all for SQL", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)

		request := sdk.NewAlterFunctionRequest(id).WithSet(
			*sdk.NewFunctionSetRequest().
				WithEnableConsoleOutput(true).
				WithLogLevel(sdk.LogLevelWarn).
				WithLogEventLevel(sdk.LogLevelWarn).
				WithMetricLevel(sdk.MetricLevelAll).
				WithTraceLevel(sdk.TraceLevelAlways).
				WithComment("new comment"),
		)

		err := client.Functions.Alter(ctx, request)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasName(id.Name()).
				HasDescription("new comment"),
		)

		assertParametersSet(t, id)

		unsetRequest := sdk.NewAlterFunctionRequest(id).WithUnset(
			*sdk.NewFunctionUnsetRequest().
				WithEnableConsoleOutput(true).
				WithLogLevel(true).
				WithLogEventLevel(true).
				WithMetricLevel(true).
				WithTraceLevel(true).
				WithComment(true),
		)

		err = client.Functions.Alter(ctx, unsetRequest)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasCreatedOnNotEmpty().
				HasName(id.Name()).
				HasDescription(sdk.DefaultFunctionComment),
		)

		assertThatObject(
			t, objectparametersassert.FunctionParameters(t, id).
				HasAllDefaults().
				HasAllDefaultsExplicit(),
		)
	})

	t.Run("alter function: set and unset secure", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		assertThatObject(
			t, objectassert.FunctionFromObject(t, f).
				HasIsSecure(false),
		)

		err := client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithSetSecure(true))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasIsSecure(true),
		)

		err = client.Functions.Alter(ctx, sdk.NewAlterFunctionRequest(id).WithUnsetSecure(true))
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.Function(t, id).
				HasIsSecure(false),
		)
	})

	t.Run("drop: existing", func(t *testing.T) {
		f, _ := testClientHelper().Function.CreateSql(t)
		id := f.ID()
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		err := client.Functions.Drop(ctx, sdk.NewDropFunctionRequest(id))
		require.NoError(t, err)

		_, err = client.Functions.ShowByID(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop: non-existing", func(t *testing.T) {
		err := client.Functions.Drop(ctx, sdk.NewDropFunctionRequest(NonExistingSchemaObjectIdentifierWithArguments))
		require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
	})

	t.Run("drop: if exists on non-existing", func(t *testing.T) {
		err := client.Functions.Drop(ctx, sdk.NewDropFunctionRequest(NonExistingSchemaObjectIdentifierWithArguments).WithIfExists(true))
		require.NoError(t, err)
	})

	t.Run("drop safely: existing", func(t *testing.T) {
		f, _ := testClientHelper().Function.CreateSql(t)
		id := f.ID()
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		err := client.Functions.DropSafely(ctx, id)
		require.NoError(t, err)

		_, err = client.Functions.ShowByIDSafely(ctx, id)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	t.Run("drop safely: non-existing", func(t *testing.T) {
		err := client.Functions.DropSafely(ctx, NonExistingSchemaObjectIdentifierWithArguments)
		require.NoError(t, err)
	})

	t.Run("show: like and in", func(t *testing.T) {
		f1, fCleanup1 := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup1)
		f2, fCleanup2 := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup2)

		withoutClauses, err := client.Functions.Show(ctx, sdk.NewShowFunctionRequest())
		require.NoError(t, err)
		require.Contains(t, withoutClauses, *f1)
		require.Contains(t, withoutClauses, *f2)

		byLike, err := client.Functions.Show(ctx, sdk.NewShowFunctionRequest().WithLike(sdk.Like{Pattern: &f1.Name}))
		require.NoError(t, err)
		require.Len(t, byLike, 1)
		require.Contains(t, byLike, *f1)
		assertThatObject(t, objectassert.FunctionFromObject(t, &byLike[0]).
			HasName(f1.Name).
			HasSchemaName(f1.SchemaName),
		)

		otherSchema, otherSchemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(otherSchemaCleanup)
		otherId := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArgumentsInSchema(otherSchema.ID(), testdatatypes.DataTypeFloat)
		f3, fCleanup3 := testClientHelper().Function.CreateSqlWithIdentifierAndArgument(t, otherId.SchemaObjectId(), testdatatypes.DataTypeFloat)
		t.Cleanup(fCleanup3)

		inSchema, err := client.Functions.Show(ctx, sdk.NewShowFunctionRequest().WithIn(sdk.ExtendedIn{In: sdk.In{Schema: testClientHelper().Ids.SchemaId()}}))
		require.NoError(t, err)
		require.Contains(t, inSchema, *f1)
		require.Contains(t, inSchema, *f2)
		require.NotContains(t, inSchema, *f3)

		inOtherSchema, err := client.Functions.Show(ctx, sdk.NewShowFunctionRequest().WithIn(sdk.ExtendedIn{In: sdk.In{Schema: otherSchema.ID()}}))
		require.NoError(t, err)
		require.Len(t, inOtherSchema, 1)
		assertThatObject(t, objectassert.FunctionFromObject(t, &inOtherSchema[0]).
			HasName(otherId.Name()).
			HasSchemaName(otherSchema.ID().Name()),
		)

		likeInOtherSchema, err := client.Functions.Show(ctx, sdk.NewShowFunctionRequest().
			WithLike(sdk.Like{Pattern: &f1.Name}).
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: otherSchema.ID()}}))
		require.NoError(t, err)
		require.Empty(t, likeInOtherSchema)

		noMatches, err := client.Functions.Show(ctx, sdk.NewShowFunctionRequest().
			WithIn(sdk.ExtendedIn{In: sdk.In{Schema: testClientHelper().Ids.SchemaId()}}).
			WithLike(sdk.Like{Pattern: sdk.String(NonExistingSchemaObjectIdentifier.Name())}))
		require.NoError(t, err)
		require.Empty(t, noMatches)
	})

	t.Run("describe function: for Java - minimal", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateJava(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasExactlySignature(sdk.NormalizedArgument{Name: "x", DataType: testdatatypes.DataTypeVarchar_100}).
				HasReturns(sdk.NormalizedReturns{DataType: testdatatypes.DataTypeVarchar_100, NotNull: false}).
				HasLanguage("JAVA").
				HasBody(testClientHelper().Function.SampleJavaDefinition(t, "TestFunc", "echoVarchar", "x")).
				HasNullHandling(sdk.NullInputBehaviorCalledOnNullInput).
				HasVolatility(sdk.ReturnResultsBehaviorVolatile).
				HasNoExternalAccessIntegrations().
				HasNoSecrets().
				HasNoImports().
				HasHandler("TestFunc.echoVarchar").
				HasNoRuntimeVersion(),
		)
	})

	t.Run("describe function: for SQL - with arguments", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasExactlySignature(sdk.NormalizedArgument{Name: "x", DataType: testdatatypes.DataTypeFloat}).
				HasReturns(sdk.NormalizedReturns{DataType: testdatatypes.DataTypeFloat, NotNull: false}).
				HasLanguage("SQL").
				HasBody(testClientHelper().Function.SampleSqlDefinition(t)).
				HasNoNullHandling().
				HasNoVolatility(),
		)
	})

	t.Run("describe function: for SQL - no arguments", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSqlNoArgs(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasNoSignature().
				HasReturns(sdk.NormalizedReturns{DataType: testdatatypes.DataTypeFloat, NotNull: false}).
				HasLanguage("SQL").
				HasBody(testClientHelper().Function.SampleSqlDefinition(t)).
				HasNoNullHandling().
				HasNoVolatility(),
		)
	})

	t.Run("show by id - same name in different schemas", func(t *testing.T) {
		schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
		t.Cleanup(schemaCleanup)

		dataType := testdatatypes.DataTypeFloat
		id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(dataType)
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierWithArgumentsInSchema(id1.Name(), schema.ID(), dataType)

		_, fCleanup1 := testClientHelper().Function.CreateSqlWithIdentifierAndArgument(t, id1.SchemaObjectId(), dataType)
		t.Cleanup(fCleanup1)
		_, fCleanup2 := testClientHelper().Function.CreateSqlWithIdentifierAndArgument(t, id2.SchemaObjectId(), dataType)
		t.Cleanup(fCleanup2)

		assertThatObject(
			t, objectassert.Function(t, id1).
				HasName(id1.Name()).
				HasSchemaName(id1.SchemaName()).
				HasCatalogName(id1.DatabaseName()),
		)

		assertThatObject(
			t, objectassert.Function(t, id2).
				HasName(id2.Name()).
				HasSchemaName(id2.SchemaName()).
				HasCatalogName(id2.DatabaseName()),
		)
	})

	t.Run("show function by id - same name, different arguments", func(t *testing.T) {
		dataType := testdatatypes.DataTypeFloat
		name := testClientHelper().Ids.Alpha()

		id1 := testClientHelper().Ids.NewSchemaObjectIdentifierWithArgumentsInSchema(name, testClientHelper().Ids.SchemaId(), dataType)
		id2 := testClientHelper().Ids.NewSchemaObjectIdentifierWithArgumentsInSchema(name, testClientHelper().Ids.SchemaId(), testdatatypes.DataTypeNumber, testdatatypes.DataTypeVarchar)

		testClientHelper().Function.CreateWithIdentifier(t, id1)
		testClientHelper().Function.CreateWithIdentifier(t, id2)

		assertThatObject(
			t, objectassert.Function(t, id1).
				HasName(name).
				HasMinNumArguments(1).
				HasMaxNumArguments(1).
				HasArguments(dataType),
		)

		assertThatObject(
			t, objectassert.Function(t, id2).
				HasName(name).
				HasMinNumArguments(2).
				HasMaxNumArguments(2),
		)
	})

	t.Run("show by id safely: existing", func(t *testing.T) {
		f, fCleanup := testClientHelper().Function.CreateSql(t)
		t.Cleanup(fCleanup)
		id := f.ID()

		function, err := client.Functions.ShowByIDSafely(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, objectassert.FunctionFromObject(t, function).
				HasName(id.Name()).
				HasSchemaName(id.SchemaName()).
				HasCatalogName(id.DatabaseName()),
		)
	})

	t.Run("show by id safely: non-existing", func(t *testing.T) {
		_, err := client.Functions.ShowByIDSafely(ctx, NonExistingSchemaObjectIdentifierWithArguments)
		require.ErrorIs(t, err, collections.ErrObjectNotFound)
	})

	// This test shows behavior of detailed types (e.g. VARCHAR(20) and NUMBER(10, 0)) on Snowflake side for functions.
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
		{"NUMBER(2, 0)", "NUMBER"},
		{"NUMBER", "NUMBER"},
		{"DECIMAL", "NUMBER"},
		{"INTEGER", "NUMBER"},
		{"FLOAT", "FLOAT"},
		{"DOUBLE", "FLOAT"},
		{"DECFLOAT(38)", "DECFLOAT"},
		{"VARCHAR", "VARCHAR"},
		{"VARCHAR(20)", "VARCHAR"},
		{fmt.Sprintf("VARCHAR(%d)", datatypes.MaxVarcharLength), "VARCHAR"},
		{"CHAR", "VARCHAR"},
		{"CHAR(10)", "VARCHAR"},
		{"STRING", "VARCHAR"},
		{"TEXT", "VARCHAR"},
		{"BINARY", "BINARY"},
		{"BINARY(1000)", "BINARY"},
		{fmt.Sprintf("BINARY(%d)", datatypes.DefaultBinarySize), "BINARY"},
		{fmt.Sprintf("BINARY(%d)", datatypes.MaxBinarySize), "BINARY"},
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
		tc := tc
		t.Run(fmt.Sprintf("function returns non detailed data types of arguments for %s", tc.input), func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			argName := "A"
			dataType, err := datatypes.ParseDataType(tc.input)
			require.NoError(t, err)
			args := []sdk.FunctionArgumentRequest{
				*sdk.NewFunctionArgumentRequest(argName, dataType),
			}

			err = client.Functions.CreateSql(
				ctx, sdk.NewCreateSqlFunctionRequestDefinitionWrapped(
					id,
					*sdk.NewFunctionReturnsRequest().WithResultDataType(*sdk.NewFunctionReturnsResultDataTypeRequest(dataType)),
					testClientHelper().Function.SampleSqlDefinitionWithArgument(t, argName),
				).
					WithArguments(args),
			)
			require.NoError(t, err)

			dataTypeWithoutAttrs := dataType.ToLegacyDataTypeSql()
			idWithArguments := sdk.NewSchemaObjectIdentifierWithArguments(id.DatabaseName(), id.SchemaName(), id.Name(), dataType)

			function, err := client.Functions.ShowByID(ctx, idWithArguments)
			require.NoError(t, err)
			expectedShowDataType, err := datatypes.ParseDataType(tc.expectedShowValue)
			require.NoError(t, err)
			assertThatObject(t, objectassert.FunctionFromObject(t, function).
				HasArguments(expectedShowDataType).
				HasArgumentsRaw(tc.expectedShowValue),
			)

			expectedArgDataType, err := datatypes.ParseDataType(dataTypeWithoutAttrs)
			require.NoError(t, err)
			expectedReturnDataType, err := datatypes.ParseDataType(dataType.Canonical())
			require.NoError(t, err)
			assertThatObject(t, objectassert.FunctionDetails(t, idWithArguments).
				HasExactlySignature(sdk.NormalizedArgument{Name: argName, DataType: expectedArgDataType}).
				HasReturns(sdk.NormalizedReturns{DataType: expectedReturnDataType, NotNull: false}),
			)
		})
	}

	t.Run("create function for SQL - return table data type", func(t *testing.T) {
		argName := "x"

		returnDataType, err := datatypes.ParseDataType(fmt.Sprintf("TABLE(PRICE %s, THIRD %s)", datatypes.FloatLegacyDataType, datatypes.VarcharLegacyDataType))
		require.NoError(t, err)

		id := testClientHelper().Ids.RandomSchemaObjectIdentifierWithArguments(testdatatypes.DataTypeVarchar)

		definition := `
SELECT 2.2::float, 'abc');` // the ending parenthesis has to be there (otherwise SQL compilation error is thrown)
		dt := sdk.NewFunctionReturnsResultDataTypeRequest(returnDataType)
		returns := sdk.NewFunctionReturnsRequest().WithResultDataType(*dt)
		argument := sdk.NewFunctionArgumentRequest(argName, testdatatypes.DataTypeVarchar)
		request := sdk.NewCreateSqlFunctionRequestDefinitionWrapped(id.SchemaObjectId(), *returns, definition).
			WithArguments([]sdk.FunctionArgumentRequest{*argument})

		err = client.Functions.CreateSql(ctx, request)
		require.NoError(t, err)
		t.Cleanup(testClientHelper().Function.DropFunctionFunc(t, id))

		function, err := client.Functions.ShowByID(ctx, id)
		require.NoError(t, err)

		assertThatObject(
			t, hasCommonFields(objectassert.FunctionFromObject(t, function), id).
				HasReturnType(returnDataType),
		)

		assertThatObject(
			t, objectassert.FunctionDetails(t, id).
				HasReturns(sdk.NormalizedReturns{DataType: returnDataType, NotNull: false}),
		)
	})
}
