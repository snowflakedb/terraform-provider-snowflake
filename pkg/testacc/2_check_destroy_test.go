package testacc

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func ComposeCheckDestroy(t *testing.T, resources ...resources.Resource) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		errs := make([]error, 0, len(resources))
		for _, resource := range resources {
			checkFunc := CheckDestroy(t, resource)
			errs = append(errs, checkFunc(s))
		}
		return errors.Join(errs...)
	}
}

func CheckDestroy(t *testing.T, resource resources.Resource) func(*terraform.State) error {
	t.Helper()
	return checkDestroy(t, resource, decodeSnowflakeId)
}

// CheckDestroyUsingLegacyIdParsing is meant to be used in tests checking older provider versions with the legacy identifier logic.
func CheckDestroyUsingLegacyIdParsing(t *testing.T, resource resources.Resource) func(*terraform.State) error {
	t.Helper()
	return checkDestroy(t, resource, decodeSnowflakeIdLegacy)
}

func checkDestroy(t *testing.T, resource resources.Resource, decodeSnowflakeIdFunc decodeSnowflakeIdFunc) func(*terraform.State) error {
	t.Helper()
	// TODO [SNOW-1653619]: use TestClient() here
	client := atc.defaultTestEnv.client
	t.Logf("running check destroy for resource %s", resource)

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resource.String() {
				continue
			}
			t.Logf("found resource %s in state", resource)
			ctx := context.Background()
			id, err := decodeSnowflakeIdFunc(rs, resource)
			if err != nil {
				return err
			}
			if id == nil {
				return fmt.Errorf("could not get the id of %s", resource)
			}
			showById, ok := showByIdFunctions[resource]
			if !ok {
				return fmt.Errorf("unsupported show by id in cleanup for %s, with id %v", resource, id.FullyQualifiedName())
			}
			if err := showById(ctx, client, id); err == nil {
				return fmt.Errorf("%s %v still exists", resource, id.FullyQualifiedName())
			} else {
				if _, ok := errors.AsType[*IncorrectIdentifierError](err); ok {
					return err
				} else {
					t.Logf("resource %s (%v) was dropped successfully in Snowflake, err: %v", resource, id.FullyQualifiedName(), err)
				}
			}
		}
		return nil
	}
}

func decodeSnowflakeId(rs *terraform.ResourceState, resource resources.Resource) (sdk.ObjectIdentifier, error) {
	switch resource {
	// resources using schema object identifier with arguments
	case resources.ExternalFunction,
		resources.FunctionJava,
		resources.FunctionJavascript,
		resources.FunctionPython,
		resources.FunctionScala,
		resources.FunctionSql,
		resources.ProcedureJava,
		resources.ProcedureJavascript,
		resources.ProcedurePython,
		resources.ProcedureScala,
		resources.ProcedureSql:
		return sdk.ParseSchemaObjectIdentifierWithArguments(rs.Primary.ID)
	// resources using legacy identifier encoding (with pipes)
	case resources.AccountAuthenticationPolicyAttachment,
		resources.AccountPasswordPolicyAttachment,
		resources.ApiIntegration,
		resources.CortexSearchService,
		resources.DynamicTable,
		resources.EmailNotificationIntegration,
		resources.ExternalTable,
		resources.FileFormat,
		resources.ManagedAccount,
		resources.MaterializedView,
		resources.NotificationIntegration,
		resources.Sequence,
		resources.Share,
		resources.Stage:
		return decodeSnowflakeIdLegacy(rs, resource)
	// Handling user separately, due to existing test with "." as part of the identifier.
	case resources.User:
		return sdk.ParseAccountObjectIdentifier(rs.Primary.ID)
	case resources.Account:
		id, err := sdk.ParseObjectIdentifierString(rs.Primary.ID)
		if err != nil {
			return id, err
		}
		return sdk.NewAccountObjectIdentifier(id.Name()), nil
	default:
		return sdk.ParseObjectIdentifierString(rs.Primary.ID)
	}
}

