package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var functionPythonAttrs = struct {
	Arguments      ssot.Attribute
	Returns        ssot.Attribute
	Language       ssot.Attribute
	RuntimeVersion ssot.Attribute
	Handler        ssot.Attribute
}{
	Arguments:      functionAndProcedureArguments("FunctionArgument"),
	Returns:        functionReturns(),
	Language:       handlerLanguage("PYTHON"),
	RuntimeVersion: requiredAttr(functionAndProcedureAttrs.RuntimeVersion),
	Handler:        requiredAttr(functionAndProcedureAttrs.Handler),
}

// FunctionPython is a function with a Python handler, in-line or staged.
var FunctionPython = ssot.Object{
	Name:       "FunctionPython",
	NamePlural: "Functions",
	Variant:    &ssot.ObjectVariant{Of: &Function},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		functionAttrs.IsAggregate,
		functionPythonAttrs.Arguments,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAttrs.ReturnResultsBehavior,
		functionPythonAttrs.RuntimeVersion,
		functionAndProcedureAttrs.Comment,
		functionAndProcedureAttrs.Imports,
		functionAndProcedureAttrs.Packages,
		functionAndProcedureAttrs.ArtifactRepository,
		functionPythonAttrs.Handler,
		functionAndProcedureAttrs.ExternalAccessIntegrations,
		functionAndProcedureAttrs.Secrets,
		functionAttrs.FunctionDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:                   "https://docs.snowflake.com/en/sql-reference/sql/create-function#python-handler",
		AdditionalValidations: true,
		KeywordsBefore: []*ssot.Attribute{
			&functionAttrs.Temporary,
			&functionAndProcedureAttrs.IsSecure,
			&functionAttrs.IsAggregate,
		},
		Clauses: []*ssot.Attribute{
			&functionPythonAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&functionPythonAttrs.Returns,
			&functionPythonAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAttrs.ReturnResultsBehavior,
			&functionPythonAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.Comment,
			&functionAndProcedureAttrs.Imports,
			&functionAndProcedureAttrs.Packages,
			&functionAndProcedureAttrs.ArtifactRepository,
			&functionPythonAttrs.Handler,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAttrs.FunctionDefinition,
		},
	},
}
