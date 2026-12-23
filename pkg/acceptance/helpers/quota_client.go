package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type QuotaClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewQuotaClient(context *TestClientContext, idsGenerator *IdsGenerator) *QuotaClient {
	return &QuotaClient{context: context, ids: idsGenerator}
}

func (c *QuotaClient) client() sdk.Quotas {
	return c.context.client.Quotas
}

func (c *QuotaClient) Create(t *testing.T) (*sdk.Quota, func()) {
	t.Helper()
	return c.CreateWithId(t, c.ids.RandomSchemaObjectIdentifier())
}

func (c *QuotaClient) CreateWithId(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.Quota, func()) {
	t.Helper()
	return c.CreateWithRequest(t, id, sdk.NewCreateQuotaRequest(id))
}

func (c *QuotaClient) CreateWithRequest(t *testing.T, id sdk.SchemaObjectIdentifier, request *sdk.CreateQuotaRequest) (*sdk.Quota, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, request)
	require.NoError(t, err)

	quota, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return quota, c.DropFunc(t, id)
}

func (c *QuotaClient) DropFunc(t *testing.T, id sdk.SchemaObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().DropSafely(ctx, id)
		require.NoError(t, err)
	}
}

func (c *QuotaClient) Show(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.Quota, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().ShowByID(ctx, id)
}

func (c *QuotaClient) DescribeDetails(t *testing.T, id sdk.SchemaObjectIdentifier) (*sdk.QuotaDetails, error) {
	t.Helper()
	ctx := context.Background()

	return c.client().DescribeDetails(ctx, id)
}

// AddSharedResourceWholeDomain adds all the resources of the domain.
func (c *QuotaClient) AddSharedResourceWholeDomain(t *testing.T, id sdk.SchemaObjectIdentifier, domain sdk.QuotaSharedResourceDomain) {
	t.Helper()
	c.addSharedResource(t, id, sdk.NewQuotaAddSharedResourceArgsRequest().WithWholeDomain(*sdk.NewQuotaAddSharedResourceArgsWholeDomainRequest(domain)))
}

// AddSharedResourceByName adds a resource of a domain that is identified by a plain name (AI FUNCTION and SNOWFLAKE COCO).
func (c *QuotaClient) AddSharedResourceByName(t *testing.T, id sdk.SchemaObjectIdentifier, domain sdk.QuotaSharedResourceDomain, name string) {
	t.Helper()
	args := sdk.NewQuotaAddSharedResourceArgsRequest()
	switch domain {
	case sdk.QuotaSharedResourceDomainAiFunction:
		args.WithAiFunction(*sdk.NewQuotaAddSharedResourceArgsAiFunctionRequest(name))
	case sdk.QuotaSharedResourceDomainSnowflakeCoco:
		args.WithSnowflakeCoco(*sdk.NewQuotaAddSharedResourceArgsSnowflakeCocoRequest(name))
	default:
		require.FailNowf(t, "unsupported domain", "domain %s is not identified by a name", domain)
	}
	c.addSharedResource(t, id, args)
}

// AddSharedResourceWithId adds a resource of a domain that is identified by an object identifier:
// an AccountObjectIdentifier for WAREHOUSE, SNOWFLAKE COWORK, and AI GATEWAY, and a SchemaObjectIdentifier for CORTEX AGENT.
func (c *QuotaClient) AddSharedResourceWithId(t *testing.T, id sdk.SchemaObjectIdentifier, domain sdk.QuotaSharedResourceDomain, objectId sdk.ObjectIdentifier) {
	t.Helper()
	args := sdk.NewQuotaAddSharedResourceArgsRequest()
	switch objectId := objectId.(type) {
	case sdk.AccountObjectIdentifier:
		switch domain {
		case sdk.QuotaSharedResourceDomainWarehouse:
			args.WithWarehouse(*sdk.NewQuotaAddSharedResourceArgsWarehouseRequest(objectId))
		case sdk.QuotaSharedResourceDomainSnowflakeCowork:
			args.WithSnowflakeCowork(*sdk.NewQuotaAddSharedResourceArgsSnowflakeCoworkRequest(objectId))
		case sdk.QuotaSharedResourceDomainAiGateway:
			args.WithAiGateway(*sdk.NewQuotaAddSharedResourceArgsAiGatewayRequest(objectId))
		default:
			require.FailNowf(t, "unsupported domain", "domain %s is not identified by an account object identifier", domain)
		}
	case sdk.SchemaObjectIdentifier:
		if domain != sdk.QuotaSharedResourceDomainCortexAgent {
			require.FailNowf(t, "unsupported domain", "domain %s is not identified by a schema object identifier", domain)
		}
		args.WithCortexAgent(*sdk.NewQuotaAddSharedResourceArgsCortexAgentRequest(objectId))
	default:
		require.FailNowf(t, "unsupported identifier", "identifier type %T is not supported for domain %s", objectId, domain)
	}
	c.addSharedResource(t, id, args)
}

