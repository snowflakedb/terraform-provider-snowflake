package sdk

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

const DefaultFunctionComment = "user-defined function"

func (opts *CreateJavaFunctionOptions) additionalValidations() error {
	var errs []error
	if opts.FunctionDefinition == nil {
		if opts.TargetPath != nil {
			errs = append(errs, NewError("TARGET_PATH must be nil when AS is nil"))
		}
		if len(opts.Imports) == 0 {
			errs = append(errs, NewError("IMPORTS must not be empty when AS is nil"))
		}
	}
	return JoinErrors(errs...)
}

func (opts *CreatePythonFunctionOptions) additionalValidations() error {
	var errs []error
	if opts.FunctionDefinition == nil {
		if len(opts.Imports) == 0 {
			errs = append(errs, NewError("IMPORTS must not be empty when AS is nil"))
		}
	}
	return JoinErrors(errs...)
}

func (opts *CreateScalaFunctionOptions) additionalValidations() error {
	var errs []error
	if opts.FunctionDefinition == nil {
		if opts.TargetPath != nil {
			errs = append(errs, NewError("TARGET_PATH must be nil when AS is nil"))
		}
		if len(opts.Imports) == 0 {
			errs = append(errs, NewError("IMPORTS must not be empty when AS is nil"))
		}
	}
	return JoinErrors(errs...)
}

func (v *Function) ID() SchemaObjectIdentifierWithArguments {
	return NewSchemaObjectIdentifierWithArguments(v.CatalogName, v.SchemaName, v.Name, v.Arguments...)
}

// ArgumentsStrings returns the SQL of each parsed argument type, falling back to the raw SHOW value when parsing failed.
func (v *Function) ArgumentsStrings() []string {
	result := make([]string, len(v.ArgumentsRaw))
	for i, raw := range v.ArgumentsRaw {
		if i < len(v.Arguments) && v.Arguments[i] != nil {
			result[i] = v.Arguments[i].ToSql()
		} else {
			result[i] = raw
		}
	}
	return result
}

// ReturnTypeString returns the SQL of the parsed return type, falling back to the raw SHOW value when parsing failed.
func (v *Function) ReturnTypeString() string {
	if v.ReturnType != nil {
		return v.ReturnType.ToSql()
	}
	return v.ReturnTypeRaw
}

type (
	FunctionImportDetails = NormalizedPath
	FunctionSecretDetails = SecretReference
)

func (v *FunctionDetails) ID() SchemaObjectIdentifierWithArguments {
	return v.Id
}

func validateFunctionDescribed(FunctionDetails) error {
	return nil
}

func ParseFunctionSignatureDescribed(value string) ([]NormalizedArgument, error) {
	return ParseDescribeSignature(value)
}

func ParseFunctionReturnsDescribed(value string) (NormalizedReturns, error) {
	dataType, notNull, err := parseFunctionOrProcedureReturns(value)
	return NormalizedReturns{DataType: dataType, NotNull: notNull}, err
}

func ParseFunctionNullHandlingDescribed(value string) (*NullInputBehavior, error) {
	nullHandling, err := ToNullInputBehavior(value)
	if err != nil {
		return nil, err
	}
	return &nullHandling, nil
}

func ParseFunctionVolatilityDescribed(value string) (*ReturnResultsBehavior, error) {
	volatility, err := ToReturnResultsBehavior(value)
	if err != nil {
		return nil, err
	}
	return &volatility, nil
}

func ParseFunctionBodyDescribed(value string) (*string, error) {
	// Snowflake reports body as SQL NULL, converted to an empty value, when the function is staged and has no inline body.
	if value == "" {
		return nil, nil
	}
	return new(value), nil
}

func ParseFunctionExternalAccessIntegrationsDescribed(value string) ([]AccountObjectIdentifier, error) {
	return ParseCommaSeparatedAccountObjectIdentifierArray(value)
}

func ParseFunctionSecretsDescribed(value string) ([]FunctionSecretDetails, error) {
	return parseFunctionOrProcedureSecrets(value)
}

func ParseFunctionImportsDescribed(value string) ([]FunctionImportDetails, error) {
	return parseFunctionOrProcedureImports(&value)
}

