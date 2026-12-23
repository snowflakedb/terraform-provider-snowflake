package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// DataMovementPolicyAttrs holds reusable data movement policy fields.
//
// Checked against create-data-movement-policy, alter-data-movement-policy, drop-data-movement-policy,
// show-data-movement-policies, desc-data-movement-policy, and the data movement policies user guide. A probe on 2026-11-24
// checked every clause below against Snowflake.
//
// SHOW returned created_on, name, database_name, schema_name, kind, owner, comment, owner_role_type, options. The SHOW page
// lists neither kind (always DATA_MOVEMENT_POLICY) nor options (always an empty string). comment is an empty string when unset.
// SHOW accepts STARTS WITH, LIMIT, and LIMIT ... FROM after IN, and they are applied. The SHOW page omits them. SHOW TERSE
// returns the same columns and is not used. IN APPLICATION is accepted by the parser but is not on the SHOW page, so it is
// not offered.
//
// The DESCRIBE page is desc-data-movement-policy, not describe-data-movement-policy, so the SdkDescribeDoc is set.
// The DESCRIBE page lists the columns created_on, name, enforce_rules (ARRAY), alert_rules (ARRAY), and comment.
// DESCRIBE returns none of them. It returns property rows with the columns name and value: ENFORCE_RULES and ALERT_RULES
// with the rule names joined by ", ", and COMMENT. A row is missing when its list is empty or the comment is unset.
// The rule names are not qualified, even for a rule in another schema. ParseDataMovementPolicyDescribed is hand-written,
// because the generated parse reads the property name from a column named property.
//
// ALTER accepts UNSET ENFORCE_RULES and UNSET ALERT_RULES, which empty the list, and several of COMMENT, ENFORCE_RULES, and
// ALERT_RULES in one UNSET. The ALTER page lists only UNSET COMMENT. SET accepts ENFORCE_RULES, ALERT_RULES, and COMMENT in one
// statement, and ADD and REMOVE accept both lists in one statement. The ALTER page shows one property per statement.
//
// CREATE and ALTER reject TAG, WITH TAG, SET TAG, and UNSET TAG. SYSTEM$GET_TAG returns "Object tagging not supported for
// object type DATA_MOVEMENT_POLICY". None of the pages mention tags. The pages show no parameters.
//
// A rule name that is not qualified is resolved in the schema of the session, not the schema of the policy. The SDK sends
// fully qualified rule names. GET_DDL also returns the rule names unqualified.
//
// ENFORCE_RULES and ALERT_RULES upper-case every part of a rule name, even a quoted one. A rule whose database, schema, or
// name has lower-case letters fails with error 002003 in CREATE, ALTER SET, and ALTER ADD. IDENTIFIER() is rejected with
// error 001008, and a string literal is upper-cased the same way. None of the pages mention it.
// The "rule names:" tests in TestInt_DataMovementPolicies prove it.
//
// ALTER, DESCRIBE, and DROP of a missing policy fail with error 002003, and the message names the object type POLICY, not
// DATA MOVEMENT POLICY. ALTER IF EXISTS and DROP IF EXISTS of a missing policy succeed.
var DataMovementPolicyAttrs = struct {
	EnforceRules         ssot.Attribute
	AlertRules           ssot.Attribute
	Comment              ssot.Attribute
	CreatedOn            ssot.Attribute
	Name                 ssot.Attribute
	DatabaseName         ssot.Attribute
	SchemaName           ssot.Attribute
	Kind                 ssot.Attribute
	Owner                ssot.Attribute
	OwnerRoleType        ssot.Attribute
	Options              ssot.Attribute
	DescribeEnforceRules ssot.Attribute
	DescribeAlertRules   ssot.Attribute
	PropertyValue        ssot.Attribute
}{
	EnforceRules: ssot.Attribute{
		Name:          "enforce_rules",
		Type:          ssot.AttrSet,
		Description:   "Specifies the fully qualified names of the data movement rules that block a data movement operation when the operation matches a rule.",
		Elem:          &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"},
		UpdateMapping: ssot.SetValueUpdate("toDataMovementPolicyEnforceRules"),
	},
	AlertRules: ssot.Attribute{
		Name:          "alert_rules",
		Type:          ssot.AttrSet,
		Description:   "Specifies the fully qualified names of the data movement rules that allow a data movement operation and generate an alert when the operation matches a rule.",
		Elem:          &ssot.Attribute{Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier"},
		UpdateMapping: ssot.SetValueUpdate("toDataMovementPolicyAlertRules"),
	},
	Comment: ssot.Attribute{
		Name:        "comment",
		Type:        ssot.AttrString,
		Description: "Specifies a comment for the data movement policy.",
	},
	CreatedOn:     ssot.Attribute{Name: "created_on", Type: ssot.AttrTime, Readonly: true},
	Name:          ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:  ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	SchemaName:    ssot.Attribute{Name: "schema_name", Type: ssot.AttrString, Readonly: true},
	Kind:          ssot.Attribute{Name: "kind", Type: ssot.AttrString, Readonly: true},
	Owner:         ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	OwnerRoleType: ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, Readonly: true},
	Options:       ssot.Attribute{Name: "options", Type: ssot.AttrString, Readonly: true},
	DescribeEnforceRules: ssot.Attribute{
		Name: "describe_enforce_rules", ShowName: "enforce_rules", Type: ssot.AttrList, Readonly: true,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	},
	DescribeAlertRules: ssot.Attribute{
		Name: "describe_alert_rules", ShowName: "alert_rules", Type: ssot.AttrList, Readonly: true,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	},
	PropertyValue: ssot.Attribute{Name: "value", Type: ssot.AttrString, Readonly: true},
}

