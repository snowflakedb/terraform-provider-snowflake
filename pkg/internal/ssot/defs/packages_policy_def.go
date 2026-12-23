package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// PackagesPolicyAttrs holds reusable packages policy fields.
//
// SHOW returns options (always an empty string), which the SHOW page does not list.
// SHOW accepts LIKE, IN ACCOUNT, IN DATABASE, STARTS WITH, and LIMIT, which the SHOW page omits. LIMIT is applied before
// LIKE and STARTS WITH, so a filtered SHOW with LIMIT can return fewer matching rows than exist. FROM is ignored.
// The DESCRIBE page has no column list. DESCRIBE returns created_on, name, language, allowlist, blocklist,
// additional_creation_blocklist, and comment. It returns no database_name or schema_name.
// DESCRIBE returns each list as text, for example ['numpy','pandas==1.2.3'], and the SDK parses it into a slice. The pages say ADDITIONAL_CREATION_BLOCKLIST
// defaults to (), but DESCRIBE returns null for it until it is set, and again after UNSET. comment is null when unset.
// ALTER accepts RENAME TO, which the ALTER page omits.
// ALTER, DESCRIBE, and DROP of a missing policy fail with error 002003, and the message names the object type POLICY.
// Snowflake accepts an empty list, such as ALLOWLIST = (). The SDK does not send it, because a must-parentheses list is
// rendered even when it is nil.
var PackagesPolicyAttrs = struct {
	Allowlist                   ssot.Attribute
	Blocklist                   ssot.Attribute
	AdditionalCreationBlocklist ssot.Attribute
	Comment                     ssot.Attribute
	CreatedOn                   ssot.Attribute
	Name                        ssot.Attribute
	DatabaseName                ssot.Attribute
	SchemaName                  ssot.Attribute
	Kind                        ssot.Attribute
	Owner                       ssot.Attribute
	OwnerRoleType               ssot.Attribute
	Options                     ssot.Attribute
	Language                    ssot.Attribute
}{
	Allowlist: ssot.Attribute{
		Name:         "allowlist",
		Type:         ssot.AttrSet,
		Description:  "Specifies a list of package specs that are allowed.",
		Elem:         &ssot.Attribute{Type: ssot.AttrString},
		Min:          new(1),
		OptionalInDb: true,
		CustomParser: "parsePackagesPolicyPackageSpecs",
	},
	Blocklist: ssot.Attribute{
		Name:         "blocklist",
		Type:         ssot.AttrSet,
		Description:  "Specifies a list of package specs that are blocked.",
		Elem:         &ssot.Attribute{Type: ssot.AttrString},
		Min:          new(1),
		OptionalInDb: true,
		CustomParser: "parsePackagesPolicyPackageSpecs",
	},
	AdditionalCreationBlocklist: ssot.Attribute{
		Name:         "additional_creation_blocklist",
		Type:         ssot.AttrSet,
		Description:  "Specifies a list of package specs that are blocked at creation time.",
		Elem:         &ssot.Attribute{Type: ssot.AttrString},
		Min:          new(1),
		OptionalInDb: true,
		CustomParser: "parsePackagesPolicyPackageSpecs",
	},
	Comment: ssot.Attribute{
		Name:         "comment",
		Type:         ssot.AttrString,
		Description:  "Specifies a comment for the packages policy.",
		OptionalInDb: true,
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:          ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:  ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:    ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Kind:          ssot.Attribute{Name: "kind", Type: ssot.AttrString, Readonly: true},
	Owner:         ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	OwnerRoleType: ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, Readonly: true},
	Options:       ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true},
	Language:      ssot.Attribute{Name: "language", Type: ssot.AttrString, Readonly: true},
}

var packagesPolicyLanguagePython = ssot.Attribute{
	Name:      "language_python",
	SqlOnly:   true,
	CreateSql: ssot.StaticSQL("languagePython", "LANGUAGE PYTHON"),
}

var PackagesPolicy = ssot.Object{
	Name:                "PackagesPolicy",
	NamePlural:          "PackagesPolicies",
	DescribeFailRead:    true,
	IdType:              "SchemaObjectIdentifier",
	SupportsRenameTo:    true,
	PreviewFeature:      true,
	ResourceDescription: "Resource used to manage packages policies. For more information, check [packages policy documentation](https://docs.snowflake.com/en/developer-guide/udf/python/packages-policy).",
	// The generated describe_output computed-if skips sets, so a change of a package spec list is listed in the extension.
	AdditionalCustomizeDiffs: []ssot.CustomizeDiffFunc{
		"packagesPolicyDescribeOutputComputedIfSpecsChanged",
	},
	Generators: []ssot.GeneratorOption{
		ssot.WithDataSource(ssot.DataSourceInProductionProvider()),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		// The data source keeps limit, although Snowflake applies LIMIT before LIKE and STARTS WITH, so a filtered data
		// source with limit can return fewer matching policies than exist.
		ssot.WithAllGenerators(),
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkAlter(),
			ssot.SdkDrop(),
			ssot.SdkShow(
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalIn(),
				ssot.SdkShowOptionalStartsWith(),
				ssot.SdkShowOptionalLimit(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDIn),
			),
			ssot.SdkDescribe(
				ssot.SdkDescribePlainOnlyField("DatabaseName", "string"),
				ssot.SdkDescribePlainOnlyField("SchemaName", "string"),
				ssot.SdkDescribeDetailsFromIdentifier(),
			),
		),
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.ExtCall()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithSetDescribeOutput(ssot.Generated()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithHandleExternalChangesInDescribe(ssot.ExtCall()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	ImportPermissiveModeInExt: true,
	Attributes: []ssot.Attribute{
		PackagesPolicyAttrs.Allowlist,
		PackagesPolicyAttrs.Blocklist,
		PackagesPolicyAttrs.AdditionalCreationBlocklist,
		PackagesPolicyAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&packagesPolicyLanguagePython,
			&PackagesPolicyAttrs.Allowlist,
			&PackagesPolicyAttrs.Blocklist,
			&PackagesPolicyAttrs.AdditionalCreationBlocklist,
			&PackagesPolicyAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				&PackagesPolicyAttrs.Allowlist,
				&PackagesPolicyAttrs.Blocklist,
				&PackagesPolicyAttrs.AdditionalCreationBlocklist,
				&PackagesPolicyAttrs.Comment,
			),
			ssot.AlterUnset(
				&PackagesPolicyAttrs.Allowlist,
				&PackagesPolicyAttrs.Blocklist,
				&PackagesPolicyAttrs.AdditionalCreationBlocklist,
				&PackagesPolicyAttrs.Comment,
			),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&PackagesPolicyAttrs.CreatedOn,
			&PackagesPolicyAttrs.Name,
			&PackagesPolicyAttrs.DatabaseName,
			&PackagesPolicyAttrs.SchemaName,
			&PackagesPolicyAttrs.Kind,
			&PackagesPolicyAttrs.Owner,
			&PackagesPolicyAttrs.Comment,
			&PackagesPolicyAttrs.OwnerRoleType,
			&PackagesPolicyAttrs.Options,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&PackagesPolicyAttrs.CreatedOn,
			&PackagesPolicyAttrs.Name,
			&PackagesPolicyAttrs.Language,
			&PackagesPolicyAttrs.Allowlist,
			&PackagesPolicyAttrs.Blocklist,
			&PackagesPolicyAttrs.AdditionalCreationBlocklist,
			&PackagesPolicyAttrs.Comment,
		},
	},
}