func decodeSnowflakeIdLegacy(rs *terraform.ResourceState, _ resources.Resource) (sdk.ObjectIdentifier, error) {
	return helpers.DecodeSnowflakeIDLegacy(rs.Primary.ID), nil
}

type supportedIdentifierTypes interface {
	sdk.AccountObjectIdentifier | sdk.DatabaseObjectIdentifier | sdk.SchemaObjectIdentifier | sdk.TableColumnIdentifier | sdk.SchemaObjectIdentifierWithArguments
}

type (
	runShowByIdFunc                                 func(context.Context, *sdk.Client, sdk.ObjectIdentifier) error
	showByIdFunc[T supportedIdentifierTypes, U any] func(context.Context, T) (U, error)
	decodeSnowflakeIdFunc                           func(rs *terraform.ResourceState, resource resources.Resource) (sdk.ObjectIdentifier, error)
)

func runShowById[T supportedIdentifierTypes, U any](ctx context.Context, id sdk.ObjectIdentifier, show showByIdFunc[T, U]) error {
	idCast, err := asId[T](id)
	if err != nil {
		return err
	}
	_, err = show(ctx, *idCast)
	return err
}

type IncorrectIdentifierError struct {
	expectedType string
	id           sdk.ObjectIdentifier
}

func (e *IncorrectIdentifierError) Error() string {
	return fmt.Sprintf("expected %s identifier type, but got: %T", e.expectedType, e.id)
}

func asId[T supportedIdentifierTypes](id sdk.ObjectIdentifier) (*T, error) {
	if idCast, ok := id.(T); !ok {
		return nil, &IncorrectIdentifierError{reflect.TypeFor[T]().Name(), id}
	} else {
		return &idCast, nil
	}
}

