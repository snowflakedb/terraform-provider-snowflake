package sdk

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	DefaultProcedureComment     = "user-defined procedure"
	JavaSnowparkPackageString   = "com.snowflake:snowpark:"
	PythonSnowparkPackageString = "snowflake-snowpark-python=="
)

func (v *Procedure) ID() SchemaObjectIdentifierWithArguments {
	return NewSchemaObjectIdentifierWithArguments(v.CatalogName, v.SchemaName, v.Name, v.Arguments...)
}

// ArgumentsStrings returns the SQL of each parsed argument type, falling back to the raw SHOW value when parsing failed.
func (v *Procedure) ArgumentsStrings() []string {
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
func (v *Procedure) ReturnTypeString() string {
	if v.ReturnType != nil {
		return v.ReturnType.ToSql()
	}
	return v.ReturnTypeRaw
}

type (
	ProcedureImportDetails = NormalizedPath
	ProcedureSecretDetails = SecretReference
)

func (v *ProcedureDetails) ID() SchemaObjectIdentifierWithArguments {
	return v.Id
}

// SnowparkVersion returns the version of the Snowpark package in Packages, or an empty string when there is none.
func (v *ProcedureDetails) SnowparkVersion() string {
	version, _, _ := v.splitSnowparkPackage()
	return version
}

// PackagesWithoutSnowpark returns Packages without the Snowpark package, whose version is in SnowparkVersion.
func (v *ProcedureDetails) PackagesWithoutSnowpark() []string {
	_, packages, _ := v.splitSnowparkPackage()
	return packages
}

func (v *ProcedureDetails) splitSnowparkPackage() (version string, packages []string, found bool) {
	packages = make([]string, 0)
	var prefix string
	switch strings.ToUpper(v.Language) {
	case "JAVA", "SCALA":
		prefix = JavaSnowparkPackageString
	case "PYTHON":
		prefix = PythonSnowparkPackageString
	default:
		return "", slices.Clone(v.Packages), false
	}
	for _, p := range v.Packages {
		if after, ok := strings.CutPrefix(p, prefix); ok {
			version = after
			found = true
		} else {
			packages = append(packages, p)
		}
	}
	return version, packages, found
}

func validateProcedureDescribed(details ProcedureDetails) error {
	switch strings.ToUpper(details.Language) {
	case "JAVA", "SCALA", "PYTHON":
		if _, packages, found := details.splitSnowparkPackage(); !found {
			return fmt.Errorf("could not parse package from Snowflake, expected at least snowpark package, got %v", packages)
		}
	}
	return nil
}

func ParseProcedureSignatureDescribed(value string) ([]NormalizedArgument, error) {
	return ParseDescribeSignature(value)
}

func ParseProcedureReturnsDescribed(value string) (NormalizedReturns, error) {
	dataType, notNull, err := parseFunctionOrProcedureReturns(value)
	return NormalizedReturns{DataType: dataType, NotNull: notNull}, err
}

func ParseProcedureNullHandlingDescribed(value string) (*NullInputBehavior, error) {
	nullHandling, err := ToNullInputBehavior(value)
	if err != nil {
		return nil, err
	}
	return &nullHandling, nil
}

func ParseProcedureVolatilityDescribed(value string) (*ReturnResultsBehavior, error) {
	volatility, err := ToReturnResultsBehavior(value)
	if err != nil {
		return nil, err
	}
	return &volatility, nil
}

func ParseProcedureBodyDescribed(value string) (*string, error) {
	// Snowflake reports body as SQL NULL, converted to an empty value, when the procedure is staged and has no inline body.
	if value == "" {
		return nil, nil
	}
	return new(value), nil
}

func ParseProcedureExternalAccessIntegrationsDescribed(value string) ([]AccountObjectIdentifier, error) {
	return ParseCommaSeparatedAccountObjectIdentifierArray(value)
}

func ParseProcedureSecretsDescribed(value string) ([]ProcedureSecretDetails, error) {
	if value == "" {
		return nil, nil
	}
	secrets, err := parseFunctionOrProcedureSecrets(value)
	if err != nil {
		return nil, err
	}
	result := make([]ProcedureSecretDetails, 0, len(secrets))
	for _, variableName := range slices.Sorted(maps.Keys(secrets)) {
		result = append(result, SecretReference{VariableName: variableName, Name: secrets[variableName]})
	}
	return result, nil
}

func ParseProcedureImportsDescribed(value string) ([]ProcedureImportDetails, error) {
	return parseFunctionOrProcedureImports(&value)
}

func ParseProcedureHandlerDescribed(value string) (*string, error) {
	return new(value), nil
}

func ParseProcedureRuntimeVersionDescribed(value string) (*string, error) {
	return new(value), nil
}

func ParseProcedurePackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseProcedureTargetPathDescribed(value string) (*ProcedureTargetPathDetails, error) {
	// Snowflake reports target_path as SQL NULL, converted to an empty value, when the procedure has no target path.
	if value == "" {
		return nil, nil
	}
	path, err := parseFunctionOrProcedureStageLocationPath(value)
	if err != nil {
		return nil, err
	}
	return &ProcedureTargetPathDetails{StageLocation: path.StageLocation, PathOnStage: path.PathOnStage}, nil
}

func ParseProcedureInstalledPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseProcedureArtifactRepositoryDescribed(value string) (*SchemaObjectIdentifier, error) {
	id, err := ParseSchemaObjectIdentifier(value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func ParseProcedureArtifactRepositoryPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseProcedureArtifactRepositoryInstalledPackagesDescribed(value string) ([]string, error) {
	return parseFunctionOrProcedurePackages(value)
}

func ParseProcedureExecuteAsDescribed(value string) (ExecuteAs, error) {
	return ToExecuteAs(value)
}

func (v *procedures) ShowParameters(ctx context.Context, id SchemaObjectIdentifierWithArguments) ([]*Parameter, error) {
	return v.client.Parameters.ShowParameters(ctx, &ShowParametersOptions{
		In: &ParametersIn{
			Procedure: id,
		},
	})
}

func (s *CreateJavaProcedureRequest) WithProcedureDefinitionWrapped(procedureDefinition string) *CreateJavaProcedureRequest {
	s.ProcedureDefinition = String(fmt.Sprintf(`$$%s$$`, procedureDefinition))
	return s
}

func (s *CreatePythonProcedureRequest) WithProcedureDefinitionWrapped(procedureDefinition string) *CreatePythonProcedureRequest {
	s.ProcedureDefinition = String(fmt.Sprintf(`$$%s$$`, procedureDefinition))
	return s
}

func (s *CreateScalaProcedureRequest) WithProcedureDefinitionWrapped(procedureDefinition string) *CreateScalaProcedureRequest {
	s.ProcedureDefinition = String(fmt.Sprintf(`$$%s$$`, procedureDefinition))
	return s
}

func NewCreateSqlProcedureRequestDefinitionWrapped(
	name SchemaObjectIdentifier,
	returns ProcedureReturnsRequest,
	procedureDefinition string,
) *CreateSqlProcedureRequest {
	s := CreateSqlProcedureRequest{}
	s.name = name
	s.Returns = returns
	s.ProcedureDefinition = fmt.Sprintf(`$$%s$$`, procedureDefinition)
	return &s
}

func NewCreateJavascriptProcedureRequestDefinitionWrapped(
	name SchemaObjectIdentifier,
	returns ProcedureJavascriptReturnsRequest,
	procedureDefinition string,
) *CreateJavascriptProcedureRequest {
	s := CreateJavascriptProcedureRequest{}
	s.name = name
	s.Returns = returns
	s.ProcedureDefinition = fmt.Sprintf(`$$%s$$`, procedureDefinition)
	return &s
}

func (opts *CreateJavaProcedureOptions) additionalValidations() error {
	var errs []error
	if opts.ProcedureDefinition == nil && opts.TargetPath != nil {
		errs = append(errs, NewError("TARGET_PATH must be nil when AS is nil"))
	}
	return JoinErrors(errs...)
}

func (opts *CreateScalaProcedureOptions) additionalValidations() error {
	var errs []error
	if opts.ProcedureDefinition == nil && opts.TargetPath != nil {
		errs = append(errs, NewError("TARGET_PATH must be nil when AS is nil"))
	}
	return JoinErrors(errs...)
}

func (r proceduresRow) additionalConvert(result *Procedure) error {
	result.SchemaName = strings.Trim(r.SchemaName, `"`)
	result.CatalogName = strings.Trim(r.CatalogName, `"`)
	showArguments, err := parseFunctionOrProcedureShowArguments(r.Name, r.Arguments)
	if err != nil {
		return fmt.Errorf("failed to parse procedure arguments: %w", err)
	}
	result.Arguments = showArguments.Arguments
	result.ArgumentsRaw = showArguments.ArgumentsRaw
	result.ReturnType = showArguments.ReturnType
	result.ReturnTypeRaw = showArguments.ReturnTypeRaw
	return nil
}
