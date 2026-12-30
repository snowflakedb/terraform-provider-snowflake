package helpers

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type SnowflakeDefaultsClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewSnowflakeDefaultsClient(context *TestClientContext) *SnowflakeDefaultsClient {
	return &SnowflakeDefaultsClient{
		context: context,
	}
}

func (c *SnowflakeDefaultsClient) WarehouseGenerationEmptyByDefault(t *testing.T) bool {
	t.Helper()
	if c.context.snowflakeEnvironment == testenvs.SnowflakePreProdGovEnvironment {
		return true
	}
	return false
}

// DefaultQuotedIdentifiersIgnoreCaseLevel returns the expected parameter level for
// QUOTED_IDENTIFIERS_IGNORE_CASE on a newly created object. Prod accounts surface the
// Snowflake default (empty level); non-prod accounts have it set at ACCOUNT level.
func (c *SnowflakeDefaultsClient) DefaultQuotedIdentifiersIgnoreCaseLevel(t *testing.T) sdk.ParameterType {
	t.Helper()
	if c.context.snowflakeEnvironment != testenvs.SnowflakeProdEnvironment {
		return sdk.ParameterTypeAccount
	}
	return sdk.ParameterTypeSnowflakeDefault
}

// DefaultStatementTimeoutInSecondsLevel returns the expected parameter level for
// STATEMENT_TIMEOUT_IN_SECONDS on a newly created object. Prod inherits the
// Snowflake default (empty level). Non-prod accounts currently surface ACCOUNT.
// The value is the catalog default, 172800, in both environments.
func (c *SnowflakeDefaultsClient) DefaultStatementTimeoutInSecondsLevel(t *testing.T) sdk.ParameterType {
	t.Helper()
	if c.context.snowflakeEnvironment != testenvs.SnowflakeProdEnvironment {
		return sdk.ParameterTypeAccount
	}
	return sdk.ParameterTypeSnowflakeDefault
}

// DefaultMfaEnrollment returns the expected mfa_enrollment value for a newly created
// authentication policy without an explicit mfa_enrollment setting.
// Prod accounts still use the legacy OPTIONAL default; non-prod accounts have
// already moved to the REQUIRED default (Snowflake is deprecating OPTIONAL).
func (c *SnowflakeDefaultsClient) DefaultMfaEnrollment(t *testing.T) string {
	t.Helper()
	if c.context.snowflakeEnvironment != testenvs.SnowflakeProdEnvironment {
		return string(sdk.MfaEnrollmentReadOptionRequired)
	}
	return string(sdk.MfaEnrollmentOptionOptional)
}

// DefaultEnableCortexAnalystLevel returns the expected parameter level for
// ENABLE_CORTEX_ANALYST after unset. Prod accounts surface SYSTEM; non-prod
// accounts inherit the Snowflake default (empty level).
func (c *SnowflakeDefaultsClient) DefaultEnableCortexAnalystLevel(t *testing.T) sdk.ParameterType {
	t.Helper()
	if c.context.snowflakeEnvironment == testenvs.SnowflakeProdEnvironment {
		return sdk.ParameterTypeSystem
	}
	return sdk.ParameterTypeSnowflakeDefault
}

// DefaultEnableNotebookCreationInPersonalDbLevel returns the expected parameter
// level for ENABLE_NOTEBOOK_CREATION_IN_PERSONAL_DB after unset. Prod accounts
// surface SYSTEM; non-prod accounts inherit the Snowflake default (empty level).
func (c *SnowflakeDefaultsClient) DefaultEnableNotebookCreationInPersonalDbLevel(t *testing.T) sdk.ParameterType {
	t.Helper()
	if c.context.snowflakeEnvironment == testenvs.SnowflakeProdEnvironment {
		return sdk.ParameterTypeSystem
	}
	return sdk.ParameterTypeSnowflakeDefault
}

// AssertBuiltInPolicyIsSetOnAccount checks that the Snowflake BUILT-IN policy of the given kind
// (e.g. PASSWORD, AUTHENTICATION) is the only one set on the account. It uses a raw SHOW query,
// because the SDK filters out rows without a database and schema.
func (c *SnowflakeDefaultsClient) AssertBuiltInPolicyIsSetOnAccount(t *testing.T, policyKind string) {
	t.Helper()

	rows, err := c.context.client.QueryUnsafe(context.Background(), fmt.Sprintf("SHOW %s POLICIES ON ACCOUNT", policyKind))
	require.NoError(t, err)

	var builtInFound bool
	for _, row := range rows {
		if unsafeRowValue(row, "name") != "BUILT-IN" {
			continue
		}
		require.Equal(t, "SYSTEM", unsafeRowValue(row, "set_on"))
		require.Nil(t, unsafeRowValue(row, "database_name"))
		require.Nil(t, unsafeRowValue(row, "schema_name"))
		builtInFound = true
	}
	require.True(t, builtInFound, "BUILT-IN %s policy is not set on the account", policyKind)
	require.Len(t, rows, 1, "expected no user-defined %s policy set on the account", policyKind)
}

func unsafeRowValue(row map[string]*any, column string) any {
	if v, ok := row[column]; ok && v != nil {
		return *v
	}
	return nil
}
