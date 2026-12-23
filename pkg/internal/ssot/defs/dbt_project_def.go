package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// DbtProjectAttrs holds reusable dbt project fields.
//
// Inconsistencies with the docs:
//   - The parameters page lists no parameter for a dbt project. CREATE rejects LOG_LEVEL, TRACE_LEVEL, METRIC_LEVEL, and
//     LOG_EVENT_LEVEL, SHOW PARAMETERS IN DBT PROJECT fails, and ALTER SET accepts them, also with an invalid value. The
//     definition has no parameters.
//   - ALTER ... ADD VERSION is accepted, and BCR 2026_06 says it no longer adds a version. SET DEFAULT_VERSION fails on a
//     project with a live version. Both are left out, and so is SHOW VERSIONS IN DBT PROJECT.
//   - The ALTER and EXECUTE pages list IF EXISTS, and Snowflake rejects it on ALTER ... DEPLOY FROM and on EXECUTE.
//   - SHOW accepts TERSE, and the page does not list it. It returns the full row.
//   - EXECUTE returns SUCCESS, STDOUT, and EXCEPTION, and the page lists no columns.
//   - EXECUTE rejects an ENV_VARS name that does not start with DBT_, and the page does not say so.
//   - The error for an invalid DBT_VERSION lists 2.0.0-preview, and the parameters page does not.
//   - last_deployed_from describes the latest deployment: it is NULL after a deployment from a stage, a workspace, or a dbt project,
//     also after EXECUTE, and it holds the JSON object with stage_url, git_commit, git_branch, user, and timestamp after a deployment
//     from a Git repository.
//   - The CREATE page lists an existing dbt project as a source. Snowflake accepts it only as snow://dbt/<name>/versions/<version>/,
//     and rejects the plain name, with or without quotes. A location without the leading @ is rejected too.
//   - The pages list a Git repository as a source without saying that a dbt project accepts only a branch: @<repository>/branches/<name>.
//     A tag and a commit fail with "Invalid git branch path", and a branch name with a slash has to be quoted in the location.
//   - A new workspace has no live version, so PUT fails with "Live version is not found" until ALTER WORKSPACE ... ADD LIVE VERSION
//     FROM LAST adds one. ALTER WORKSPACE ... COMMIT publishes it as the next version, and the first one is version$2. DESCRIBE WORKSPACE
//     fails with "Workspace feature disabled: internal only ddl".
//   - Snowflake does not check that the path of a Git repository, a workspace, or an existing dbt project exists when the project is
//     created without the compile.
//
// Values that Snowflake returns differently:
//   - external_access_integrations is NULL when it was never set, [] when it was created with (), and the text null after
//     UNSET. ParseDbtProjectExternalAccessIntegrations reads all three as no integrations.
//   - default_version_location_uri quotes only the parts of the name that need quotes.
//   - default_version_source_location_uri is the FROM text as it was written, with its case and quotes, and a path gets a trailing
//     slash: /project comes back as /project/. A Git branch is not a path, so @repository/branches/main has no slash added.
//   - A workspace version of head becomes the live version when the workspace has one and the last committed version otherwise, and
//     last becomes the last committed version. A dbt project version of head becomes live and last becomes the last version. The
//     project does not follow later versions. A deployment from the live version keeps the location live after the live version is
//     committed or aborted, and the project keeps the files it was deployed with.
var DbtProjectAttrs = struct {
	From                      ssot.Attribute
	DbtVersion                ssot.Attribute
	DefaultTarget             ssot.Attribute
	DefaultEnvironment        ssot.Attribute
	ExternalAccessIntegration ssot.Attribute
	AutoCompile               ssot.Attribute
	DefaultWriteback          ssot.Attribute
	Comment                   ssot.Attribute
	CreatedOn                 ssot.Attribute
	UpdatedOn                 ssot.Attribute
	Name                      ssot.Attribute
	DatabaseName              ssot.Attribute
	SchemaName                ssot.Attribute
	Owner                     ssot.Attribute
	DbtSnowflakeVersion       ssot.Attribute
	LastDeployedFrom          ssot.Attribute
	DefaultVersion            ssot.Attribute
	DefaultVersionName        ssot.Attribute
	DefaultVersionAlias       ssot.Attribute
	DefaultVersionLocationUri ssot.Attribute
	DefaultVersionSourceUri   ssot.Attribute
}{
	From: ssot.Attribute{
		Name:          "from",
		Type:          ssot.AttrObject,
		SdkString:     true,
		Required:      true,
		SkipUpdate:    true,
		Description:   "Specifies the source location of the dbt project. Exactly one of the sub-fields has to be set. A change deploys the project from the new location with ALTER DBT PROJECT ... DEPLOY FROM.",
		CreateSql:     ssot.StringParameter(ssot.NoEquals(), ssot.Required()),
		CreateMapping: ssot.AttributeMappedValueCreate("toDbtProjectFrom"),
		Children: []ssot.Attribute{
			{
				Name:        "stage",
				Type:        ssot.AttrObject,
				Description: "Specifies an internal named stage. (conflicts with `git_repository`, `workspace`, and `dbt_project`)",
				Children: []ssot.Attribute{
					{
						Name:           "id",
						Type:           ssot.AttrIdentifier,
						IdentifierType: "SchemaObjectIdentifier",
						Required:       true,
						Description:    "Identifier of the stage.",
					},
					{
						Name:        "path",
						Type:        ssot.AttrString,
						Description: "Specifies the path to the dbt project in the stage, without a slash at the beginning or at the end. When it is not set, the project is at the root of the stage.",
					},
				},
			},
			{
				Name:        "git_repository",
				Type:        ssot.AttrObject,
				Description: "Specifies a Git repository. (conflicts with `stage`, `workspace`, and `dbt_project`)",
				Children: []ssot.Attribute{
					{
						Name:           "id",
						Type:           ssot.AttrIdentifier,
						IdentifierType: "SchemaObjectIdentifier",
						Required:       true,
						Description:    "Identifier of the Git repository.",
					},
					{
						Name:        "path",
						Type:        ssot.AttrString,
						Required:    true,
						Description: "Specifies the branch and the path to the dbt project in the repository, without a slash at the beginning or at the end, for example `branches/main/dbt`. Snowflake accepts only a branch. A branch name with a slash has to be quoted: `branches/\"feat/x\"`.",
					},
				},
			},
			{
				Name:        "workspace",
				Type:        ssot.AttrObject,
				Description: "Specifies a workspace. (conflicts with `stage`, `git_repository`, and `dbt_project`)",
				Children: []ssot.Attribute{
					{
						Name:           "id",
						Type:           ssot.AttrIdentifier,
						IdentifierType: "SchemaObjectIdentifier",
						Required:       true,
						Description:    "Identifier of the workspace.",
					},
					{
						Name:     "version",
						Type:     ssot.AttrString,
						Required: true,
						Description: "Specifies the version of the workspace: `head`, `last`, `live`, or a committed version like `version$2`. " +
							"`head` is the live version when the workspace has one, and the last committed version otherwise. `last` is the last committed version. " +
							"Snowflake deploys the project from the version that `head` or `last` resolves to at that moment, and the project does not follow later commits, so the plan stays empty until the configuration changes. " +
							"To deploy a newer version, set its number, or change `head` to `last` or the other way. " +
							"`live` is the version that is being edited, and it has no number: the project keeps the location `live` after the live version is committed or aborted, so it does not show whether the project matches the live version now.",
					},
					{
						Name:        "path",
						Type:        ssot.AttrString,
						Description: "Specifies the path to the dbt project in the workspace, without a slash at the beginning or at the end. When it is not set, the project is at the root of the workspace.",
					},
				},
			},
			{
				Name:        "dbt_project",
				Type:        ssot.AttrObject,
				Description: "Specifies an existing dbt project. (conflicts with `stage`, `git_repository`, and `workspace`)",
				Children: []ssot.Attribute{
					{
						Name:           "id",
						Type:           ssot.AttrIdentifier,
						IdentifierType: "SchemaObjectIdentifier",
						Required:       true,
						Description:    "Identifier of the dbt project.",
					},
					{
						Name:     "version",
						Type:     ssot.AttrString,
						Required: true,
						Description: "Specifies the version of the dbt project: `live`, `last`, `head`, or a committed version like `version$1`. " +
							"Snowflake replaces `head` with `live` and `last` with the last version at the time of the deployment, and the project does not follow later versions, so the plan stays empty until the configuration changes. " +
							"To deploy a newer version, set its number, or change `head` to `last` or the other way.",
					},
					{
						Name:        "path",
						Type:        ssot.AttrString,
						Description: "Specifies the path to the dbt project in the version, without a slash at the beginning or at the end. When it is not set, the project is at the root.",
					},
				},
			},
		},
		Validations: []ssot.Validation{ssot.ExactlyOneOf(
			ssot.Attribute{Name: "stage"},
			ssot.Attribute{Name: "git_repository"},
			ssot.Attribute{Name: "workspace"},
			ssot.Attribute{Name: "dbt_project"},
		)},
	},
	DbtVersion: ssot.Attribute{
		Name:                "dbt_version",
		HasSnowflakeDefault: true,
		Type:                ssot.AttrString,
		Description:         "Specifies the dbt version of the dbt project object. When it is not set, Snowflake uses the DEFAULT_DBT_VERSION account parameter.",
	},
	DefaultTarget: ssot.Attribute{
		Name:           "default_target",
		Type:           ssot.AttrString,
		OptionalInShow: true,
		OptionalInDb:   true,
		Description:    "Specifies the default target (profile) used for compilation and execution, such as `prod` or `dev`.",
	},
	DefaultEnvironment: ssot.Attribute{
		Name:           "default_environment",
		Type:           ssot.AttrString,
		OptionalInShow: true,
		OptionalInDb:   true,
		Description:    "Specifies the default environment from the `env.yml` file of the dbt project.",
	},
	ExternalAccessIntegration: ssot.Attribute{
		Name:          "external_access_integrations",
		Type:          ssot.AttrSet,
		Description:   "Specifies the external access integrations the dbt project is allowed to use to pull remote dependencies from the dbt package hub or GitHub.",
		Elem:          &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier"},
		OptionalInDb:  true,
		UpdateMapping: ssot.SetValueUpdate("toDbtProjectExternalAccessIntegrations"),
		CustomParser:  "ParseDbtProjectExternalAccessIntegrations",
		CreateSql:     ssot.ListParameter("AccountObjectIdentifier"),
		SetSql:        ssot.ListParameter("AccountObjectIdentifier"),
	},
	AutoCompile: ssot.Attribute{
		Name:                "auto_compile",
		HasSnowflakeDefault: true,
		Type:                ssot.AttrBool,
		StoredAsText:        true,
		Description:         "Specifies whether Snowflake compiles the dbt project after deployment.",
	},
	DefaultWriteback: ssot.Attribute{
		Name:                "default_writeback",
		HasSnowflakeDefault: true,
		Type:                ssot.AttrBool,
		StoredAsText:        true,
		Description:         "Specifies whether executions write the generated target and log files back to the live version by default.",
	},
	Comment: ssot.Attribute{
		Name:           "comment",
		Type:           ssot.AttrString,
		OptionalInShow: true,
		OptionalInDb:   true,
		Description:    "Specifies a comment for the dbt project.",
	},
	CreatedOn:           ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	UpdatedOn:           ssot.Attribute{Name: "updated_on", Type: ssot.AttrTime, Readonly: true, OptionalInDb: true},
	Name:                ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:        ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:          ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Owner:               ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	DbtSnowflakeVersion: ssot.Attribute{Name: "dbt_snowflake_version", Type: ssot.AttrString, Readonly: true},
	LastDeployedFrom: ssot.Attribute{
		Name:           "last_deployed_from",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	DefaultVersion: ssot.Attribute{Name: "default_version", Type: ssot.AttrString, Readonly: true},
	DefaultVersionName: ssot.Attribute{
		Name:           "default_version_name",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	DefaultVersionAlias: ssot.Attribute{
		Name:           "default_version_alias",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
	DefaultVersionLocationUri: ssot.Attribute{Name: "default_version_location_uri", Type: ssot.AttrString, Readonly: true},
	DefaultVersionSourceUri: ssot.Attribute{
		Name:           "default_version_source_location_uri",
		Type:           ssot.AttrString,
		Readonly:       true,
		OptionalInShow: true,
		OptionalInDb:   true,
	},
}

// dbtProjectExecuteAttrs are the clauses of EXECUTE DBT PROJECT. They are not resource attributes.
var dbtProjectExecuteAttrs = struct {
	Args        ssot.Attribute
	Environment ssot.Attribute
	EnvVars     ssot.Attribute
	Imports     ssot.Attribute
	Writeback   ssot.Attribute
	Success     ssot.Attribute
	Stdout      ssot.Attribute
	Exception   ssot.Attribute
}{
	Args:        ssot.Attribute{Name: "args", Type: ssot.AttrString},
	Environment: ssot.Attribute{Name: "environment", Type: ssot.AttrString},
	EnvVars: ssot.Attribute{
		Name:      "env_vars",
		Type:      ssot.AttrSet,
		CreateSql: ssot.ListOfObjects(ssot.Parentheses(), ssot.StructName("DbtProjectEnvVar")),
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(),
			Children: []ssot.Attribute{
				{Name: "key", Type: ssot.AttrString, Required: true, CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
				{Name: "env_var_separator", SqlOnly: true, CreateSql: ssot.StaticSQL("equals", "=")},
				{Name: "value", Type: ssot.AttrString, Required: true, CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
			},
		},
	},
	Imports: ssot.Attribute{
		Name:      "imports",
		Type:      ssot.AttrSet,
		CreateSql: ssot.ListOfObjects(ssot.Parentheses(), ssot.StructName("DbtProjectImport")),
		Elem: &ssot.Attribute{
			Type:      ssot.AttrObject,
			CreateSql: ssot.ObjectParameter(),
			Children: []ssot.Attribute{
				{Name: "source_location", Type: ssot.AttrString, Required: true, CreateSql: ssot.TextKeyword(ssot.SingleQuotes())},
				{Name: "alias", Type: ssot.AttrString, CreateSql: ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals())},
			},
		},
	},
	Writeback: ssot.Attribute{Name: "writeback", Type: ssot.AttrBool},
	Success:   ssot.Attribute{Name: "success", ShowName: "SUCCESS", Type: ssot.AttrBool, Readonly: true},
	Stdout:    ssot.Attribute{Name: "stdout", ShowName: "STDOUT", Type: ssot.AttrString, Readonly: true},
	Exception: ssot.Attribute{Name: "exception", ShowName: "EXCEPTION", Type: ssot.AttrString, Readonly: true, OptionalInDb: true, OptionalInShow: true},
}

func dbtProjectExecuteOperation() ssot.CustomOperationSpec {
	return ssot.CustomOperationSpec{
		Kind: "Execute",
		Doc:  "https://docs.snowflake.com/en/sql-reference/sql/execute-dbt-project",
		Clauses: []ssot.CustomOperationClause{
			ssot.CustomStaticSQL("EXECUTE"),
			ssot.CustomObjectWords(),
			ssot.CustomName(),
			ssot.CustomAttribute(&dbtProjectExecuteAttrs.Args),
			ssot.CustomAttribute(&DbtProjectAttrs.DbtVersion),
			ssot.CustomAttribute(&DbtProjectAttrs.ExternalAccessIntegration),
			ssot.CustomAttribute(&dbtProjectExecuteAttrs.Environment),
			ssot.CustomAttribute(&dbtProjectExecuteAttrs.EnvVars),
			ssot.CustomAttribute(&dbtProjectExecuteAttrs.Imports),
			ssot.CustomAttribute(&dbtProjectExecuteAttrs.Writeback),
		},
		Paired: &ssot.CustomPairedShow{
			DbRow: "dbtProjectExecuteDBRow",
			Plain: "DbtProjectExecution",
			Columns: []*ssot.Attribute{
				&dbtProjectExecuteAttrs.Success,
				&dbtProjectExecuteAttrs.Stdout,
				&dbtProjectExecuteAttrs.Exception,
			},
		},
	}
}

func dbtProjectAlterDeployOperation() ssot.CustomOperationSpec {
	return ssot.CustomOperationSpec{
		Kind: "AlterDeploy",
		Doc:  "https://docs.snowflake.com/en/sql-reference/sql/alter-dbt-project",
		Clauses: []ssot.CustomOperationClause{
			ssot.CustomStaticSQL("ALTER"),
			ssot.CustomObjectWords(),
			ssot.CustomName(),
			ssot.CustomStaticSQL("DEPLOY"),
			ssot.CustomAttribute(&DbtProjectAttrs.From),
		},
	}
}

var DbtProject = ssot.Object{
	Name:             "DbtProject",
	NamePlural:       "DbtProjects",
	DescribeFailRead: true,
	IdType:           "SchemaObjectIdentifier",
	PreviewFeature:   true,
	SupportsRenameTo: true,
	ResourceDescription: "Resource used to manage dbt projects. For more information, check [dbt project documentation](https://docs.snowflake.com/en/sql-reference/sql/create-dbt-project). " +
		"The `from` block names the source of the project: an internal named stage, a branch of a Git repository, a workspace, or an existing dbt project. " +
		"A change of `from` deploys the project from the new source with `ALTER DBT PROJECT ... DEPLOY FROM`, also when the kind of the source changes, and a deployment made outside Terraform is a change of `from`. " +
		"Snowflake returns the identifiers in `from` as they were written, with the same case and quotes, so after an import write them the same way in the configuration. " +
		"Snowflake compiles the project on create unless `auto_compile` is `false`, and the create fails when the compile fails.",
	Generators: []ssot.GeneratorOption{
		ssot.WithDataSource(ssot.DataSourceInProductionProvider()),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithAllGenerators(
			ssot.WithModel(
				ssot.ModelExclusiveArms(),
				ssot.ModelRequestType(&DbtProjectAttrs.From, "sdk.DbtProjectSource"),
			),
			ssot.WithResourceAssert(ssot.ResourceAssertExclusiveArms()),
		),
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkShow(
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalIn(),
				ssot.SdkShowOptionalStartsWith(),
				ssot.SdkShowOptionalLimit(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDIn),
			),
			ssot.SdkDrop(),
			ssot.SdkAlter(),
			ssot.SdkCustomOperations(),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-dbt-project"),
				ssot.SdkDescribePlainOnlyField("DatabaseName", "string"),
				ssot.SdkDescribePlainOnlyField("SchemaName", "string"),
				ssot.SdkDescribeDetailsFromIdentifier(),
			),
		),
	},
	// FROM is applied on create, and a changed FROM is deployed with ALTER ... DEPLOY FROM before the other changes.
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
		ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithBeforeAlter(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Generated()),
		ssot.WithAfterHandleExternalChanges(ssot.ExtCall()),
		ssot.WithCustomizeDiff(ssot.Generated()),
		ssot.WithConstructor(ssot.Generated()),
	},
	// EXECUTE and DEPLOY FROM are statements with their own clauses, so each one is a custom operation.
	CustomOperations: []ssot.CustomOperationSpec{
		dbtProjectExecuteOperation(),
		dbtProjectAlterDeployOperation(),
	},
	Attributes: []ssot.Attribute{
		DbtProjectAttrs.From,
		DbtProjectAttrs.DbtVersion,
		DbtProjectAttrs.DefaultTarget,
		DbtProjectAttrs.DefaultEnvironment,
		DbtProjectAttrs.ExternalAccessIntegration,
		DbtProjectAttrs.AutoCompile,
		DbtProjectAttrs.DefaultWriteback,
		DbtProjectAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&DbtProjectAttrs.From,
			&DbtProjectAttrs.DbtVersion,
			&DbtProjectAttrs.DefaultTarget,
			&DbtProjectAttrs.DefaultEnvironment,
			&DbtProjectAttrs.ExternalAccessIntegration,
			&DbtProjectAttrs.AutoCompile,
			&DbtProjectAttrs.DefaultWriteback,
			&DbtProjectAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				&DbtProjectAttrs.DbtVersion,
				&DbtProjectAttrs.DefaultTarget,
				&DbtProjectAttrs.DefaultEnvironment,
				&DbtProjectAttrs.ExternalAccessIntegration,
				&DbtProjectAttrs.AutoCompile,
				&DbtProjectAttrs.DefaultWriteback,
				&DbtProjectAttrs.Comment,
			),
			ssot.AlterUnset(
				&DbtProjectAttrs.DbtVersion,
				&DbtProjectAttrs.DefaultTarget,
				&DbtProjectAttrs.DefaultEnvironment,
				&DbtProjectAttrs.ExternalAccessIntegration,
				&DbtProjectAttrs.AutoCompile,
				&DbtProjectAttrs.DefaultWriteback,
				&DbtProjectAttrs.Comment,
			),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DbtProjectAttrs.Name,
			&DbtProjectAttrs.DatabaseName,
			&DbtProjectAttrs.SchemaName,
			&DbtProjectAttrs.CreatedOn,
			&DbtProjectAttrs.UpdatedOn,
			&DbtProjectAttrs.Owner,
			&DbtProjectAttrs.Comment,
			&DbtProjectAttrs.DbtVersion,
			&DbtProjectAttrs.DbtSnowflakeVersion,
			&DbtProjectAttrs.DefaultTarget,
			&DbtProjectAttrs.DefaultEnvironment,
			&DbtProjectAttrs.DefaultWriteback,
			&DbtProjectAttrs.AutoCompile,
			&DbtProjectAttrs.ExternalAccessIntegration,
			&DbtProjectAttrs.LastDeployedFrom,
			&DbtProjectAttrs.DefaultVersion,
			&DbtProjectAttrs.DefaultVersionName,
			&DbtProjectAttrs.DefaultVersionAlias,
			&DbtProjectAttrs.DefaultVersionLocationUri,
			&DbtProjectAttrs.DefaultVersionSourceUri,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DbtProjectAttrs.Name,
			&DbtProjectAttrs.Owner,
			&DbtProjectAttrs.Comment,
			&DbtProjectAttrs.DbtVersion,
			&DbtProjectAttrs.DbtSnowflakeVersion,
			&DbtProjectAttrs.DefaultTarget,
			&DbtProjectAttrs.ExternalAccessIntegration,
			&DbtProjectAttrs.DefaultEnvironment,
			&DbtProjectAttrs.DefaultWriteback,
			&DbtProjectAttrs.AutoCompile,
			&DbtProjectAttrs.LastDeployedFrom,
			&DbtProjectAttrs.DefaultVersion,
			&DbtProjectAttrs.DefaultVersionName,
			&DbtProjectAttrs.DefaultVersionAlias,
			&DbtProjectAttrs.DefaultVersionLocationUri,
			&DbtProjectAttrs.DefaultVersionSourceUri,
		},
	},
}
