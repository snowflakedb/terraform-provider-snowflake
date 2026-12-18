package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
)

var ViewDataMetricScheduleStatusOperationOptionEnumDef = g.NewEnum(
	"ViewDataMetricScheduleStatusOperationOption", "ViewDataMetricScheduleStatusOperationOptions",
	"RESUME", "SUSPEND",
)

var viewPairs = g.StructPair("viewDBRow", "View").
	Text("created_on").
	Text("name").
	OptionalText("kind", g.WithRequiredInPlain()).
	OptionalText("reserved", g.WithRequiredInPlain()).
	Text("database_name").
	Text("schema_name").
	OptionalText("owner", g.WithRequiredInPlain()).
	OptionalText("comment", g.WithRequiredInPlain()).
	OptionalText("text", g.WithRequiredInPlain(), g.WithValueAdjuster("tracking.TrimMetadata")).
	OptionalBool("is_secure", g.WithRequiredInPlain()).
	OptionalBool("is_materialized", g.WithRequiredInPlain()).
	OptionalText("owner_role_type", g.WithRequiredInPlain()).
	OptionalText("change_tracking", g.WithRequiredInPlain())

// TODO [SNOW-965322]: extract common type for describe
var viewDetailsPairs = g.StructPair("viewDetailsRow", "ViewDetails").
	Text("name").
	DataType("type", g.WithRawFallback("DataTypeRaw")).
	Text("kind").
	Field("null?", "string", "bool", g.WithDbFieldName("Null"), g.WithPlainFieldName("IsNullable")).
	OptionalText("default").
	Field("primary key", "string", "bool", g.WithPlainFieldName("IsPrimary")).
	Field("unique key", "string", "bool", g.WithPlainFieldName("IsUnique")).
	Field("check", "sql.NullString", "*bool").
	OptionalText("expression").
	OptionalText("comment").
	OptionalText("policy name", g.WithPlainFieldName("PolicyName")).
	OptionalText("privacy domain", g.WithPlainFieldName("PrivacyDomain"))

var columnDef = g.NewQueryStruct("Column").
	Text("Value", g.KeywordOptions().Required().DoubleQuotes())

var viewMinute = g.NewQueryStruct("ViewMinute").
	Number("Minutes", g.KeywordOptions().Required()).
	SQL("MINUTE")

var viewUsingCron = g.NewQueryStruct("ViewUsingCron").
	SQL("USING CRON").
	Text("Cron", g.KeywordOptions().Required())

var dataMetricFunctionDef = g.NewQueryStruct("ViewDataMetricFunction").
	Identifier("DataMetricFunction", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().Required()).
	ListAssignment("ON", "Column", g.ParameterOptions().Required().NoEquals().Parentheses()).
	WithValidation(g.ValidIdentifier, "DataMetricFunction")

var modifyDataMetricFunctionDef = g.NewQueryStruct("ViewModifyDataMetricFunction").
	Identifier("DataMetricFunction", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().Required()).
	ListAssignment("ON", "Column", g.ParameterOptions().Required().NoEquals().Parentheses()).
	EnumAssignment("", ViewDataMetricScheduleStatusOperationOptionEnumDef, g.ParameterOptions().NoEquals().NoQuotes()).
	WithValidation(g.ValidIdentifier, "DataMetricFunction")

var viewColumn = g.NewQueryStruct("ViewColumn").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	OptionalQueryStructField("ProjectionPolicy", viewColumnProjectionPolicy, g.KeywordOptions()).
	OptionalQueryStructField("MaskingPolicy", viewColumnMaskingPolicy, g.KeywordOptions()).
	OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes().NoEquals()).
	OptionalTags()

// CREATE OR ALTER VIEW does not support adding or changing policies and tags, so only the name and comment are set here.
var viewCreateOrAlterColumn = g.NewQueryStruct("ViewCreateOrAlterColumn").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes().NoEquals())

