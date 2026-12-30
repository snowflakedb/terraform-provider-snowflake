package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func (a *AuthenticationPolicyModel) WithClientPolicy(entries ...sdk.AuthenticationPolicyClientPolicyRequest) *AuthenticationPolicyModel {
	blocks := make([]tfconfig.Variable, len(entries))
	for i, e := range entries {
		blocks[i] = tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"client_type":     tfconfig.StringVariable(string(e.ClientType)),
			"minimum_version": tfconfig.StringVariable(e.Params.MinimumVersion),
		})
	}
	return a.WithClientPolicyValue(tfconfig.SetVariable(blocks...))
}

func (a *AuthenticationPolicyModel) WithMfaPolicy(mfaPolicy sdk.AuthenticationPolicyMfaPolicyRequest) *AuthenticationPolicyModel {
	m := make(map[string]tfconfig.Variable)
	if mfaPolicy.EnforceMfaOnExternalAuthentication != nil {
		m["enforce_mfa_on_external_authentication"] = tfconfig.StringVariable(string(*mfaPolicy.EnforceMfaOnExternalAuthentication))
	}
	if mfaPolicy.AllowedMethods != nil {
		m["allowed_methods"] = config.ListVariableOf(mfaPolicy.AllowedMethods, func(allowedMethod sdk.MfaPolicyAllowedMethodsOption) string { return string(allowedMethod) })
	}
	return a.WithMfaPolicyValue(tfconfig.ObjectVariable(m))
}

func (a *AuthenticationPolicyModel) WithPatPolicy(patPolicy sdk.AuthenticationPolicyPatPolicyRequest) *AuthenticationPolicyModel {
	m := make(map[string]tfconfig.Variable)
	if patPolicy.DefaultExpiryInDays != nil {
		m["default_expiry_in_days"] = tfconfig.IntegerVariable(*patPolicy.DefaultExpiryInDays)
	}
	if patPolicy.MaxExpiryInDays != nil {
		m["max_expiry_in_days"] = tfconfig.IntegerVariable(*patPolicy.MaxExpiryInDays)
	}
	if patPolicy.RequireRoleRestrictionForServiceUsers != nil {
		m["require_role_restriction_for_service_users"] = tfconfig.BoolVariable(*patPolicy.RequireRoleRestrictionForServiceUsers)
	}
	if patPolicy.RequireRoleRestrictionForPersonUsers != nil {
		m["require_role_restriction_for_person_users"] = tfconfig.BoolVariable(*patPolicy.RequireRoleRestrictionForPersonUsers)
	}
	if patPolicy.BlockedRolesList != nil {
		m["blocked_roles_list"] = config.SetVariableOf(patPolicy.BlockedRolesList, func(blockedRole string) string {
			return sdk.NewAccountObjectIdentifierFromFullyQualifiedName(blockedRole).Name()
		})
	}
	if patPolicy.NetworkPolicyEvaluation != nil {
		m["network_policy_evaluation"] = tfconfig.StringVariable(string(*patPolicy.NetworkPolicyEvaluation))
	}
	return a.WithPatPolicyValue(tfconfig.ObjectVariable(m))
}

func (a *AuthenticationPolicyModel) WithWorkloadIdentityPolicy(workloadIdentityPolicy sdk.AuthenticationPolicyWorkloadIdentityPolicyRequest) *AuthenticationPolicyModel {
	m := make(map[string]tfconfig.Variable)
	if workloadIdentityPolicy.AllowedProviders != nil {
		m["allowed_providers"] = config.SetVariableOf(workloadIdentityPolicy.AllowedProviders, func(allowedProvider sdk.AllowedProviderOption) string { return string(allowedProvider) })
	}
	if workloadIdentityPolicy.AllowedAwsAccounts != nil {
		m["allowed_aws_accounts"] = config.StringSetVariable(workloadIdentityPolicy.AllowedAwsAccounts...)
	}
	if workloadIdentityPolicy.AllowedAzureIssuers != nil {
		m["allowed_azure_issuers"] = config.StringSetVariable(workloadIdentityPolicy.AllowedAzureIssuers...)
	}
	if workloadIdentityPolicy.AllowedOidcIssuers != nil {
		m["allowed_oidc_issuers"] = config.StringSetVariable(workloadIdentityPolicy.AllowedOidcIssuers...)
	}
	return a.WithWorkloadIdentityPolicyValue(tfconfig.ObjectVariable(m))
}