func ParseFunctionHandlerDescribed(value string) (*string, error) {
	return new(value), nil
}

func ParseFunctionRuntimeVersionDescribed(value string) (*string, error) {
	// Snowflake reports runtime_version as SQL NULL, converted to an empty value, when a Java or Scala function was created without it.
	if value == "" {
		return nil, nil
	}
	return new(value), nil
}

func ParseFunctionPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseFunctionTargetPathDescribed(value string) (*FunctionTargetPathDetails, error) {
	// Snowflake reports target_path as SQL NULL, converted to an empty value, when the function has no target path.
	if value == "" {
		return nil, nil
	}
	path, err := parseFunctionOrProcedureStageLocationPath(value)
	if err != nil {
		return nil, err
	}
	return &FunctionTargetPathDetails{StageLocation: path.StageLocation, PathOnStage: path.PathOnStage}, nil
}

func ParseFunctionInstalledPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseFunctionArtifactRepositoryDescribed(value string) (*SchemaObjectIdentifier, error) {
	id, err := ParseSchemaObjectIdentifier(value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func ParseFunctionArtifactRepositoryPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseFunctionArtifactRepositoryInstalledPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

// ParseFunctionIsAggregateDescribed reads true or false; DESCRIBE has the property only for Python.
func ParseFunctionIsAggregateDescribed(value string) (bool, error) {
	if value == "" {
		return false, nil
	}
	return strconv.ParseBool(value)
}

func (v *functions) ShowParameters(ctx context.Context, id SchemaObjectIdentifierWithArguments) ([]*Parameter, error) {
	return v.client.Parameters.ShowParameters(ctx, &ShowParametersOptions{
		In: &ParametersIn{
			Function: id,
		},
	})
}

func (s *CreateJavaFunctionRequest) WithFunctionDefinitionWrapped(functionDefinition string) *CreateJavaFunctionRequest {
	s.FunctionDefinition = String(fmt.Sprintf(`$$%s$$`, functionDefinition))
	return s
}

func (s *CreatePythonFunctionRequest) WithFunctionDefinitionWrapped(functionDefinition string) *CreatePythonFunctionRequest {
	s.FunctionDefinition = String(fmt.Sprintf(`$$%s$$`, functionDefinition))
	return s
}

func (s *CreateScalaFunctionRequest) WithFunctionDefinitionWrapped(functionDefinition string) *CreateScalaFunctionRequest {
	s.FunctionDefinition = String(fmt.Sprintf(`$$%s$$`, functionDefinition))
	return s
}

func NewCreateSqlFunctionRequestDefinitionWrapped(
	name SchemaObjectIdentifier,
	returns FunctionReturnsRequest,
	functionDefinition string,
) *CreateSqlFunctionRequest {
	s := CreateSqlFunctionRequest{}
	s.name = name
	s.Returns = returns
	s.FunctionDefinition = fmt.Sprintf(`$$%s$$`, functionDefinition)
	return &s
}

func NewCreateJavascriptFunctionRequestDefinitionWrapped(
	name SchemaObjectIdentifier,
	returns FunctionReturnsRequest,
	functionDefinition string,
) *CreateJavascriptFunctionRequest {
	s := CreateJavascriptFunctionRequest{}
	s.name = name
	s.Returns = returns
	s.FunctionDefinition = fmt.Sprintf(`$$%s$$`, functionDefinition)
	return &s
}

func (r functionsRow) additionalConvert(result *Function) error {
	result.SchemaName = strings.Trim(r.SchemaName, `"`)
	result.CatalogName = strings.Trim(r.CatalogName, `"`)
	showArguments, err := parseFunctionOrProcedureShowArguments(r.Name, r.Arguments)
	if err != nil {
		return fmt.Errorf("failed to parse function arguments: %w", err)
	}
	result.Arguments = showArguments.Arguments
	result.ArgumentsRaw = showArguments.ArgumentsRaw
	result.ReturnType = showArguments.ReturnType
	result.ReturnTypeRaw = showArguments.ReturnTypeRaw
	return nil
}