var (
	dataMovementPolicyAdd = ssot.Attribute{
		Name:        "add",
		Type:        ssot.AttrObject,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(),
		Validations: []ssot.Validation{ssot.AtLeastOneOf()},
		Children: []ssot.Attribute{
			DataMovementPolicyAttrs.EnforceRules,
			DataMovementPolicyAttrs.AlertRules,
		},
	}
	dataMovementPolicyRemove = ssot.Attribute{
		Name:        "remove",
		Type:        ssot.AttrObject,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(),
		Validations: []ssot.Validation{ssot.AtLeastOneOf()},
		Children: []ssot.Attribute{
			DataMovementPolicyAttrs.EnforceRules,
			DataMovementPolicyAttrs.AlertRules,
		},
	}
)

var DataMovementPolicy = ssot.Object{
	Name:                "DataMovementPolicy",
	NamePlural:          "DataMovementPolicies",
	DescribeFailRead:    true,
	IdType:              "SchemaObjectIdentifier",
	SupportsRenameTo:    true,
	PreviewFeature:      true,
	ResourceDescription: "Resource used to manage data movement policies. For more information, check [data movement policy documentation](https://docs.snowflake.com/en/user-guide/data-movement-policies).",
	Generators: []ssot.GeneratorOption{
		ssot.WithObjectParametersAssert(),
		ssot.WithResourceParametersAssert(),
		ssot.WithObjectAssert(
			ssot.ObjectAssertShow(),
			ssot.ObjectAssertDescribe(),
		),
		ssot.WithSchema(
			ssot.SchemaShow(),
			ssot.SchemaDescribe(),
		),
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithDataSource(ssot.DataSourceInProductionProvider()),
		ssot.WithDataSourceModel(),
		ssot.WithModel(),
		ssot.WithResourceAssert(),
		ssot.WithShowOutputAssert(
			ssot.ShowOutputShow(),
			ssot.ShowOutputDescribe(),
		),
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
				ssot.SdkDescribeDoc("https://docs.snowflake.com/en/sql-reference/sql/desc-data-movement-policy"),
				ssot.SdkDescribeDetails(ssot.SdkDescribeDetailsMethod()),
			),
		),
	},
	// DESCRIBE is a property list, so Read calls DescribeDetails in the ext. The rule lists are kept from config, because
	// DESCRIBE returns rule names without database and schema. The describe output ext compares the names to detect drift.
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
		ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	Attributes: []ssot.Attribute{
		DataMovementPolicyAttrs.EnforceRules,
		DataMovementPolicyAttrs.AlertRules,
		DataMovementPolicyAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&DataMovementPolicyAttrs.EnforceRules,
			&DataMovementPolicyAttrs.AlertRules,
			&DataMovementPolicyAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{
		Clauses: []ssot.AlterClause{
			ssot.AlterRenameTo(),
			ssot.AlterSet(
				&DataMovementPolicyAttrs.EnforceRules,
				&DataMovementPolicyAttrs.AlertRules,
				&DataMovementPolicyAttrs.Comment,
			),
			ssot.AlterKeywordBlock("Add", "ADD", &dataMovementPolicyAdd),
			ssot.AlterKeywordBlock("Remove", "REMOVE", &dataMovementPolicyRemove),
			ssot.AlterUnset(
				&DataMovementPolicyAttrs.EnforceRules,
				&DataMovementPolicyAttrs.AlertRules,
				&DataMovementPolicyAttrs.Comment,
			),
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DataMovementPolicyAttrs.CreatedOn,
			&DataMovementPolicyAttrs.Name,
			&DataMovementPolicyAttrs.DatabaseName,
			&DataMovementPolicyAttrs.SchemaName,
			&DataMovementPolicyAttrs.Kind,
			&DataMovementPolicyAttrs.Owner,
			&DataMovementPolicyAttrs.Comment,
			&DataMovementPolicyAttrs.OwnerRoleType,
			&DataMovementPolicyAttrs.Options,
		},
	},
	DescribeRows: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DataMovementPolicyAttrs.Name,
			&DataMovementPolicyAttrs.PropertyValue,
		},
	},
	Describe: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DataMovementPolicyAttrs.DescribeEnforceRules,
			&DataMovementPolicyAttrs.DescribeAlertRules,
			&DataMovementPolicyAttrs.Comment,
		},
	},
}
