package defs

import (
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	ssotdefs "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/parameterdefs"
)

var icebergTableParameters = ParameterDefsForLevel(parameterdefs.ParameterLevelIcebergTable)

// Structs that Table emits and iceberg tables reference. Table defines them in SSOT with SharedToOpts, so Table generates
// their standalone toOpts. The fields below reference them with the Shared helpers, and the iceberg statements call that toOpts.
var (
	tableColumnMaskingPolicy         = g.QueryStructFromAttribute("Table", ssotdefs.TableColumnMaskingPolicy)
	tableColumnProjectionPolicy      = g.QueryStructFromAttribute("Table", ssotdefs.TableColumnProjectionPolicy)
	tableDropColumnAction            = g.QueryStructFromAttribute("Table", ssotdefs.TableDropColumnAction)
	tableRenameColumnAction          = g.QueryStructFromAttribute("Table", ssotdefs.TableRenameColumnAction)
	tableSetColumnMaskingPolicy      = g.QueryStructFromAttributeUse("Table", ssotdefs.TableAlterColumnMaskingPolicy, ssot.ClauseSet)
	tableUnsetColumnMaskingPolicy    = g.QueryStructFromAttributeUse("Table", ssotdefs.TableAlterColumnMaskingPolicy, ssot.ClauseUnset)
	tableSetColumnProjectionPolicy   = g.QueryStructFromAttributeUse("Table", ssotdefs.TableAlterColumnProjectionPolicy, ssot.ClauseSet)
	tableUnsetColumnProjectionPolicy = g.QueryStructFromAttributeUse("Table", ssotdefs.TableAlterColumnProjectionPolicy, ssot.ClauseUnset)
	tableSetColumnTags               = g.QueryStructFromAttributeUse("Table", ssotdefs.TableAlterColumnTags, ssot.ClauseSet)
	tableUnsetColumnTags             = g.QueryStructFromAttributeUse("Table", ssotdefs.TableAlterColumnTags, ssot.ClauseUnset)
)

// tableOutOfLineConstraint is the out-of-line constraint struct that Table emits. CREATE and ALTER ADD reference it.
func tableOutOfLineConstraint() *g.QueryStruct {
	return g.QueryStructFromAttribute("Table", ssotdefs.TableOutOfLineConstraint)
}

// tableColumnInlineConstraint is the inline constraint struct that Table emits. Iceberg CREATE and ADD COLUMN reference it.
func tableColumnInlineConstraint() *g.QueryStruct {
	return g.QueryStructFromAttribute("Table", ssotdefs.TableColumnInlineConstraint)
}

// The Table ALTER blocks below are emitted by Table, so iceberg tables reference them with OptionalSharedQueryStructField.
func tableSearchOptimizationAction() *g.QueryStruct {
	return g.QueryStructFromAttribute("Table", ssotdefs.TableSearchOptimizationAction)
}

func tableAddRowAccessPolicy() *g.QueryStruct {
	return g.QueryStructFromAttribute("Table", ssotdefs.TableAddRowAccessPolicy)
}

func tableDropRowAccessPolicy() *g.QueryStruct {
	return g.QueryStructFromAttribute("Table", ssotdefs.TableDropRowAccessPolicy)
}

func tableDropAndAddRowAccessPolicy() *g.QueryStruct {
	return g.QueryStructFromAttribute("Table", ssotdefs.TableDropAndAddRowAccessPolicy)
}

func tableSetAggregationPolicy() *g.QueryStruct {
	return g.QueryStructFromAttributeUse("Table", ssotdefs.TableAggregationPolicy, ssot.ClauseSet)
}

func tableUnsetAggregationPolicy() *g.QueryStruct {
	return g.QueryStructFromAttributeUse("Table", ssotdefs.TableAggregationPolicy, ssot.ClauseUnset)
}

func tableSetJoinPolicy() *g.QueryStruct {
	return g.QueryStructFromAttributeUse("Table", ssotdefs.TableJoinPolicy, ssot.ClauseSet)
}

