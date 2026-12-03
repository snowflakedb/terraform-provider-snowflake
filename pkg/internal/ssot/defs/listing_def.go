package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// Listing is the base of OrganizationListing. It is not registered in All: it only names the SDK interface (Listings) and the
// SHOW row (sdk.Listing) that the organization listing shares with the handwritten snowflake_listing resource.
var Listing = ssot.Object{
	Name:       "Listing",
	NamePlural: "Listings",
	IdType:     "AccountObjectIdentifier",
	BaseVariant: &ssot.BaseVariant{
		NotResource: true,
	},
}
