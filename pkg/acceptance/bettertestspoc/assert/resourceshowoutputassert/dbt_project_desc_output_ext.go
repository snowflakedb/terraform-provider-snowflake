package resourceshowoutputassert

import (
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (d *DbtProjectDescribeOutputAssert) HasExternalAccessIntegrations(ids ...sdk.AccountObjectIdentifier) *DbtProjectDescribeOutputAssert {
	d.ValueSet("external_access_integrations.#", strconv.Itoa(len(ids)))
	for _, id := range ids {
		d.SetContainsElem("external_access_integrations", id.Name())
	}
	return d
}
