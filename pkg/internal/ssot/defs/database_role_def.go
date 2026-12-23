package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// DatabaseRoleAttrs holds the database role fields that CREATE, ALTER, and SHOW reuse.
//
// The SHOW columns keep the types of the former handwritten SDK definition, so
// the migration does not change sdk.DatabaseRole or the resource show_output: created_on stays a string, and is_default,
// is_current, and is_inherited are nullable 'Y'/'N' text mapped to a plain bool.
var DatabaseRoleAttrs = struct {
	Comment                ssot.Attribute
	CreatedOn              ssot.Attribute
	Name                   ssot.Attribute
	DatabaseName           ssot.Attribute
	IsDefault              ssot.Attribute
	IsCurrent              ssot.Attribute
	IsInherited            ssot.Attribute
	GrantedToRoles         ssot.Attribute
	GrantedToDatabaseRoles ssot.Attribute
	GrantedDatabaseRoles   ssot.Attribute
	Owner                  ssot.Attribute
	OwnerRoleType          ssot.Attribute
}{
	Comment: ssot.Attribute{
		Name:         "comment",
		Type:         ssot.AttrString,
		Description:  "Specifies a comment for the database role.",
		OptionalInDb: true,
	},
	CreatedOn:              ssot.Attribute{Name: "created_on", Type: ssot.AttrString, Readonly: true},
	Name:                   ssot.Attribute{Name: "name", Type: ssot.AttrString, Readonly: true},
	DatabaseName:           ssot.Attribute{Name: "database_name", Type: ssot.AttrString, Readonly: true},
	IsDefault:              ssot.Attribute{Name: "is_default", Type: ssot.AttrBool, StoredAsText: true, OptionalInDb: true, BoolTrueValue: "Y", Readonly: true},
	IsCurrent:              ssot.Attribute{Name: "is_current", Type: ssot.AttrBool, StoredAsText: true, OptionalInDb: true, BoolTrueValue: "Y", Readonly: true},
	IsInherited:            ssot.Attribute{Name: "is_inherited", Type: ssot.AttrBool, StoredAsText: true, OptionalInDb: true, BoolTrueValue: "Y", Readonly: true},
	GrantedToRoles:         ssot.Attribute{Name: "granted_to_roles", Type: ssot.AttrInt, Readonly: true},
	GrantedToDatabaseRoles: ssot.Attribute{Name: "granted_to_database_roles", Type: ssot.AttrInt, Readonly: true},
	GrantedDatabaseRoles:   ssot.Attribute{Name: "granted_database_roles", Type: ssot.AttrInt, Readonly: true},
	Owner:                  ssot.Attribute{Name: "owner", Type: ssot.AttrString, Readonly: true},
	OwnerRoleType:          ssot.Attribute{Name: "owner_role_type", Type: ssot.AttrString, OptionalInDb: true, Readonly: true},
}

var (
	databaseRoleKindOfRoleChildren = []ssot.Attribute{
		{
			Name:      "database_role_name",
			Type:      ssot.AttrIdentifier,
			SqlOnly:   true,
			CreateSql: ssot.IdentifierKeyword("DatabaseObjectIdentifier", ssot.Sql("DATABASE ROLE"), ssot.FieldName("DatabaseRoleName")),
		},
		{
			Name:      "account_role_name",
			Type:      ssot.AttrIdentifier,
			SqlOnly:   true,
			CreateSql: ssot.IdentifierKeyword("AccountObjectIdentifier", ssot.Sql("ROLE"), ssot.FieldName("AccountRoleName")),
		},
	}

	databaseRoleGrantTo = ssot.Attribute{
		Name:        "to",
		Type:        ssot.AttrObject,
		Required:    true,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(ssot.Sql("TO"), ssot.KeywordShape(), ssot.StructName("DatabaseRoleKindOfRole")),
		Children:    databaseRoleKindOfRoleChildren,
		Validations: []ssot.Validation{ssot.ExactlyOneOf()},
	}

	databaseRoleWithGrantOption = ssot.Attribute{
		Name:      "with_grant_option",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(ssot.Sql("WITH GRANT OPTION"), ssot.FieldName("WithGrantOption")),
	}

	databaseRoleGrantOptionFor = ssot.Attribute{
		Name:      "grant_option_for",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(ssot.Sql("GRANT OPTION FOR"), ssot.FieldName("GrantOptionFor")),
	}

	databaseRoleRevokeRestrict = ssot.Attribute{
		Name:      "restrict",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(),
	}

	databaseRoleRevokeCascade = ssot.Attribute{
		Name:      "cascade",
		Type:      ssot.AttrBool,
		SqlOnly:   true,
		CreateSql: ssot.BoolKeyword(),
	}

	databaseRoleRevokeFrom = ssot.Attribute{
		Name:        "from",
		Type:        ssot.AttrObject,
		Required:    true,
		SqlOnly:     true,
		CreateSql:   ssot.ObjectParameter(ssot.Sql("FROM"), ssot.KeywordShape(), ssot.StructName("DatabaseRoleKindOfRole")),
		Children:    databaseRoleKindOfRoleChildren,
		Validations: []ssot.Validation{ssot.ExactlyOneOf()},
	}
)

