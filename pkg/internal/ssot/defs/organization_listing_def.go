package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// OrganizationListingAttrs holds the organization listing fields.
//
// The fields are the ones of snowflake_listing without comment. SET COMMENT and UNSET COMMENT reject an organization listing
// ("The old apis do not support organization listings"), so the comment can only change through ALTER LISTING ... AS.
//
// CREATE ORGANIZATION LISTING and ALTER LISTING ... AS take the manifest, the share or the application package, and the publish
// state, in a shape the generators do not express (a manifest from a stage is a version added by ALTER). The attributes carry no SQL
// clauses and the SDK stays handwritten: the ext files build the requests.
var OrganizationListingAttrs = struct {
	Manifest           ssot.Attribute
	Share              ssot.Attribute
	ApplicationPackage ssot.Attribute
	Publish            ssot.Attribute
}{
	Manifest: ssot.Attribute{
		Name:       "manifest",
		Type:       ssot.AttrObject,
		Required:   true,
		SkipCreate: true,
		Description: "Specifies the way manifest is provided for the organization listing. For more information on manifest syntax, see " +
			"[Organization listing manifest reference](https://docs.snowflake.com/en/user-guide/collaboration/listings/organizational/org-listing-manifest-reference).",
		AdditionalDescription: "External changes to the manifest are not detected.",
		Children: []ssot.Attribute{
			{
				Name: "from_string",
				Type: ssot.AttrString,
				Description: "Manifest provided as a string. A proper YAML indentation (2 spaces) is required. " +
					"Also, the [multiline string syntax](https://developer.hashicorp.com/terraform/language/expressions/strings#heredoc-strings) is a must here.",
			},
			{
				Name: "from_stage",
				Type: ssot.AttrObject,
				Description: "Manifest provided from a given stage. If the manifest file is in the root, only stage needs to be passed. " +
					"A proper YAML indentation (2 spaces) is required.",
				Children: []ssot.Attribute{
					{
						Name:           "stage",
						Type:           ssot.AttrIdentifier,
						IdentifierType: "SchemaObjectIdentifier",
						Required:       true,
						Description:    "Identifier of the stage where the manifest file is located.",
					},
					{
						Name:        "location",
						Type:        ssot.AttrString,
						Description: "Location of the manifest file in the stage. If not specified, the manifest file will be expected to be at the root of the stage.",
					},
					{
						Name: "version_name",
						Type: ssot.AttrString,
						Description: "Represents manifest version name. It's case-sensitive and used in manifest versioning. " +
							"Version name should be specified or changed whenever any changes in the manifest should be applied to the organization listing. " +
							"Later on the versions of the organization listing can be analyzed by calling the [SHOW VERSIONS IN LISTING](https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-listing) command. " +
							"The resource does not track the changes on the specified stage.",
					},
					{
						Name: "version_comment",
						Type: ssot.AttrString,
						Description: "Specifies a comment for the organization listing version. Whenever a new version is created, this comment will be associated with it. " +
							"The comment on the version will be visible in the [SHOW VERSIONS IN LISTING](https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-listing) command output.",
					},
				},
			},
		},
		Validations: []ssot.Validation{
			ssot.ExactlyOneOf(ssot.Attribute{Name: "from_string"}, ssot.Attribute{Name: "from_stage"}),
		},
	},
	Share: ssot.Attribute{
		Name:           "share",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "AccountObjectIdentifier",
		ForceNew:       true,
		SkipCreate:     true,
		Description:    "Specifies the identifier for the share to attach to the organization listing.",
	},
	ApplicationPackage: ssot.Attribute{
		Name:           "application_package",
		Type:           ssot.AttrIdentifier,
		IdentifierType: "AccountObjectIdentifier",
		ForceNew:       true,
		SkipCreate:     true,
		Description:    "Specifies the application package attached to the organization listing.",
	},
	Publish: ssot.Attribute{
		Name:       "publish",
		Type:       ssot.AttrBool,
		SkipCreate: true,
		Description: "Determines if the organization listing should be published. When not set, Snowflake publishes the organization listing on creation. " +
			"It has to be set to `false` when neither `share` nor `application_package` is set. Publishing requires `organization_profile` in the manifest.",
	},
}

