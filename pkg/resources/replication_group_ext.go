package resources

import (
	"context"
	"errors"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Listed on the replication group SSOT object and appended to the generated customdiff.All.
var replicationGroupRecreateWhenNotPrimary = RecreateWhenResourceBoolFieldChangedExternally("is_primary", true)

func replicationGroupApplyCreateOptionalsExt(d *schema.ResourceData, request *sdk.CreateReplicationGroupRequest) error {
	// CREATE has no COMMENT clause. Comment is set with ALTER.
	return errors.Join(
		listValueCreate(d, "object_types", &request.ObjectTypes, enumFromAny(sdk.ToReplicationGroupObjectType)),
		listValueCreate(d, "allowed_databases", &request.AllowedDatabases, toReplicationGroupAllowedDatabases),
		listValueCreate(d, "allowed_external_volumes", &request.AllowedExternalVolumes, toReplicationGroupAllowedExternalVolumes),
		listValueCreate(d, "allowed_shares", &request.AllowedShares, toReplicationGroupAllowedShares),
		listValueCreate(d, "allowed_integration_types", &request.AllowedIntegrationTypes, enumFromAny(sdk.ToReplicationGroupIntegrationType)),
		setMappedValueCreateBuilder(d, "allowed_accounts", func(values []sdk.AccountIdentifier) *sdk.CreateReplicationGroupRequest {
			request.AllowedAccounts = values
			return request
		}, toReplicationGroupAllowedAccounts),
		booleanStringAttributeCreateBuilder(d, "ignore_edition_check", request.WithIgnoreEditionCheck),
		stringAttributeCreateBuilder(d, "replication_schedule", request.WithReplicationSchedule),
		accountObjectIdentifierAttributeCreateBuilder(d, "error_integration", request.WithErrorIntegration),
	)
}

func replicationGroupNewCreateRequestExt(_ *schema.ResourceData, id sdk.AccountObjectIdentifier) (*sdk.CreateReplicationGroupRequest, error) {
	// OBJECT_TYPES and ALLOWED_ACCOUNTS are constructor arguments. ApplyCreateOptionals fills them.
	return sdk.NewCreateReplicationGroupRequest(id, nil, nil), nil
}

// SHOW lists the source account among the allowed accounts.
func replicationGroupAfterSetConfigFieldsExt(ctx context.Context, d *schema.ResourceData, meta any, group *sdk.ReplicationGroup) error {
	allowedAccounts, err := allowedAccountsWithoutCurrent(ctx, meta, group.AllowedAccounts)
	if err != nil {
		return err
	}
	return d.Set("allowed_accounts", collections.Map(allowedAccounts, sdk.AccountIdentifier.FullyQualifiedName))
}

func toReplicationGroupAllowedDatabases(value any) (sdk.AccountObjectIdentifier, error) {
	return sdk.ParseAccountObjectIdentifier(value.(string))
}

func toReplicationGroupAllowedExternalVolumes(value any) (sdk.AccountObjectIdentifier, error) {
	return sdk.ParseAccountObjectIdentifier(value.(string))
}

func toReplicationGroupAllowedShares(value any) (sdk.AccountObjectIdentifier, error) {
	return sdk.ParseAccountObjectIdentifier(value.(string))
}

func toReplicationGroupAllowedAccounts(value any) (sdk.AccountIdentifier, error) {
	return sdk.ParseAccountIdentifier(value.(string))
}
