package resources

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// procedureJavascriptAttributesModificationExt adds what the attribute generator has no concept of:
// the data type validation, normalization and diff suppression of the argument and result data types (the generator knows them only as strings),
// and the whitespace-insensitive comparison of the definition.
func procedureJavascriptAttributesModificationExt(s map[string]*schema.Schema) map[string]*schema.Schema {
	for _, dataType := range []*schema.Schema{
		s["arguments"].Elem.(*schema.Resource).Schema["arg_data_type"],
		s["returns"].Elem.(*schema.Resource).Schema["result_data_type"],
	} {
		dataType.ValidateDiagFunc = IsDataTypeValid
		dataType.DiffSuppressFunc = DiffSuppressDataTypes
		dataType.StateFunc = DataTypeStateFunc
	}
	s["procedure_definition"].DiffSuppressFunc = DiffSuppressStatement
	return s
}
