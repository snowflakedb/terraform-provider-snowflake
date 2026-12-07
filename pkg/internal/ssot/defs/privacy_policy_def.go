package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// PrivacyPolicyAttrs holds reusable privacy policy fields.
//
//   - The ALTER page lists SET TAG and UNSET TAG, but Snowflake rejects both with "Unsupported feature 'ALTER SET/UNSET TAG for
//     Privacy policy'". CREATE rejects TAG and WITH TAG.
//   - The ALTER page allows several properties in one SET, but Snowflake rejects BODY and COMMENT in one SET, in either order.
//   - SHOW accepts STARTS WITH and LIMIT after IN, which the SHOW page omits. LIMIT ... FROM is accepted, but FROM is ignored.
//   - SHOW ... IN APPLICATION PACKAGE <package> finds a policy created in a schema of that package, as IN DATABASE and IN ACCOUNT do. The SHOW page omits it.
//   - SHOW ... IN APPLICATION <application> is accepted, and the SHOW page omits it. An unknown application is rejected with "does not exist or not authorized", not with a syntax error.
//     Both are offered through the extended IN, because no IN variant leaves them out.
//   - SHOW ... ON ACCOUNT, ON APPLICATION, ON DATABASE, ON SCHEMA, and ON APPLICATION PACKAGE are all syntax errors, so there is no ON clause and no set_on column.
//   - DROP accepts IF EXISTS, which the DROP page omits.
var PrivacyPolicyAttrs = struct {
	Body          ssot.Attribute
	Comment       ssot.Attribute
	CreatedOn     ssot.Attribute
	Name          ssot.Attribute
	DatabaseName  ssot.Attribute
	SchemaName    ssot.Attribute
	Kind          ssot.Attribute
	Owner         ssot.Attribute
	OwnerRoleType ssot.Attribute
	Options       ssot.Attribute
	Signature     ssot.Attribute
	ReturnType    ssot.Attribute
}{
	Body: ssot.Attribute{
		Name:         "body",
		Type:         ssot.AttrString,
		Required:     true,
		Description:  "SQL expression that determines whether the privacy policy returns a privacy budget, and if it does, which one. The expression must call PRIVACY_BUDGET or NO_PRIVACY_POLICY.",
		DiffSuppress: ssot.SuppressStatement,
		CreateSql:    ssot.StringParameter(ssot.Sql("AS () RETURNS PRIVACY_BUDGET ->"), ssot.NoEquals(), ssot.NoQuotes(), ssot.Required(), ssot.FieldName("Body")),
		SetSql:       ssot.StringParameter(ssot.Sql("BODY ->"), ssot.NoEquals(), ssot.NoQuotes(), ssot.FieldName("SetBody")),
	},
	Comment: ssot.Attribute{
		Name:        "comment",
		Type:        ssot.AttrString,
		Description: "Specifies a comment for the privacy policy.",
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:          ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:  ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:    ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Kind:          ssot.Attribute{Name: "kind", Type: ssot.AttrString, Readonly: true},
	Owner:         ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	OwnerRoleType: ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, Readonly: true},
	Options:       ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true},
	Signature:     ssot.Attribute{Name: "signature", Type: ssot.AttrString, Readonly: true},
	ReturnType:    ssot.Attribute{Name: "return_type", Type: ssot.AttrString, Readonly: true},
}

var PrivacyPolicy = ssot.Object{
	Name:             "PrivacyPolicy",
	NamePlural:       "PrivacyPolicies",
	DescribeFailRead: true,
	IdType:           "SchemaObjectIdentifier",
	SupportsRenameTo: true,
	Generators: []ssot.GeneratorOption{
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
				ssot.SdkDescribePlainOnlyField("DatabaseName", "string"),
				ssot.SdkDescribePlainOnlyField("SchemaName", "string"),
				ssot.SdkDescribeDetailsFromIdentifier(),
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
		ssot.WithConstructor(ssot.Generated()),
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Generated()),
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
		PrivacyPolicyAttrs.Body,
		PrivacyPolicyAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&PrivacyPolicyAttrs.Body,
			&PrivacyPolicyAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				ssot.AlterGroup("Body", &PrivacyPolicyAttrs.Body),
				ssot.AlterGroup(ssot.MainAlterGroup, &PrivacyPolicyAttrs.Comment),
			),
			ssot.AlterUnset(&PrivacyPolicyAttrs.Comment),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&PrivacyPolicyAttrs.CreatedOn,
			&PrivacyPolicyAttrs.Name,
			&PrivacyPolicyAttrs.DatabaseName,
			&PrivacyPolicyAttrs.SchemaName,
			&PrivacyPolicyAttrs.Kind,
			&PrivacyPolicyAttrs.Owner,
			&PrivacyPolicyAttrs.Comment,
			&PrivacyPolicyAttrs.OwnerRoleType,
			&PrivacyPolicyAttrs.Options,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&PrivacyPolicyAttrs.Name,
			&PrivacyPolicyAttrs.Signature,
			&PrivacyPolicyAttrs.ReturnType,
			&PrivacyPolicyAttrs.Body,
		},
	},
}
