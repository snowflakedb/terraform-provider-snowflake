package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

func procedureSqlReturns() ssot.Attribute {
	resultDataType := ssot.Attribute{
		Name:      "result_data_type",
		Type:      ssot.AttrObject,
		SqlOnly:   true,
		CreateSql: ssot.ObjectParameter(ssot.KeywordShape(), ssot.StructName("ProcedureSQLReturnsResultDataType")),
		Children: []ssot.Attribute{
			{Name: "result_data_type", Type: ssot.AttrString, Required: true, CreateSql: ssot.PredefinedType("datatypes.DataType", ssot.NoQuotes(), ssot.NoEquals())},
		},
	}
	table := returnsTable("Procedure")
	return ssot.Attribute{
		Name:        "returns",
		Type:        ssot.AttrObject,
		Required:    true,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(ssot.Sql("RETURNS"), ssot.KeywordShape(), ssot.StructName("ProcedureSQLReturns")),
		Children:    []ssot.Attribute{resultDataType, table, functionAndProcedureAttrs.ReturnNotNull},
		Validations: []ssot.Validation{ssot.ExactlyOneOf(resultDataType, table)},
	}
}

var procedureSqlAttrs = struct {
	Arguments           ssot.Attribute
	Returns             ssot.Attribute
	Language            ssot.Attribute
	ProcedureDefinition ssot.Attribute
}{
	Arguments: ssot.Attribute{
		Name: "arguments",
		Type: ssot.AttrList,
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(),
			Children: []ssot.Attribute{
				functionAndProcedureAttrs.ArgName,
				{Name: "arg_mode", Type: ssot.AttrEnum, Enum: ProcedureArgumentMode, CreateSql: ssot.EnumKeyword()},
				functionAndProcedureAttrs.ArgDataType,
				functionAndProcedureAttrs.ArgDefaultValue,
			},
		},
		CreateSql: ssot.ListOfObjects(ssot.MustParentheses(), ssot.FieldName("Arguments"), ssot.StructName("ProcedureSqlArgument")),
	},
	Returns:             procedureSqlReturns(),
	Language:            procedureLanguage("SQL"),
	ProcedureDefinition: requiredAttr(procedureAttrs.ProcedureDefinition),
}

// ProcedureSql is a procedure written in Snowflake Scripting. Its body is not quoted.
var ProcedureSql = ssot.Object{
	Name:       "ProcedureSql",
	NamePlural: "Procedures",
	Variant:    &ssot.ObjectVariant{Of: &Procedure},
	IdType:     "SchemaObjectIdentifierWithArguments",
	Attributes: []ssot.Attribute{
		functionAndProcedureAttrs.IsSecure,
		procedureSqlAttrs.Arguments,
		functionAndProcedureAttrs.NullInputBehavior,
		functionAndProcedureAttrs.Comment,
		procedureAttrs.ExecuteAs,
		procedureSqlAttrs.ProcedureDefinition,
	},
	Create: ssot.CreateSpec{
		Doc:            "https://docs.snowflake.com/en/sql-reference/sql/create-procedure",
		KeywordsBefore: []*ssot.Attribute{&functionAndProcedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&procedureSqlAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&procedureSqlAttrs.Returns,
			&procedureSqlAttrs.Language,
			&functionAndProcedureAttrs.NullInputBehavior,
			&functionAndProcedureAttrs.ReturnResultsBehavior,
			&functionAndProcedureAttrs.Comment,
			&procedureAttrs.ExecuteAs,
			&procedureSqlAttrs.ProcedureDefinition,
		},
	},
}
