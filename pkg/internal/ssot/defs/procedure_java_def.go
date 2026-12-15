package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// requiredAttr is the attribute that a language requires and another language may omit.
func requiredAttr(attr ssot.Attribute) ssot.Attribute {
	attr.Required = true
	return attr
}

var procedureJavaAttrs = struct {
	Arguments      ssot.Attribute
	Returns        ssot.Attribute
	Language       ssot.Attribute
	RuntimeVersion ssot.Attribute
	Packages       ssot.Attribute
	Handler        ssot.Attribute
}{
	Arguments:      functionAndProcedureArguments("ProcedureArgument"),
	Returns:        procedureReturns(),
	Language:       procedureLanguage("JAVA"),
	RuntimeVersion: requiredAttr(functionAndProcedureAttrs.RuntimeVersion),
	Packages:       requiredAttr(functionAndProcedureAttrs.Packages),
	Handler:        requiredAttr(functionAndProcedureAttrs.Handler),
}

// ProcedureJava is a procedure with a Java handler, in-line or staged. TARGET_PATH needs an in-line handler.
var ProcedureJava = ssot.Object{
	Name:       "ProcedureJava",
	NamePlural: "Procedures",
	Variant:    &ssot.ObjectVariant{Of: &Procedure},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		procedureJavaAttrs.Arguments,
		procedureJavaAttrs.RuntimeVersion,
		procedureJavaAttrs.Packages,
		functionAndProcedureAttrs.Imports,
		procedureJavaAttrs.Handler,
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
			&procedureJavaAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&procedureJavaAttrs.Returns,
			&procedureJavaAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAndProcedureAttrs.ReturnResultsBehavior,
			&procedureJavaAttrs.RuntimeVersion,
			&procedureJavaAttrs.Packages,
			&functionAndProcedureAttrs.Imports,
			&procedureJavaAttrs.Handler,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.TargetPath,
			&functionAndProcedureAttrs.Comment,
			&procedureAttrs.ExecuteAs,
			&procedureAttrs.ProcedureDefinition,
		},
	},
}
