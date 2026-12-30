package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func NetworkRuleFromId(
	id sdk.SchemaObjectIdentifier,
	mode sdk.NetworkRuleMode,
	type_ sdk.NetworkRuleType,
	valueList []string,
) *NetworkRuleModel {
	n := &NetworkRuleModel{ResourceModelMeta: config.Meta("test", resources.NetworkRule)}
	n.WithDatabase(id.DatabaseName())
	n.WithSchema(id.SchemaName())
	n.WithName(id.Name())
	n.WithModeEnum(mode)
	n.WithTypeEnum(type_)
	n.WithValueList(valueList...)
	return n
}
