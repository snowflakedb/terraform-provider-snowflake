package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// WarehouseInteractiveAttrs holds interactive warehouse fields.
// None of WarehouseAttrs match: every description says "interactive warehouse", auto_suspend
// has its own fallback, auto_resume is a boolean string with that wording, warehouse_type is computed,
// and tables is interactive-only.
//
// WarehouseSize is the shared enum. sdk.ValidWarehouseSizesString is sdk.AllWarehouseSizesString,
// so enum validation and the listed values match the existing schema.
//
// show_output stays on schemas.ShowWarehouseInteractiveSchema. The resource has no describe_output.
// Parameter output schema stays in the extension because its description and SHOW schema are
// interactive-specific. fallback_warehouse state stays there too: generated set-fields writes
// AccountObjectIdentifier.FullyQualifiedName(), and this resource stores Name().
var WarehouseInteractiveAttrs = struct {
	WarehouseSize      ssot.Attribute
	MaxClusterCount    ssot.Attribute
	MinClusterCount    ssot.Attribute
	AutoSuspend        ssot.Attribute
	AutoResume         ssot.Attribute
	InitiallySuspended ssot.Attribute
	ResourceMonitor    ssot.Attribute
	Comment            ssot.Attribute
	Tables             ssot.Attribute
	WarehouseType      ssot.Attribute
}{
	WarehouseSize: ssot.Attribute{
		Name:                "warehouse_size",
		HasSnowflakeDefault: true,
		// An interactive warehouse is XSMALL when CREATE does not send a size.
		Default:                        ssot.DefaultValue("XSMALL"),
		UpdateMapping:                  ssot.AttributeMappedValueUpdateSetOnlyAlways("sdk.ToWarehouseSize"),
		Type:                           ssot.AttrEnum,
		Description:                    "Specifies the size of the interactive warehouse.",
		AdditionalDescription:          "Note: changing the size briefly suspends and resumes the warehouse to apply the resize (an interactive warehouse cannot be resized while running); removing the size from config will result in the resource recreation.",
		Enum:                           WarehouseSize,
		IncludeAliasedInTheDescription: true,
		ShowName:                       "size",
		CreateSql:                      ssot.Clause(ssot.SingleQuotes()),
		SetSql:                         ssot.Clause(ssot.SingleQuotes()),
	},
	MaxClusterCount: ssot.Attribute{
		Name:                "max_cluster_count",
		HasSnowflakeDefault: true,
		Default:             ssot.DefaultValue(1),
		Type:                ssot.AttrInt,
		Description:         "Specifies the maximum number of server clusters for the interactive warehouse.",
		Min:                 new(1),
	},
	MinClusterCount: ssot.Attribute{
		Name:                "min_cluster_count",
		HasSnowflakeDefault: true,
		Default:             ssot.DefaultValue(1),
		Type:                ssot.AttrInt,
		Description:         "Specifies the minimum number of server clusters for the interactive warehouse (only applies to multi-cluster warehouses).",
		Min:                 new(1),
	},
	// Snowflake rejects 0 for now but is expected to support it, so Min is 0: the attribute is held with the IntDefault
	// sentinel, as the regular warehouse does.
	// A removed attribute is set to the default, because UNSET AUTO_SUSPEND yields NULL and misbehaves (SNOW-1473453).
	AutoSuspend: ssot.Attribute{
		Name:                "auto_suspend",
		HasSnowflakeDefault: true,
		// Snowflake rejects an AUTO_SUSPEND below 3600 seconds, which Min does not state.
		Default:       ssot.DefaultValue(3600),
		UpdateMapping: ssot.IntAttributeWithSpecialDefaultUnsetFallbackUpdate("interactiveWarehouseDefaultAutoSuspend"),
		Type:          ssot.AttrInt,
		Description:   "Specifies the number of seconds of inactivity after which an interactive warehouse is automatically suspended.",
		Min:           new(0),
	},
	AutoResume: ssot.Attribute{
		Name:                "auto_resume",
		HasSnowflakeDefault: true,
		Default:             ssot.DefaultValue(true),
		Type:                ssot.AttrBool,
		Description:         "Specifies whether to automatically resume an interactive warehouse when a SQL statement (e.g. query) is submitted to it.",
	},
	InitiallySuspended: ssot.Attribute{
		Name:        "initially_suspended",
		Type:        ssot.AttrBool,
		CreateOnly:  true,
		NativeBool:  true,
		Description: "Specifies whether the interactive warehouse is created initially in the ‘Suspended’ state.",
	},
	ResourceMonitor: ssot.Attribute{
		Name:            "resource_monitor",
		Type:            ssot.AttrIdentifier,
		IdentifierType:  "AccountObjectIdentifier",
		Description:     "Specifies the name of a resource monitor that is explicitly assigned to the interactive warehouse.",
		RelatedResource: &ResourceMonitor,
		CreateSql:       ssot.IdentifierKeyword("AccountObjectIdentifier", ssot.Equals()),
		SetSql:          ssot.IdentifierKeyword("AccountObjectIdentifier", ssot.Equals()),
	},
	Comment: ssot.Attribute{
		Name:        "comment",
		Type:        ssot.AttrString,
		Description: "Specifies a comment for the interactive warehouse.",
	},
	Tables: ssot.Attribute{
		Name: "tables",
		Type: ssot.AttrSet,
		// SHOW reports the tables as one comma-separated string, so it is optional in the database row.
		OptionalInDb: true,
		CustomParser: "ParseCommaSeparatedSchemaObjectIdentifierArray",
		Description:  "Specifies the fully qualified names of the tables associated with the interactive warehouse. Changes are applied incrementally (ADD TABLES / DROP TABLES) rather than by full re-association.",
		Elem: &ssot.Attribute{
			Type:           ssot.AttrIdentifier,
			IdentifierType: "SchemaObjectIdentifier",
		},
		CreateSql: ssot.ListParameter("SchemaObjectIdentifier", ssot.Parentheses(), ssot.NoEquals()),
	},
	// FixedValue is INTERACTIVE. CREATE does not send WAREHOUSE_TYPE: the object words are INTERACTIVE WAREHOUSE.
	// The schema field is computed. SHOW drift suppression is skipped, so a different type recreates the resource.
	WarehouseType: ssot.Attribute{
		Name:        "warehouse_type",
		Type:        ssot.AttrString,
		FixedValue:  "INTERACTIVE",
		ShowName:    "type",
		Description: "Specifies the type for the interactive warehouse. This field is used for checking external changes and recreating the resource if needed.",
	},
}

