package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// MaintenancePolicyAttrs holds reusable maintenance policy fields.
//
//   - The SHOW and DESCRIBE pages list no columns. DESCRIBE returns property and value rows.
//   - SHOW accepts LIKE, STARTS WITH, and LIMIT, and works without IN. The SHOW page omits them. LIMIT ... FROM is accepted, but FROM is ignored.
//   - SHOW ... ON ACCOUNT and ON APPLICATION <app> list the policy attached there and add a set_on column (ACCOUNT or APPLICATION), which the SHOW page omits.
//     ON DATABASE, ON SCHEMA, and ON APPLICATION PACKAGE, which the SHOW page lists, are rejected: "Unsupported feature 'SHOW MAINTENANCE POLICIES ON DATABASE'" or a SQL compilation error.
//     LIKE goes before ON, and ON ... LIKE is a SQL compilation error. ON ... IN is a SQL compilation error as well.
//   - SHOW ... IN APPLICATION PACKAGE <package> finds a policy created in a schema of that package, as IN DATABASE and IN ACCOUNT do.
//   - SHOW ... IN APPLICATION is accepted, and the SHOW page omits it. It returned no rows for an application that has a policy attached with ALTER APPLICATION ... SET MAINTENANCE POLICY,
//     which only ON APPLICATION lists, and for an application whose setup script creates a policy. It is offered through the extended IN, because no IN variant leaves it out.
//   - ON ACCOUNT returns the policy attached with ALTER ACCOUNT SET MAINTENANCE POLICY ... FOR ALL APPLICATIONS, and its options are {"target_scopes":["APPLICATIONS"]}.
//   - ALTER rejects RENAME TO, which the ALTER page shows, with "Unsupported feature 'renaming MAINTENANCE_POLICY'".
//   - ALTER accepts SET TAG and UNSET TAG, and CREATE rejects TAG and WITH TAG. None of the pages mention tags.
var MaintenancePolicyAttrs = struct {
	Schedule      ssot.Attribute
	Comment       ssot.Attribute
	CreatedOn     ssot.Attribute
	Name          ssot.Attribute
	DatabaseName  ssot.Attribute
	SchemaName    ssot.Attribute
	Kind          ssot.Attribute
	Owner         ssot.Attribute
	OwnerRoleType ssot.Attribute
	Options       ssot.Attribute
	SetOn         ssot.Attribute
	Property      ssot.Attribute
	PropertyValue ssot.Attribute
}{
	Schedule: ssot.Attribute{
		Name:        "schedule",
		Type:        ssot.AttrString,
		Required:    true,
		Description: "Specifies the schedule for the maintenance policy, for example `USING CRON 0 2 * * SAT UTC`. It uses the same syntax as the SCHEDULE parameter of the CREATE TASK command.",
	},
	Comment: ssot.Attribute{
		Name:        "comment",
		Type:        ssot.AttrString,
		Description: "Specifies a comment for the maintenance policy.",
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true, DescribeString: true},
	Name:          ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:  ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:    ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Kind:          ssot.Attribute{Name: "kind", Type: ssot.AttrString, Readonly: true},
	Owner:         ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	OwnerRoleType: ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, Readonly: true},
	Options:       ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true},
	SetOn:         ssot.Attribute{Name: "set_on", Type: ssot.AttrString, Readonly: true, OptionalInShow: true, OptionalInDb: true},
	Property:      ssot.Attribute{Name: "property", Type: ssot.AttrString, Readonly: true},
	PropertyValue: ssot.Attribute{Name: "value", Type: ssot.AttrString, Readonly: true, OptionalInDb: true},
}

var MaintenancePolicy = ssot.Object{
	Name:             "MaintenancePolicy",
	NamePlural:       "MaintenancePolicies",
	DescribeFailRead: true,
	IdType:           "SchemaObjectIdentifier",
	Generators: []ssot.GeneratorOption{
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkAlter(),
			ssot.SdkDrop(),
			ssot.SdkShow(
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedIn(),
				ssot.SdkShowOptionalOnWithApplication(),
				ssot.SdkShowOptionalStartsWith(),
				ssot.SdkShowOptionalLimit(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDExtendedIn),
			),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-maintenance-policy"),
				ssot.SdkDescribeDetails(
					ssot.SdkDescribeDetailsMethod(),
					ssot.SdkDescribeDetailsParseIgnoreUnknown(),
					ssot.SdkDescribeDetailsParse(
						ssot.DescribeProperty(&MaintenancePolicyAttrs.CreatedOn, "created_on"),
						ssot.DescribeProperty(&MaintenancePolicyAttrs.Name, "name"),
						ssot.DescribeProperty(&MaintenancePolicyAttrs.Owner, "owner"),
						ssot.DescribeProperty(&MaintenancePolicyAttrs.OwnerRoleType, "owner_role_type"),
						ssot.DescribeProperty(&MaintenancePolicyAttrs.Comment, "comment"),
						ssot.DescribeProperty(&MaintenancePolicyAttrs.Schedule, "schedule"),
					),
				),
			),
		),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe()),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.ExtCall()),
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithSetDescribeOutput(ssot.Generated()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		MaintenancePolicyAttrs.Schedule,
		MaintenancePolicyAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&MaintenancePolicyAttrs.Schedule,
			&MaintenancePolicyAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&MaintenancePolicyAttrs.Schedule,
				&MaintenancePolicyAttrs.Comment,
			),
			ssot.AlterUnset(&MaintenancePolicyAttrs.Comment),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&MaintenancePolicyAttrs.CreatedOn,
			&MaintenancePolicyAttrs.Name,
			&MaintenancePolicyAttrs.DatabaseName,
			&MaintenancePolicyAttrs.SchemaName,
			&MaintenancePolicyAttrs.Kind,
			&MaintenancePolicyAttrs.Owner,
			&MaintenancePolicyAttrs.Comment,
			&MaintenancePolicyAttrs.OwnerRoleType,
			&MaintenancePolicyAttrs.Options,
			&MaintenancePolicyAttrs.SetOn,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&MaintenancePolicyAttrs.Property,
			&MaintenancePolicyAttrs.PropertyValue,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&MaintenancePolicyAttrs.CreatedOn,
			&MaintenancePolicyAttrs.Name,
			&MaintenancePolicyAttrs.Owner,
			&MaintenancePolicyAttrs.OwnerRoleType,
			&MaintenancePolicyAttrs.Comment,
			&MaintenancePolicyAttrs.Schedule,
		},
	},
}
