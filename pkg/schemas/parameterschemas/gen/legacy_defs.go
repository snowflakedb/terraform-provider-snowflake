package gen

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// legacyParametersSchemaDef is an object that is not ssot-defined yet. Its parameters still come from the ssot catalog.
// An object that moves to ssot and enables WithParametersSchema() is removed from here.
type legacyParametersSchemaDef struct {
	name       string
	parameters []ssot.ParameterDef
}

func legacyInputs() []ParametersSchemaInput {
	inputs := make([]ParametersSchemaInput, 0, len(allLegacyParametersSchemaDefs))
	for _, def := range allLegacyParametersSchemaDefs {
		inputs = append(inputs, ParametersSchemaInput{Name: def.name, Parameters: def.parameters})
	}
	return inputs
}

var (
	icebergTableExternallyManagedParameters = []ssot.ParameterDef{
		defs.ExternalVolume,
		defs.Catalog,
		defs.ReplaceInvalidCharacters,
	}

	icebergTableFromRestParameters = append(slices.Clone(icebergTableExternallyManagedParameters),
		defs.TargetFileSize,
		defs.StorageSerializationPolicy,
		defs.EnableIcebergMergeOnRead,
		defs.IcebergMergeOnReadBehavior,
	)

	icebergTableSnowflakeManagedParameters = []ssot.ParameterDef{
		defs.ExternalVolume,
		defs.Catalog,
		defs.TargetFileSize,
		defs.StorageSerializationPolicy,
		defs.CatalogSync,
		defs.DataRetentionTimeInDays,
		defs.MaxDataExtensionTimeInDays,
		defs.EnableDataCompaction,
		defs.EnableIcebergMergeOnRead,
	}

	// SEARCH_PATH has no ParameterLevelTask membership in the catalog (it is not settable on a task at all), but SHOW PARAMETERS
	// IN TASK still reports it, and the resource keeps a search_path field for that.
	taskParameters = append(slices.Clone(defs.ParameterDefsForLevel(ssot.ParameterLevelTask)), defs.SearchPath)
)

var allLegacyParametersSchemaDefs = []legacyParametersSchemaDef{
	{name: "Account", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelAccountExt)},
	{name: "Database", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelDatabase)},
	{name: "Function", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelFunction)},
	{name: "HybridTable", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelHybridTable)},
	{name: "IcebergTableExternallyManaged", parameters: icebergTableExternallyManagedParameters},
	{name: "IcebergTableFromRest", parameters: icebergTableFromRestParameters},
	{name: "IcebergTableSnowflakeManaged", parameters: icebergTableSnowflakeManagedParameters},
	{name: "IcebergTableAllTypes", parameters: uniqueBySqlName(slices.Concat(icebergTableSnowflakeManagedParameters, icebergTableFromRestParameters, icebergTableExternallyManagedParameters))},
	{name: "OpenflowDeployment", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelOpenflowDeployment)},
	{name: "Procedure", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelProcedure)},
	{name: "Service", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelService)},
	{name: "Task", parameters: taskParameters},
	{name: "User", parameters: defs.ParameterDefsForLevel(ssot.ParameterLevelUser)},
}

// uniqueBySqlName keeps the first parameter of each SQL name, in order.
func uniqueBySqlName(parameters []ssot.ParameterDef) []ssot.ParameterDef {
	seen := make(map[string]struct{}, len(parameters))
	var out []ssot.ParameterDef
	for _, p := range parameters {
		if _, ok := seen[p.SqlName]; ok {
			continue
		}
		seen[p.SqlName] = struct{}{}
		out = append(out, p)
	}
	return out
}
