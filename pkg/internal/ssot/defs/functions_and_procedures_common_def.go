package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// NullInputBehavior is how a function or procedure is called with null arguments. Snowflake accepts STRICT and reports it
// as RETURNS NULL ON NULL INPUT.
var NullInputBehavior = ssot.NewEnum("NullInputBehavior", "NullInputBehaviors", "CALLED ON NULL INPUT").
	WithValue("ReturnsNullInput", "RETURNS NULL ON NULL INPUT").
	WithAliases("RETURNS NULL ON NULL INPUT", "STRICT")

// functionAndProcedureAttrs are the clauses that functions and procedures share. A language uses the subset that its
// CREATE syntax lists.
var functionAndProcedureAttrs = struct {
	IsSecure                   ssot.Attribute
	CopyGrants                 ssot.Attribute
	ArgName                    ssot.Attribute
	ArgDataType                ssot.Attribute
	ArgDefaultValue            ssot.Attribute
	NullInputBehavior          ssot.Attribute
	RuntimeVersion             ssot.Attribute
	Packages                   ssot.Attribute
	Imports                    ssot.Attribute
	Handler                    ssot.Attribute
	ExternalAccessIntegrations ssot.Attribute
	Secrets                    ssot.Attribute
	TargetPath                 ssot.Attribute
	ArtifactRepository         ssot.Attribute
	Comment                    ssot.Attribute
	ReturnNotNull              ssot.Attribute
	ColumnName                 ssot.Attribute
	ColumnDataType             ssot.Attribute
}{
	IsSecure: ssot.Attribute{
		Name:          "is_secure",
		Type:          ssot.AttrBool,
		CreateSql:     ssot.BoolKeyword(ssot.Sql("SECURE")),
		StoredAsText:  true,
		BoolTrueValue: "Y",
		OptionalInDb:  true,
	},
	CopyGrants: ssot.Attribute{
		Name:      "copy_grants",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(ssot.Sql("COPY GRANTS")),
	},
	ArgName: ssot.Attribute{
		Name:      "arg_name",
		Type:      ssot.AttrString,
		Required:  true,
		CreateSql: ssot.TextKeyword(ssot.DoubleQuotes()),
	},
	ArgDataType: ssot.Attribute{
		Name:      "arg_data_type",
		Type:      ssot.AttrString,
		Required:  true,
		CreateSql: ssot.PredefinedType("datatypes.DataType", ssot.NoQuotes(), ssot.NoEquals()),
	},
	ArgDefaultValue: ssot.Attribute{
		Name:      "arg_default_value",
		Type:      ssot.AttrString,
		CreateSql: ssot.PlainParameter(ssot.Sql("DEFAULT"), ssot.NoEquals(), ssot.FieldName("DefaultValue")),
	},
	NullInputBehavior: ssot.Attribute{
		Name:           "null_input_behavior",
		Type:           ssot.AttrEnum,
		Enum:           NullInputBehavior,
		CreateSql:      ssot.EnumKeyword(),
		ShowName:       "null handling",
		OptionalInShow: true,
	},
	RuntimeVersion: ssot.Attribute{
		Name:           "runtime_version",
		Type:           ssot.AttrString,
		OptionalInShow: true,
	},
	Packages: ssot.Attribute{
		Name:           "packages",
		Type:           ssot.AttrSet,
		Elem:           &ssot.Attribute{Type: ssot.AttrString},
		CreateSql:      ssot.ListParameter("StringListItemWrapper"),
		DescribeString: true,
		OptionalInShow: true,
	},
	Imports: ssot.Attribute{
		Name:           "imports",
		Type:           ssot.AttrSet,
		Elem:           &ssot.Attribute{Type: ssot.AttrString},
		CreateSql:      ssot.ListParameter("StringListItemWrapper"),
		DescribeString: true,
		OptionalInShow: true,
	},
	Handler: ssot.Attribute{
		Name:           "handler",
		Type:           ssot.AttrString,
		OptionalInShow: true,
	},
	ExternalAccessIntegrations: ssot.Attribute{
		Name:           "external_access_integrations",
		Type:           ssot.AttrSet,
		Elem:           &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"},
		ShowString:     true,
		DescribeString: true,
		OptionalInDb:   true,
		OptionalInShow: true,
	},
	Secrets: ssot.Attribute{
		Name:           "secrets",
		Type:           ssot.AttrSet,
		ShowString:     true,
		DescribeString: true,
		OptionalInDb:   true,
		OptionalInShow: true,
		Elem: &ssot.Attribute{
			Type: ssot.AttrObject,
			Children: []ssot.Attribute{
				{Name: "secret_variable_name", Type: ssot.AttrString, Required: true},
				{Name: "secret_id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true},
			},
		},
		CreateSql: ssot.PredefinedType("[]SecretReference", ssot.Sql("SECRETS"), ssot.Parentheses()),
		SetSql:    ssot.PredefinedType("[]SecretReference", ssot.Sql("SECRETS"), ssot.Parentheses()),
	},
	TargetPath: ssot.Attribute{
		Name:           "target_path",
		Type:           ssot.AttrString,
		OptionalInShow: true,
	},
	ArtifactRepository: ssot.Attribute{
		Name:           "artifact_repository",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "SchemaObjectIdentifier",
		CreateSql:      ssot.IdentifierKeyword("SchemaObjectIdentifier", ssot.Sql("ARTIFACT_REPOSITORY =")),
		OptionalInShow: true,
	},
	Comment: ssot.Attribute{
		Name:     "comment",
		Type:     ssot.AttrString,
		ShowName: "description",
	},
	ReturnNotNull: ssot.Attribute{
		Name:      "not_null",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(ssot.Sql("NOT NULL")),
	},
	ColumnName: ssot.Attribute{
		Name:      "column_name",
		Type:      ssot.AttrString,
		Required:  true,
		CreateSql: ssot.TextKeyword(ssot.DoubleQuotes()),
	},
	ColumnDataType: ssot.Attribute{
		Name:      "column_data_type",
		Type:      ssot.AttrString,
		Required:  true,
		CreateSql: ssot.PredefinedType("datatypes.DataType", ssot.NoQuotes(), ssot.NoEquals()),
	},
}

// functionAndProcedureArguments is the argument list of every language but SQL. Snowflake requires the parentheses when
// the list is empty.
func functionAndProcedureArguments(structName string) ssot.Attribute {
	return ssot.Attribute{
		Name: "arguments",
		Type: ssot.AttrList,
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(),
			Children: []ssot.Attribute{
				functionAndProcedureAttrs.ArgName,
				functionAndProcedureAttrs.ArgDataType,
				functionAndProcedureAttrs.ArgDefaultValue,
			},
		},
		CreateSql: ssot.ListOfObjects(ssot.MustParentheses(), ssot.FieldName("Arguments"), ssot.StructName(structName)),
	}
}

// returnsTable is RETURNS TABLE of owner, such as Procedure. Snowflake requires the parentheses when the column list is
// empty.
func returnsTable(owner string) ssot.Attribute {
	return ssot.Attribute{
		Name:      "table",
		Type:      ssot.AttrObject,
		SqlOnly:   true,
		CreateSql: ssot.ObjectParameter(ssot.Sql("TABLE"), ssot.KeywordShape(), ssot.StructName(owner+"ReturnsTable")),
		Children: []ssot.Attribute{
			{
				Name: "columns",
				Type: ssot.AttrList,
				Elem: &ssot.Attribute{
					Type:      ssot.AttrObject,
					CreateSql: ssot.ObjectParameter(),
					Children:  []ssot.Attribute{functionAndProcedureAttrs.ColumnName, functionAndProcedureAttrs.ColumnDataType},
				},
				CreateSql: ssot.ListOfObjects(ssot.MustParentheses(), ssot.FieldName("Columns"), ssot.StructName(owner+"Column")),
			},
		},
	}
}
