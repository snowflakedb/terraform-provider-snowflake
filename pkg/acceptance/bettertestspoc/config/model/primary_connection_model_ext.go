package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (c *PrimaryConnectionModel) WithEnableFailover(toAccount ...sdk.AccountIdentifier) *PrimaryConnectionModel {
	c.EnableFailoverToAccounts = config.ListVariableOf(toAccount, func(v sdk.AccountIdentifier) string { return v.Name() })

	return c
}
