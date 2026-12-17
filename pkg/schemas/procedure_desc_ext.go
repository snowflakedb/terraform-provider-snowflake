package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (procedureDetailsToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	stagePathSchema := map[string]*schema.Schema{
		"stage_location": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"path_on_stage": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}
	return map[string]*schema.Schema{
		"signature": {
			Type:     schema.TypeList,
			Computed: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"name": {
						Type:     schema.TypeString,
						Computed: true,
					},
					"type": {
						Type:     schema.TypeString,
						Computed: true,
					},
				},
			},
		},
		"returns": {
			Type:     schema.TypeList,
			Computed: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"type": {
						Type:     schema.TypeString,
						Computed: true,
					},
					"not_null": {
						Type:     schema.TypeBool,
						Computed: true,
					},
				},
			},
		},
		"secrets": functionAndProcedureSecretsSchema(),
		"imports": {
			Type:     schema.TypeList,
			Computed: true,
			Elem:     &schema.Resource{Schema: stagePathSchema},
		},
		"target_path": {
			Type:     schema.TypeList,
			Computed: true,
			Elem:     &schema.Resource{Schema: stagePathSchema},
		},
	}
}

func (procedureDetailsToSchemaMapper) additionalToSchema(src *sdk.ProcedureDetails, dst map[string]any) {
	signature := make([]map[string]any, len(src.Signature))
	for i, argument := range src.Signature {
		signature[i] = map[string]any{
			"name": argument.Name,
			"type": argument.DataType.ToSql(),
		}
	}
	dst["signature"] = signature
	if src.Returns.DataType != nil {
		dst["returns"] = []map[string]any{{
			"type":     src.Returns.DataType.ToSql(),
			"not_null": src.Returns.NotNull,
		}}
	}
	dst["secrets"] = functionAndProcedureSecretsToSchema(src.Secrets)
	imports := make([]map[string]any, len(src.Imports))
	for i, imp := range src.Imports {
		imports[i] = map[string]any{
			"stage_location": imp.StageLocation,
			"path_on_stage":  imp.PathOnStage,
		}
	}
	dst["imports"] = imports
	if src.TargetPath != nil {
		dst["target_path"] = []map[string]any{{
			"stage_location": src.TargetPath.StageLocation,
			"path_on_stage":  src.TargetPath.PathOnStage,
		}}
	}
}