var showByIdFunctions = map[resources.Resource]runShowByIdFunc{
	resources.Account: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Accounts.ShowByID)
	},
	resources.AccountRole: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Roles.ShowByID)
	},
	resources.AggregationPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.AggregationPolicies.ShowByID)
	},
	resources.Alert: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Alerts.ShowByID)
	},
	resources.ApiAuthenticationIntegrationWithAuthorizationCodeGrant: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.ApiAuthenticationIntegrationWithClientCredentials: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.ApiAuthenticationIntegrationWithJwtBearer: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.ApiIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationAmazonApiGateway: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationAzureApiManagement: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationExternalMcpDynamicClient: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationExternalMcpOAuth2: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationGitRepositoryGithubApp: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationGitRepositoryOauth2: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationGitRepositoryPrivateLink: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationGitRepositoryToken: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.ApiIntegrationGoogleCloudApiGateway: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ApiIntegrations.ShowByID)
	},
	resources.AuthenticationPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.AuthenticationPolicies.ShowByID)
	},
	resources.BackupPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.BackupPolicies.ShowByID)
	},
	resources.CatalogIntegrationAwsGlue: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CatalogIntegrations.ShowByID)
	},
	resources.CatalogIntegrationObjectStorage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CatalogIntegrations.ShowByID)
	},
	resources.CatalogIntegrationOpenCatalog: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CatalogIntegrations.ShowByID)
	},
	resources.CatalogIntegrationIcebergRest: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CatalogIntegrations.ShowByID)
	},
	resources.CatalogLinkedDatabase: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Databases.ShowByID)
	},
	resources.PrimaryConnection: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Connections.ShowByID)
	},
	resources.PrivacyPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.PrivacyPolicies.ShowByID)
	},
	resources.CodeBundle: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CodeBundles.ShowByID)
	},
	resources.BackupSet: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.BackupSets.ShowByID)
	},
	resources.ComputePool: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ComputePools.ShowByID)
	},
	resources.CortexAgent: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CortexAgents.ShowByID)
	},
	resources.CortexSearchService: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.CortexSearchServices.ShowByID)
	},
	resources.DataMovementRule: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.DataMovementRules.ShowByID)
	},
	resources.Database: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Databases.ShowByID)
	},
	resources.DcmProject: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.DcmProjects.ShowByID)
	},
	resources.DbtProject: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.DbtProjects.ShowByID)
	},
	resources.DatabaseRole: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.DatabaseRoles.ShowByID)
	},
	resources.DataMovementPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.DataMovementPolicies.ShowByID)
	},
	resources.DynamicTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.DynamicTables.ShowByID)
	},
	resources.EmailNotificationIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.ExternalAccessIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ExternalAccessIntegrations.ShowByID)
	},
	resources.ExternalAzureStage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Stages.ShowByID)
	},
	resources.ExternalGcsStage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Stages.ShowByID)
	},
	resources.ExternalS3Stage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Stages.ShowByID)
	},
	resources.ExternalS3CompatibleStage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Stages.ShowByID)
	},
	resources.ExternalFunction: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ExternalFunctions.ShowByID)
	},
	resources.ExternalOauthSecurityIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.ExternalTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ExternalTables.ShowByID)
	},
	resources.ExternalVolume: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ExternalVolumes.ShowByID)
	},
	resources.FailoverGroup: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FailoverGroups.ShowByID)
	},
	resources.FailoverGroupSecondary: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FailoverGroups.ShowByID)
	},
	resources.FeaturePolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FeaturePolicies.ShowByID)
	},
	resources.FileFormat: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormatsLegacy.ShowByID)
	},
	resources.IngressPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.IngressPolicies.ShowByID)
	},
	resources.FunctionJava: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Functions.ShowByID)
	},
	resources.FunctionJavascript: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Functions.ShowByID)
	},
	resources.FunctionPython: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Functions.ShowByID)
	},
	resources.FunctionScala: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Functions.ShowByID)
	},
	resources.FunctionSql: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Functions.ShowByID)
	},
	resources.GitRepository: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.GitRepositories.ShowByID)
	},
	resources.IcebergTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.IcebergTables.ShowByID)
	},
	resources.IcebergTableFromDeltaFiles: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.IcebergTables.ShowByID)
	},
	resources.IcebergTableFromFiles: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.IcebergTables.ShowByID)
	},
	resources.IcebergTableFromAwsGlue: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.IcebergTables.ShowByID)
	},
	resources.IcebergTableFromRest: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.IcebergTables.ShowByID)
	},
	resources.ImageRepository: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ImageRepositories.ShowByID)
	},
	resources.HybridTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.HybridTables.ShowByID)
	},
	resources.InternalStage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Stages.ShowByID)
	},
	resources.JobService: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Services.ShowByID)
	},
	resources.JoinPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.JoinPolicies.ShowByID)
	},
	resources.LegacyServiceUser: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Users.ShowByID)
	},
	resources.Listing: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Listings.ShowByID)
	},
	resources.MaintenancePolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.MaintenancePolicies.ShowByID)
	},
	resources.ManagedAccount: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ManagedAccounts.ShowByID)
	},
	resources.MaskingPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.MaskingPolicies.ShowByID)
	},
	resources.MaterializedView: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.MaterializedViews.ShowByID)
	},
	resources.McpServer: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.McpServers.ShowByID)
	},
	resources.FileFormatCsv: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormats.ShowByID)
	},
	resources.FileFormatJson: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormats.ShowByID)
	},
	resources.FileFormatOrc: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormats.ShowByID)
	},
	resources.FileFormatAvro: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormats.ShowByID)
	},
	resources.FileFormatParquet: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormats.ShowByID)
	},
	resources.FileFormatXml: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.FileFormats.ShowByID)
	},
	resources.NetworkPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NetworkPolicies.ShowByID)
	},
	resources.NetworkRule: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NetworkRules.ShowByID)
	},
	resources.Notebook: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Notebooks.ShowByID)
	},
	resources.NotificationIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationEmail: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationInboundAzureStorageQueue: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationInboundGcpPubsub: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationInboundMultiQueue: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationOutboundAwsSns: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationOutboundAzureEventGrid: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationOutboundGcpPubsub: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.NotificationIntegrationWebhook: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.NotificationIntegrations.ShowByID)
	},
	resources.OauthIntegrationForCustomClients: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.OauthIntegrationForPartnerApplications: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.OpenflowConnector: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.OpenflowConnectors.ShowByID)
	},
	resources.OpenflowDeploymentByoc: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.OpenflowDeployments.ShowByID)
	},
	resources.OpenflowDeploymentSnowflakeManaged: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.OpenflowDeployments.ShowByID)
	},
	resources.OpenflowRuntime: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.OpenflowRuntimes.ShowByID)
	},
	resources.OrganizationListing: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Listings.ShowByID)
	},
	resources.PackagesPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.PackagesPolicies.ShowByID)
	},
	resources.PasswordPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.PasswordPolicies.ShowByID)
	},
	resources.Pipe: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Pipes.ShowByID)
	},
	resources.PostgresFork: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.PostgresInstances.ShowByID)
	},
	resources.PostgresInstance: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.PostgresInstances.ShowByID)
	},
	// A mirror ID is the plain mirror name, which parses as a single-part identifier. DESCRIBE_MIRROR returns no row for a dropped mirror.
	resources.PostgresMirror: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		_, err := client.PostgresMirrors.Describe(ctx, sdk.NewDescribePostgresMirrorRequest(*sdk.NewDescribePostgresMirrorArgumentsRequest(id.Name())))
		return err
	},
	resources.ProcedureJava: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Procedures.ShowByID)
	},
	resources.ProcedureJavascript: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Procedures.ShowByID)
	},
	resources.ProcedurePython: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Procedures.ShowByID)
	},
	resources.ProcedureScala: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Procedures.ShowByID)
	},
	resources.ProcedureSql: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Procedures.ShowByID)
	},
	resources.ProjectionPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ProjectionPolicies.ShowByID)
	},
	resources.Quota: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Quotas.ShowByID)
	},
	resources.ReplicationGroup: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ReplicationGroups.ShowByID)
	},
	resources.ReplicationGroupSecondary: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ReplicationGroups.ShowByID)
	},
	resources.ResourceMonitor: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.ResourceMonitors.ShowByID)
	},
	resources.RowAccessPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.RowAccessPolicies.ShowByID)
	},
	resources.Saml2SecurityIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.Schema: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Schemas.ShowByID)
	},
	resources.ScimSecurityIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SecurityIntegrations.ShowByID)
	},
	resources.SecondaryConnection: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Connections.ShowByID)
	},
	resources.SecondaryDatabase: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Databases.ShowByID)
	},
	resources.SecretWithAuthorizationCodeGrant: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Secrets.ShowByID)
	},
	resources.SecretWithBasicAuthentication: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Secrets.ShowByID)
	},
	resources.SecretWithClientCredentials: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Secrets.ShowByID)
	},
	resources.SecretWithGenericString: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Secrets.ShowByID)
	},
	resources.SemanticView: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SemanticViews.ShowByID)
	},
	resources.Service: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Services.ShowByID)
	},
	resources.Sequence: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Sequences.ShowByID)
	},
	resources.ServiceUser: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Users.ShowByID)
	},
	resources.SessionPolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.SessionPolicies.ShowByID)
	},
	resources.Share: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Shares.ShowByID)
	},
	resources.SharedDatabase: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Databases.ShowByID)
	},
	resources.Stage: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Stages.ShowByID)
	},
	resources.StorageIntegration: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.StorageIntegrations.ShowByID)
	},
	resources.StorageIntegrationAws: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.StorageIntegrations.ShowByID)
	},
	resources.StorageIntegrationAzure: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.StorageIntegrations.ShowByID)
	},
	resources.StorageIntegrationGcs: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.StorageIntegrations.ShowByID)
	},
	resources.StorageLifecyclePolicy: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.StorageLifecyclePolicies.ShowByID)
	},
	resources.StreamOnDirectoryTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Streams.ShowByID)
	},
	resources.StreamOnExternalTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Streams.ShowByID)
	},
	resources.StreamOnTable: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Streams.ShowByID)
	},
	resources.StreamOnView: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Streams.ShowByID)
	},
	resources.Streamlit: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Streamlits.ShowByID)
	},
	resources.Table: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Tables.ShowByID)
	},
	resources.Tag: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Tags.ShowByID)
	},
	resources.Task: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Tasks.ShowByID)
	},
	resources.User: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Users.ShowByID)
	},
	resources.View: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Views.ShowByID)
	},
	resources.WarehouseAdaptive: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Warehouses.ShowByID)
	},
	resources.WarehouseInteractive: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Warehouses.ShowByID)
	},
	resources.Warehouse: func(ctx context.Context, client *sdk.Client, id sdk.ObjectIdentifier) error {
		return runShowById(ctx, id, client.Warehouses.ShowByID)
	},
}

// CheckGrantAccountRoleDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckGrantAccountRoleDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_grant_account_role" {
				continue
			}
			parts := strings.Split(rs.Primary.ID, "|")
			roleName := parts[0]
			roleIdentifier := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(roleName)
			objectType := parts[1]
			targetIdentifier := parts[2]
			grants, err := testClient().Grant.ShowGrantsOfAccountRole(t, roleIdentifier)
			if err != nil {
				return nil
			}

			var found bool
			for _, grant := range grants {
				if grant.GrantedTo == sdk.ObjectType(objectType) {
					if grant.GranteeName.FullyQualifiedName() == targetIdentifier {
						found = true
						break
					}
				}
			}
			if found {
				return fmt.Errorf("role grant %v still exists", rs.Primary.ID)
			}
		}
		return nil
	}
}

// CheckGrantDatabaseRoleDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckGrantDatabaseRoleDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_grant_database_role" {
				continue
			}
			id := rs.Primary.ID
			ids := strings.Split(id, "|")
			databaseRoleName := ids[0]
			objectType := ids[1]
			parentRoleName := ids[2]
			grants, err := testClient().Grant.ShowGrantsOfDatabaseRole(t, sdk.NewDatabaseObjectIdentifierFromFullyQualifiedName(databaseRoleName))
			if err != nil {
				continue
			}
			for _, grant := range grants {
				if grant.GrantedTo == sdk.ObjectType(objectType) {
					if grant.GranteeName.FullyQualifiedName() == parentRoleName {
						return fmt.Errorf("database role grant %v still exists", grant)
					}
				}
			}
		}
		return nil
	}
}

