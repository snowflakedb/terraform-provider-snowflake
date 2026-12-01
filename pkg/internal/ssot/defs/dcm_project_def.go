package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// DcmProjectAttrs holds reusable DCM project fields.
//
// Inconsistencies with the docs:
//   - The parameters page lists LOG_LEVEL and LOG_EVENT_LEVEL for a DCM project. SHOW PARAMETERS returns only LOG_LEVEL,
//     ALTER SET LOG_EVENT_LEVEL is accepted without effect, and CREATE with it fails with an insufficient privileges
//     error. LOG_EVENT_LEVEL is left out.
//   - CREATE lists the LOG_LEVEL values DEBUG, INFO, WARN, ERROR, and it also accepts TRACE and OFF.
//   - SHOW PARAMETERS IN DCM PROJECT works, and the SHOW PARAMETERS page does not list it. The level is empty for the
//     default value and DCM_PROJECT for a value set on the project.
//   - ALTER RENAME TO is accepted, and the ALTER page does not list it.
//   - SHOW accepts STARTS WITH, after IN, and the page does not list it.
//   - SHOW returns a NULL comment, not an empty string, when it is unset.
var DcmProjectAttrs = struct {
	Comment                    ssot.Attribute
	CreatedOn                  ssot.Attribute
	Name                       ssot.Attribute
	DatabaseName               ssot.Attribute
	SchemaName                 ssot.Attribute
	Owner                      ssot.Attribute
	Kind                       ssot.Attribute
	LastExecutedDeploymentTime ssot.Attribute
	LastExecutedVersionName    ssot.Attribute
	LastExecutedVersionAlias   ssot.Attribute
	LastExecutedVersionPath    ssot.Attribute
	LastExecutedSourcePath     ssot.Attribute
}{
	Comment: ssot.Attribute{
		Name:           "comment",
		Type:           ssot.AttrString,
		OptionalInShow: true,
		OptionalInDb:   true,
		Description:    "Specifies a comment for the DCM project.",
	},
	CreatedOn:    ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:         ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName: ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:   ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Owner:        ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	Kind:         ssot.Attribute{Name: "kind", Type: ssot.AttrString, Readonly: true},
	LastExecutedDeploymentTime: ssot.Attribute{
		Name:         "last_executed_deployment_time",
		Type:         ssot.AttrTime,
		Readonly:     true,
		OptionalInDb: true,
	},
	LastExecutedVersionName: ssot.Attribute{
		Name:           "last_executed_version_name",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	LastExecutedVersionAlias: ssot.Attribute{
		Name:           "last_executed_version_alias",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	LastExecutedVersionPath: ssot.Attribute{
		Name:           "last_executed_version_path",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	LastExecutedSourcePath: ssot.Attribute{
		Name:           "last_executed_source_path",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
}

var DcmProject = ssot.Object{
	Name:             "DcmProject",
	NamePlural:       "DcmProjects",
	DescribeFailRead: true,
	IdType:           "SchemaObjectIdentifier",
	SupportsRenameTo: true,
	Generators: []ssot.GeneratorOption{
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkDrop(),
			ssot.SdkAlter(),
			ssot.SdkShowParameters(),
			ssot.SdkShowParametersDetails(),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-dcm-project"),
				ssot.SdkDescribePlainOnlyField("DatabaseName", "string"),
				ssot.SdkDescribePlainOnlyField("SchemaName", "string"),
				ssot.SdkDescribeDetailsFromIdentifier(),
			),
			ssot.SdkShow(
				ssot.SdkShowTerse(),
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalIn(),
				ssot.SdkShowOptionalStartsWith(),
				ssot.SdkShowOptionalLimit(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDIn),
			),
		),
		ssot.WithObjectAssert(ssot.ObjectAssertShow(), ssot.ObjectAssertDescribe()),
		ssot.WithObjectParametersAssert(),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithResourceParametersAssert(),
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
		ssot.WithDropSafelyInSdk(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithSetDescribeOutput(ssot.Generated()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithApplyParametersCreate(ssot.Generated()),
		ssot.WithShowParametersInSdk(ssot.Generated()),
		ssot.WithParametersDetailsFromRaw(ssot.Generated()),
		ssot.WithSetParametersFields(ssot.Generated()),
		ssot.WithParametersOutputSet(ssot.Generated()),
		ssot.WithApplyParametersChanges(ssot.Generated()),
		ssot.WithParametersAttributesSchema(ssot.Generated()),
		ssot.WithParametersOutputSchema(ssot.Generated()),
		ssot.WithParametersFieldNames(ssot.Generated()),
		ssot.WithParametersCustomDiff(ssot.Generated()),
		ssot.WithCustomizeDiff(ssot.Generated()),
		ssot.WithConstructor(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		DcmProjectAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&DcmProjectAttrs.Comment,
			ssot.Parameters,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(&DcmProjectAttrs.Comment, ssot.Parameters),
			ssot.AlterUnset(&DcmProjectAttrs.Comment, ssot.Parameters),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DcmProjectAttrs.CreatedOn,
			&DcmProjectAttrs.Name,
			&DcmProjectAttrs.DatabaseName,
			&DcmProjectAttrs.SchemaName,
			&DcmProjectAttrs.Comment,
			&DcmProjectAttrs.Owner,
			&DcmProjectAttrs.Kind,
			&DcmProjectAttrs.LastExecutedDeploymentTime,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DcmProjectAttrs.Name,
			&DcmProjectAttrs.CreatedOn,
			&DcmProjectAttrs.Owner,
			&DcmProjectAttrs.Comment,
			&DcmProjectAttrs.LastExecutedVersionName,
			&DcmProjectAttrs.LastExecutedVersionAlias,
			&DcmProjectAttrs.LastExecutedVersionPath,
			&DcmProjectAttrs.LastExecutedSourcePath,
		},
	},
}
