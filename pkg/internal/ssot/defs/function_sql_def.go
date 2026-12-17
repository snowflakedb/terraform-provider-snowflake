package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

var functionSqlAttrs = struct {
	Arguments          ssot.Attribute
	Returns            ssot.Attribute
	FunctionDefinition ssot.Attribute
}{
	Arguments:          functionAndProcedureArguments("FunctionArgument"),
	Returns:            functionReturns(),
	FunctionDefinition: requiredAttr(functionAttrs.FunctionDefinition),
}

// FunctionSql is a function whose body is a SQL expression. CREATE has no LANGUAGE and no null input behavior.
var FunctionSql = ssot.Object{
	Name:       "FunctionSql",
	NamePlural: "Functions",
	Variant:    &ssot.ObjectVariant{Of: &Function},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		functionSqlAttrs.Arguments,
		functionAttrs.ReturnResultsBehavior,
		functionAttrs.IsMemoizable,
		functionAndProcedureAttrs.Comment,
		functionSqlAttrs.FunctionDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:            "https://docs.snowflake.com/en/sql-reference/sql/create-function#sql-handler",
		KeywordsBefore: []*ssot.Attribute{&functionAttrs.Temporary, &functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&functionSqlAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&functionSqlAttrs.Returns,
			&functionAttrs.ReturnResultsBehavior,
			&functionAttrs.IsMemoizable,
			&functionAndProcedureAttrs.Comment,
			&functionSqlAttrs.FunctionDefinition,
		},
	},
}
