package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var procedureJavascriptAttrs = struct {
	Arguments           ssot.Attribute
	Returns             ssot.Attribute
	Language            ssot.Attribute
	ProcedureDefinition ssot.Attribute
}{
	Arguments: functionAndProcedureArguments("ProcedureArgument"),
	Returns: requiredAttr(procedureResultDataType(
		"returns",
		ssot.ObjectParameter(ssot.Sql("RETURNS"), ssot.KeywordShape(), ssot.StructName("ProcedureJavascriptReturns")),
	)),
	Language:            procedureLanguage("JAVASCRIPT"),
	ProcedureDefinition: requiredAttr(procedureAttrs.ProcedureDefinition),
}

// ProcedureJavascript is a procedure with an in-line JavaScript handler.
var ProcedureJavascript = ssot.Object{
	Name:       "ProcedureJavascript",
	NamePlural: "Procedures",
	Variant:    &ssot.ObjectVariant{Of: &Procedure},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		procedureJavascriptAttrs.Arguments,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAndProcedureAttrs.Comment,
		procedureAttrs.ExecuteAs,
		procedureJavascriptAttrs.ProcedureDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:            "https://docs.snowflake.com/en/sql-reference/sql/create-procedure",
		KeywordsBefore: []*ssot.Attribute{&functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&procedureJavascriptAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&procedureJavascriptAttrs.Returns,
			&procedureJavascriptAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAndProcedureAttrs.ReturnResultsBehavior,
			&functionAndProcedureAttrs.Comment,
			&procedureAttrs.ExecuteAs,
			&procedureJavascriptAttrs.ProcedureDefinition,
		},
	},
}
