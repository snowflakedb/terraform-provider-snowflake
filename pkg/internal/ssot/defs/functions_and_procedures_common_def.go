package defs

import (
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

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
		Name:                "secure",
		ShowName:            "is_secure",
		Type:                ssot.AttrBool,
		CreateSql:           ssot.BoolKeyword(),
		StoredAsText:        true,
		BoolTrueValue:       "Y",
		OptionalInDb:        true,
		HasSnowflakeDefault: true,
	},
	CopyGrants: ssot.Attribute{
		Name:      "copy_grants",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(ssot.Sql("COPY GRANTS")),
	},
	ArgName: ssot.Attribute{
		Name:        "arg_name",
		Type:        ssot.AttrString,
		Required:    true,
		ForceNew:    true,
		CreateSql:   ssot.TextKeyword(ssot.DoubleQuotes()),
		Description: "The argument name. The provider wraps it in double quotes by default, so be aware of that while referencing the argument in the function or procedure definition.",
	},
	ArgDataType: ssot.Attribute{
		Name:        "arg_data_type",
		Type:        ssot.AttrString,
		Required:    true,
		ForceNew:    true,
		CreateSql:   ssot.PredefinedType("datatypes.DataType", ssot.NoQuotes(), ssot.NoEquals()),
		Description: "The argument type.",
	},
	ArgDefaultValue: ssot.Attribute{
		Name:        "arg_default_value",
		Type:        ssot.AttrString,
		ForceNew:    true,
		CreateSql:   ssot.PlainParameter(ssot.Sql("DEFAULT"), ssot.NoEquals(), ssot.FieldName("DefaultValue")),
		Description: "Optional default value for the argument. For text values use single quotes. Numeric values can be unquoted. External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using \"terraform taint\".",
	},
	NullInputBehavior: ssot.Attribute{
		Name:                "null_input_behavior",
		Type:                ssot.AttrEnum,
		Enum:                NullInputBehavior,
		CreateSql:           ssot.EnumKeyword(),
		ShowName:            "null handling",
		OptionalInShow:      true,
		ForceNew:            true,
		HasSnowflakeDefault: true,
	},
	RuntimeVersion: ssot.Attribute{
		Name:           "runtime_version",
		Type:           ssot.AttrString,
		OptionalInShow: true,
	},
	Packages: ssot.Attribute{
		Name: "packages",
		Type: ssot.AttrSet,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	},
	Imports: ssot.Attribute{
		Name:            "imports",
		Type:            ssot.AttrSet,
		Elem:            &ssot.Attribute{Type: ssot.AttrString},
		PairedPlainKind: "[]NormalizedPath",
	},
	Handler: ssot.Attribute{
		Name:           "handler",
		Type:           ssot.AttrString,
		OptionalInShow: true,
	},
	ExternalAccessIntegrations: ssot.Attribute{
		Name:         "external_access_integrations",
		Type:         ssot.AttrSet,
		Elem:         &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"},
		OptionalInDb: true,
		CustomParser: "ParseCommaSeparatedAccountObjectIdentifierArray",
	},
	Secrets: ssot.Attribute{
		Name:         "secrets",
		Type:         ssot.AttrSet,
		OptionalInDb: true,
		CustomParser: "parseFunctionOrProcedureSecrets",
		Elem: &ssot.Attribute{
			Type: ssot.AttrObject,
			Children: []ssot.Attribute{
				{Name: "secret_variable_name", Type: ssot.AttrString, Required: true},
				{Name: "secret_id", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true},
			},
		},
		CreateSql: ssot.PredefinedType("[]SecretReference", ssot.Sql("SECRETS"), ssot.Parentheses()),
		// UNSET SECRETS does nothing in Snowflake, so ALTER has no UNSET for the secrets. To remove them, SET sends
		// SECRETS = (). That needs the SecretsList wrapper: an empty SecretsList is sent as SECRETS = (), and no
		// SecretsList leaves SECRETS out of the statement. A plain list could not tell these two apart.
		SetSql: ssot.PredefinedType("*SecretsList", ssot.Sql("SECRETS"), ssot.Parentheses()),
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
		Name:                "comment",
		Type:                ssot.AttrString,
		ShowName:            "description",
		HasSnowflakeDefault: true,
	},
	ReturnNotNull: ssot.Attribute{
		Name:      "not_null",
		Type:      ssot.AttrBool,
		ForceNew:  true,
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
		Name:       "arguments",
		Type:       ssot.AttrList,
		ForceNew:   true,
		SkipCreate: true,
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			ForceNew:  true,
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

func handlerLanguage(language string) ssot.Attribute {
	return ssot.Attribute{
		Name:      "language_" + strings.ToLower(language),
		SqlOnly:   true,
		CreateSql: ssot.StaticSQL("language", "LANGUAGE "+language),
	}
}

// functionAndProcedureReturns is RETURNS of owner, such as Procedure: a type that may be NULL or NOT NULL, or a table.
func functionAndProcedureReturns(owner string) ssot.Attribute {
	resultDataType := resultDataTypeWithNotNull("result_data_type", ssot.ObjectParameter(ssot.KeywordShape(), ssot.StructName(owner+"ReturnsResultDataType")))
	table := returnsTable(owner)
	return ssot.Attribute{
		Name:        "returns",
		Type:        ssot.AttrObject,
		Required:    true,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(ssot.Sql("RETURNS"), ssot.KeywordShape(), ssot.StructName(owner+"Returns")),
		Children:    []ssot.Attribute{resultDataType, table},
		Validations: []ssot.Validation{ssot.ExactlyOneOf(resultDataType, table)},
	}
}

// resultDataTypeWithNotNull is a result type that may be NOT NULL.
func resultDataTypeWithNotNull(name string, clause ssot.SqlClause) ssot.Attribute {
	return ssot.Attribute{
		Name:       name,
		Type:       ssot.AttrObject,
		SqlOnly:    true,
		ForceNew:   true,
		SkipCreate: true,
		CreateSql:  clause,
		Children: []ssot.Attribute{
			{
				Name:        "result_data_type",
				Type:        ssot.AttrString,
				Required:    true,
				ForceNew:    true,
				CreateSql:   ssot.PredefinedType("datatypes.DataType", ssot.NoQuotes(), ssot.NoEquals()),
				Description: "The Snowflake data type of the result. Use the Snowflake data type that corresponds to the type of the language that you are using.",
			},
			functionAndProcedureAttrs.ReturnNotNull,
		},
	}
}

// returnsResultDataType is RETURNS of a language that returns a result data type only, with no table: a required resource block
// of the result data type and not_null.
func returnsResultDataType(clause ssot.SqlClause) ssot.Attribute {
	attr := resultDataTypeWithNotNull("returns", clause)
	attr.SqlOnly = false
	attr.Required = true
	return attr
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

// functionAndProcedureShowAttrs are the columns that SHOW USER FUNCTIONS and SHOW USER PROCEDURES share.
var functionAndProcedureShowAttrs = struct {
	CreatedOn          ssot.Attribute
	Name               ssot.Attribute
	SchemaName         ssot.Attribute
	IsBuiltin          ssot.Attribute
	IsAggregate        ssot.Attribute
	IsAnsi             ssot.Attribute
	MinNumArguments    ssot.Attribute
	MaxNumArguments    ssot.Attribute
	Arguments          ssot.Attribute
	ArgumentsRaw       ssot.Attribute
	ReturnType         ssot.Attribute
	ReturnTypeRaw      ssot.Attribute
	CatalogName        ssot.Attribute
	IsTableFunction    ssot.Attribute
	ValidForClustering ssot.Attribute
}{
	CreatedOn:          ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:               ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	SchemaName:         ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	IsBuiltin:          ssot.Attribute{Name: "is_builtin", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsAggregate:        ssot.Attribute{Name: "is_aggregate", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	IsAnsi:             ssot.Attribute{Name: "is_ansi", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	MinNumArguments:    ssot.Attribute{Name: "min_num_arguments", Type: ssot.AttrInt, Readonly: true},
	MaxNumArguments:    ssot.Attribute{Name: "max_num_arguments", Type: ssot.AttrInt, Readonly: true},
	Arguments:          ssot.Attribute{Name: "arguments", Type: ssot.AttrString, Readonly: true, ManualConvert: true, PairedPlainKind: "[]datatypes.DataType"},
	ArgumentsRaw:       ssot.Attribute{Name: "arguments_raw", Type: ssot.AttrString, Readonly: true, SkipInSchema: true},
	ReturnType:         ssot.Attribute{Name: "return_type", Type: ssot.AttrString, Readonly: true},
	ReturnTypeRaw:      ssot.Attribute{Name: "return_type_raw", Type: ssot.AttrString, Readonly: true, SkipInSchema: true},
	CatalogName:        ssot.Attribute{Name: "catalog_name", Type: ssot.AttrString, Readonly: true, ManualConvert: true},
	IsTableFunction:    ssot.Attribute{Name: "is_table_function", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
	ValidForClustering: ssot.Attribute{Name: "valid_for_clustering", Type: ssot.AttrBool, StoredAsText: true, BoolTrueValue: "Y", Readonly: true},
}

// functionAndProcedureDescribeAttrs are the DESCRIBE rows and the properties that DESCRIBE FUNCTION and DESCRIBE PROCEDURE
// share and no resource attribute sets.
var functionAndProcedureDescribeAttrs = struct {
	Property                            ssot.Attribute
	Value                               ssot.Attribute
	Signature                           ssot.Attribute
	Returns                             ssot.Attribute
	Language                            ssot.Attribute
	Volatility                          ssot.Attribute
	TargetPath                          ssot.Attribute
	InstalledPackages                   ssot.Attribute
	ArtifactRepositoryPackages          ssot.Attribute
	ArtifactRepositoryInstalledPackages ssot.Attribute
}{
	Property:   ssot.Attribute{Name: "property", Type: ssot.AttrString, Readonly: true},
	Value:      ssot.Attribute{Name: "value", Type: ssot.AttrString, Readonly: true, OptionalInDb: true},
	Signature:  ssot.Attribute{Name: "signature", Type: ssot.AttrString, Readonly: true, PairedPlainKind: "[]NormalizedArgument"},
	Returns:    ssot.Attribute{Name: "returns", Type: ssot.AttrString, SdkString: true, Readonly: true, PairedPlainKind: "NormalizedReturns"},
	Language:   ssot.Attribute{Name: "language", Type: ssot.AttrString, Readonly: true},
	Volatility: ssot.Attribute{Name: "volatility", Type: ssot.AttrEnum, Enum: ReturnResultsBehavior, Readonly: true, OptionalInShow: true},
	// TargetPath is the stage and the path of functionAndProcedureAttrs.TargetPath, which CREATE sends as one string.
	TargetPath: ssot.Attribute{
		Name:           "target_path",
		Type:           ssot.AttrObject,
		Readonly:       true,
		OptionalInShow: true,
		Children: []ssot.Attribute{
			{Name: "stage_location", Type: ssot.AttrString},
			{Name: "path_on_stage", Type: ssot.AttrString},
		},
	},
	InstalledPackages:                   describePackageList("installed_packages"),
	ArtifactRepositoryPackages:          describePackageList("artifact_repository_packages"),
	ArtifactRepositoryInstalledPackages: describePackageList("artifact_repository_installed_packages"),
}

func describePackageList(name string) ssot.Attribute {
	return ssot.Attribute{Name: name, Type: ssot.AttrList, Elem: &ssot.Attribute{Type: ssot.AttrString}, Readonly: true}
}

func describedAttr(attr ssot.Attribute, description string) ssot.Attribute {
	attr.Description = description
	return attr
}
