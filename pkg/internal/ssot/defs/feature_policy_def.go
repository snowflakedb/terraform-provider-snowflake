package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// FeaturePolicyObjectType is the BLOCKED_OBJECT_TYPES_FOR_CREATION list. The values are the plural forms that DESCRIBE returns.
var FeaturePolicyObjectType = ssot.NewEnum(
	"FeaturePolicyObjectType", "FeaturePolicyObjectTypes",
	"AGENTS",
	"APPLICATION_SERVICES",
	"ARTIFACT_REPOSITORIES",
	"COMPUTE_POOLS",
	"CORTEX_SEARCH_SERVICES",
	"DATABASES",
	"DYNAMIC_TABLES",
	"FILE_FORMATS",
	"FUNCTIONS",
	"GIT_REPOSITORIES",
	"ICEBERG_TABLES",
	"MATERIALIZED_VIEWS",
	"MCP_SERVERS",
	"PROCEDURES",
	"SCHEMAS",
	"SECRETS",
	"STAGES",
	"TABLES",
	"TASKS",
	"VIEWS",
	"WAREHOUSES",
	"WORKSPACES",
).
	WithAliases("AGENTS", "AGENT").
	WithAliases("APPLICATION_SERVICES", "APPLICATION_SERVICE").
	WithAliases("ARTIFACT_REPOSITORIES", "ARTIFACT_REPOSITORY").
	WithAliases("COMPUTE_POOLS", "COMPUTE_POOL").
	WithAliases("CORTEX_SEARCH_SERVICES", "CORTEX_SEARCH_SERVICE").
	WithAliases("DATABASES", "DATABASE").
	WithAliases("DYNAMIC_TABLES", "DYNAMIC_TABLE").
	WithAliases("FILE_FORMATS", "FILE_FORMAT").
	WithAliases("FUNCTIONS", "FUNCTION").
	WithAliases("GIT_REPOSITORIES", "GIT_REPOSITORY").
	WithAliases("ICEBERG_TABLES", "ICEBERG_TABLE").
	WithAliases("MATERIALIZED_VIEWS", "MATERIALIZED_VIEW").
	WithAliases("MCP_SERVERS", "MCP_SERVER").
	WithAliases("PROCEDURES", "PROCEDURE").
	WithAliases("SCHEMAS", "SCHEMA").
	WithAliases("SECRETS", "SECRET").
	WithAliases("STAGES", "STAGE").
	WithAliases("TABLES", "TABLE").
	WithAliases("TASKS", "TASK").
	WithAliases("VIEWS", "VIEW").
	WithAliases("WAREHOUSES", "WAREHOUSE").
	WithAliases("WORKSPACES", "WORKSPACE")

// FeaturePolicyAttrs holds reusable feature policy fields.
//
//   - DESCRIBE returns every type in its plural form, sorted and joined with commas. The pages list APPLICATION_SERVICE,
//     ARTIFACT_REPOSITORY, GIT_REPOSITORY, SCHEMA, SECRET, and WORKSPACE in the singular.
//   - The pages show unquoted types, but an unquoted TABLE or SCHEMA is a syntax error, so the SDK quotes every type.
//   - DESCRIBE returns policy_definition with the spaces that the SDK writes between $$ and the body, so the SDK returns it normalized.
//   - The DESCRIBE page example omits the policy_definition row.
//   - SHOW accepts STARTS WITH and LIMIT after IN. The SHOW page omits both. LIMIT ... FROM ignores FROM.
//   - DROP accepts IF EXISTS. The DROP page omits it.
//   - ALTER ... SET with only AS $$ <yaml-body> $$ is a syntax error. The ALTER page allows it, so the SDK sends the body with ALTER ... AS.
//   - UNSET needs commas between the properties. The ALTER page shows none.
var FeaturePolicyAttrs = struct {
	BlockedObjectTypesForCreation ssot.Attribute
	Comment                       ssot.Attribute
	PolicyDefinition              ssot.Attribute
	CreatedOn                     ssot.Attribute
	Name                          ssot.Attribute
	DatabaseName                  ssot.Attribute
	SchemaName                    ssot.Attribute
	Kind                          ssot.Attribute
	Owner                         ssot.Attribute
	OwnerRoleType                 ssot.Attribute
	Options                       ssot.Attribute
	Property                      ssot.Attribute
	PropertyValue                 ssot.Attribute
}{
	BlockedObjectTypesForCreation: ssot.Attribute{
		Name:          "blocked_object_types_for_creation",
		UpdateMapping: ssot.SetValueUpdate("toFeaturePolicyBlockedObjectTypesForCreation"),
		Type:          ssot.AttrSet,
		Description:   "Specifies the object types that can't be created.",
		Elem:          &ssot.Attribute{Type: ssot.AttrEnum, Enum: FeaturePolicyObjectType},
	},
	Comment: ssot.Attribute{
		Name:        "comment",
		Type:        ssot.AttrString,
		Description: "Specifies a comment for the feature policy.",
	},
	PolicyDefinition: ssot.Attribute{
		Name:          "policy_definition",
		Type:          ssot.AttrString,
		Description:   "Specifies the YAML body that defines the conditional creation rules of the feature policy. The body is compared as parsed YAML, so formatting differences and key order do not cause diffs.",
		DiffSuppress:  ssot.SuppressNormalized.WithKey("sdk.NormalizeFeaturePolicyDefinition"),
		SkipUpdate:    true,
		CreateMapping: ssot.AttributeMappedValueCreate("toFeaturePolicyPolicyDefinition"),
		CreateSql:     ssot.WrapString(ssot.SQLBefore("as", "AS $$"), ssot.SQLAfter("closeAs", "$$")),
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true, DescribeString: true},
	Name:          ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:  ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:    ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Kind:          ssot.Attribute{Name: "kind", Type: ssot.AttrString, Readonly: true},
	Owner:         ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	OwnerRoleType: ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, Readonly: true},
	Options:       ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true},
	Property:      ssot.Attribute{Name: "property", Type: ssot.AttrString, Readonly: true},
	PropertyValue: ssot.Attribute{Name: "value", Type: ssot.AttrString, Readonly: true, OptionalInDb: true},
}

