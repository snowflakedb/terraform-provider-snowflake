package model

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (n *NetworkPolicyModel) WithAllowedNetworkRules(rules ...sdk.SchemaObjectIdentifier) *NetworkPolicyModel {
	return n.WithAllowedNetworkRuleListValue(config.SetVariableOf(rules, func(rule sdk.SchemaObjectIdentifier) string { return rule.FullyQualifiedName() }))
}

func (n *NetworkPolicyModel) WithAllowedNetworkRulesUnquotedNamePart(rules ...sdk.SchemaObjectIdentifier) *NetworkPolicyModel {
	return n.WithAllowedNetworkRuleListValue(config.SetVariableOf(rules, func(rule sdk.SchemaObjectIdentifier) string {
		return fmt.Sprintf("\"%s\".\"%s\".%s", rule.DatabaseName(), rule.SchemaName(), rule.Name())
	}))
}

func (n *NetworkPolicyModel) WithBlockedNetworkRules(rules ...sdk.SchemaObjectIdentifier) *NetworkPolicyModel {
	return n.WithBlockedNetworkRuleListValue(config.SetVariableOf(rules, func(rule sdk.SchemaObjectIdentifier) string { return rule.FullyQualifiedName() }))
}

func (n *NetworkPolicyModel) WithBlockedNetworkRulesUnquotedNamePart(rules ...sdk.SchemaObjectIdentifier) *NetworkPolicyModel {
	return n.WithBlockedNetworkRuleListValue(config.SetVariableOf(rules, func(rule sdk.SchemaObjectIdentifier) string {
		return fmt.Sprintf("\"%s\".\"%s\".%s", rule.DatabaseName(), rule.SchemaName(), rule.Name())
	}))
}

func (n *NetworkPolicyModel) WithAllowedIps(ips ...string) *NetworkPolicyModel {
	return n.WithAllowedIpListValue(config.StringSetVariable(ips...))
}

func (n *NetworkPolicyModel) WithBlockedIps(ips ...string) *NetworkPolicyModel {
	return n.WithBlockedIpListValue(config.StringSetVariable(ips...))
}