// CheckAccountRolePrivilegesRevoked is a custom check that should be later incorporated into generic CheckDestroy
func CheckAccountRolePrivilegesRevoked(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return checkAccountRolePrivilegesRevoked(t, 0)
}

// CheckAccountRolePrivilegesRevokedAtMost checks if the number of granted privileges is less than or equal to the given number
func CheckAccountRolePrivilegesRevokedAtMost(t *testing.T, atMost int) func(*terraform.State) error {
	t.Helper()

	return checkAccountRolePrivilegesRevoked(t, atMost)
}

func checkAccountRolePrivilegesRevoked(t *testing.T, atMost int) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_grant_privileges_to_account_role" {
				continue
			}

			id := sdk.NewAccountObjectIdentifierFromFullyQualifiedName(rs.Primary.Attributes["account_role_name"])
			grants, err := testClient().Grant.ShowGrantsToAccountRole(t, id)
			if err != nil {
				if errors.Is(err, sdk.ErrObjectNotExistOrAuthorized) {
					continue
				}
				return err
			}
			var grantedPrivileges []string
			for _, grant := range grants {
				grantedPrivileges = append(grantedPrivileges, grant.Privilege)
			}
			if len(grantedPrivileges) > atMost {
				return fmt.Errorf("account role (%s) is still granted with more than %d privileges: %v", id.FullyQualifiedName(), atMost, grantedPrivileges)
			}
		}
		return nil
	}
}

// CheckDatabaseRolePrivilegesRevoked is a custom checks that should be later incorporated into generic CheckDestroy
func CheckDatabaseRolePrivilegesRevoked(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_grant_privileges_to_database_role" {
				continue
			}

			id := sdk.NewDatabaseObjectIdentifierFromFullyQualifiedName(rs.Primary.Attributes["database_role_name"])
			grants, err := testClient().Grant.ShowGrantsToDatabaseRole(t, id)
			if err != nil {
				return err
			}
			var grantedPrivileges []string
			for _, grant := range grants {
				// usage is the default privilege available after creation (it won't be revoked)
				if grant.Privilege != "USAGE" {
					grantedPrivileges = append(grantedPrivileges, grant.Privilege)
				}
			}
			if len(grantedPrivileges) > 0 {
				return fmt.Errorf("database role (%s) is still granted, granted privileges %v", id.FullyQualifiedName(), grantedPrivileges)
			}
		}
		return nil
	}
}

