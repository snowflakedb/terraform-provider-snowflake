package sdk

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

type NormalizedPath struct {
	// StageLocation is a normalized (fully-quoted id or `~`) stage location
	StageLocation string
	// PathOnStage is path to the file on stage without opening `/`
	PathOnStage string
}

// NormalizedArgument does not contain default value because it is not returned in the Signature (or any other field).
type NormalizedArgument struct {
	Name     string
	DataType datatypes.DataType
}

// NormalizedReturns is the returns property of DESCRIBE: the result type and whether it is NOT NULL.
type NormalizedReturns struct {
	DataType datatypes.DataType
	NotNull  bool
}

// TODO [SNOW-1850370]: use ParseCommaSeparatedStringArray + collections.MapErr combo here and in other methods?
func parseFunctionOrProcedureImports(importsRaw *string) ([]NormalizedPath, error) {
	normalizedImports := make([]NormalizedPath, 0)
	if importsRaw == nil || *importsRaw == "" || *importsRaw == "[]" {
		return normalizedImports, nil
	}
	if !strings.HasPrefix(*importsRaw, "[") || !strings.HasSuffix(*importsRaw, "]") {
		return normalizedImports, fmt.Errorf("could not parse imports from Snowflake: %s, wrapping brackets not found", *importsRaw)
	}
	raw := (*importsRaw)[1 : len(*importsRaw)-1]
	imports := strings.SplitSeq(raw, ",")
	for imp := range imports {
		p, err := parseFunctionOrProcedureStageLocationPath(imp)
		if err != nil {
			return nil, fmt.Errorf("could not parse imports from Snowflake: %s, err: %w", *importsRaw, err)
		}
		normalizedImports = append(normalizedImports, *p)
	}
	return normalizedImports, nil
}

func parseFunctionOrProcedureStageLocationPath(location string) (*NormalizedPath, error) {
	log.Printf("[DEBUG] parsing stage location path part: %s", location)
	idx := strings.Index(location, "/")
	if idx < 0 {
		return nil, fmt.Errorf("part %s cannot be split into stage and path", location)
	}
	stageRaw := strings.TrimPrefix(strings.TrimSpace(location[:idx]), "@")
	if stageRaw != "~" {
		stageId, err := ParseSchemaObjectIdentifier(stageRaw)
		if err != nil {
			return nil, fmt.Errorf("part %s contains incorrect stage location: %w", location, err)
		}
		stageRaw = stageId.FullyQualifiedName()
	}
	pathRaw := strings.TrimPrefix(strings.TrimSpace(location[idx:]), "/")
	if pathRaw == "" {
		return nil, fmt.Errorf("part %s contains empty path", location)
	}
	return &NormalizedPath{stageRaw, pathRaw}, nil
}

type functionOrProcedureShowArguments struct {
	Arguments     []datatypes.DataType
	ArgumentsRaw  []string
	ReturnType    datatypes.DataType
	ReturnTypeRaw string
}

// Format of the SHOW FUNCTIONS/PROCEDURES arguments column is: NAME(argType, argType, ...) RETURN returnType.
func parseFunctionOrProcedureShowArguments(name string, argumentsRaw string) (*functionOrProcedureShowArguments, error) {
	arguments := strings.TrimLeft(argumentsRaw, name)
	returnIndex := strings.Index(arguments, ") RETURN ")
	returnTypeRaw := arguments[returnIndex+len(") RETURN "):]
	parsedArguments, err := ParseFunctionAndProcedureArguments(arguments[:returnIndex+1])
	if err != nil {
		return nil, err
	}
	argumentsRawList := collections.Map(parsedArguments, func(a ParsedArgument) string {
		return a.ArgType
	})
	return &functionOrProcedureShowArguments{
		Arguments:     collections.Map(argumentsRawList, parseDataTypeOrNil),
		ArgumentsRaw:  argumentsRawList,
		ReturnType:    parseDataTypeOrNil(returnTypeRaw),
		ReturnTypeRaw: returnTypeRaw,
	}, nil
}

func parseFunctionOrProcedureReturns(returns string) (datatypes.DataType, bool, error) {
	var returnNotNull bool
	trimmed := strings.TrimSpace(returns)
	if strings.HasSuffix(trimmed, " NOT NULL") {
		returnNotNull = true
		trimmed = strings.TrimSuffix(trimmed, " NOT NULL")
	}
	dt, err := datatypes.ParseDataType(trimmed)
	return dt, returnNotNull, err
}

// TODO [SNOW-1850370]: is this combo enough? - e.g. whitespace looks to be not trimmed
func parseFunctionOrProcedureExternalAccessIntegrations(raw string) ([]AccountObjectIdentifier, error) {
	log.Printf("[DEBUG] external access integrations: %s", raw)
	return collections.MapErr(ParseCommaSeparatedStringArray(raw, false), ParseAccountObjectIdentifier)
}

// TODO [before V1]: test
func parseFunctionOrProcedurePackages(raw string) ([]string, error) {
	log.Printf("[DEBUG] packages: %s", raw)
	return collections.Map(ParseCommaSeparatedStringArray(raw, true), strings.TrimSpace), nil
}

// TODO [before V1]: unit test
func parseFunctionOrProcedureSecrets(raw string) (map[string]SchemaObjectIdentifier, error) {
	log.Printf("[DEBUG] parsing secrets: %s", raw)
	secrets := make(map[string]string)
	err := json.Unmarshal([]byte(raw), &secrets)
	if err != nil {
		return nil, fmt.Errorf("could not parse secrets from Snowflake: %s, err: %w", raw, err)
	}
	normalizedSecrets := make(map[string]SchemaObjectIdentifier)
	for k, v := range secrets {
		id, err := ParseSchemaObjectIdentifier(v)
		if err != nil {
			return nil, fmt.Errorf("could not parse secrets from Snowflake: %s, err: %w", raw, err)
		}
		normalizedSecrets[k] = id
	}
	return normalizedSecrets, nil
}
