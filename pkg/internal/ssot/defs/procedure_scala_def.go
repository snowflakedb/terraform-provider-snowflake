package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var procedureScalaAttrs = struct {
	Arguments      ssot.Attribute
	Returns        ssot.Attribute
	Language       ssot.Attribute
	RuntimeVersion ssot.Attribute
	Packages       ssot.Attribute
	Handler        ssot.Attribute
}{
	Arguments:      functionAndProcedureArguments("ProcedureArgument"),
	Returns:        procedureReturns(),
	Language:       procedureLanguage("SCALA"),
	RuntimeVersion: requiredAttr(functionAndProcedureAttrs.RuntimeVersion),
	Packages:       requiredAttr(functionAndProcedureAttrs.Packages),
	Handler:        requiredAttr(functionAndProcedureAttrs.Handler),
}

// ProcedureScala is a procedure with a Scala handler, in-line or staged. TARGET_PATH needs an in-line handler.
var ProcedureScala = ssot.Object{
	Name:       "ProcedureScala",
	NamePlural: "Procedures",
	Variant:    &ssot.ObjectVariant{Of: &Procedure},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		procedureScalaAttrs.Arguments,
		procedureScalaAttrs.RuntimeVersion,
		procedureScalaAttrs.Packages,
		functionAndProcedureAttrs.Imports,
		procedureScalaAttrs.Handler,
		functionAndProcedureAttrs.ExternalAccessIntegrations,
		functionAndProcedureAttrs.Secrets,
		functionAndProcedureAttrs.TargetPath,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAndProcedureAttrs.Comment,
		procedureAttrs.ExecuteAs,
		procedureAttrs.ProcedureDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:                   "https://docs.snowflake.com/en/sql-reference/sql/create-procedure",
		AdditionalValidations: true,
		KeywordsBefore:        []*ssot.Attribute{&functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&procedureScalaAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&procedureScalaAttrs.Returns,
			&procedureScalaAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAndProcedureAttrs.ReturnResultsBehavior,
			&procedureScalaAttrs.RuntimeVersion,
			&procedureScalaAttrs.Packages,
			&functionAndProcedureAttrs.Imports,
			&procedureScalaAttrs.Handler,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.TargetPath,
			&functionAndProcedureAttrs.Comment,
			&procedureAttrs.ExecuteAs,
			&procedureAttrs.ProcedureDefinition,
		},
	},
}
