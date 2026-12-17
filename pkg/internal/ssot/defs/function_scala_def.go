package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var functionScalaAttrs = struct {
	Arguments      ssot.Attribute
	Returns        ssot.Attribute
	Language       ssot.Attribute
	RuntimeVersion ssot.Attribute
	Handler        ssot.Attribute
}{
	Arguments: functionAndProcedureArguments("FunctionArgument"),
	Returns: requiredAttr(resultDataTypeWithNulls(
		"returns",
		ssot.ObjectParameter(ssot.Sql("RETURNS"), ssot.KeywordShape(), ssot.StructName("FunctionScalaReturns")),
	)),
	Language:       handlerLanguage("SCALA"),
	RuntimeVersion: requiredAttr(functionAndProcedureAttrs.RuntimeVersion),
	Handler:        requiredAttr(functionAndProcedureAttrs.Handler),
}

// FunctionScala is a function with a Scala handler, in-line or staged. TARGET_PATH needs an in-line handler.
var FunctionScala = ssot.Object{
	Name:       "FunctionScala",
	NamePlural: "Functions",
	Variant:    &ssot.ObjectVariant{Of: &Function},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		functionScalaAttrs.Arguments,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAttrs.ReturnResultsBehavior,
		functionScalaAttrs.RuntimeVersion,
		functionAndProcedureAttrs.Comment,
		functionAndProcedureAttrs.Imports,
		functionAndProcedureAttrs.Packages,
		functionScalaAttrs.Handler,
		functionAndProcedureAttrs.ExternalAccessIntegrations,
		functionAndProcedureAttrs.Secrets,
		functionAndProcedureAttrs.TargetPath,
		functionAttrs.FunctionDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:                   "https://docs.snowflake.com/en/sql-reference/sql/create-function#scala-handler",
		AdditionalValidations: true,
		KeywordsBefore:        []*ssot.Attribute{&functionAttrs.Temporary, &functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&functionScalaAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&functionScalaAttrs.Returns,
			&functionScalaAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAttrs.ReturnResultsBehavior,
			&functionScalaAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.Comment,
			&functionAndProcedureAttrs.Imports,
			&functionAndProcedureAttrs.Packages,
			&functionScalaAttrs.Handler,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.TargetPath,
			&functionAttrs.FunctionDefinition,
		},
	},
}
