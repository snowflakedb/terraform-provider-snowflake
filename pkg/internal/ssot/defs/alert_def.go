package defs

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// AlertAttrs holds reusable alert fields.
//
// alert_schedule is a block in Terraform and one SCHEDULE string in SQL, SHOW, and DESCRIBE (SdkString).
// The resource converts between the two in alert_ext.go. cron and interval conflict.
// An alert without a schedule runs when new rows arrive. A probe on 2026-11-02 showed that Snowflake converts
// neither way: UNSET SCHEDULE fails with 392026 and SET SCHEDULE on such an alert fails with 392025.
// Adding or removing the block recreates the alert.
//
// enabled uses SkipCreate. CREATE has no ENABLED clause. The ext after-create hook resumes the alert, and the generated
// SuspendForAlter guard applies enabled on update.
//
// Without warehouse the alert is serverless. SHOW returns null for it, and SET and UNSET WAREHOUSE switch
// between the two. condition and action come back from SHOW as written.
var AlertAttrs = struct {
	Comment       ssot.Attribute
	Warehouse     ssot.Attribute
	Condition     ssot.Attribute
	Action        ssot.Attribute
	AlertSchedule ssot.Attribute
	Enabled       ssot.Attribute
	CreatedOn     ssot.Attribute
	Name          ssot.Attribute
	DatabaseName  ssot.Attribute
	SchemaName    ssot.Attribute
	Owner         ssot.Attribute
	State         ssot.Attribute
	OwnerRoleType ssot.Attribute
}{
	Enabled: ssot.Attribute{
		Name:       "enabled",
		Type:       ssot.AttrBool,
		NativeBool: true,
		SkipCreate: true,
		// Applied after create with the RESUME keyword linked to true.
		SetAfterCreate: true,
		Description:    "Specifies if an alert should be 'started' (enabled) after creation or should remain 'suspended' (default).",
	},
	Comment: ssot.Attribute{
		Name:           "comment",
		OptionalInShow: true,
		OptionalInDb:   true,
		Type:           ssot.AttrString,
		Description:    "Specifies a comment for the alert.",
	},
	Warehouse: ssot.Attribute{
		Name:           "warehouse",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "AccountObjectIdentifier",
		OptionalInShow: true,
		OptionalInDb:   true,
		Description:    "The warehouse the alert will use. When not set, the alert uses serverless compute resources. Creating, resuming, or switching to a serverless alert requires the EXECUTE MANAGED ALERT privilege; using a named warehouse requires its USAGE privilege.",
		CreateSql:      ssot.IdentifierKeyword("AccountObjectIdentifier", ssot.Equals()),
		SetSql:         ssot.IdentifierKeyword("AccountObjectIdentifier", ssot.Equals()),
	},
	Condition: ssot.Attribute{
		Name:         "condition",
		Type:         ssot.AttrString,
		Required:     true,
		Description:  "The SQL statement that represents the condition for the alert. (SELECT, SHOW, CALL)",
		DiffSuppress: ssot.SuppressNormalized.WithKey("normalizeStatement"),
		CreateSql: ssot.WrapString(
			ssot.SQLBefore("ifExists", "IF (EXISTS ("),
			ssot.SQLAfter("closeIfExists", "))"),
		),
	},
	Action: ssot.Attribute{
		Name:         "action",
		Type:         ssot.AttrString,
		Required:     true,
		Description:  "The SQL statement that should be executed if the condition returns one or more rows.",
		DiffSuppress: ssot.SuppressNormalized.WithKey("normalizeStatement"),
		CreateSql:    ssot.PlainParameter(ssot.Sql("THEN"), ssot.NoEquals(), ssot.Required(), ssot.FieldName("action")),
	},
	AlertSchedule: ssot.Attribute{
		Name:           "alert_schedule",
		ShowName:       "schedule",
		Type:           ssot.AttrObject,
		SdkString:      true,
		SkipCreate:     true,
		OptionalInShow: true,
		OptionalInDb:   true,
		Description:    "The schedule for periodically running an alert. Without it, the alert runs when new rows arrive in the tables of the condition. Adding or removing the schedule recreates the alert.",
		CreateSql:      ssot.StringParameter(ssot.Sql("SCHEDULE"), ssot.FieldName("Schedule")),
		SetSql:         ssot.StringParameter(ssot.Sql("SCHEDULE"), ssot.FieldName("Schedule")),
		UnsetSql:       ssot.BoolKeyword(ssot.Sql("SCHEDULE"), ssot.FieldName("Schedule")),
		Children: []ssot.Attribute{
			{
				Name: "cron",
				Type: ssot.AttrObject,
				Description: "Specifies the cron expression for the alert. The cron expression must be in the following format: \"minute hour day-of-month month day-of-week\". " +
					"The following values are supported: minute: 0-59 hour: 0-23 day-of-month: 1-31 month: 1-12 day-of-week: 0-6 (0 is Sunday)",
				Children: []ssot.Attribute{
					{
						Name:        "expression",
						Type:        ssot.AttrString,
						Required:    true,
						Description: "Specifies the cron expression for the alert. The cron expression must be in the following format: \"minute hour day-of-month month day-of-week\". The following values are supported: minute: 0-59 hour: 0-23 day-of-month: 1-31 month: 1-12 day-of-week: 0-6 (0 is Sunday)",
					},
					{
						Name:        "time_zone",
						Type:        ssot.AttrString,
						Required:    true,
						Description: "Specifies the time zone for alert refresh.",
					},
				},
			},
			{
				Name:        "interval",
				Type:        ssot.AttrInt,
				Description: "Specifies the interval in minutes for the alert schedule. The interval must be greater than 0 and less than 1440 (24 hours).",
			},
		},
		Validations: []ssot.Validation{ssot.Conflicting(ssot.Attribute{Name: "cron"}, ssot.Attribute{Name: "interval"})},
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:          ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:  ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:    ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Owner:         ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	State:         ssot.Attribute{Name: "state", Type: ssot.AttrEnum, Enum: alertStateEnum, DescribeString: true, Readonly: true},
	OwnerRoleType: ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, OptionalInDb: true, Readonly: true},
}

