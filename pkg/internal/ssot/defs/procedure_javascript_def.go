package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// procedureJavascriptDefinition is required, because a JavaScript procedure has an in-line handler only.
var procedureJavascriptDefinition = describedAttr(requiredAttr(procedureAttrs.ProcedureDefinition),
	procedureDefinitionDescription("JavaScript", "JavaScript", "https://docs.snowflake.com/en/developer-guide/stored-procedure/stored-procedures-javascript"))

// procedureJavascriptAttrs are the attributes of the resource that are specific to JavaScript.
var procedureJavascriptAttrs = struct {
	Returns  ssot.Attribute
	Language ssot.Attribute
}{
	Returns: procedureReturnsDataType("ProcedureJavascriptReturns", "SQL and JavaScript data type mapping",
		"https://docs.snowflake.com/en/developer-guide/stored-procedure/stored-procedures-javascript.html#label-stored-procedure-data-type-mapping"),
	Language: ssot.Attribute{
		Name:        "language",
		Type:        ssot.AttrString,
		FixedValue:  "JAVASCRIPT",
		Description: "Specifies the language of the procedure. It is always JAVASCRIPT. It is used to detect that the procedure was replaced with one in another language outside of Terraform.",
	},
}

var procedureJavascriptResourceAttributes = []ssot.Attribute{
	procedureAttrs.IsSecure,
	procedureAttrs.Arguments,
	procedureJavascriptAttrs.Returns,
	procedureJavascriptAttrs.Language,
	procedureAttrs.NullInputBehavior,
	procedureAttrs.Comment,
	procedureAttrs.ExecuteAs,
	procedureJavascriptDefinition,
}

// ProcedureJavascript is a procedure with an in-line JavaScript handler.
var ProcedureJavascript = ssot.Object{
	Name:                       "ProcedureJavascript",
	NamePlural:                 "Procedures",
	Variant:                    &ssot.ObjectVariant{Of: &Procedure, ParametersFromBase: true, SchemaShowFromBase: true},
	IdType:                     "SchemaObjectIdentifierWithArguments",
	SdkCreateRequestObjectName: "JavascriptProcedure",
	DescribeDetailsName:        "ProcedureDetails",
	DescribeFailRead:           true,
	PreviewFeature:             true,
	SupportsRenameTo:           true,
	ResourceDescription:        "Resource used to manage JavaScript procedure objects. For more information, check [procedure documentation](https://docs.snowflake.com/en/sql-reference/sql/create-procedure).",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(),
		ssot.WithModel(
			ssot.ModelRequestType(&procedureJavascriptAttrs.Returns, "sdk.ProcedureJavascriptReturnsRequest"),
			ssot.ModelMultiline(&procedureJavascriptDefinition),
		),
		ssot.WithResourceAssert(),
		ssot.WithSchema(ssot.SchemaShow()),
	},
	AttributesModification: true,
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		// An object in another language that replaced this one outside of Terraform must be recreated.
		"procedureJavascriptRecreateWhenLanguageChanged",
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithStateUpgraders(ssot.Generated()),
		ssot.WithCustomizeDiff(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAfterAlter(ssot.ExtCall()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Generated()),
		ssot.WithHandleExternalChangesInDescribe(ssot.Generated()),
		ssot.WithAfterHandleExternalChangesInDescribe(ssot.ExtCall()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithParseIdFromConfig(ssot.ExtCall()),
		ssot.WithNewCreateRequest(ssot.ExtCall()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithAfterCreate(ssot.ExtCall()),
		ssot.WithApplyParametersChanges(ssot.Generated()),
		ssot.WithParametersAttributesSchema(ssot.Generated()),
		ssot.WithShowParametersInSdk(ssot.Generated()),
		ssot.WithParametersDetailsFromRaw(ssot.Generated()),
		ssot.WithSetParametersFields(ssot.Generated()),
		ssot.WithParametersFieldNames(ssot.Generated()),
		ssot.WithParametersCustomDiff(ssot.Generated()),
		ssot.WithParametersOutputSchema(ssot.ExtCall()),
		ssot.WithParametersOutputSet(ssot.ExtCall()),
		ssot.WithShowOutputSchema(ssot.Generated()),
		ssot.WithShowOutputSet(ssot.Generated()),
		ssot.WithDescribeOutputSchema(ssot.Generated()),
		ssot.WithDescribeOutputSet(ssot.Generated()),
	},
	ResourceParameters:   procedureParametersWithoutAutoEventLogging,
	SchemaStateUpgraders: []ssot.StateUpgraderFunc{"procedureJavascriptStateUpgrader"},
	Attributes:           procedureJavascriptResourceAttributes,
	Show: ssot.OutputSpec{
		Columns: Procedure.Show.Columns,
	},
	Describe: ssot.OutputSpec{
		Columns: Procedure.Describe.Columns,
	},
	Create: ssot.CreateSpec{
		Doc:            "https://docs.snowflake.com/en/sql-reference/sql/create-procedure",
		KeywordsBefore: []*ssot.Attribute{&procedureAttrs.IsSecure},
		Clauses: []*ssot.Attribute{
			&procedureAttrs.Arguments,
			&functionAndProcedureAttrs.CopyGrants,
			&procedureJavascriptAttrs.Returns,
			&procedureJavascriptLanguageStatic,
			&procedureAttrs.NullInputBehavior,
			&procedureAttrs.Comment,
			&procedureAttrs.ExecuteAs,
			&procedureJavascriptDefinition,
		},
	},
}

var procedureJavascriptLanguageStatic = handlerLanguage("JAVASCRIPT")
