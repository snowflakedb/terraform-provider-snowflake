package resourceshowoutputassert

import (
	"fmt"
	"reflect"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// The authentication_methods, client_types, security_integrations, client_policy, mfa_policy, pat_policy, and workload_identity_policy
// describe output attributes keep the raw DESCRIBE strings (the generated assertions can't check them).
// Comparing them literally breaks every time Snowflake adds a property to the maps (e.g. ALLOW_SUBJECT_WILDCARDS).
// The assertions below parse the raw value with the SDK parser instead, so only the properties modeled by the SDK are compared.

func (a *AuthenticationPolicyDescribeOutputAssert) HasAuthenticationMethods(expected ...sdk.AuthenticationMethodsOption) *AuthenticationPolicyDescribeOutputAssert {
	a.ValueSatisfies("authentication_methods", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicyAuthenticationMethodsDescribed)
	})
	return a
}

func (a *AuthenticationPolicyDescribeOutputAssert) HasClientTypes(expected ...sdk.ClientTypesOption) *AuthenticationPolicyDescribeOutputAssert {
	a.ValueSatisfies("client_types", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicyClientTypesDescribed)
	})
	return a
}

func (a *AuthenticationPolicyDescribeOutputAssert) HasSecurityIntegrations(expected sdk.AuthenticationPolicySecurityIntegrationsDetails) *AuthenticationPolicyDescribeOutputAssert {
	a.ValueSatisfies("security_integrations", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicySecurityIntegrationsDescribed)
	})
	return a
}

// HasClientPolicy checks the client policy entries in the order returned by Snowflake. Pass no entries to expect an empty client policy.
func (a *AuthenticationPolicyDescribeOutputAssert) HasClientPolicy(expected ...sdk.AuthenticationPolicyClientPolicyDetails) *AuthenticationPolicyDescribeOutputAssert {
	if expected == nil {
		expected = []sdk.AuthenticationPolicyClientPolicyDetails{}
	}
	a.ValueSatisfies("client_policy", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicyClientPolicyDescribed)
	})
	return a
}

func (a *AuthenticationPolicyDescribeOutputAssert) HasMfaPolicy(expected sdk.AuthenticationPolicyMfaPolicyDetails) *AuthenticationPolicyDescribeOutputAssert {
	a.ValueSatisfies("mfa_policy", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicyMfaPolicyDescribed)
	})
	return a
}

func (a *AuthenticationPolicyDescribeOutputAssert) HasPatPolicy(expected sdk.AuthenticationPolicyPatPolicyDetails) *AuthenticationPolicyDescribeOutputAssert {
	a.ValueSatisfies("pat_policy", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicyPatPolicyDescribed)
	})
	return a
}

func (a *AuthenticationPolicyDescribeOutputAssert) HasWorkloadIdentityPolicy(expected sdk.AuthenticationPolicyWorkloadIdentityPolicyDetails) *AuthenticationPolicyDescribeOutputAssert {
	a.ValueSatisfies("workload_identity_policy", func(value string) error {
		return checkParsedDescribeValue(value, expected, sdk.ParseAuthenticationPolicyWorkloadIdentityPolicyDescribed)
	})
	return a
}

func checkParsedDescribeValue[T any](value string, expected T, parse func(string) (T, error)) error {
	actual, err := parse(value)
	if err != nil {
		return fmt.Errorf("parsing %q: %w", value, err)
	}
	if !reflect.DeepEqual(expected, actual) {
		return fmt.Errorf("expected %+v, got %+v (raw value: %q)", expected, actual, value)
	}
	return nil
}