func (c *QuotaClient) addSharedResource(t *testing.T, id sdk.SchemaObjectIdentifier, args *sdk.QuotaAddSharedResourceArgsRequest) {
	t.Helper()
	_, err := c.client().AddSharedResource(context.Background(), sdk.NewAddSharedResourceQuotaRequest(id, *args))
	require.NoError(t, err)
}

// RemoveSharedResourceWholeDomain removes all the resources of the domain.
func (c *QuotaClient) RemoveSharedResourceWholeDomain(t *testing.T, id sdk.SchemaObjectIdentifier, domain sdk.QuotaSharedResourceDomain) {
	t.Helper()
	c.removeSharedResource(t, id, sdk.NewQuotaRemoveSharedResourceArgsRequest().WithWholeDomain(*sdk.NewQuotaRemoveSharedResourceArgsWholeDomainRequest(domain)))
}

// RemoveSharedResourceByName is the counterpart of AddSharedResourceByName.
func (c *QuotaClient) RemoveSharedResourceByName(t *testing.T, id sdk.SchemaObjectIdentifier, domain sdk.QuotaSharedResourceDomain, name string) {
	t.Helper()
	args := sdk.NewQuotaRemoveSharedResourceArgsRequest()
	switch domain {
	case sdk.QuotaSharedResourceDomainAiFunction:
		args.WithAiFunction(*sdk.NewQuotaRemoveSharedResourceArgsAiFunctionRequest(name))
	case sdk.QuotaSharedResourceDomainSnowflakeCoco:
		args.WithSnowflakeCoco(*sdk.NewQuotaRemoveSharedResourceArgsSnowflakeCocoRequest(name))
	default:
		require.FailNowf(t, "unsupported domain", "domain %s is not identified by a name", domain)
	}
	c.removeSharedResource(t, id, args)
}

// RemoveSharedResourceWithId is the counterpart of AddSharedResourceWithId.
func (c *QuotaClient) RemoveSharedResourceWithId(t *testing.T, id sdk.SchemaObjectIdentifier, domain sdk.QuotaSharedResourceDomain, objectId sdk.ObjectIdentifier) {
	t.Helper()
	args := sdk.NewQuotaRemoveSharedResourceArgsRequest()
	switch objectId := objectId.(type) {
	case sdk.AccountObjectIdentifier:
		switch domain {
		case sdk.QuotaSharedResourceDomainWarehouse:
			args.WithWarehouse(*sdk.NewQuotaRemoveSharedResourceArgsWarehouseRequest(objectId))
		case sdk.QuotaSharedResourceDomainSnowflakeCowork:
			args.WithSnowflakeCowork(*sdk.NewQuotaRemoveSharedResourceArgsSnowflakeCoworkRequest(objectId))
		case sdk.QuotaSharedResourceDomainAiGateway:
			args.WithAiGateway(*sdk.NewQuotaRemoveSharedResourceArgsAiGatewayRequest(objectId))
		default:
			require.FailNowf(t, "unsupported domain", "domain %s is not identified by an account object identifier", domain)
		}
	case sdk.SchemaObjectIdentifier:
		if domain != sdk.QuotaSharedResourceDomainCortexAgent {
			require.FailNowf(t, "unsupported domain", "domain %s is not identified by a schema object identifier", domain)
		}
		args.WithCortexAgent(*sdk.NewQuotaRemoveSharedResourceArgsCortexAgentRequest(objectId))
	default:
		require.FailNowf(t, "unsupported identifier", "identifier type %T is not supported for domain %s", objectId, domain)
	}
	c.removeSharedResource(t, id, args)
}

func (c *QuotaClient) removeSharedResource(t *testing.T, id sdk.SchemaObjectIdentifier, args *sdk.QuotaRemoveSharedResourceArgsRequest) {
	t.Helper()
	_, err := c.client().RemoveSharedResource(context.Background(), sdk.NewRemoveSharedResourceQuotaRequest(id, *args))
	require.NoError(t, err)
}

func (c *QuotaClient) SetPerUserLimit(t *testing.T, id sdk.SchemaObjectIdentifier, limit int, cycle sdk.QuotaCycle) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().SetPerUserLimit(ctx, sdk.NewSetPerUserLimitQuotaRequest(id, *sdk.NewQuotaSetPerUserLimitArgsRequest(limit).WithCycle(cycle)))
	require.NoError(t, err)
}