var viewColumnMaskingPolicy = g.NewQueryStruct("ViewColumnMaskingPolicy").
	Identifier("MaskingPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("MASKING POLICY").Required()).
	ListAssignment("USING", "Column", g.ParameterOptions().NoEquals().Parentheses()).
	WithValidation(g.ValidIdentifier, "MaskingPolicy")

var viewColumnProjectionPolicy = g.NewQueryStruct("ViewColumnProjectionPolicy").
	Identifier("ProjectionPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("PROJECTION POLICY").Required()).
	WithValidation(g.ValidIdentifier, "ProjectionPolicy")

func viewRowAccessPolicy() *g.QueryStruct {
	return g.NewQueryStruct("ViewRowAccessPolicy").
		Identifier("RowAccessPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("ROW ACCESS POLICY").Required()).
		ListAssignment("ON", "Column", g.ParameterOptions().Required().NoEquals().Parentheses()).
		WithValidation(g.ValidIdentifier, "RowAccessPolicy").
		WithValidation(g.ValidateValueSet, "On").
		WithSharedToOpts()
}

func viewAggregationPolicy() *g.QueryStruct {
	return g.NewQueryStruct("ViewAggregationPolicy").
		Identifier("AggregationPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("AGGREGATION POLICY").Required()).
		ListAssignment("ENTITY KEY", "Column", g.ParameterOptions().NoEquals().Parentheses()).
		WithValidation(g.ValidIdentifier, "AggregationPolicy").
		WithSharedToOpts()
}

var viewAddDataMetricFunction = g.NewQueryStruct("ViewAddDataMetricFunction").
	SQL("ADD").
	ListAssignment("DATA METRIC FUNCTION", "ViewDataMetricFunction", g.ParameterOptions().NoEquals().Required())

var viewDropDataMetricFunction = g.NewQueryStruct("ViewDropDataMetricFunction").
	SQL("DROP").
	ListAssignment("DATA METRIC FUNCTION", "ViewDataMetricFunction", g.ParameterOptions().NoEquals().Required())

var viewModifyDataMetricFunction = g.NewQueryStruct("ViewModifyDataMetricFunctions").
	SQL("MODIFY").
	ListAssignment("DATA METRIC FUNCTION", "ViewModifyDataMetricFunction", g.ParameterOptions().NoEquals().Required())

var viewSetDataMetricSchedule = g.NewQueryStruct("ViewSetDataMetricSchedule").
	SQL("SET").
	TextAssignment("DATA_METRIC_SCHEDULE", g.ParameterOptions().SingleQuotes())

var viewUnsetDataMetricSchedule = g.NewQueryStruct("ViewUnsetDataMetricSchedule").
	SQL("UNSET DATA_METRIC_SCHEDULE")

var viewAddRowAccessPolicy = g.NewQueryStruct("ViewAddRowAccessPolicy").
	SQL("ADD").
	Identifier("RowAccessPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("ROW ACCESS POLICY").Required()).
	ListAssignment("ON", "Column", g.ParameterOptions().Required().NoEquals().Parentheses()).
	WithValidation(g.ValidIdentifier, "RowAccessPolicy").
	WithValidation(g.ValidateValueSet, "On").
	WithSharedToOpts()

var viewDropRowAccessPolicy = g.NewQueryStruct("ViewDropRowAccessPolicy").
	SQL("DROP").
	Identifier("RowAccessPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("ROW ACCESS POLICY").Required()).
	WithValidation(g.ValidIdentifier, "RowAccessPolicy").
	WithSharedToOpts()

var viewDropAndAddRowAccessPolicy = g.NewQueryStruct("ViewDropAndAddRowAccessPolicy").
	SharedQueryStructField("Drop", viewDropRowAccessPolicy, g.KeywordOptions().Required()).
	SharedQueryStructField("Add", viewAddRowAccessPolicy, g.KeywordOptions().Required()).
	WithSharedToOpts()

var viewSetAggregationPolicy = g.NewQueryStruct("ViewSetAggregationPolicy").
	SQL("SET").
	Identifier("AggregationPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("AGGREGATION POLICY").Required()).
	ListAssignment("ENTITY KEY", "Column", g.ParameterOptions().NoEquals().Parentheses()).
	OptionalSQL("FORCE").
	WithValidation(g.ValidIdentifier, "AggregationPolicy").
	WithSharedToOpts()

var viewUnsetAggregationPolicy = g.NewQueryStruct("ViewUnsetAggregationPolicy").
	SQL("UNSET AGGREGATION POLICY").
	WithSharedToOpts()

var viewSetColumnMaskingPolicy = g.NewQueryStruct("ViewSetColumnMaskingPolicy").
	// In the docs there is a MODIFY alternative, but for simplicity only one is supported here.
	SQL("ALTER").
	SQL("COLUMN").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	SQL("SET").
	Identifier("MaskingPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("MASKING POLICY").Required()).
	ListAssignment("USING", "Column", g.ParameterOptions().NoEquals().Parentheses()).
	OptionalSQL("FORCE")

var viewUnsetColumnMaskingPolicy = g.NewQueryStruct("ViewUnsetColumnMaskingPolicy").
	// In the docs there is a MODIFY alternative, but for simplicity only one is supported here.
	SQL("ALTER").
	SQL("COLUMN").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	SQL("UNSET").
	SQL("MASKING POLICY")

var viewSetProjectionPolicy = g.NewQueryStruct("ViewSetProjectionPolicy").
	// In the docs there is a MODIFY alternative, but for simplicity only one is supported here.
	SQL("ALTER").
	SQL("COLUMN").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	SQL("SET").
	Identifier("ProjectionPolicy", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("PROJECTION POLICY").Required()).
	OptionalSQL("FORCE")

var viewUnsetProjectionPolicy = g.NewQueryStruct("ViewUnsetProjectionPolicy").
	// In the docs there is a MODIFY alternative, but for simplicity only one is supported here.
	SQL("ALTER").
	SQL("COLUMN").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	SQL("UNSET").
	SQL("PROJECTION POLICY")

var viewSetColumnTags = g.NewQueryStruct("ViewSetColumnTags").
	// In the docs there is a MODIFY alternative, but for simplicity only one is supported here.
	SQL("ALTER").
	SQL("COLUMN").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	SetTags()

var viewUnsetColumnTags = g.NewQueryStruct("ViewUnsetColumnTags").
	// In the docs there is a MODIFY alternative, but for simplicity only one is supported here.
	SQL("ALTER").
	SQL("COLUMN").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	UnsetTags()

var viewsDef = g.NewInterface(
	"Views",
	"View",
	g.KindOfT[sdkcommons.SchemaObjectIdentifier](),
).
	CreateOperation(
		"https://docs.snowflake.com/en/sql-reference/sql/create-view",
		g.NewQueryStruct("CreateView").
			Create().
			OrReplace().
			OptionalSQL("SECURE").
			// There are multiple variants in the docs: { [ { LOCAL | GLOBAL } ] TEMP | TEMPORARY | VOLATILE }
			// but from description they are all the same. For the sake of simplicity only one option is used here.
			OptionalSQL("TEMPORARY").
			OptionalSQL("RECURSIVE").
			SQL("VIEW").
			IfNotExists().
			Name().
			ListQueryStructField("Columns", viewColumn, g.ListOptions().Parentheses()).
			OptionalCopyGrants().
			OptionalIgnoreGrants().
			OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
			// In the current docs ROW ACCESS POLICY and TAG are specified twice.
			// It is a mistake probably so here they are present only once.
			OptionalQueryStructField("RowAccessPolicy", viewRowAccessPolicy(), g.KeywordOptions()).
			OptionalQueryStructField("AggregationPolicy", viewAggregationPolicy(), g.KeywordOptions()).
			OptionalTags().
			SQL("AS").
			Text("sql", g.KeywordOptions().NoQuotes().Required()).
			WithValidation(g.ValidIdentifier, "name").
			WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists").
			WithValidation(g.ConflictingFields, "CopyGrants", "IgnoreGrants"),
	).
	CustomOperation(
		"CreateOrAlter",
		"https://docs.snowflake.com/en/sql-reference/sql/create-view#create-or-alter-view",
		// TEMPORARY and RECURSIVE are left out; the view resource recreates such views with CREATE OR REPLACE VIEW.
		// Policies and tags are left out because CREATE OR ALTER VIEW does not support adding or changing them.
		g.NewQueryStruct("CreateOrAlterView").
			CreateOrAlter().
			OptionalSQL("SECURE").
			SQL("VIEW").
			Name().
			ListQueryStructField("Columns", viewCreateOrAlterColumn, g.ListOptions().Parentheses()).
			OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
			OptionalBooleanAssignment("CHANGE_TRACKING", nil).
			SQL("AS").
			Text("sql", g.KeywordOptions().NoQuotes().Required()).
			WithValidation(g.ValidIdentifier, "name"),
	).
	CustomOperation(
		"Alter",
		"https://docs.snowflake.com/en/sql-reference/sql/alter-view",
		g.NewQueryStruct("AlterView").
			Alter().
			SQL("VIEW").
			IfExists().
			Name().
			RenameTo().
			OptionalTextAssignment("SET COMMENT", g.ParameterOptions().SingleQuotes()).
			OptionalSQL("UNSET COMMENT").
			OptionalSQL("SET SECURE").
			OptionalBooleanAssignment("SET CHANGE_TRACKING", nil).
			OptionalSQL("UNSET SECURE").
			OptionalSetTags().
			OptionalUnsetTags().
			OptionalQueryStructField("AddDataMetricFunction", viewAddDataMetricFunction, g.KeywordOptions()).
			OptionalQueryStructField("DropDataMetricFunction", viewDropDataMetricFunction, g.KeywordOptions()).
			OptionalQueryStructField("ModifyDataMetricFunction", viewModifyDataMetricFunction, g.KeywordOptions()).
			OptionalQueryStructField("SetDataMetricSchedule", viewSetDataMetricSchedule, g.KeywordOptions()).
			OptionalQueryStructField("UnsetDataMetricSchedule", viewUnsetDataMetricSchedule, g.KeywordOptions()).
			OptionalQueryStructField("AddRowAccessPolicy", viewAddRowAccessPolicy, g.KeywordOptions()).
			OptionalQueryStructField("DropRowAccessPolicy", viewDropRowAccessPolicy, g.KeywordOptions()).
			OptionalQueryStructField("DropAndAddRowAccessPolicy", viewDropAndAddRowAccessPolicy, g.ListOptions().NoParentheses()).
			OptionalSQL("DROP ALL ROW ACCESS POLICIES").
			OptionalQueryStructField("SetAggregationPolicy", viewSetAggregationPolicy, g.KeywordOptions()).
			OptionalQueryStructField("UnsetAggregationPolicy", viewUnsetAggregationPolicy, g.KeywordOptions()).
			OptionalQueryStructField("SetMaskingPolicyOnColumn", viewSetColumnMaskingPolicy, g.KeywordOptions()).
			OptionalQueryStructField("UnsetMaskingPolicyOnColumn", viewUnsetColumnMaskingPolicy, g.KeywordOptions()).
			OptionalQueryStructField("SetProjectionPolicyOnColumn", viewSetProjectionPolicy, g.KeywordOptions()).
			OptionalQueryStructField("UnsetProjectionPolicyOnColumn", viewUnsetProjectionPolicy, g.KeywordOptions()).
			OptionalQueryStructField("SetTagsOnColumn", viewSetColumnTags, g.KeywordOptions()).
			OptionalQueryStructField("UnsetTagsOnColumn", viewUnsetColumnTags, g.KeywordOptions()).
			WithValidation(g.ValidIdentifier, "name").
			WithValidation(g.ExactlyOneValueSet, "RenameTo", "SetComment", "UnsetComment", "SetSecure", "SetChangeTracking",
				"UnsetSecure", "SetTags", "UnsetTags", "AddDataMetricFunction", "DropDataMetricFunction", "ModifyDataMetricFunction", "SetDataMetricSchedule", "UnsetDataMetricSchedule",
				"AddRowAccessPolicy", "DropRowAccessPolicy", "DropAndAddRowAccessPolicy",
				"DropAllRowAccessPolicies", "SetAggregationPolicy", "UnsetAggregationPolicy", "SetMaskingPolicyOnColumn",
				"UnsetMaskingPolicyOnColumn", "SetProjectionPolicyOnColumn", "UnsetProjectionPolicyOnColumn", "SetTagsOnColumn",
				"UnsetTagsOnColumn").
			WithValidation(g.ConflictingFields, "IfExists", "SetSecure").
			WithValidation(g.ConflictingFields, "IfExists", "UnsetSecure"),
		columnDef,
		dataMetricFunctionDef,
		modifyDataMetricFunctionDef,
	).
	DropOperation(
		"https://docs.snowflake.com/en/sql-reference/sql/drop-view",
		g.NewQueryStruct("DropView").
			Drop().
			SQL("VIEW").
			IfExists().
			Name().
			WithValidation(g.ValidIdentifier, "name"),
	).
	ShowOperationWithPairedStructs(
		"https://docs.snowflake.com/en/sql-reference/sql/show-views",
		viewPairs,
		g.NewQueryStruct("ShowViews").
			Show().
			Terse().
			SQL("VIEWS").
			OptionalLike().
			OptionalExtendedIn().
			OptionalStartsWith().
			OptionalLimit(),
		g.ShowByIDExtendedInFiltering,
		g.ShowByIDLikeFiltering,
	).
	DescribeOperationWithPairedStructs(
		g.DescriptionMappingKindSlice,
		"https://docs.snowflake.com/en/sql-reference/sql/desc-view",
		viewDetailsPairs,
		g.NewQueryStruct("DescribeView").
			Describe().
			SQL("VIEW").
			Name().
			WithValidation(g.ValidIdentifier, "name"),
	).
	WithEnums(
		ViewDataMetricScheduleStatusOperationOptionEnumDef,
	)
