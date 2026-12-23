package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// IngressPolicyAttrs holds reusable ingress policy fields.
//
//   - CREATE accepts a policy without AS $$ <yaml-body> $$, but the policy is not usable then: DESCRIBE and ALTER report that it does not exist. The CREATE page makes the body required, and the SDK does too.
//   - The body is rejected when its first line follows "AS $$ " (a space after the opening $$) on the same line, because that
//     indents only the first line (for example "Ingress policy must specify at least one condition"). The SDK writes
//     AS $$<body>$$ with no spaces, which Snowflake accepts. The same holds for ALTER ... AS.
//   - DESCRIBE returns policy_definition exactly as it was sent, including the spaces that the SDK writes around it, so the SDK returns it normalized.
//   - DESCRIBE returns the rows NAME, OWNER, COMMENT, and POLICY_DEFINITION, with the extra columns default and description. The DESCRIBE page also lists CREATED_ON and OWNER_ROLE_TYPE, which Snowflake does not return. A property name is upper case. COMMENT is null when unset.
//   - SHOW accepts LIKE, IN, STARTS WITH, and LIMIT. LIMIT ... FROM and TERSE are accepted and ignored. SHOW returns options (always empty), which is not described for ingress policy. SHOW ... ON ACCOUNT | USER is not supported by the SDK.
//   - DROP and ALTER accept IF EXISTS. The DROP page omits it.
//   - ALTER accepts SET COMMENT, UNSET COMMENT, and AS. RENAME TO, SET TAG, UNSET POLICY_DEFINITION, and an empty body are rejected. CREATE does not accept TAG. COMMENT after AS $$ ... $$ is a syntax error.
//   - ALTER, DESCRIBE, and DROP of a missing policy fail with error 002003.
var IngressPolicyAttrs = struct {
	Comment          ssot.Attribute
	PolicyDefinition ssot.Attribute
	CreatedOn        ssot.Attribute
	Name             ssot.Attribute
	DatabaseName     ssot.Attribute
	SchemaName       ssot.Attribute
	Kind             ssot.Attribute
	Owner            ssot.Attribute
	OwnerRoleType    ssot.Attribute
	Options          ssot.Attribute
	Property         ssot.Attribute
	PropertyValue    ssot.Attribute
}{
	Comment: ssot.Attribute{
		Name:        "comment",
		Type:        ssot.AttrString,
		Description: "Specifies a comment for the ingress policy.",
	},
	PolicyDefinition: ssot.Attribute{
		Name:         "policy_definition",
		Type:         ssot.AttrString,
		Required:     true,
		Description:  "Specifies the YAML body that defines the conditions and actions of the ingress policy. The body is compared as parsed YAML, so formatting differences and key order do not cause diffs.",
		DiffSuppress: ssot.SuppressNormalized.WithKey("sdk.NormalizePolicyYamlDefinition"),
		SkipUpdate:   true,
		CreateSql:    ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.DoubleDollarQuotes(), ssot.Required(), ssot.FieldName("PolicyDefinition")),
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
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

// IngressPolicyAlterPolicyDefinition is ALTER INGRESS POLICY <name> AS $$ <yaml-body> $$.
var IngressPolicyAlterPolicyDefinition = ssot.Attribute{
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
			CreateSql: ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.DoubleDollarQuotes(), ssot.Required(), ssot.FieldName("PolicyDefinition")),
		},
	},
}

var IngressPolicy = ssot.Object{
	Name:             "IngressPolicy",
	NamePlural:       "IngressPolicies",
	DescribeFailRead: true,
	IdType:           "SchemaObjectIdentifier",
	PreviewFeature:   true,
	Generators: []ssot.GeneratorOption{
		ssot.WithDataSource(ssot.DataSourceInProductionProvider()),
		ssot.WithAllGenerators(
			ssot.WithModel(ssot.ModelMultiline(&IngressPolicyAttrs.PolicyDefinition)),
		),
		ssot.WithSchema(ssot.SchemaShow(), ssot.SchemaDescribe()),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithModel(ssot.ModelMultiline(&IngressPolicyAttrs.PolicyDefinition)),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(ssot.ShowOutputShow(), ssot.ShowOutputDescribe()),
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
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-ingress-policy"),
				ssot.SdkDescribeDetails(
					ssot.SdkDescribeDetailsMethod(),
					ssot.SdkDescribeDetailsParseIgnoreUnknown(),
					ssot.SdkDescribeDetailsParse(
						ssot.DescribeProperty(&IngressPolicyAttrs.Name, "NAME"),
						ssot.DescribeProperty(&IngressPolicyAttrs.Owner, "OWNER"),
						ssot.DescribeProperty(&IngressPolicyAttrs.Comment, "COMMENT"),
						ssot.DescribePropertyParsed(&IngressPolicyAttrs.PolicyDefinition, "POLICY_DEFINITION"),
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
		ssot.WithBeforeAlter(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithHandleExternalChanges(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		IngressPolicyAttrs.Comment,
		IngressPolicyAttrs.PolicyDefinition,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&IngressPolicyAttrs.Comment,
			&IngressPolicyAttrs.PolicyDefinition,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterSet(
				&IngressPolicyAttrs.Comment,
			),
			ssot.AlterUnset(
				&IngressPolicyAttrs.Comment,
			),
			ssot.AlterKeywordBlock("SetPolicyDefinition", "", &IngressPolicyAlterPolicyDefinition),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&IngressPolicyAttrs.CreatedOn,
			&IngressPolicyAttrs.Name,
			&IngressPolicyAttrs.DatabaseName,
			&IngressPolicyAttrs.SchemaName,
			&IngressPolicyAttrs.Kind,
			&IngressPolicyAttrs.Owner,
			&IngressPolicyAttrs.Comment,
			&IngressPolicyAttrs.OwnerRoleType,
			&IngressPolicyAttrs.Options,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&IngressPolicyAttrs.Property,
			&IngressPolicyAttrs.PropertyValue,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&IngressPolicyAttrs.Name,
			&IngressPolicyAttrs.Owner,
			&IngressPolicyAttrs.Comment,
			&IngressPolicyAttrs.PolicyDefinition,
		},
	},
}