func tableUnsetJoinPolicy() *g.QueryStruct {
	return g.QueryStructFromAttributeUse("Table", ssotdefs.TableJoinPolicy, ssot.ClauseUnset)
}

var icebergTableParameterFieldNames = collections.Map(icebergTableParameters, g.ParameterSqlToFieldName)

var (
	IcebergTableTargetFileSizeEnumDef = g.NewEnum(
		"IcebergTableTargetFileSize", "IcebergTableTargetFileSizes",
		"AUTO", "16MB", "32MB", "64MB", "128MB",
	)
	IcebergTablePathLayoutEnumDef = g.NewEnum(
		"IcebergTablePathLayout", "IcebergTablePathLayouts",
		"FLAT", "HIERARCHICAL",
	)
	IcebergTableDescribeTypeEnumDef = g.NewEnum(
		"IcebergTableDescribeType", "IcebergTableDescribeTypes",
		"COLUMNS", "STAGE",
	)
	IcebergTableTypeEnumDef = g.NewEnum(
		"IcebergTableType", "IcebergTableTypes",
		"MANAGED", "UNMANAGED", "NOT ICEBERG",
	)
	IcebergTableCatalogEnumDef = g.NewEnum(
		"IcebergTableCatalog", "IcebergTableCatalogs",
		"SNOWFLAKE",
	)
	StorageSerializationPolicyEnumDef = g.NewEnum(
		"StorageSerializationPolicy", "StorageSerializationPolicies",
		"COMPATIBLE", "OPTIMIZED",
	)
	IcebergTableIcebergMergeOnReadBehaviorEnumDef = g.NewEnum(
		"IcebergTableIcebergMergeOnReadBehavior", "IcebergTableIcebergMergeOnReadBehaviors",
		"AUTO", "ENABLED", "DISABLED",
	)
)

