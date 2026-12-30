package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (t *TagAssociationModel) WithObjectIdentifiers(objectIdentifiers []sdk.ObjectIdentifier) *TagAssociationModel {
	t.ObjectIdentifiers = config.SetVariableOf(objectIdentifiers, func(v sdk.ObjectIdentifier) string {
		return v.FullyQualifiedName()
	})
	return t
}