var WarehouseInteractive = ssot.Object{
	Name:             "WarehouseInteractive",
	NamePlural:       "Warehouses",
	IdType:           "AccountObjectIdentifier",
	SupportsRenameTo: true,
	Variant: &ssot.ObjectVariant{
		Of:                       &Warehouse,
		CreateName:               "INTERACTIVE WAREHOUSE",
		RequestObjectName:        "InteractiveWarehouse",
		ObjectAssertShowFromBase: "ShowByIDInteractive",
	},
	// A started interactive warehouse is suspended while its size changes, through SuspendIfStarted of the base warehouse.
	SuspendForAlter: &ssot.SuspendForAlter{When: []*ssot.Attribute{&WarehouseInteractiveAttrs.WarehouseSize}},
	Generators: []ssot.GeneratorOption{
		ssot.WithIntegrationTests(
			// CREATE INTERACTIVE WAREHOUSE switches the session to the new warehouse, which has a 5 second statement timeout.
			ssot.IntegrationTestsUseMethod(ssot.IntegrationTestOperationCreate, "CreateInteractivePreservingSession"),
			ssot.IntegrationTestsSkipField(&WarehouseInteractiveAttrs.WarehouseSize, "UNSET is not supported for the size of an interactive warehouse; ext sets it"),
		),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithAllGenerators(
			// show_output.tables was released as a list. A set would break indexing, so SHOW stays TypeList.
			ssot.WithSchema(ssot.SchemaShow(ssot.SchemaShowListFields(&WarehouseInteractiveAttrs.Tables)), ssot.SchemaDescribe()),
			ssot.WithObjectAssert(ssot.ObjectAssertShow(
				ssot.ObjectAssertShowSkipFields(&WarehouseInteractiveAttrs.Tables),
			), ssot.ObjectAssertDescribe()),
		),
	},
	ResourceDescription: "Resource used to manage interactive warehouse objects. Interactive warehouses are optimized for low-latency, high-concurrency queries against a defined set of tables. For more information, check [interactive warehouse documentation](https://docs.snowflake.com/en/user-guide/warehouses-interactive).",
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithAfterSetConfigFields(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Omitted()),
		ssot.WithDescribeOutputSchema(ssot.Omitted()),
		ssot.WithShowOutputSet(ssot.Omitted()),
		ssot.WithShowOutputSchema(ssot.ExtCall()),
		ssot.WithHierarchyRename(ssot.ExtCall()),
		ssot.WithSuspendForAlter(ssot.Generated()),
		ssot.WithBeforeAlter(ssot.ExtCall()),
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithCustomizeDiff(ssot.Generated()),
		// TODO [next PRs]: Generate HandleExternalChanges: it panics on the tables set, which SetConfigFields reads directly,
		// so the generator should skip a SHOW list or set without a Snowflake default.
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithApplyParametersCreate(ssot.Generated()),
		ssot.WithShowParametersInSdk(ssot.Generated()),
		ssot.WithParametersDetailsFromRaw(ssot.Generated()),
		ssot.WithSetParametersFields(ssot.ExtCall()),
		ssot.WithParametersOutputSet(ssot.Generated()),
		ssot.WithApplyParametersChanges(ssot.Generated()),
		ssot.WithParametersAttributesSchema(ssot.Generated()),
		ssot.WithParametersOutputSchema(ssot.ExtCall()),
		ssot.WithParametersFieldNames(ssot.Generated()),
		ssot.WithParametersCustomDiff(ssot.Generated()),
	},
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"warehouseInteractiveTablesMarkShowOutputComputed",
		"warehouseInteractiveWarehouseSizeRemovedForcesNew",
	},
	Attributes: []ssot.Attribute{
		WarehouseInteractiveAttrs.WarehouseSize,
		WarehouseInteractiveAttrs.MaxClusterCount,
		WarehouseInteractiveAttrs.MinClusterCount,
		WarehouseInteractiveAttrs.AutoSuspend,
		WarehouseInteractiveAttrs.AutoResume,
		WarehouseInteractiveAttrs.InitiallySuspended,
		WarehouseInteractiveAttrs.ResourceMonitor,
		WarehouseInteractiveAttrs.Comment,
		WarehouseInteractiveAttrs.Tables,
		WarehouseInteractiveAttrs.WarehouseType,
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&WarehouseAttrs.Name,
			&WarehouseAttrs.State,
			&WarehouseAttrs.WarehouseType,
			&WarehouseAttrs.WarehouseSize,
			&WarehouseAttrs.MinClusterCount,
			&WarehouseAttrs.MaxClusterCount,
			&WarehouseAttrs.StartedClusters,
			&WarehouseAttrs.Running,
			&WarehouseAttrs.Queued,
			&WarehouseAttrs.IsDefault,
			&WarehouseAttrs.IsCurrent,
			&WarehouseAttrs.AutoSuspend,
			&WarehouseAttrs.AutoResume,
			&WarehouseAttrs.Available,
			&WarehouseAttrs.Provisioning,
			&WarehouseAttrs.Quiescing,
			&WarehouseAttrs.Other,
			&WarehouseAttrs.CreatedOn,
			&WarehouseAttrs.ResumedOn,
			&WarehouseAttrs.UpdatedOn,
			&WarehouseAttrs.Owner,
			&WarehouseAttrs.Comment,
			&WarehouseAttrs.ResourceMonitor,
			&WarehouseAttrs.OwnerRoleType,
			&WarehouseInteractiveAttrs.Tables,
		},
	},
	Create: ssot.CreateSpec{
		Doc:                   "https://docs.snowflake.com/en/user-guide/warehouses-interactive",
		AdditionalValidations: true,
		Clauses: []*ssot.Attribute{
			&WarehouseInteractiveAttrs.Tables,
			&WarehouseInteractiveAttrs.WarehouseSize,
			&WarehouseInteractiveAttrs.MaxClusterCount,
			&WarehouseInteractiveAttrs.MinClusterCount,
			&WarehouseInteractiveAttrs.AutoSuspend,
			&WarehouseInteractiveAttrs.AutoResume,
			&WarehouseInteractiveAttrs.InitiallySuspended,
			&WarehouseInteractiveAttrs.ResourceMonitor,
			&WarehouseInteractiveAttrs.Comment,
			ssot.Parameters,
			ssot.Tags,
		},
	},
	Alter: ssot.AlterSpec{
		Doc:                      "https://docs.snowflake.com/en/sql-reference/sql/alter-warehouse",
		SetAdditionalValidations: true,
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				&WarehouseInteractiveAttrs.WarehouseSize,
				&WarehouseInteractiveAttrs.MaxClusterCount,
				&WarehouseInteractiveAttrs.MinClusterCount,
				&WarehouseInteractiveAttrs.AutoSuspend,
				&WarehouseInteractiveAttrs.AutoResume,
				&WarehouseInteractiveAttrs.ResourceMonitor,
				&WarehouseInteractiveAttrs.Comment,
				ssot.Parameters,
			),
			ssot.AlterUnset(
				&WarehouseInteractiveAttrs.WarehouseSize,
				&WarehouseInteractiveAttrs.MaxClusterCount,
				&WarehouseInteractiveAttrs.MinClusterCount,
				&WarehouseInteractiveAttrs.AutoSuspend,
				&WarehouseInteractiveAttrs.AutoResume,
				&WarehouseInteractiveAttrs.ResourceMonitor,
				&WarehouseInteractiveAttrs.Comment,
				ssot.Parameters,
			),
			ssot.AlterList("ADD TABLES", "SchemaObjectIdentifier"),
			ssot.AlterList("DROP TABLES", "SchemaObjectIdentifier"),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
		},
	},
}
