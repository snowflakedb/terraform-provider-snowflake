package model

import (
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// withOrganizationListingAcceptanceTimeout gives the acceptance config the longer listing timeouts.
func withOrganizationListingAcceptanceTimeout(o *OrganizationListingModel) *OrganizationListingModel {
	return o.WithTimeout(config.Timeouts{
		Create: listingAcceptanceTimeout,
		Read:   listingAcceptanceTimeout,
		Update: listingAcceptanceTimeout,
		Delete: listingAcceptanceTimeout,
	})
}

// WithManifest sets the manifest block to one staged location.
func (o *OrganizationListingModel) WithManifest(locations []sdk.StageLocation) *OrganizationListingModel {
	if len(locations) != 1 {
		log.Panicf("expected exactly one location for manifest, got %d", len(locations))
	}
	return o.WithManifestFromStage(locations[0].GetStageId(), locations[0].GetPath(), "", "")
}

// OrganizationListingWithInlineManifest returns a model with the manifest given as a string.
func OrganizationListingWithInlineManifest(
	resourceName string,
	name string,
	manifest string,
) *OrganizationListingModel {
	o := &OrganizationListingModel{ResourceModelMeta: config.Meta(resourceName, resources.OrganizationListing)}
	o.WithName(name)
	o.WithManifestFromString(manifest)
	return withOrganizationListingAcceptanceTimeout(o)
}

// OrganizationListingWithStagedManifestWithLocation returns a model with the manifest read from a location in the stage.
func OrganizationListingWithStagedManifestWithLocation(
	resourceName string,
	name string,
	stageId sdk.SchemaObjectIdentifier,
	location string,
) *OrganizationListingModel {
	return withOrganizationListingAcceptanceTimeout(OrganizationListing(resourceName, name, []sdk.StageLocation{sdk.NewStageLocation(stageId, location)}))
}

// OrganizationListingWithStagedManifestWithOptionals returns a model with the staged manifest and its version name and comment.
func OrganizationListingWithStagedManifestWithOptionals(
	resourceName string,
	name string,
	stageId sdk.SchemaObjectIdentifier,
	versionName string,
	versionComment string,
	location string,
) *OrganizationListingModel {
	o := &OrganizationListingModel{ResourceModelMeta: config.Meta(resourceName, resources.OrganizationListing)}
	o.WithName(name)
	o.WithManifestFromStage(stageId, location, versionName, versionComment)
	return withOrganizationListingAcceptanceTimeout(o)
}
