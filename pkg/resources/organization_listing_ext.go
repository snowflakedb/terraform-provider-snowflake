package resources

import (
	"context"
	"errors"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	organizationListingCreateExt      = PreviewFeatureCreateContextWrapper(string(previewfeatures.OrganizationListingResource), TrackingCreateWrapper(resources.OrganizationListing, CreateOrganizationListing))
	organizationListingReadExt        = PreviewFeatureReadContextWrapper(string(previewfeatures.OrganizationListingResource), TrackingReadWrapper(resources.OrganizationListing, ReadOrganizationListingFunc(true)))
	organizationListingUpdateExt      = PreviewFeatureUpdateContextWrapper(string(previewfeatures.OrganizationListingResource), TrackingUpdateWrapper(resources.OrganizationListing, UpdateOrganizationListing))
	organizationListingDescriptionExt = docs.WithPreviewFeatureMark() + "Resource used to manage organization listings. For more information, check [organization listing documentation](https://docs.snowflake.com/en/sql-reference/sql/create-organization-listing)."
	organizationListingImporterExt    = &schema.ResourceImporter{
		StateContext: TrackingImportWrapper(resources.OrganizationListing, ImportOrganizationListing),
	}
)

// organizationListingShowOutputSchemaExt is the show_output of SHOW LISTINGS, the same as for snowflake_listing.
var organizationListingShowOutputSchemaExt = schemas.ShowOutputListSchema(sdk.ObjectTypeListing, schemas.ShowListingSchema)

// organizationListingAttributesModificationExt adds the validations and the publish diff suppressor the generator does not know about.
func organizationListingAttributesModificationExt(attributes map[string]*schema.Schema) map[string]*schema.Schema {
	manifest := attributes["manifest"].Elem.(*schema.Resource).Schema
	manifest["from_string"].ValidateDiagFunc = forbidDoubleDollarQuotes
	manifest["from_stage"].Elem.(*schema.Resource).Schema["stage"].ValidateDiagFunc = IsValidIdentifier[sdk.SchemaObjectIdentifier]()
	// publish is a boolean, while SHOW reports it as the state, so the state is mapped before the comparison.
	attributes["publish"].DiffSuppressFunc = IgnoreChangeToCurrentSnowflakeValueInShowWithMapping("state", func(state any) any {
		return booleanStringFromBool(state == string(sdk.ListingStatePublished))
	})
	return attributes
}

// organizationListingShowOutputSetExt sets show_output from the SHOW row.
func organizationListingShowOutputSetExt(d *schema.ResourceData, listing *sdk.Listing) error {
	return d.Set(ShowOutputAttributeName, []map[string]any{schemas.ListingToSchema(listing)})
}

// organizationListingApplyCreateOptionalsExt puts the share, the application package, the manifest, and the publish state into CREATE.
func organizationListingApplyCreateOptionalsExt(d *schema.ResourceData, req *sdk.CreateOrganizationListingRequest) error {
	withReq := sdk.NewListingWithRequest()
	if err := errors.Join(
		stringAttributeCreateBuilder(d, "manifest.0.from_string", req.WithAs),
		attributeMappedValueCreateBuilder(d, "share", withReq.WithShare, sdk.ParseAccountObjectIdentifier),
		attributeMappedValueCreateBuilder(d, "application_package", withReq.WithApplicationPackage, sdk.ParseAccountObjectIdentifier),
	); err != nil {
		return err
	}
	if *withReq != *sdk.NewListingWithRequest() {
		req.WithWith(*withReq)
	}

	if publishString := d.Get("publish").(string); publishString != BooleanDefault {
		publish, err := booleanStringToBool(publishString)
		if err != nil {
			return err
		}
		// As in snowflake_listing, REVIEW follows PUBLISH: Snowflake rejects PUBLISH = TRUE with REVIEW = FALSE, and REVIEW = TRUE
		// validates the manifest for publishing even when the listing stays a draft.
		req.WithPublish(publish).WithReview(publish)
	}

	if fromStage, ok := d.GetOk("manifest.0.from_stage"); ok && len(fromStage.([]any)) == 1 {
		location, err := organizationListingStageLocation(fromStage.([]any)[0].(map[string]any))
		if err != nil {
			return err
		}
		req.WithFrom(location)
	}
	return nil
}

// organizationListingStageLocation reads the stage and the location of a from_stage block.
func organizationListingStageLocation(fromStage map[string]any) (sdk.StageLocation, error) {
	stage, err := sdk.ParseSchemaObjectIdentifier(fromStage["stage"].(string))
	if err != nil {
		return sdk.StageLocation{}, err
	}
	location, _ := fromStage["location"].(string)
	return sdk.NewStageLocation(stage, location), nil
}