// DatabaseRole defines the database role object and its SDK interface from SSoT.
//
// Checked against create-database-role, alter-database-role, drop-database-role, show-database-roles,
// grant-database-role, revoke-database-role, grant-database-role-share, and revoke-database-role-share.
//
// CREATE OR ALTER DATABASE ROLE is documented. It is never added, because our resources do not use CREATE OR ALTER.
//
// GRANT DATABASE ROLE omits TO USER and TO APPLICATION, and REVOKE DATABASE ROLE omits FROM APPLICATION, matching the
// former handwritten SDK definition. RESTRICT and CASCADE conflict, which the ext validation checks.
//
// SHOW DATABASE ROLES documents no column list. The columns are the ones of the handwritten SDK definition, kept as they
// are so the stable resource does not change. An uncommitted probe confirmed the same 11 columns in the same order.
// created_on is TIMESTAMP_LTZ in Snowflake and stays a string, as in the handwritten definition. A role without a
// comment returns an empty comment, not NULL.
//
// The page also does not show LIKE, which the SDK and ShowByID use. The probe showed that LIKE before IN DATABASE and
// LIMIT ... FROM are applied, not only accepted: each filtered a database with two roles to the expected row, and a LIKE
// that matches nothing returned no rows. STARTS WITH and SHOW TERSE are rejected, so they are not added.
//
// TODO(SNOW-4638641): SHOW DATABASE ROLES does not return the database, which is a missing feature in Snowflake.
// database_name is a plain-only SHOW field, and the generated ShowByID copies it from the identifier
// (SdkShowByIDFromIdentifier). Show leaves it empty. Make it a SHOW column when Snowflake returns it.
//
// SHOW DATABASE ROLES requires IN DATABASE. A database role is a database-level object like a schema, so the SDK has the
// optional IN without a schema level, and the ext validation requires its database.
//
// Object parameters: none is documented for a database role.
var DatabaseRole = ssot.Object{
	Name:                "DatabaseRole",
	NamePlural:          "DatabaseRoles",
	IdType:              "DatabaseObjectIdentifier",
	SupportsRenameTo:    true,
	ResourceDescription: "Resource used to manage database roles. For more information, check [database roles documentation](https://docs.snowflake.com/en/sql-reference/sql/create-database-role).",
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithSdk(
			ssot.SdkDefineFromSsot(),
			ssot.SdkCreate(),
			ssot.SdkShow(
				ssot.SdkShowOptionalLike(),
				ssot.SdkShowOptionalExtendedInWithoutSchema(),
				ssot.SdkShowOptionalLimitFrom(),
				ssot.SdkShowAdditionalValidations(),
				ssot.SdkShowByIDFiltering(ssot.SdkShowByIDExtendedInWithoutSchema, ssot.SdkShowByIDLike),
				ssot.SdkShowPlainOnly(&DatabaseRoleAttrs.DatabaseName, "string"),
				ssot.SdkShowByIDFromIdentifier(),
			),
			ssot.SdkDrop(),
			// The ext validation keeps a rename in the same database. SET stays a comma list, as in the handwritten definition.
			ssot.SdkAlter(ssot.SdkAlterAdditionalValidations(), ssot.SdkAlterSetList()),
			ssot.SdkCustomOperations(),
			ssot.SdkCustomInterfaceMethods(),
		),
		ssot.WithAllGenerators(ssot.WithoutDataSource(), ssot.WithoutDataSourceModel()),
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithApplyCreateOptionals(ssot.Generated()),
		ssot.WithCreateInSdk(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithDescribeInSdk(ssot.Omitted()),
		ssot.WithSetStateToValuesFromConfig(ssot.Omitted()),
		ssot.WithSetConfigFields(ssot.Generated()),
		ssot.WithHierarchyRename(ssot.Generated()),
		ssot.WithApplySetUnset(ssot.Generated()),
		ssot.WithAlterSetInSdk(ssot.Generated()),
		ssot.WithAlterUnsetInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Omitted()),
		ssot.WithSetFieldsNotSetByRead(ssot.Omitted()),
		ssot.WithDropSafelyInSdk(ssot.Generated()),
		ssot.WithStateUpgraders(ssot.Generated()),
		ssot.WithIdentitySchema(ssot.ExtCall()),
		ssot.WithShowOutputSchema(ssot.ExtCall()),
		ssot.WithDescribeOutputSchema(ssot.Omitted()),
		ssot.WithCustomizeDiff(ssot.Generated()),
		ssot.WithConstructor(ssot.Generated()),
	},
	SchemaStateUpgraders: []ssot.StateUpgraderFunc{
		"migratePipeSeparatedObjectIdentifierResourceIdToFullyQualifiedName",
	},
	Attributes: []ssot.Attribute{
		DatabaseRoleAttrs.Comment,
	},
	Create: ssot.CreateSpec{
		Clauses: []*ssot.Attribute{
			&DatabaseRoleAttrs.Comment,
		},
	},
	Alter: ssot.AlterSpec{Clauses: []ssot.AlterClause{
		ssot.AlterRenameTo(),
		ssot.AlterSet(
			&DatabaseRoleAttrs.Comment,
		),
		ssot.AlterUnset(
			&DatabaseRoleAttrs.Comment,
		),
		ssot.AlterSetTags(),
		ssot.AlterUnsetTags(),
	}},
	// The share operations keep the handwritten query struct names.
	CustomOperations: []ssot.CustomOperationSpec{
		{
			Kind: "Grant",
			Doc:  "https://docs.snowflake.com/en/sql-reference/sql/grant-database-role",
			Clauses: []ssot.CustomOperationClause{
				ssot.CustomStaticSQL("GRANT"),
				ssot.CustomObjectWords(),
				ssot.CustomName(),
				ssot.CustomAttribute(&databaseRoleGrantTo),
				ssot.CustomAttribute(&databaseRoleWithGrantOption),
			},
		},
		{
			Kind:                  "Revoke",
			Doc:                   "https://docs.snowflake.com/en/sql-reference/sql/revoke-database-role",
			AdditionalValidations: true,
			Clauses: []ssot.CustomOperationClause{
				ssot.CustomStaticSQL("REVOKE"),
				ssot.CustomAttribute(&databaseRoleGrantOptionFor),
				ssot.CustomObjectWords(),
				ssot.CustomName(),
				ssot.CustomAttribute(&databaseRoleRevokeFrom),
				ssot.CustomAttribute(&databaseRoleRevokeRestrict),
				ssot.CustomAttribute(&databaseRoleRevokeCascade),
			},
		},
		{
			Kind:            "GrantToShare",
			Doc:             "https://docs.snowflake.com/en/sql-reference/sql/grant-database-role-share",
			QueryStructName: "GrantDatabaseRoleToShare",
			Clauses: []ssot.CustomOperationClause{
				ssot.CustomStaticSQL("GRANT"),
				ssot.CustomObjectWords(),
				ssot.CustomName(),
				ssot.CustomStaticSQL("TO SHARE"),
				ssot.CustomIdentifier("Share", "AccountObjectIdentifier", true),
			},
		},
		{
			Kind:            "RevokeFromShare",
			Doc:             "https://docs.snowflake.com/en/sql-reference/sql/revoke-database-role-share",
			QueryStructName: "RevokeDatabaseRoleFromShare",
			Clauses: []ssot.CustomOperationClause{
				ssot.CustomStaticSQL("REVOKE"),
				ssot.CustomObjectWords(),
				ssot.CustomName(),
				ssot.CustomStaticSQL("FROM SHARE"),
				ssot.CustomIdentifier("Share", "AccountObjectIdentifier", true),
			},
		},
	},
	// The bodies are in database_roles_ext.go.
	CustomInterfaceMethods: []ssot.CustomInterfaceMethodSpec{
		{
			Name:       "RevokeSafely",
			Parameters: []ssot.CustomInterfaceMethodParameter{{Name: "request", Kind: "*RevokeDatabaseRoleRequest"}},
		},
		{
			Name:       "RevokeFromShareSafely",
			Parameters: []ssot.CustomInterfaceMethodParameter{{Name: "request", Kind: "*RevokeFromShareDatabaseRoleRequest"}},
		},
	},
	Show: ssot.OutputSpec{
		Columns: []*ssot.Attribute{
			&DatabaseRoleAttrs.CreatedOn,
			&DatabaseRoleAttrs.Name,
			&DatabaseRoleAttrs.IsDefault,
			&DatabaseRoleAttrs.IsCurrent,
			&DatabaseRoleAttrs.IsInherited,
			&DatabaseRoleAttrs.GrantedToRoles,
			&DatabaseRoleAttrs.GrantedToDatabaseRoles,
			&DatabaseRoleAttrs.GrantedDatabaseRoles,
			&DatabaseRoleAttrs.Owner,
			&DatabaseRoleAttrs.Comment,
			&DatabaseRoleAttrs.OwnerRoleType,
			&DatabaseRoleAttrs.DatabaseName,
		},
	},
}
