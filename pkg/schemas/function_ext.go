package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (functionToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return functionAndProcedureShowAdditionalSchema()
}

func (functionToSchemaMapper) additionalToSchema(src *sdk.Function, dst map[string]any) {
	functionAndProcedureShowAdditionalToSchema(src.ArgumentsStrings(), src.ReturnTypeString(), src.Secrets, dst)
}
