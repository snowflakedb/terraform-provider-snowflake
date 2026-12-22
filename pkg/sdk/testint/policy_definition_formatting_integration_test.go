//go:build non_account_level_tests

package testint

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

// TestInt_PolicyDefinitionFormatting shows which policy definitions Snowflake rejects when the YAML body starts on
// the same line as the opening dollars with a space in between ("AS $$ <body>$$"). That space shifts only the first
// line of the body by one space, so Snowflake loses the following top-level keys. The SDK writes "AS $$<body>$$",
// so the very same strings are accepted when they go through it.
func TestInt_PolicyDefinitionFormatting(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	const (
		ingressConditionsFirst = `conditions:
  - name: from_corp
    expression: $CLIENT_IP IN ('203.0.113.0/24')
actions:
  - type: allow request
    when_any:
      - name: from_corp`
		ingressActionsFirst = `actions:
  - type: allow request
    when_any:
      - name: from_corp
conditions:
  - name: from_corp
    expression: $CLIENT_IP IN ('198.51.100.0/24')`
		featureRulesFirst = `blocked_creation_rules:
  - object_type: TASK
    block_when_any: [is_temp]
conditions:
  - name: is_temp
    expression: "$IS_TEMPORARY"`
	)

	type policy struct {
		// kind is the policy type used in the SQL, e.g. INGRESS.
		kind string
		// existing creates a policy to alter and registers its cleanup.
		existing func(t *testing.T) sdk.SchemaObjectIdentifier
		// sdkCreate and sdkAlter set the body through the SDK.
		sdkCreate func(t *testing.T, id sdk.SchemaObjectIdentifier, body string)
		sdkAlter  func(t *testing.T, id sdk.SchemaObjectIdentifier, body string)
	}
	ingress := policy{
		kind: "INGRESS",
		existing: func(t *testing.T) sdk.SchemaObjectIdentifier {
			t.Helper()
			id, cleanup := testClientHelper().IngressPolicy.Create(t)
			t.Cleanup(cleanup)
			return id
		},
		sdkCreate: func(t *testing.T, id sdk.SchemaObjectIdentifier, body string) {
			t.Helper()
			require.NoError(t, client.IngressPolicies.Create(ctx, sdk.NewCreateIngressPolicyRequest(id, body)))
			t.Cleanup(testClientHelper().IngressPolicy.DropFunc(t, id))
		},
		sdkAlter: func(t *testing.T, id sdk.SchemaObjectIdentifier, body string) {
			t.Helper()
			require.NoError(t, client.IngressPolicies.Alter(ctx, sdk.NewAlterIngressPolicyRequest(id).
				WithSetPolicyDefinition(*sdk.NewIngressPolicyAlterPolicyDefinitionRequest(body))))
		},
	}
	feature := policy{
		kind: "FEATURE",
		existing: func(t *testing.T) sdk.SchemaObjectIdentifier {
			t.Helper()
			id, cleanup := testClientHelper().FeaturePolicy.Create(t)
			t.Cleanup(cleanup)
			return id
		},
		sdkCreate: func(t *testing.T, id sdk.SchemaObjectIdentifier, body string) {
			t.Helper()
			require.NoError(t, client.FeaturePolicies.Create(ctx, sdk.NewCreateFeaturePolicyRequest(id).
				WithPolicyDefinition(body)))
			t.Cleanup(testClientHelper().FeaturePolicy.DropFunc(t, id))
		},
		sdkAlter: func(t *testing.T, id sdk.SchemaObjectIdentifier, body string) {
			t.Helper()
			require.NoError(t, client.FeaturePolicies.Alter(ctx, sdk.NewAlterFeaturePolicyRequest(id).
				WithSetPolicyDefinition(*sdk.NewFeaturePolicyAlterPolicyDefinitionRequest(body))))
		},
	}

	testCases := []struct {
		name    string
		policy  policy
		body    string
		wantErr string
	}{
		{
			name:    "ingress: conditions first",
			policy:  ingress,
			body:    ingressConditionsFirst,
			wantErr: `Ingress policy must specify at least one "allow request" or "block request" action`,
		},
		{
			name:    "ingress: actions first",
			policy:  ingress,
			body:    ingressActionsFirst,
			wantErr: "Ingress policy must specify at least one condition",
		},
		{
			name:    "feature: blocked_creation_rules first",
			policy:  feature,
			body:    featureRulesFirst,
			wantErr: "uses block_when_any but no conditions section is defined",
		},
	}

	for _, tc := range testCases {
		rawCreate := func(id sdk.SchemaObjectIdentifier, opening string) error {
			_, err := client.ExecForTests(ctx, fmt.Sprintf("CREATE %s POLICY %s AS $$%s%s$$", tc.policy.kind, id.FullyQualifiedName(), opening, tc.body))
			return err
		}
		rawAlter := func(id sdk.SchemaObjectIdentifier, opening string) error {
			_, err := client.ExecForTests(ctx, fmt.Sprintf("ALTER %s POLICY %s AS $$%s%s$$", tc.policy.kind, id.FullyQualifiedName(), opening, tc.body))
			return err
		}
		dropRaw := func(t *testing.T, id sdk.SchemaObjectIdentifier) {
			t.Helper()
			t.Cleanup(func() {
				_, _ = client.ExecForTests(ctx, fmt.Sprintf("DROP %s POLICY IF EXISTS %s", tc.policy.kind, id.FullyQualifiedName()))
			})
		}

		t.Run(tc.name+": raw create with a space after the opening dollars is rejected", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			dropRaw(t, id)
			require.ErrorContains(t, rawCreate(id, " "), tc.wantErr)
		})

		t.Run(tc.name+": raw alter with a space after the opening dollars is rejected", func(t *testing.T) {
			require.ErrorContains(t, rawAlter(tc.policy.existing(t), " "), tc.wantErr)
		})

		t.Run(tc.name+": raw create with a line break after the opening dollars is accepted", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			dropRaw(t, id)
			require.NoError(t, rawCreate(id, "\n"))
		})

		t.Run(tc.name+": the same body is accepted by the sdk on create", func(t *testing.T) {
			tc.policy.sdkCreate(t, testClientHelper().Ids.RandomSchemaObjectIdentifier(), tc.body)
		})

		t.Run(tc.name+": the same body is accepted by the sdk on alter", func(t *testing.T) {
			tc.policy.sdkAlter(t, tc.policy.existing(t), tc.body)
		})
	}
}
