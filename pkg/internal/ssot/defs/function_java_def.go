package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var functionJavaAttrs = struct {
	Arguments ssot.Attribute
	Returns   ssot.Attribute
	Language  ssot.Attribute
	Handler   ssot.Attribute
}{
	Arguments: functionAndProcedureArguments("FunctionArgument"),
	Returns:   functionReturns(),
	Language:  handlerLanguage("JAVA"),
	Handler:   requiredAttr(functionAndProcedureAttrs.Handler),
}

// FunctionJava is a function with a Java handler, in-line or staged. TARGET_PATH needs an in-line handler.
var FunctionJava = ssot.Object{
	Name:       "FunctionJava",
	NamePlural: "Functions",
	Variant:    &ssot.ObjectVariant{Of: &Function},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		functionJavaAttrs.Arguments,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAttrs.ReturnResultsBehavior,
		functionAndProcedureAttrs.RuntimeVersion,
		functionAndProcedureAttrs.Comment,
		functionAndProcedureAttrs.Imports,
		functionAndProcedureAttrs.Packages,
		functionJavaAttrs.Handler,
		functionAndProcedureAttrs.ExternalAccessIntegrations,
		functionAndProcedureAttrs.Secrets,
		functionAndProcedureAttrs.TargetPath,
		functionAttrs.FunctionDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:                   "https://docs.snowflake.com/en/sql-reference/sql/create-function#java-handler",
		AdditionalValidations: true,
		KeywordsBefore:        []*ssot.Attribute{&functionAttrs.Temporary, &functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&functionJavaAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&functionJavaAttrs.Returns,
			&functionJavaAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAttrs.ReturnResultsBehavior,
			&functionAndProcedureAttrs.RuntimeVersion,
			&functionAndProcedureAttrs.Comment,
			&functionAndProcedureAttrs.Imports,
			&functionAndProcedureAttrs.Packages,
			&functionJavaAttrs.Handler,
			&functionAndProcedureAttrs.ExternalAccessIntegrations,
			&functionAndProcedureAttrs.Secrets,
			&functionAndProcedureAttrs.TargetPath,
			&functionAttrs.FunctionDefinition,
		},
	},
}
