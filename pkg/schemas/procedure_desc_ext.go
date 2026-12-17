package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (procedureDetailsToSchemaMapper) additionalSchema() map[string]*schema.Schema {
	return functionAndProcedureDescribeAdditionalSchema()
}

func (procedureDetailsToSchemaMapper) additionalToSchema(src *sdk.ProcedureDetails, dst map[string]any) {
	var targetPath *sdk.NormalizedPath
	if src.TargetPath != nil {
		targetPath = &sdk.NormalizedPath{StageLocation: src.TargetPath.StageLocation, PathOnStage: src.TargetPath.PathOnStage}
	}
	functionAndProcedureDescribeAdditionalToSchema(src.Signature, src.Returns, src.Secrets, src.Imports, targetPath, dst)
}
