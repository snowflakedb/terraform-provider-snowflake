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
//   - SHOW accepts STARTS WITH, after IN, and the page does not list it. LIMIT accepts FROM and applies it: the result
//     starts after the given name. The page lists FROM for neither.
//   - SHOW returns a NULL comment, not an empty string, when it is unset.
//   - DESCRIBE returns last_executed_deployment_name, last_executed_deployment_alias, and last_executed_deployment_path,
//     and the page lists last_executed_version_name, last_executed_version_alias, and last_executed_version_path. It also
//     returns last_executed_deployment_time, and the page does not list it.
//   - The deployment alias is rejected when it is FIRST, LAST, LIVE, or DEFAULT in any case, contains a slash, or is
//     DEPLOYMENT$N or VERSION$N. The error says that it must be an identifier and cannot start with version$. The page
//     shows an alias with a space.
//   - A failed deployment still sets the SHOW last_executed_deployment_time, and leaves the DESCRIBE deployment columns NULL.
//   - Dropping a deployed project leaves the objects it deployed, and PURGE drops them.
var DcmProjectAttrs = struct {
	Comment                     ssot.Attribute
	CreatedOn                   ssot.Attribute
	Name                        ssot.Attribute
	DatabaseName                ssot.Attribute
	SchemaName                  ssot.Attribute
	Owner                       ssot.Attribute
	Kind                        ssot.Attribute
	LastExecutedDeploymentTime  ssot.Attribute
	LastExecutedDeploymentName  ssot.Attribute
	LastExecutedDeploymentAlias ssot.Attribute
	LastExecutedDeploymentPath  ssot.Attribute
	LastExecutedSourcePath      ssot.Attribute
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
	LastExecutedDeploymentName: ssot.Attribute{
		Name:           "last_executed_deployment_name",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	LastExecutedDeploymentAlias: ssot.Attribute{
		Name:           "last_executed_deployment_alias",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	LastExecutedDeploymentPath: ssot.Attribute{
		Name:           "last_executed_deployment_path",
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

// dcmProjectExecuteAttrs are the clauses of EXECUTE DCM PROJECT. They are not resource attributes.
var dcmProjectExecuteAttrs = struct {
	Alias         ssot.Attribute
	Configuration ssot.Attribute
	From          ssot.Attribute
	Result        ssot.Attribute
}{
	Alias: ssot.Attribute{
		Name:      "alias",
		Type:      ssot.AttrString,
		CreateSql: ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.DoubleQuotes(), ssot.FieldName("Alias")),
	},
	Configuration: ssot.Attribute{
		Name:           "configuration",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "AccountObjectIdentifier",
		CreateSql:      ssot.IdentifierKeyword("AccountObjectIdentifier", ssot.Sql("USING CONFIGURATION"), ssot.FieldName("Configuration")),
	},
	From: ssot.Attribute{
		Name:      "from",
		Type:      ssot.AttrString,
		Required:  true,
		CreateSql: ssot.StringParameter(ssot.NoEquals(), ssot.SingleQuotes(), ssot.Required(), ssot.FieldName("From")),
	},
	Result: ssot.Attribute{Name: "result", Type: ssot.AttrString, Readonly: true},
}

func dcmProjectExecuteOperation(kind string, action ssot.CustomOperationClause, attrs ...*ssot.Attribute) ssot.CustomOperationSpec {
	clauses := make([]ssot.CustomOperationClause, 0, 4+len(attrs))
	clauses = append(clauses,
		ssot.CustomStaticSQL("EXECUTE"),
		ssot.CustomObjectWords(),
		ssot.CustomName(),
		action,
	)
	for _, attr := range attrs {
		clauses = append(clauses, ssot.CustomAttribute(attr))
	}
	return ssot.CustomOperationSpec{
		Kind:    kind,
		Doc:     "https://docs.snowflake.com/en/sql-reference/sql/execute-dcm-project",
		Clauses: clauses,
		Paired: &ssot.CustomPairedShow{
			DbRow:   "dcmProjectExecuteDBRow",
			Plain:   "DcmProjectExecution",
			Columns: []*ssot.Attribute{&dcmProjectExecuteAttrs.Result},
		},
	}
}

var DcmProject = ssot.Object{
	Name:                "DcmProject",
	NamePlural:          "DcmProjects",
	DescribeFailRead:    true,
	IdType:              "SchemaObjectIdentifier",
	PreviewFeature:      true,
	ResourceDescription: "Resource used to manage DCM projects. For more information, check [DCM project documentation](https://docs.snowflake.com/en/sql-reference/sql/create-dcm-project). The resource manages the project object only: dropping it does not drop the objects that were deployed with it.",
	SupportsRenameTo:    true,
	Generators: []ssot.GeneratorOption{
		ssot.WithDataSource(ssot.DataSourceInProductionProvider()),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithAllGenerators(),
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkDrop(),
			ssot.SdkAlter(),
			ssot.SdkShowParameters(),
			ssot.SdkShowParametersDetails(),
			ssot.SdkCustomOperations(),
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
	// PLAN, DEPLOY, and PURGE are three statements with their own clauses, so each one is a custom operation.
	CustomOperations: []ssot.CustomOperationSpec{
		dcmProjectExecuteOperation("ExecutePlan", ssot.CustomStaticSQL("PLAN"), &dcmProjectExecuteAttrs.Configuration, &dcmProjectExecuteAttrs.From),
		dcmProjectExecuteOperation("ExecuteDeploy", ssot.CustomStaticSQL("DEPLOY"), &dcmProjectExecuteAttrs.Alias, &dcmProjectExecuteAttrs.Configuration, &dcmProjectExecuteAttrs.From),
		dcmProjectExecuteOperation("ExecutePurge", ssot.CustomStaticSQL("PURGE"), &dcmProjectExecuteAttrs.Alias),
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
			&DcmProjectAttrs.LastExecutedDeploymentName,
			&DcmProjectAttrs.LastExecutedDeploymentAlias,
			&DcmProjectAttrs.LastExecutedDeploymentPath,
			&DcmProjectAttrs.LastExecutedSourcePath,
			&DcmProjectAttrs.LastExecutedDeploymentTime,
		},
	},
}