// organizationListingCreateInSdkExt runs CREATE ORGANIZATION LISTING.
func organizationListingCreateInSdkExt(ctx context.Context, meta any, _ sdk.AccountObjectIdentifier, req *sdk.CreateOrganizationListingRequest) diag.Diagnostics {
	if err := meta.(*provider.Context).Client.Listings.CreateOrganization(ctx, req); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

// organizationListingHandleExternalChangesExt marks a publish state changed outside of Terraform.
func organizationListingHandleExternalChangesExt(d *schema.ResourceData, listing *sdk.Listing, withExternalChangesMarking bool) error {
	if !withExternalChangesMarking {
		return nil
	}
	return handleExternalChangesToObjectInShow(d,
		outputMapping{"state", "publish", string(listing.State), booleanStringFromBool(listing.State == sdk.ListingStatePublished), nil},
	)
}

// organizationListingSetConfigFieldsExt sets the share and the application package from DESCRIBE.
func organizationListingSetConfigFieldsExt(ctx context.Context, d *schema.ResourceData, meta any, listing *sdk.Listing) error {
	details, err := meta.(*provider.Context).Client.Listings.Describe(ctx, sdk.NewDescribeListingRequest(listing.ID()))
	if err != nil {
		return err
	}
	return errors.Join(
		setOptionalValueWithMapping(d, "share", details.Share, (*sdk.AccountObjectIdentifier).FullyQualifiedName),
		setOptionalValueWithMapping(d, "application_package", details.ApplicationPackage, (*sdk.AccountObjectIdentifier).FullyQualifiedName),
	)
}

// organizationListingSetFieldsNotSetByReadExt sets the name and the publish state on import.
func organizationListingSetFieldsNotSetByReadExt(d *schema.ResourceData, id sdk.AccountObjectIdentifier, listing *sdk.Listing, importPermissiveMode bool) error {
	return errors.Join(
		d.Set("name", id.Name()),
		importBooleanStringAttribute(d, "publish", importPermissiveMode, listing.State == sdk.ListingStatePublished),
	)
}

// organizationListingHierarchyRenameExt renames the listing when its name changed.
func organizationListingHierarchyRenameExt(ctx context.Context, d *schema.ResourceData, meta any, id *sdk.AccountObjectIdentifier) diag.Diagnostics {
	if !d.HasChange("name") {
		return nil
	}
	newId := sdk.NewAccountObjectIdentifier(d.Get("name").(string))
	if err := meta.(*provider.Context).Client.Listings.Alter(ctx, sdk.NewAlterListingRequest(*id).WithRenameTo(newId)); err != nil {
		d.Partial(true)
		return diag.FromErr(err)
	}
	d.SetId(helpers.EncodeResourceIdentifier(newId))
	*id = newId
	return nil
}

// organizationListingBeforeAlterExt applies a changed manifest and a changed publish state.
func organizationListingBeforeAlterExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.AccountObjectIdentifier) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	if d.HasChange("manifest.0.from_string") {
		if manifest := d.Get("manifest.0.from_string").(string); manifest != "" {
			listing, err := client.Listings.ShowByID(ctx, id)
			if err != nil {
				d.Partial(true)
				return diag.FromErr(err)
			}
			// ALTER LISTING ... AS publishes the organization listing when PUBLISH is omitted,
			// so the current state is sent and publish changes are applied separately below.
			published := listing.State == sdk.ListingStatePublished
			req := sdk.NewAlterListingAsRequest(manifest).WithPublish(published).WithReview(published)
			if err := client.Listings.Alter(ctx, sdk.NewAlterListingRequest(id).WithAlterListingAs(*req)); err != nil {
				d.Partial(true)
				return diag.FromErr(err)
			}
		}
	}

	if d.HasChange("manifest.0.from_stage") {
		if fromStage := d.Get("manifest.0.from_stage").([]any); len(fromStage) > 0 {
			fromStageMap := fromStage[0].(map[string]any)
			location, err := organizationListingStageLocation(fromStageMap)
			if err != nil {
				d.Partial(true)
				return diag.FromErr(err)
			}
			req := sdk.NewAddListingVersionRequest(location)
			if v := fromStageMap["version_name"].(string); v != "" {
				req.WithVersionName(v)
			}
			if v := fromStageMap["version_comment"].(string); v != "" {
				req.WithComment(v)
			}
			if err := client.Listings.Alter(ctx, sdk.NewAlterListingRequest(id).WithAddVersion(*req)); err != nil {
				d.Partial(true)
				return diag.FromErr(err)
			}
		}
	}

	if d.HasChange("publish") {
		if publishString := d.Get("publish").(string); publishString != BooleanDefault {
			publish, err := booleanStringToBool(publishString)
			if err != nil {
				d.Partial(true)
				return diag.FromErr(err)
			}
			req := sdk.NewAlterListingRequest(id)
			if publish {
				req.WithPublish(true)
			} else {
				req.WithUnpublish(true)
			}
			if err := client.Listings.Alter(ctx, req); err != nil {
				d.Partial(true)
				return diag.FromErr(err)
			}
		}
	}
	return nil
}
