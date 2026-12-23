package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources/gen"
)

// importPermissiveModeHandWrittenResources are the resources that support IMPORT_PERMISSIVE_MODE and have no definition.
// A resource with a definition is listed from it (see gen.ImportPermissiveModeResources), so remove the name here when
// the resource gets one.
var importPermissiveModeHandWrittenResources = []string{
	"snowflake_openflow_deployment_snowflake_managed",
	"snowflake_quota",
	"snowflake_stage_external_azure",
	"snowflake_stage_external_gcs",
	"snowflake_stage_external_s3",
	"snowflake_stage_external_s3_compatible",
	"snowflake_stage_internal",
	`snowflake_api_integration_git_repository_oauth2`,
	`snowflake_api_integration_git_repository_token`,
}

// importPermissiveModeSupportedNote lists the resources of the definitions and the hand-written ones.
func importPermissiveModeSupportedNote() string {
	names := slices.Concat(gen.ImportPermissiveModeResources(), importPermissiveModeHandWrittenResources)
	slices.Sort(names)
	names = slices.Compact(names)
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = fmt.Sprintf("`%s`", name)
	}
	return fmt.Sprintf("Note: this is currently supported on the %s, and %s resources.", strings.Join(quoted[:len(quoted)-1], ", "), quoted[len(quoted)-1])
}