// CheckSharePrivilegesRevoked is a custom checks that should be later incorporated into generic CheckDestroy
func CheckSharePrivilegesRevoked(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return func(state *terraform.State) error {
		for _, rs := range state.RootModule().Resources {
			if rs.Type != "snowflake_grant_privileges_to_share" {
				continue
			}

			id := sdk.NewExternalObjectIdentifierFromFullyQualifiedName(rs.Primary.Attributes["to_share"])
			grants, err := testClient().Grant.ShowGrantsToShare(t, sdk.NewAccountObjectIdentifier(id.Name()))
			if err != nil {
				return err
			}
			var grantedPrivileges []string
			for _, grant := range grants {
				grantedPrivileges = append(grantedPrivileges, grant.Privilege)
			}
			if len(grantedPrivileges) > 0 {
				return fmt.Errorf("share (%s) is still granted with privileges: %v", id.FullyQualifiedName(), grantedPrivileges)
			}
		}
		return nil
	}
}

// CheckUserPasswordPolicyAttachmentDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckUserPasswordPolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkUserPolicyAttachmentDestroy(t, resources.UserPasswordPolicyAttachment, sdk.PolicyKindPasswordPolicy)
}

// CheckAccountPasswordPolicyAttachmentDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckAccountPasswordPolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkAccountPolicyAttachmentDestroy(t, resources.AccountPasswordPolicyAttachment, sdk.PolicyKindPasswordPolicy)
}

// CheckUserAuthenticationPolicyAttachmentDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckUserAuthenticationPolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkUserPolicyAttachmentDestroy(t, resources.UserAuthenticationPolicyAttachment, sdk.PolicyKindAuthenticationPolicy)
}

// CheckAccountAuthenticationPolicyAttachmentDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckAccountAuthenticationPolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkAccountPolicyAttachmentDestroy(t, resources.AccountAuthenticationPolicyAttachment, sdk.PolicyKindAuthenticationPolicy)
}

// CheckUserSessionPolicyAttachmentDestroy is a custom check that should be later incorporated into generic CheckDestroy
func CheckUserSessionPolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkUserPolicyAttachmentDestroy(t, resources.UserSessionPolicyAttachment, sdk.PolicyKindSessionPolicy)
}

// CheckAccountSessionPolicyAttachmentDestroy is a custom checks that should be later incorporated into generic CheckDestroy
func CheckAccountSessionPolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkAccountPolicyAttachmentDestroy(t, resources.AccountSessionPolicyAttachment, sdk.PolicyKindSessionPolicy)
}

// CheckTableStorageLifecyclePolicyAttachmentDestroy is a custom check that should be later incorporated into generic CheckDestroy
func CheckTableStorageLifecyclePolicyAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return checkPolicyAttachmentDestroy(t, resources.TableStorageLifecyclePolicyAttachment, func(rs *terraform.ResourceState) (sdk.ObjectIdentifier, error) {
		return sdk.ParseSchemaObjectIdentifier(rs.Primary.Attributes["table_name"])
	}, sdk.PolicyEntityDomainTable, sdk.PolicyKindStorageLifecyclePolicy)
}