// OrganizationListing generates the resource, its model builder and its resource assertions.
//
// Checked against create-organization-listing and the organizational listing guides.
// SHOW LISTINGS, DESCRIBE LISTING, ALTER LISTING and DROP LISTING are the listing commands of the handwritten Listings SDK, so the
// SHOW row and the DESCRIBE details are sdk.Listing and sdk.ListingDetails, and the show_output schema, the object assertion and the
// show output assertion are the ones of snowflake_listing. The resource has no describe_output.
//
// Publish changes made outside Terraform are read from the SHOW state, as snowflake_compute_pool does for a suspended pool.
var OrganizationListing = ssot.Object{
	Name:                   "OrganizationListing",
	NamePlural:             "Listings",
	IdType:                 "AccountObjectIdentifier",
	PreviewFeature:         true,
	SupportsRenameTo:       true,
	DescribeFailRead:       true,
	AttributesModification: true,
	AdditionalIdentityNameDescription: "It must be unique within the organization, regardless of which Snowflake region the account is located in. " +
		"Must start with an alphabetic character and cannot contain spaces or special characters except for underscores and hyphens. Snowflake allows renaming only listings in the DRAFT state.",
	Variant: &ssot.ObjectVariant{
		Of: &Listing,
	},
	Generators: []ssot.GeneratorOption{
		ssot.WithResource(ssot.ResourceInProductionProvider()),
		ssot.WithModel(
			ssot.ModelRequestType(&OrganizationListingAttrs.Manifest, "[]sdk.StageLocation"),
			ssot.ModelMultiline(OrganizationListingAttrs.Manifest.ChildNamed("from_string")),
			ssot.ModelExclusiveArms(),
		),
		ssot.WithResourceAssert(ssot.ResourceAssertExclusiveArms()),
	},
	ResourceHooks: []ssot.ResourceHookOption{
		ssot.WithParseIdFromConfig(ssot.Generated()),
		ssot.WithParseId(ssot.Generated()),
		ssot.WithNewCreateRequest(ssot.Generated()),
		ssot.WithShowByIdSafelyInSdk(ssot.Generated()),
		ssot.WithShowByIdInSdk(ssot.Generated()),
		ssot.WithDropSafelyInSdk(ssot.Generated()),
		ssot.WithSetFieldsNotSetByRead(ssot.Generated()),
		ssot.WithAfterSetFieldsNotSetByRead(ssot.ExtCall()),
		ssot.WithDescribeInSdk(ssot.Omitted()),
		ssot.WithDescribeOutputSchema(ssot.Omitted()),
		ssot.WithShowOutputSchema(ssot.ExtCall()),
		ssot.WithShowOutputSet(ssot.ExtCall()),
		ssot.WithHandleExternalChanges(ssot.ExtCall()),
		ssot.WithSetConfigFields(ssot.ExtCall()),
		ssot.WithHierarchyRename(ssot.ExtCall()),
		ssot.WithApplySetUnset(ssot.Omitted()),
		ssot.WithAlterSetInSdk(ssot.Omitted()),
		ssot.WithBeforeAlter(ssot.ExtCall()),
		ssot.WithCustomizeDiff(ssot.Generated()),
	},
	ImportPermissiveModeInExt: true,
	Attributes: []ssot.Attribute{
		OrganizationListingAttrs.Manifest,
		OrganizationListingAttrs.Share,
		OrganizationListingAttrs.ApplicationPackage,
		OrganizationListingAttrs.Publish,
	},
	Validations: []ssot.Validation{
		ssot.Conflicting(OrganizationListingAttrs.Share, OrganizationListingAttrs.ApplicationPackage),
	},
}
