package resources

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestRoleGrantOption_findsGrant(t *testing.T) {
	grants := []sdk.Grant{
		{Privilege: "USAGE", GrantedOn: sdk.ObjectTypeRole, Name: sdk.NewAccountObjectIdentifier("A"), GrantOption: false},
		{Privilege: "USAGE", GrantedOn: sdk.ObjectTypeRole, Name: sdk.NewAccountObjectIdentifier("B"), GrantOption: true},
		{Privilege: "OWNERSHIP", GrantedOn: sdk.ObjectTypeRole, Name: sdk.NewAccountObjectIdentifier("B"), GrantOption: false},
	}

	testCases := []struct {
		name            string
		grantedId       sdk.ObjectIdentifier
		wantFound       bool
		wantGrantOption bool
	}{
		{name: "with grant option", grantedId: sdk.NewAccountObjectIdentifier("B"), wantFound: true, wantGrantOption: true},
		{name: "without grant option", grantedId: sdk.NewAccountObjectIdentifier("A"), wantFound: true, wantGrantOption: false},
		{name: "not granted", grantedId: sdk.NewAccountObjectIdentifier("C"), wantFound: false, wantGrantOption: false},
		// Quoted identifiers are case-sensitive, so "b" is a different role than "B".
		{name: "case-sensitive name", grantedId: sdk.NewAccountObjectIdentifier("b"), wantFound: false, wantGrantOption: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			found, grantOption := findRoleGrantOption(grants, sdk.ObjectTypeRole, tc.grantedId)

			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantGrantOption, grantOption)
		})
	}
}

func TestRoleGrantOption_ignoresOtherObjectTypes(t *testing.T) {
	grants := []sdk.Grant{
		{Privilege: "USAGE", GrantedOn: sdk.ObjectTypeDatabase, Name: sdk.NewAccountObjectIdentifier("B"), GrantOption: true},
	}

	found, grantOption := findRoleGrantOption(grants, sdk.ObjectTypeRole, sdk.NewAccountObjectIdentifier("B"))

	assert.False(t, found)
	assert.False(t, grantOption)
}

func TestGrantDatabaseRole_withGrantOptionNotSupportedForShares(t *testing.T) {
	// The value Terraform uses for an attribute that is unknown at plan time,
	// e.g. a reference to an attribute of a resource that is created in the same apply.
	const unknown = "74D93920-ED26-11E3-AC10-0800200C9A66"

	testResource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"parent_role_name":  {Type: schema.TypeString, Optional: true},
			"share_name":        {Type: schema.TypeString, Optional: true},
			"with_grant_option": roleGrantWithGrantOptionSchema,
		},
		CustomizeDiff: withGrantOptionNotSupportedForShares,
	}

	testCases := []struct {
		name    string
		config  map[string]any
		wantErr bool
	}{
		{name: "role grantee with grant option", config: map[string]any{"parent_role_name": "R", "with_grant_option": true}},
		{name: "unknown role grantee with grant option", config: map[string]any{"parent_role_name": unknown, "with_grant_option": true}},
		{name: "share grantee without grant option", config: map[string]any{"share_name": "S"}},
		{name: "unknown share grantee without grant option", config: map[string]any{"share_name": unknown}},
		{name: "share grantee with grant option", config: map[string]any{"share_name": "S", "with_grant_option": true}, wantErr: true},
		{name: "unknown share grantee with grant option", config: map[string]any{"share_name": unknown, "with_grant_option": true}, wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := testResource.Diff(context.Background(), &terraform.InstanceState{}, terraform.NewResourceConfigRaw(tc.config), nil)

			if tc.wantErr {
				assert.ErrorContains(t, err, "with_grant_option can't be set to true with share_name, because GRANT DATABASE ROLE ... TO SHARE has no WITH GRANT OPTION clause")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRoleGrantOption_matchesMixedQuotingFromSnowflake(t *testing.T) {
	// For a database role with a lowercase name, the name column of SHOW GRANTS TO ROLE quotes only the role part,
	// e.g. DB."lower_role". Parsing it the same way as the SDK does must still match the configured identifier.
	name, err := sdk.ParseObjectIdentifierString(`DB."lower_role"`)
	assert.NoError(t, err)
	grants := []sdk.Grant{
		{Privilege: "USAGE", GrantedOn: sdk.ObjectTypeDatabaseRole, Name: name, GrantOption: true},
	}

	found, grantOption := findRoleGrantOption(grants, sdk.ObjectTypeDatabaseRole, sdk.NewDatabaseObjectIdentifier("DB", "lower_role"))

	assert.True(t, found)
	assert.True(t, grantOption)
}
