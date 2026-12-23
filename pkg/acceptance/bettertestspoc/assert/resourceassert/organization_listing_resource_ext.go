package resourceassert

func (o *OrganizationListingResourceAssert) HasManifestFromStringNotEmpty() *OrganizationListingResourceAssert {
	o.ValuePresent("manifest.0.from_string")
	return o
}

func (o *OrganizationListingResourceAssert) HasManifestFromStageNotEmpty() *OrganizationListingResourceAssert {
	o.ValuePresent("manifest.0.from_stage.0.stage")
	return o
}

func (o *OrganizationListingResourceAssert) HasNoManifest() *OrganizationListingResourceAssert {
	o.ValueNotSet("manifest")
	return o
}
