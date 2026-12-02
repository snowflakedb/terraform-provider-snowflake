package resources

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataMovementPolicyDescribeInSdkExt(ctx context.Context, meta any, id sdk.SchemaObjectIdentifier) (*sdk.DataMovementPolicyDetails, error) {
	return meta.(*provider.Context).Client.DataMovementPolicies.DescribeDetails(ctx, id)
}

// Read keeps the rule lists from config, because DESCRIBE returns rule names without database and schema. A list whose
// names differ from DESCRIBE is stored with the DESCRIBE names qualified by the policy schema, so the next plan restores
// the configured rules.
func dataMovementPolicySetDescribeOutputExt(d *schema.ResourceData, id sdk.SchemaObjectIdentifier, details *sdk.DataMovementPolicyDetails, describeErr error, withExternalChangesMarking bool) error {
	if describeErr != nil {
		return describeErr
	}
	if !withExternalChangesMarking {
		return nil
	}
	return errors.Join(
		dataMovementPolicyMarkRulesChangedExternally(d, id, "enforce_rules", details.EnforceRules),
		dataMovementPolicyMarkRulesChangedExternally(d, id, "alert_rules", details.AlertRules),
	)
}

func dataMovementPolicyMarkRulesChangedExternally(d *schema.ResourceData, policyId sdk.SchemaObjectIdentifier, key string, describedNames []string) error {
	stateRules, err := collections.MapErr(expandStringList(d.Get(key).(*schema.Set).List()), sdk.ParseSchemaObjectIdentifier)
	if err != nil {
		return err
	}
	stateNames := collections.Map(stateRules, func(rule sdk.SchemaObjectIdentifier) string { return strings.ToUpper(rule.Name()) })
	snowflakeNames := collections.Map(describedNames, strings.ToUpper)
	slices.Sort(stateNames)
	slices.Sort(snowflakeNames)
	if slices.Equal(stateNames, snowflakeNames) {
		return nil
	}
	return d.Set(key, dataMovementPolicyRulesInPolicySchema(policyId, describedNames))
}

func dataMovementPolicyRulesInPolicySchema(policyId sdk.SchemaObjectIdentifier, names []string) []string {
	return collections.Map(names, func(name string) string {
		return sdk.NewSchemaObjectIdentifierInSchema(policyId.SchemaId(), name).FullyQualifiedName()
	})
}

func dataMovementPolicySetFieldsNotSetByReadExt(d *schema.ResourceData, id sdk.SchemaObjectIdentifier, dataMovementPolicy *sdk.DataMovementPolicy, _ bool) error {
	return errors.Join(
		d.Set("name", id.Name()),
		d.Set("database", id.DatabaseName()),
		d.Set("schema", id.SchemaName()),
		d.Set("comment", dataMovementPolicy.Comment),
		// Import starts with empty rule lists. Read fills them from DESCRIBE, qualified with the policy schema.
		d.Set("enforce_rules", []string{}),
		d.Set("alert_rules", []string{}),
	)
}

func toDataMovementPolicyEnforceRules(value any) (sdk.SchemaObjectIdentifier, error) {
	return sdk.ParseSchemaObjectIdentifier(value.(string))
}

func toDataMovementPolicyAlertRules(value any) (sdk.SchemaObjectIdentifier, error) {
	return sdk.ParseSchemaObjectIdentifier(value.(string))
}
