package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func functionAndProcedureSecretsSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Computed: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"secret_variable_name": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"secret_id": {
					Type:     schema.TypeString,
					Computed: true,
				},
			},
		},
	}
}

func functionAndProcedureSecretsToSchema(secrets []sdk.SecretReference) []map[string]any {
	result := make([]map[string]any, len(secrets))
	for i, secret := range secrets {
		result[i] = map[string]any{
			"secret_variable_name": secret.VariableName,
			"secret_id":            secret.Name.FullyQualifiedName(),
		}
	}
	return result
}

// functionAndProcedureShowAdditionalSchema is the part of the SHOW output schema that functions and procedures map by hand.
func functionAndProcedureShowAdditionalSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"arguments": {
			Type:     schema.TypeList,
			Computed: true,
			Elem:     &schema.Schema{Type: schema.TypeString},
		},
		"return_type": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"secrets": functionAndProcedureSecretsSchema(),
	}
}

func functionAndProcedureShowAdditionalToSchema(arguments []string, returnType string, secrets []sdk.SecretReference, dst map[string]any) {
	dst["arguments"] = arguments
	dst["return_type"] = returnType
	dst["secrets"] = functionAndProcedureSecretsToSchema(secrets)
}

// functionAndProcedureDescribeAdditionalSchema is the part of the DESCRIBE output schema that functions and procedures map by hand:
// the parsed structs and slices of structs.
func functionAndProcedureDescribeAdditionalSchema() map[string]*schema.Schema {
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

func functionAndProcedureDescribeAdditionalToSchema(
	signature []sdk.NormalizedArgument,
	returns sdk.NormalizedReturns,
	secrets []sdk.SecretReference,
	imports []sdk.NormalizedPath,
	targetPath *sdk.NormalizedPath,
	dst map[string]any,
) {
	signatureSchema := make([]map[string]any, len(signature))
	for i, argument := range signature {
		signatureSchema[i] = map[string]any{
			"name": argument.Name,
			"type": argument.DataType.ToSql(),
		}
	}
	dst["signature"] = signatureSchema
	if returns.DataType != nil {
		dst["returns"] = []map[string]any{{
			"type":     returns.DataType.ToSql(),
			"not_null": returns.NotNull,
		}}
	}
	dst["secrets"] = functionAndProcedureSecretsToSchema(secrets)
	importsSchema := make([]map[string]any, len(imports))
	for i, imp := range imports {
		importsSchema[i] = map[string]any{
			"stage_location": imp.StageLocation,
			"path_on_stage":  imp.PathOnStage,
		}
	}
	dst["imports"] = importsSchema
	if targetPath != nil {
		dst["target_path"] = []map[string]any{{
			"stage_location": targetPath.StageLocation,
			"path_on_stage":  targetPath.PathOnStage,
		}}
	}
}