func (c *QuotaClient) SetBlockEnforcementEnabled(t *testing.T, id sdk.SchemaObjectIdentifier, enabled bool, notifyUsers bool) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().SetBlockEnforcementEnabled(ctx, sdk.NewSetBlockEnforcementEnabledQuotaRequest(id, *sdk.NewQuotaSetBlockEnforcementEnabledArgsRequest(enabled).WithNotifyUsers(notifyUsers)))
	require.NoError(t, err)
}

func (c *QuotaClient) UnsetPerUserLimit(t *testing.T, id sdk.SchemaObjectIdentifier, cycle sdk.QuotaCycle) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().UnsetPerUserLimit(ctx, sdk.NewUnsetPerUserLimitQuotaRequest(id, *sdk.NewQuotaUnsetPerUserLimitArgsRequest(cycle)))
	require.NoError(t, err)
}

// IncludeUsers adds the users to the included ones; without users, it clears them.
func (c *QuotaClient) IncludeUsers(t *testing.T, id sdk.SchemaObjectIdentifier, users ...sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().IncludeUsers(ctx, sdk.NewIncludeUsersQuotaRequest(id, *sdk.NewQuotaIncludeUsersArgsRequestFromIds(users...)))
	require.NoError(t, err)
}

// ExcludeUsers adds the users to the excluded ones; without users, it clears them.
func (c *QuotaClient) ExcludeUsers(t *testing.T, id sdk.SchemaObjectIdentifier, users ...sdk.AccountObjectIdentifier) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().ExcludeUsers(ctx, sdk.NewExcludeUsersQuotaRequest(id, *sdk.NewQuotaExcludeUsersArgsRequest().
		WithByUser(*sdk.NewQuotaExcludeUsersByUserRequestFromIds(users...))))
	require.NoError(t, err)
}

// ExcludeUsersByTag replaces the excluded tags; without tags, it clears them.
func (c *QuotaClient) ExcludeUsersByTag(t *testing.T, id sdk.SchemaObjectIdentifier, tags ...sdk.QuotaExcludedUserTagRequest) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().ExcludeUsers(ctx, sdk.NewExcludeUsersQuotaRequest(id, *sdk.NewQuotaExcludeUsersArgsRequest().
		WithByTag(*sdk.NewQuotaExcludeUsersByTagRequest(tags))))
	require.NoError(t, err)
}

// SetUserTags replaces the tags that select users.
func (c *QuotaClient) SetUserTags(t *testing.T, id sdk.SchemaObjectIdentifier, operator sdk.QuotaUserTagsOperator, tags ...sdk.QuotaUserTagRequest) {
	t.Helper()
	ctx := context.Background()

	_, err := c.client().SetUserTags(ctx, sdk.NewSetUserTagsQuotaRequest(id, *sdk.NewQuotaSetUserTagsArgsRequest(tags, operator)))
	require.NoError(t, err)
}

func (c *QuotaClient) AddCustomAction(t *testing.T, id sdk.SchemaObjectIdentifier, procedureId sdk.SchemaObjectIdentifierWithArguments, arguments []string, strategy sdk.QuotaSpendStrategy, threshold int) {
	t.Helper()
	_, err := c.client().AddCustomAction(context.Background(), sdk.NewAddCustomActionQuotaRequest(id, *sdk.NewQuotaAddCustomActionArgsRequest(procedureId, arguments, strategy, threshold)))
	require.NoError(t, err)
}

// RemoveCustomActions removes the actions of both spend strategies at the threshold that call the procedure.
func (c *QuotaClient) RemoveCustomActions(t *testing.T, id sdk.SchemaObjectIdentifier, procedureId sdk.SchemaObjectIdentifierWithArguments, threshold int) {
	t.Helper()
	args := sdk.NewQuotaRemoveCustomActionsArgsRequest().WithThreshold(threshold).WithProcedureId(procedureId)
	_, err := c.client().RemoveCustomActions(context.Background(), sdk.NewRemoveCustomActionsQuotaRequest(id, *args))
	require.NoError(t, err)
}

func (c *QuotaClient) SetCycleStartAction(t *testing.T, id sdk.SchemaObjectIdentifier, procedureId sdk.SchemaObjectIdentifierWithArguments, arguments []string) {
	t.Helper()
	_, err := c.client().SetCycleStartAction(context.Background(), sdk.NewSetCycleStartActionQuotaRequest(id, *sdk.NewQuotaSetCycleStartActionArgsRequest(procedureId, arguments)))
	require.NoError(t, err)
}
