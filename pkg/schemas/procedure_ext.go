package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (procedureToSchemaMapper) additionalSchema() map[string]*schema.Schema {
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
		"secrets": procedureSecretsSchema(),
	}
}

func (procedureToSchemaMapper) additionalToSchema(src *sdk.Procedure, dst map[string]any) {
	dst["arguments"] = src.ArgumentsStrings()
	dst["return_type"] = src.ReturnTypeString()
	dst["secrets"] = procedureSecretsToSchema(src.Secrets)
}

func procedureSecretsSchema() *schema.Schema {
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

func procedureSecretsToSchema(secrets []sdk.ProcedureSecretDetails) []map[string]any {
	result := make([]map[string]any, len(secrets))
	for i, secret := range secrets {
		result[i] = map[string]any{
			"secret_variable_name": secret.VariableName,
			"secret_id":            secret.Name.FullyQualifiedName(),
		}
	}
	return result
}