// alertStateStarted and alertStateSuspended are the SHOW state values. SuspendForAlter uses them too.
const (
	alertStateStarted   = "started"
	alertStateSuspended = "suspended"
)

// alertStateEnum is the SHOW state column. RESUME and SUSPEND are ALTER keywords, not this enum.
var alertStateEnum = ssot.NewEnum("AlertState", "AlertStates", alertStateStarted, alertStateSuspended)

var Alert = ssot.Object{
	Name:           "Alert",
	NamePlural:     "Alerts",
	IdType:         "SchemaObjectIdentifier",
	PreviewFeature: true,
	// An alert is suspended while any of its attributes changes and is resumed afterwards when enabled is true.
	SuspendForAlter: &ssot.SuspendForAlter{
		State:     &AlertAttrs.State,
		Started:   alertStateStarted,
		Suspended: alertStateSuspended,
		Enabled:   &AlertAttrs.Enabled,
	},
	// The CREATE request takes the condition and action SQL clauses, not resource attributes, and the alert_schedule
	// string. Set and unset of alert_schedule, MODIFY CONDITION, and MODIFY ACTION are ext code too.
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.ExtCall()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithAfterCreate(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithAfterSetConfigFields(ssot.ExtCall()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithSuspendForAlter(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.ExtCall()),
		ssot.WithAlterSetInSdk(ssot.ExtCall()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithStateUpgraders(ssot.Generated()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	SchemaStateUpgraders: []ssot.StateUpgraderFunc{
		"migratePipeSeparatedObjectIdentifierResourceIdToFullyQualifiedName",
	},
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"alertForceNewIfScheduleAddedOrRemoved",
	},
	Generators: []ssot.GeneratorOption{
		ssot.WithDataSource(ssot.DataSourceInProductionProvider()),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithAllGenerators(),
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkSuspendIfStarted(),
			ssot.SdkCreate(),
			ssot.SdkAlter(),
			ssot.SdkDrop(),
			ssot.SdkShow(
				ssot.SdkShowTerse(),
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedIn(),
				ssot.SdkShowOptionalStartsWith(),
				ssot.SdkShowOptionalLimitFrom(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDExtendedIn),
			),
			ssot.SdkDescribe(),
		),
	},
	Create: ssot.CreateSpec{Clauses: []*ssot.Attribute{
		&AlertAttrs.Warehouse,
		&AlertAttrs.AlertSchedule,
		&AlertAttrs.Comment,
		&AlertAttrs.Condition,
		&AlertAttrs.Action,
	}},
	Alter: ssot.AlterSpec{Clauses: []ssot.AlterClause{
		ssot.AlterKeywordFor(&AlertAttrs.Enabled, true, "RESUME"),
		ssot.AlterKeywordFor(&AlertAttrs.Enabled, false, "SUSPEND"),
		ssot.AlterSet(
			&AlertAttrs.Warehouse,
			&AlertAttrs.AlertSchedule,
			&AlertAttrs.Comment,
		),
		ssot.AlterUnset(
			&AlertAttrs.Warehouse,
			&AlertAttrs.AlertSchedule,
			&AlertAttrs.Comment,
		),
		ssot.AlterKeywordList("ModifyCondition", "MODIFY CONDITION EXISTS", "string"),
		ssot.AlterPlainText("ModifyAction", "MODIFY ACTION"),
	}},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&AlertAttrs.CreatedOn,
			&AlertAttrs.Name,
			&AlertAttrs.DatabaseName,
			&AlertAttrs.SchemaName,
			&AlertAttrs.Owner,
			&AlertAttrs.Comment,
			&AlertAttrs.Warehouse,
			&AlertAttrs.AlertSchedule,
			&AlertAttrs.State,
			&AlertAttrs.Condition,
			&AlertAttrs.Action,
			&AlertAttrs.OwnerRoleType,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&AlertAttrs.CreatedOn,
			&AlertAttrs.Name,
			&AlertAttrs.DatabaseName,
			&AlertAttrs.SchemaName,
			&AlertAttrs.Owner,
			&AlertAttrs.Comment,
			&AlertAttrs.Warehouse,
			&AlertAttrs.AlertSchedule,
			&AlertAttrs.State,
			&AlertAttrs.Condition,
			&AlertAttrs.Action,
		},
	},
	DerivedAttributes: []ssot.DerivedAttribute{
		{Attribute: &AlertAttrs.Enabled, Column: &AlertAttrs.State, Mapping: "alertEnabledFromState"},
	},
	Attributes: []ssot.Attribute{
		AlertAttrs.Comment,
		AlertAttrs.Warehouse,
		AlertAttrs.Condition,
		AlertAttrs.Action,
		AlertAttrs.AlertSchedule,
		AlertAttrs.Enabled,
	},
}