// CheckResourceTagUnset is a custom check that should be later incorporated into generic CheckDestroy
func CheckResourceTagUnset(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_tag_association" {
				continue
			}
			objectType := sdk.ObjectType(rs.Primary.Attributes["object_type"])
			tagId, err := sdk.ParseSchemaObjectIdentifier(rs.Primary.Attributes["tag_id"])
			if err != nil {
				return err
			}
			idLen, err := strconv.Atoi(rs.Primary.Attributes["object_identifiers.#"])
			if err != nil {
				return err
			}
			for i := range idLen {
				idRaw := rs.Primary.Attributes[fmt.Sprintf("object_identifiers.%d", i)]
				var id sdk.ObjectIdentifier
				// TODO(SNOW-1229218): Use a common mapper to get object id.
				if objectType == sdk.ObjectTypeAccount {
					id, err = sdk.ParseAccountIdentifier(idRaw)
					if err != nil {
						return fmt.Errorf("invalid account id: %w", err)
					}
				} else {
					id, err = sdk.ParseObjectIdentifierString(idRaw)
					if err != nil {
						return fmt.Errorf("invalid object id: %w", err)
					}
				}
				if err := assertTagUnset(t, tagId, id, objectType); err != nil {
					return err
				}
			}
		}
		return nil
	}
}

// CheckTagUnset is a custom check that should be later incorporated into generic CheckDestroy
func CheckTagUnset(t *testing.T, tagId sdk.SchemaObjectIdentifier, id sdk.ObjectIdentifier, objectType sdk.ObjectType) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		return assertTagUnset(t, tagId, id, objectType)
	}
}

func assertTagUnset(t *testing.T, tagId sdk.SchemaObjectIdentifier, id sdk.ObjectIdentifier, objectType sdk.ObjectType) error {
	t.Helper()

	tag, err := testClient().Tag.GetForObject(t, tagId, id, objectType)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist or not authorized") {
			// Note: this can happen if the referenced object was deleted before; in this case, ignore the error
			t.Logf("could not get tag for %v : %v, continuing...", id.FullyQualifiedName(), err)
			return nil
		}
		return err
	}
	if tag != nil {
		return fmt.Errorf("tag %s for object %s expected to be empty, got %s", tagId.FullyQualifiedName(), id.FullyQualifiedName(), *tag)
	}
	return err
}

func CheckGrantApplicationRoleDestroy(s *terraform.State) error {
	client := TestAccProvider.Meta().(*provider.Context).Client
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "snowflake_grant_application_role" {
			continue
		}
		ctx := context.Background()
		id := rs.Primary.ID
		ids := strings.Split(id, "|")
		applicationRoleName := ids[0]
		objectType := ids[1]
		parentRoleName := ids[2]
		grants, err := client.Grants.Show(ctx, sdk.NewShowGrantsRequest().
			WithOf(*sdk.NewShowGrantsOfRequest().
				WithApplicationRole(sdk.NewDatabaseObjectIdentifierFromFullyQualifiedName(applicationRoleName))))
		if err != nil {
			continue
		}
		for _, grant := range grants {
			if grant.GrantedTo == sdk.ObjectType(objectType) {
				if grant.GranteeName.FullyQualifiedName() == parentRoleName {
					return fmt.Errorf("application role grant %v still exists", grant)
				}
			}
		}
	}
	return nil
}

func CheckAccountParameterUnset(t *testing.T, paramName sdk.AccountParameter) func(*terraform.State) error {
	t.Helper()
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_account_parameter" {
				continue
			}
			parameter := testClient().Parameter.ShowAccountParameter(t, paramName)
			if parameter.Level != sdk.ParameterTypeSnowflakeDefault {
				return fmt.Errorf("expected parameter level empty, got %v", parameter.Level)
			}
		}
		return nil
	}
}

func CheckAccountParameterUnsetToDefaultLevel(t *testing.T, paramName sdk.AccountParameter, defaultLevel sdk.ParameterType) func(*terraform.State) error {
	t.Helper()
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_account_parameter" {
				continue
			}
			parameter := testClient().Parameter.ShowAccountParameter(t, paramName)
			if parameter.Level != defaultLevel {
				return fmt.Errorf("expected parameter level %v, got %v", defaultLevel, parameter.Level)
			}
		}
		return nil
	}
}

func CheckUserProgrammaticAccessTokenDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()
	return func(s *terraform.State) error {
		client := TestAccProvider.Meta().(*provider.Context).Client
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "snowflake_user_programmatic_access_token" {
				continue
			}
			idRaw := rs.Primary.ID
			ids := helpers.ParseResourceIdentifier(idRaw)
			userId := sdk.NewAccountObjectIdentifier(ids[0])
			tokenName := sdk.NewAccountObjectIdentifier(ids[1])
			token, err := client.Users.ShowProgrammaticAccessTokenByNameSafely(context.Background(), userId, tokenName)
			if token != nil ||
				(err != nil && !errors.Is(err, sdk.ErrObjectNotFound)) {
				return fmt.Errorf("programmatic access token %v for user %s still exists", token, userId.Name())
			}
		}
		return nil
	}
}

func checkUserPolicyAttachmentDestroy(t *testing.T, resource resources.Resource, policyKind sdk.PolicyKind) func(*terraform.State) error {
	t.Helper()
	return checkPolicyAttachmentDestroy(t, resource, func(rs *terraform.ResourceState) (sdk.ObjectIdentifier, error) {
		return sdk.NewAccountObjectIdentifierFromFullyQualifiedName(rs.Primary.Attributes["user_name"]), nil
	}, sdk.PolicyEntityDomainUser, policyKind)
}

func checkAccountPolicyAttachmentDestroy(t *testing.T, resource resources.Resource, policyKind sdk.PolicyKind) func(*terraform.State) error {
	t.Helper()
	return checkPolicyAttachmentDestroy(t, resource, func(_ *terraform.ResourceState) (sdk.ObjectIdentifier, error) {
		return sdk.NewAccountIdentifierFromAccountLocator(testClient().GetAccountLocator()), nil
	}, sdk.PolicyEntityDomainAccount, policyKind)
}

func checkPolicyAttachmentDestroy(t *testing.T, resource resources.Resource, getEntityId func(rs *terraform.ResourceState) (sdk.ObjectIdentifier, error), entityDomain sdk.PolicyEntityDomain, policyKind sdk.PolicyKind) func(*terraform.State) error {
	t.Helper()
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resource.String() {
				continue
			}
			entityId, err := getEntityId(rs)
			if err != nil {
				return err
			}
			policyReferences, err := testClient().PolicyReferences.GetPolicyReferences(t, entityId, entityDomain)
			if err != nil {
				if strings.Contains(err.Error(), "does not exist or not authorized") {
					// Note: this can happen if the policy reference or the referenced entity has been deleted as well; in this case, ignore the error
					continue
				}
				return err
			}

			for _, ref := range policyReferences {
				if ref.PolicyKind == policyKind {
					return fmt.Errorf("%s attachment on %s still exists (policy %s)", policyKind, entityId.FullyQualifiedName(), ref.PolicyName)
				}
			}
		}
		return nil
	}
}

// CheckIntelligenceCortexAgentAttachmentDestroy is a custom check that should be later incorporated into generic CheckDestroy.
func CheckIntelligenceCortexAgentAttachmentDestroy(t *testing.T) func(*terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resources.IntelligenceCortexAgentAttachment.String() {
				continue
			}

			intelligenceId, err := sdk.ParseAccountObjectIdentifier(rs.Primary.Attributes["snowflake_intelligence_name"])
			if err != nil {
				return err
			}
			agentId, err := sdk.ParseSchemaObjectIdentifier(rs.Primary.Attributes["cortex_agent_name"])
			if err != nil {
				return err
			}

			agents, err := testClient().SnowflakeIntelligence.ShowAgents(t, intelligenceId)
			if err != nil {
				if errors.Is(err, sdk.ErrObjectNotExistOrAuthorized) || errors.Is(err, sdk.ErrDoesNotExistOrOperationCannotBePerformed) {
					continue
				}
				return err
			}

			_, err = collections.FindFirst(agents, func(agent sdk.SnowflakeIntelligenceAgent) bool {
				return agent.ID().FullyQualifiedName() == agentId.FullyQualifiedName()
			})
			if err == nil {
				return fmt.Errorf("agent %s is still attached to Snowflake Intelligence %s", agentId.FullyQualifiedName(), intelligenceId.FullyQualifiedName())
			}
		}
		return nil
	}
}
