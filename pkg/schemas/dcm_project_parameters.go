package schemas

import (
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	ShowDcmProjectParametersSchema = make(map[string]*schema.Schema)
	dcmProjectParameters           = defs.ParameterDefsForLevel(ssot.ParameterLevelDcmProject)
)

func init() {
	for _, def := range dcmProjectParameters {
		ShowDcmProjectParametersSchema[def.FieldName()] = ParameterListSchema
	}
}

func DcmProjectParametersToSchema(parameters []*sdk.Parameter, providerCtx *provider.Context) map[string]any {
	dcmProjectParametersValue := make(map[string]any)
	for _, parameter := range parameters {
		if slices.ContainsFunc(dcmProjectParameters, func(def ssot.ParameterDef) bool { return def.SqlName == parameter.Key }) {
			dcmProjectParametersValue[strings.ToLower(parameter.Key)] = []map[string]any{ParameterToSchemaReducedOutput(parameter, providerCtx)}
		}
	}
	return dcmProjectParametersValue
}
