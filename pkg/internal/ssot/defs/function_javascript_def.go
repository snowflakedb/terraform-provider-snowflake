package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var functionJavascriptAttrs = struct {
	Arguments          ssot.Attribute
	Returns            ssot.Attribute
	Language           ssot.Attribute
	FunctionDefinition ssot.Attribute
}{
	Arguments:          functionAndProcedureArguments("FunctionArgument"),
	Returns:            functionReturns(),
	Language:           handlerLanguage("JAVASCRIPT"),
	FunctionDefinition: requiredAttr(functionAttrs.FunctionDefinition),
}

// FunctionJavascript is a function with an in-line JavaScript handler.
var FunctionJavascript = ssot.Object{
	Name:       "FunctionJavascript",
	NamePlural: "Functions",
	Variant:    &ssot.ObjectVariant{Of: &Function},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		functionJavascriptAttrs.Arguments,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAttrs.ReturnResultsBehavior,
		functionAndProcedureAttrs.Comment,
		functionJavascriptAttrs.FunctionDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:            "https://docs.snowflake.com/en/sql-reference/sql/create-function#javascript-handler",
		KeywordsBefore: []*ssot.Attribute{&functionAttrs.Temporary, &functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&functionJavascriptAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&functionJavascriptAttrs.Returns,
			&functionJavascriptAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAttrs.ReturnResultsBehavior,
			&functionAndProcedureAttrs.Comment,
			&functionJavascriptAttrs.FunctionDefinition,
		},
	},
}
