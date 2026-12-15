package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var procedurePythonAttrs = struct {
	Arguments      ssot.Attribute
	Returns        ssot.Attribute
	Language       ssot.Attribute
	RuntimeVersion ssot.Attribute
	Handler        ssot.Attribute
}{
	Arguments:      functionAndProcedureArguments("ProcedureArgument"),
	Returns:        procedureReturns(),
	Language:       procedureLanguage("PYTHON"),
	RuntimeVersion: requiredAttr(functionAndProcedureAttrs.RuntimeVersion),
	Handler:        requiredAttr(functionAndProcedureAttrs.Handler),
}

// ProcedurePython is a procedure with a Python handler, in-line or staged. SECURE needs an in-line handler.
var ProcedurePython = ssot.Object{
	Name:       "ProcedurePython",
	NamePlural: "Procedures",
	Variant:    &ssot.ObjectVariant{Of: &Procedure},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		procedurePythonAttrs.Arguments,
		procedurePythonAttrs.RuntimeVersion,
		functionAndProcedureAttrs.ArtifactRepository,
		functionAndProcedureAttrs.Packages,
		functionAndProcedureAttrs.Imports,
		procedurePythonAttrs.Handler,
		functionAndProcedureAttrs.ExternalAccessIntegrations,
		functionAndProcedureAttrs.Secrets,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAndProcedureAttrs.Comment,
		procedureAttrs.ExecuteAs,
		procedureAttrs.ProcedureDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:            "https://docs.snowflake.com/en/sql-reference/sql/create-procedure",
		KeywordsBefore: []*ssot.Attribute{&functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&procedurePythonAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&procedurePythonAttrs.Returns,
			&procedurePythonAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAndProcedureAttrs.ReturnResultsBehavior,
			&procedurePythonAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.ArtifactRepository,
			&functionAndProcedureAttrs.Packages,
			&functionAndProcedureAttrs.Imports,
			&procedurePythonAttrs.Handler,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.Comment,
			&procedureAttrs.ExecuteAs,
			&procedureAttrs.ProcedureDefinition,
		},
	},
}