// FeaturePolicyAlterPolicyDefinition is ALTER FEATURE POLICY <name> AS $$ <yaml-body> $$.
var FeaturePolicyAlterPolicyDefinition = ssot.Attribute{
	Name:      "alter_policy_definition",
	Type:      ssot.AttrObject,
	SqlOnly:   true,
	CreateSql: ssot.ObjectParameter(),
	Children: []ssot.Attribute{
		{
			Name:      "policy_definition",
			Type:      ssot.AttrString,
			Required:  true,
			SqlOnly:   true,
			CreateSql: ssot.WrapString(ssot.SQLBefore("as", "AS $$"), ssot.SQLAfter("closeAs", "$$")),
		},
	},
}

var FeaturePolicy = ssot.Object{
	Name:             "FeaturePolicy",
	NamePlural:       "FeaturePolicies",
	DescribeFailRead: true,
	IdType:           "SchemaObjectIdentifier",
	SupportsRenameTo: true,
	Generators: []ssot.GeneratorOption{
		ssot.WithObjectAssert(
			ssot.ObjectAssertShow(),
			ssot.ObjectAssertDescribe(),
		),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithResource(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkAlter(),
			ssot.SdkDrop(),
			ssot.SdkShow(
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedIn(),
				ssot.SdkShowOptionalStartsWith(),
				ssot.SdkShowOptionalLimit(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDLike, ssot.SdkShowByIDExtendedIn),
			),
			ssot.SdkDescribe(
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-feature-policy"),
				ssot.SdkDescribeDetails(
					ssot.SdkDescribeDetailsMethod(),
					ssot.SdkDescribeDetailsParseIgnoreUnknown(),
					ssot.SdkDescribeDetailsParse(
						ssot.DescribeProperty(&FeaturePolicyAttrs.CreatedOn, "created_on"),
						ssot.DescribeProperty(&FeaturePolicyAttrs.Name, "name"),
						ssot.DescribeProperty(&FeaturePolicyAttrs.Owner, "owner"),
						ssot.DescribeProperty(&FeaturePolicyAttrs.OwnerRoleType, "owner_role_type"),
						ssot.DescribeProperty(&FeaturePolicyAttrs.Comment, "comment"),
						ssot.DescribePropertyParsed(&FeaturePolicyAttrs.BlockedObjectTypesForCreation, "blocked_object_types_for_creation"),
						ssot.DescribePropertyParsed(&FeaturePolicyAttrs.PolicyDefinition, "policy_definition"),
					),
				),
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
		ssot.WithDescribeInSdk(ssot.ExtCall()),
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithSetDescribeOutput(ssot.ExtCall()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithBeforeAlter(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Validations: []ssot.Validation{
		ssot.AtLeastOneOf(FeaturePolicyAttrs.BlockedObjectTypesForCreation, FeaturePolicyAttrs.PolicyDefinition),
	},
	Attributes: []ssot.Attribute{
		FeaturePolicyAttrs.BlockedObjectTypesForCreation,
		FeaturePolicyAttrs.Comment,
		FeaturePolicyAttrs.PolicyDefinition,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&FeaturePolicyAttrs.BlockedObjectTypesForCreation,
			&FeaturePolicyAttrs.Comment,
			&FeaturePolicyAttrs.PolicyDefinition,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSetTags(),
			ssot.AlterUnsetTags(),
			ssot.AlterKeywordBlock("SetPolicyDefinition", "", &FeaturePolicyAlterPolicyDefinition),
			ssot.AlterSet(
				&FeaturePolicyAttrs.BlockedObjectTypesForCreation,
				&FeaturePolicyAttrs.Comment,
			),
			ssot.AlterUnset(
				&FeaturePolicyAttrs.BlockedObjectTypesForCreation,
				&FeaturePolicyAttrs.Comment,
				&FeaturePolicyAttrs.PolicyDefinition,
			),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&FeaturePolicyAttrs.CreatedOn,
			&FeaturePolicyAttrs.Name,
			&FeaturePolicyAttrs.DatabaseName,
			&FeaturePolicyAttrs.SchemaName,
			&FeaturePolicyAttrs.Kind,
			&FeaturePolicyAttrs.Owner,
			&FeaturePolicyAttrs.Comment,
			&FeaturePolicyAttrs.OwnerRoleType,
			&FeaturePolicyAttrs.Options,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&FeaturePolicyAttrs.Property,
			&FeaturePolicyAttrs.PropertyValue,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&FeaturePolicyAttrs.CreatedOn,
			&FeaturePolicyAttrs.Name,
			&FeaturePolicyAttrs.Owner,
			&FeaturePolicyAttrs.OwnerRoleType,
			&FeaturePolicyAttrs.Comment,
			&FeaturePolicyAttrs.BlockedObjectTypesForCreation,
			&FeaturePolicyAttrs.PolicyDefinition,
		},
	},
}