var icebergTableColumn = g.NewQueryStruct("IcebergTableColumn").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	PredefinedQueryStructField("ColumnType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required()).
	PredefinedQueryStructField("DefaultValue", g.KindOfTPointer[sdkcommons.ColumnDefaultValue](), g.KeywordOptions()).
	OptionalSQL("NOT NULL").
	OptionalSharedQueryStructField("InlineConstraint", tableColumnInlineConstraint(), g.KeywordOptions()).
	OptionalSharedQueryStructField("MaskingPolicy", tableColumnMaskingPolicy, g.KeywordOptions()).
	OptionalSharedQueryStructField("ProjectionPolicy", tableColumnProjectionPolicy, g.KeywordOptions()).
	OptionalTags().
	OptionalTextAssignment("COMMENT", g.ParameterOptions().NoEquals().SingleQuotes())

var icebergTableColumnsAndConstraints = g.NewQueryStruct("IcebergTableColumnsAndConstraints").
	ListQueryStructField("Columns", icebergTableColumn, g.KeywordOptions().Required()).
	ListSharedQueryStructField("OutOfLineConstraint", tableOutOfLineConstraint(), g.KeywordOptions())

var icebergTablePartitionBucketArgs = g.NewQueryStruct("IcebergTablePartitionBucketArgs").
	Number("NumBuckets", g.KeywordOptions().Required()).
	Text("Column", g.KeywordOptions().Required().DoubleQuotes())

var icebergTablePartitionBucket = g.NewQueryStruct("IcebergTablePartitionBucket").
	SQL("BUCKET").
	QueryStructField("Args", icebergTablePartitionBucketArgs, g.ListOptions().Parentheses())

var icebergTablePartitionTruncateArgs = g.NewQueryStruct("IcebergTablePartitionTruncateArgs").
	Number("Width", g.KeywordOptions().Required()).
	Text("Column", g.KeywordOptions().Required().DoubleQuotes())

var icebergTablePartitionTruncate = g.NewQueryStruct("IcebergTablePartitionTruncate").
	SQL("TRUNCATE").
	QueryStructField("Args", icebergTablePartitionTruncateArgs, g.ListOptions().Parentheses())

var icebergTablePartitionTimeArgs = g.NewQueryStruct("IcebergTablePartitionTimeArgs").
	Text("Column", g.KeywordOptions().Required().DoubleQuotes())

var icebergTablePartitionYear = g.NewQueryStruct("IcebergTablePartitionYear").
	SQL("YEAR").
	QueryStructField("Args", icebergTablePartitionTimeArgs, g.ListOptions().Parentheses())

var icebergTablePartitionMonth = g.NewQueryStruct("IcebergTablePartitionMonth").
	SQL("MONTH").
	QueryStructField("Args", icebergTablePartitionTimeArgs, g.ListOptions().Parentheses())

var icebergTablePartitionDay = g.NewQueryStruct("IcebergTablePartitionDay").
	SQL("DAY").
	QueryStructField("Args", icebergTablePartitionTimeArgs, g.ListOptions().Parentheses())

var icebergTablePartitionHour = g.NewQueryStruct("IcebergTablePartitionHour").
	SQL("HOUR").
	QueryStructField("Args", icebergTablePartitionTimeArgs, g.ListOptions().Parentheses())

var icebergTablePartitionExpression = g.NewQueryStruct("IcebergTablePartitionExpression").
	OptionalText("Identity", g.KeywordOptions().DoubleQuotes()).
	OptionalQueryStructField("Bucket", icebergTablePartitionBucket, g.KeywordOptions()).
	OptionalQueryStructField("Truncate", icebergTablePartitionTruncate, g.KeywordOptions()).
	OptionalQueryStructField("Year", icebergTablePartitionYear, g.KeywordOptions()).
	OptionalQueryStructField("Month", icebergTablePartitionMonth, g.KeywordOptions()).
	OptionalQueryStructField("Day", icebergTablePartitionDay, g.KeywordOptions()).
	OptionalQueryStructField("Hour", icebergTablePartitionHour, g.KeywordOptions()).
	WithValidation(g.ExactlyOneValueSet, "Identity", "Bucket", "Truncate", "Year", "Month", "Day", "Hour")

var icebergTableSetProperties = g.NewQueryStruct("IcebergTableSetProperties").
	WithParameters(icebergTableParameters...).
	OptionalBooleanAssignment("AUTO_REFRESH", g.ParameterOptions()).
	PredefinedQueryStructField("Contact", "[]TableContact", g.KeywordOptions().Parentheses().SQL("CONTACT")).
	OptionalBooleanAssignment("ERROR_LOGGING", g.ParameterOptions()).
	OptionalTextAssignment("COMMENT", g.ParameterOptions().SingleQuotes()).
	WithValidation(g.ValidIdentifierIfSet, "ExternalVolume").
	WithValidation(g.ValidIdentifierIfSet, "Catalog").
	WithValidation(g.AtLeastOneValueSet, append(slices.Clone(icebergTableParameterFieldNames), "AutoRefresh", "Contact", "ErrorLogging", "Comment")...)

var icebergTableUnsetProperties = g.NewQueryStruct("IcebergTableUnsetProperties").
	WithParametersUnset(icebergTableParameters...).
	OptionalSQL("ERROR_LOGGING").
	OptionalSQL("COMMENT").
	WithValidation(g.AtLeastOneValueSet, append(slices.Clone(icebergTableParameterFieldNames), "ErrorLogging", "Comment")...)

var icebergTableAddColumnAction = g.NewQueryStruct("IcebergTableAddColumnAction").
	SQL("ADD COLUMN").
	OptionalSQL("IF NOT EXISTS").
	Text("Name", g.KeywordOptions().Required().DoubleQuotes()).
	PredefinedQueryStructField("ColumnType", "datatypes.DataType", g.ParameterOptions().NoQuotes().NoEquals().Required()).
	OptionalSharedQueryStructField("InlineConstraint", tableColumnInlineConstraint(), g.KeywordOptions()).
	PredefinedQueryStructField("DefaultValue", g.KindOfTPointer[sdkcommons.ColumnDefaultValue](), g.KeywordOptions()).
	OptionalSharedQueryStructField("MaskingPolicy", tableColumnMaskingPolicy, g.KeywordOptions()).
	OptionalSharedQueryStructField("ProjectionPolicy", tableColumnProjectionPolicy, g.KeywordOptions()).
	OptionalTags()

var icebergTableAlterColumnAction = g.NewQueryStruct("IcebergTableAlterColumnAction").
	SQL("COLUMN").
	Text("ColumnName", g.KeywordOptions().Required().DoubleQuotes()).
	OptionalSQL("SET NOT NULL").
	OptionalSQL("DROP NOT NULL").
	PredefinedQueryStructField("DataType", "*datatypes.DataType", g.ParameterOptions().NoEquals().SQL("SET DATA TYPE")).
	OptionalTextAssignment("COMMENT", g.ParameterOptions().NoEquals().SingleQuotes()).
	OptionalSQL("UNSET COMMENT").
	OptionalTextAssignment("SET WRITE DEFAULT", g.ParameterOptions().NoEquals()).
	OptionalSQL("DROP WRITE DEFAULT").
	WithValidation(g.ExactlyOneValueSet, "SetNotNull", "DropNotNull", "DataType", "Comment", "UnsetComment", "SetWriteDefault", "DropWriteDefault")

var icebergTableClusteringAction = g.NewQueryStruct("IcebergTableClusteringAction").
	ListAssignment("CLUSTER BY", "string", g.ParameterOptions().NoEquals().Parentheses()).
	OptionalQueryStructField(
		"ChangeReclusterState",
		g.NewQueryStruct("IcebergTableReclusterChangeState").
			OptionalEnum("State", ssotdefs.ReclusterState, g.KeywordOptions()).
			SQL("RECLUSTER"),
		g.KeywordOptions(),
	).
	OptionalSQL("DROP CLUSTERING KEY").
	WithValidation(g.ExactlyOneValueSet, "ClusterBy", "ChangeReclusterState", "DropClusteringKey")

var tableRowAccessPolicy = g.NewQueryStruct("IcebergTableRowAccessPolicy").
	Identifier("Name", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().SQL("ROW ACCESS POLICY").Required()).
	ListAssignment("ON", "Column", g.ParameterOptions().Required().NoEquals().Parentheses()).
	WithValidation(g.ValidIdentifier, "Name")

var icebergTablesDef = g.NewInterface(
	"IcebergTables",
	"IcebergTable",
	g.KindOfT[sdkcommons.SchemaObjectIdentifier](),
).CreateOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-snowflake",
	g.NewQueryStruct("CreateIcebergTable").
		Create().
		OrReplace().
		OptionalSQL("TRANSIENT").
		SQL("ICEBERG TABLE").
		IfNotExists().
		Name().
		QueryStructField("ColumnsAndConstraints", icebergTableColumnsAndConstraints, g.ListOptions().Parentheses().Required()).
		ListQueryStructField("PartitionBy", icebergTablePartitionExpression, g.KeywordOptions().Parentheses().SQL("PARTITION BY")).
		OptionalAssignment("PATH_LAYOUT", IcebergTablePathLayoutEnumDef.KindPtr(), g.ParameterOptions().NoQuotes()).
		// TODO [next PRs]: report docs discrepancy to Snowflake - the CREATE ICEBERG TABLE docs list both PARTITION BY and
		// CLUSTER BY as available options without noting they are mutually exclusive, but Snowflake rejects setting both with
		// error 099207 (0A000): "Partition by and Cluster by cannot be specified together for Iceberg tables." This is enforced
		// by the ConflictingFields validation below.
		PredefinedQueryStructField("ClusterBy", "[]string", g.KeywordOptions().Parentheses().SQL("CLUSTER BY")).
		OptionalIdentifier("ExternalVolume", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("EXTERNAL_VOLUME").Equals().SingleQuotes()).
		OptionalAssignment("CATALOG", IcebergTableCatalogEnumDef.KindPtr(), g.ParameterOptions().SingleQuotes()).
		OptionalTextAssignment("BASE_LOCATION", g.ParameterOptions().SingleQuotes()).
		OptionalAssignment("TARGET_FILE_SIZE", IcebergTableTargetFileSizeEnumDef.KindPtr(), g.ParameterOptions().SingleQuotes()).
		OptionalTextAssignment("CATALOG_SYNC", g.ParameterOptions().SingleQuotes()).
		OptionalAssignment("STORAGE_SERIALIZATION_POLICY", StorageSerializationPolicyEnumDef.KindPtr(), g.ParameterOptions().NoQuotes()).
		OptionalNumberAssignment("DATA_RETENTION_TIME_IN_DAYS", g.ParameterOptions()).
		OptionalNumberAssignment("MAX_DATA_EXTENSION_TIME_IN_DAYS", g.ParameterOptions()).
		OptionalBooleanAssignment("CHANGE_TRACKING", g.ParameterOptions()).
		OptionalSQL("COPY GRANTS").
		OptionalBooleanAssignment("ERROR_LOGGING", g.ParameterOptions()).
		OptionalComment().
		OptionalNumberAssignment("ICEBERG_VERSION", g.ParameterOptions()).
		OptionalBooleanAssignment("ENABLE_ICEBERG_MERGE_ON_READ", g.ParameterOptions()).
		OptionalQueryStructField("RowAccessPolicy", tableRowAccessPolicy, g.KeywordOptions()).
		// TODO (next PRs): report to docs team - ENTITY KEY is accepted by the parser for CREATE ICEBERG TABLE ... AGGREGATION POLICY
		// (verified manually against a live account), but https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-snowflake
		// does not document it.
		PredefinedQueryStructField("AggregationPolicy", "*TableAggregationPolicy", g.KeywordOptions()).
		OptionalTags().
		OptionalBooleanAssignment("ENABLE_DATA_COMPACTION", g.ParameterOptions()).
		PredefinedQueryStructField("Contact", "[]TableContact", g.KeywordOptions().Parentheses().SQL("WITH CONTACT")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists").
		WithValidation(g.ConflictingFields, "PartitionBy", "ClusterBy"),
).CustomOperation(
	"CreateFromIcebergFiles",
	"https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-iceberg-files",
	g.NewQueryStruct("CreateFromIcebergFiles").
		Create().
		OrReplace().
		SQL("ICEBERG TABLE").
		IfNotExists().
		Name().
		OptionalIdentifier("ExternalVolume", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("EXTERNAL_VOLUME").Equals().SingleQuotes()).
		OptionalIdentifier("Catalog", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("CATALOG").Equals().SingleQuotes()).
		TextAssignment("METADATA_FILE_PATH", g.ParameterOptions().SingleQuotes().Required()).
		OptionalBooleanAssignment("REPLACE_INVALID_CHARACTERS", g.ParameterOptions()).
		OptionalComment().
		OptionalTags().
		PredefinedQueryStructField("Contact", "[]TableContact", g.KeywordOptions().Parentheses().SQL("WITH CONTACT")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists"),
).CustomOperation(
	"CreateFromDeltaLake",
	"https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-delta",
	g.NewQueryStruct("CreateFromDeltaLake").
		Create().
		OrReplace().
		SQL("ICEBERG TABLE").
		IfNotExists().
		Name().
		OptionalIdentifier("ExternalVolume", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("EXTERNAL_VOLUME").Equals().SingleQuotes()).
		OptionalIdentifier("Catalog", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("CATALOG").Equals().SingleQuotes()).
		TextAssignment("BASE_LOCATION", g.ParameterOptions().SingleQuotes().Required()).
		OptionalBooleanAssignment("REPLACE_INVALID_CHARACTERS", g.ParameterOptions()).
		OptionalBooleanAssignment("AUTO_REFRESH", g.ParameterOptions()).
		OptionalComment().
		OptionalTags().
		PredefinedQueryStructField("Contact", "[]TableContact", g.KeywordOptions().Parentheses().SQL("WITH CONTACT")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists"),
).CustomOperation(
	"CreateFromIcebergRest",
	"https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-rest",
	g.NewQueryStruct("CreateFromIcebergRest").
		Create().
		OrReplace().
		SQL("ICEBERG TABLE").
		IfNotExists().
		Name().
		OptionalIdentifier("ExternalVolume", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("EXTERNAL_VOLUME").Equals().SingleQuotes()).
		OptionalIdentifier("Catalog", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("CATALOG").Equals().SingleQuotes()).
		TextAssignment("CATALOG_TABLE_NAME", g.ParameterOptions().SingleQuotes().Required()).
		OptionalTextAssignment("CATALOG_NAMESPACE", g.ParameterOptions().SingleQuotes()).
		OptionalAssignment("PATH_LAYOUT", IcebergTablePathLayoutEnumDef.KindPtr(), g.ParameterOptions().NoQuotes()).
		OptionalAssignment("TARGET_FILE_SIZE", IcebergTableTargetFileSizeEnumDef.KindPtr(), g.ParameterOptions().SingleQuotes()).
		OptionalBooleanAssignment("REPLACE_INVALID_CHARACTERS", g.ParameterOptions()).
		OptionalBooleanAssignment("AUTO_REFRESH", g.ParameterOptions()).
		OptionalComment().
		OptionalAssignment("STORAGE_SERIALIZATION_POLICY", StorageSerializationPolicyEnumDef.KindPtr(), g.ParameterOptions().NoQuotes()).
		OptionalAssignment("ICEBERG_MERGE_ON_READ_BEHAVIOR", IcebergTableIcebergMergeOnReadBehaviorEnumDef.KindPtr(), g.ParameterOptions().SingleQuotes()).
		OptionalBooleanAssignment("ENABLE_ICEBERG_MERGE_ON_READ", g.ParameterOptions()).
		OptionalTags().
		PredefinedQueryStructField("Contact", "[]TableContact", g.KeywordOptions().Parentheses().SQL("WITH CONTACT")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists"),
).CustomOperation(
	"CreateFromAwsGlue",
	"https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-aws-glue",
	g.NewQueryStruct("CreateFromAwsGlue").
		Create().
		OrReplace().
		SQL("ICEBERG TABLE").
		IfNotExists().
		Name().
		OptionalIdentifier("ExternalVolume", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("EXTERNAL_VOLUME").Equals().SingleQuotes()).
		OptionalIdentifier("Catalog", g.KindOfT[sdkcommons.AccountObjectIdentifier](), g.IdentifierOptions().SQL("CATALOG").Equals().SingleQuotes()).
		TextAssignment("CATALOG_TABLE_NAME", g.ParameterOptions().SingleQuotes().Required()).
		OptionalTextAssignment("CATALOG_NAMESPACE", g.ParameterOptions().SingleQuotes()).
		OptionalBooleanAssignment("REPLACE_INVALID_CHARACTERS", g.ParameterOptions()).
		OptionalBooleanAssignment("AUTO_REFRESH", g.ParameterOptions()).
		OptionalComment().
		OptionalTags().
		PredefinedQueryStructField("Contact", "[]TableContact", g.KeywordOptions().Parentheses().SQL("WITH CONTACT")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "OrReplace", "IfNotExists"),
).AlterOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/alter-iceberg-table",
	g.NewQueryStruct("AlterIcebergTable").
		Alter().
		SQL("ICEBERG TABLE").
		IfExists().
		Name().
		OptionalQueryStructField(
			"AddColumnAction",
			icebergTableAddColumnAction,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"DropColumnAction",
			tableDropColumnAction,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"RenameColumnAction",
			tableRenameColumnAction,
			g.KeywordOptions(),
		).
		ListQueryStructField(
			"AlterColumnAction",
			icebergTableAlterColumnAction,
			g.KeywordOptions().SQL("ALTER"),
		).
		OptionalSharedQueryStructField(
			"SetMaskingPolicyOnColumn",
			tableSetColumnMaskingPolicy,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"UnsetMaskingPolicyOnColumn",
			tableUnsetColumnMaskingPolicy,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"SetProjectionPolicyOnColumn",
			tableSetColumnProjectionPolicy,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"UnsetProjectionPolicyOnColumn",
			tableUnsetColumnProjectionPolicy,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"SetTagsOnColumn",
			tableSetColumnTags,
			g.KeywordOptions(),
		).
		OptionalSharedQueryStructField(
			"UnsetTagsOnColumn",
			tableUnsetColumnTags,
			g.KeywordOptions(),
		).
		OptionalQueryStructField(
			"ClusteringAction",
			icebergTableClusteringAction,
			g.KeywordOptions(),
		).
		OptionalQueryStructField(
			"Set",
			icebergTableSetProperties,
			g.KeywordOptions().SQL("SET"),
		).
		OptionalQueryStructField(
			"Unset",
			icebergTableUnsetProperties,
			g.ListOptions().NoParentheses().SQL("UNSET"),
		).
		OptionalSetTags().
		OptionalUnsetTags().
		OptionalSharedQueryStructField("AddRowAccessPolicy", tableAddRowAccessPolicy(), g.KeywordOptions()).
		OptionalSharedQueryStructField("DropRowAccessPolicy", tableDropRowAccessPolicy(), g.KeywordOptions()).
		OptionalSharedQueryStructField("DropAndAddRowAccessPolicy", tableDropAndAddRowAccessPolicy(), g.ListOptions().NoParentheses()).
		OptionalSQL("DROP ALL ROW ACCESS POLICIES").
		OptionalSharedQueryStructField("SetAggregationPolicy", tableSetAggregationPolicy(), g.KeywordOptions()).
		OptionalSharedQueryStructField("UnsetAggregationPolicy", tableUnsetAggregationPolicy(), g.KeywordOptions()).
		// TODO(next PR): add ALTER ICEBERG TABLE ... REFRESH (separate operation; see https://docs.snowflake.com/en/sql-reference/sql/alter-iceberg-table-refresh)
		OptionalSharedQueryStructField("SetJoinPolicy", tableSetJoinPolicy(), g.KeywordOptions()).
		OptionalSharedQueryStructField("UnsetJoinPolicy", tableUnsetJoinPolicy(), g.KeywordOptions()).
		OptionalSharedQueryStructField(
			"SearchOptimizationAction",
			tableSearchOptimizationAction(),
			g.KeywordOptions(),
		).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ExactlyOneValueSet, "AddColumnAction", "DropColumnAction", "RenameColumnAction", "AlterColumnAction", "SetMaskingPolicyOnColumn", "UnsetMaskingPolicyOnColumn", "SetProjectionPolicyOnColumn", "UnsetProjectionPolicyOnColumn", "SetTagsOnColumn", "UnsetTagsOnColumn", "ClusteringAction", "Set", "Unset", "SetTags", "UnsetTags", "AddRowAccessPolicy", "DropRowAccessPolicy", "DropAndAddRowAccessPolicy", "DropAllRowAccessPolicies", "SetAggregationPolicy", "UnsetAggregationPolicy", "SetJoinPolicy", "UnsetJoinPolicy", "SearchOptimizationAction"),
).DropOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/drop-iceberg-table",
	g.NewQueryStruct("DropIcebergTable").
		Drop().
		SQL("ICEBERG TABLE").
		IfExists().
		Name().
		OptionalSQL("CASCADE").
		OptionalSQL("RESTRICT").
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ConflictingFields, "Cascade", "Restrict"),
).ShowOperationWithPairedStructs(
	"https://docs.snowflake.com/en/sql-reference/sql/show-iceberg-tables",
	g.StructPair("icebergTableRow", "IcebergTable").
		Time("created_on").
		Text("name").
		Text("database_name").
		Text("schema_name").
		OptionalText("owner").
		OptionalAccountObjectIdentifier("external_volume_name", g.WithPlainFieldName("ExternalVolumeName")).
		OptionalAccountObjectIdentifier("catalog_name", g.WithPlainFieldName("CatalogName")).
		Enum("iceberg_table_type", IcebergTableTypeEnumDef).
		OptionalText("catalog_table_name").
		OptionalText("catalog_namespace").
		OptionalText("base_location").
		Field("can_write_metadata", "string", "bool").
		OptionalText("comment").
		OptionalText("name_mapping").
		Text("owner_role_type").
		Text("catalog_sync_name").
		JsonField("auto_refresh_status", "*IcebergTableAutoRefreshStatus").
		// partition_specs is parsed in additionalConvert, because SHOW returns a non-JSON placeholder instead
		// of the specs when Snowflake cannot build them (e.g. a non-identity partition field named like a column).
		JsonField("partition_specs", "[]IcebergTablePartitionSpec", g.WithManualConvert()).
		PlainOnlyField("PartitionSpecsRaw", "string").
		Number("current_partition_spec_id").
		Number("iceberg_table_format_version"),
	g.NewQueryStruct("ShowIcebergTables").
		Show().
		Terse().
		SQL("ICEBERG TABLES").
		OptionalLike().
		OptionalIn().
		OptionalStartsWith().
		OptionalLimitFrom(),
	// NOTE: TYPE=COLUMNS returns the same data as omitting the TYPE parameter.
	//       TYPE=STAGE returns underlying stage details, but this is not needed for the resource.
	g.ShowByIDInFiltering,
	g.ShowByIDLikeFiltering,
).DescribeOperationWithPairedStructs(
	g.DescriptionMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/desc-iceberg-table",
	g.StructPair("icebergTableDetailsRow", "IcebergTableDetails").
		Text("name").
		DataType("type", g.WithRawFallback("DataTypeRaw")).
		OptionalText("source iceberg type").
		Text("kind").
		Field("null?", "string", "bool", g.WithPlainFieldName("IsNullable"), g.WithDbFieldName("Null")).
		OptionalText("default").
		PlainField("primary key", "bool", g.WithPlainFieldName("PrimaryKey")).
		PlainField("unique key", "bool", g.WithPlainFieldName("UniqueKey")).
		OptionalText("check").
		OptionalText("expression").
		OptionalText("comment").
		OptionalSchemaObjectIdentifier("policy name", g.WithPlainFieldName("PolicyName")).
		OptionalText("privacy domain", g.WithPlainFieldName("PrivacyDomain")).
		OptionalText("name mapping", g.WithPlainFieldName("NameMapping")).
		OptionalText("write default", g.WithPlainFieldName("WriteDefault")),
	g.NewQueryStruct("DescribeIcebergTable").
		Describe().
		SQL("ICEBERG TABLE").
		Name().
		OptionalAssignmentWithFieldName("TYPE", IcebergTableDescribeTypeEnumDef.Kind(), g.ParameterOptions().NoQuotes(), "DescribeType").
		WithValidation(g.ValidIdentifier, "name"),
).ShowParameters(g.KindOfT[sdkcommons.SchemaObjectIdentifier]()).
	ShowParametersDetails(icebergTableParameters...).
	WithEnums(
		IcebergTableTargetFileSizeEnumDef,
		IcebergTablePathLayoutEnumDef,
		IcebergTableDescribeTypeEnumDef,
		IcebergTableTypeEnumDef,
		IcebergTableCatalogEnumDef,
		StorageSerializationPolicyEnumDef,
		IcebergTableIcebergMergeOnReadBehaviorEnumDef,
	)
