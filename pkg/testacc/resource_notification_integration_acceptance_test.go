//go:build non_account_level_tests

package testacc

import (
	"context"
	"errors"
	"fmt"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testprofiles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_NotificationIntegration_AutoGoogle(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"
	const gcpOtherPubsubSubscriptionName = "projects/project-1234/subscriptions/other"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegration),
		Steps: []resource.TestStep{
			{
				Config: googleAutoConfig(id, gcpPubsubSubscriptionName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "GCP_PUBSUB"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "gcp_pubsub_subscription_name", gcpPubsubSubscriptionName),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "gcp_pubsub_service_account"),
				),
			},
			// change parameters
			{
				Config: googleAutoConfig(id, gcpOtherPubsubSubscriptionName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "GCP_PUBSUB"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "gcp_pubsub_subscription_name", gcpOtherPubsubSubscriptionName),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "gcp_pubsub_service_account"),
				),
			},
			// IMPORT
			{
				ResourceName:      "snowflake_notification_integration.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_NotificationIntegration_AutoAzure(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	const azureStorageQueuePrimaryUri = "azure://great-bucket/great-path/"
	const azureOtherStorageQueuePrimaryUri = "azure://great-bucket/other-great-path/"
	const azureTenantId = "00000000-0000-0000-0000-000000000000"
	const azureOtherTenantId = "11111111-1111-1111-1111-111111111111"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegration),
		Steps: []resource.TestStep{
			{
				Config: azureAutoConfig(id, azureStorageQueuePrimaryUri, azureTenantId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "AZURE_STORAGE_QUEUE"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "azure_storage_queue_primary_uri", azureStorageQueuePrimaryUri),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "azure_tenant_id", azureTenantId),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
				),
			},
			// change parameters
			{
				Config: azureAutoConfig(id, azureOtherStorageQueuePrimaryUri, azureOtherTenantId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "AZURE_STORAGE_QUEUE"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "azure_storage_queue_primary_uri", azureOtherStorageQueuePrimaryUri),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "azure_tenant_id", azureOtherTenantId),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
				),
			},
			// IMPORT
			{
				ResourceName:      "snowflake_notification_integration.test",
				ImportState:       true,
				ImportStateVerify: true,
				// it is not returned in DESCRIBE for azure automated data load
				ImportStateVerifyIgnore: []string{"azure_tenant_id"},
			},
		},
	})
}

func TestAcc_NotificationIntegration_PushAmazon(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	const awsSnsTopicArn = "arn:aws:sns:us-east-2:123456789012:MyTopic"
	const awsOtherSnsTopicArn = "arn:aws:sns:us-east-2:123456789012:OtherTopic"
	const awsSnsRoleArn = "arn:aws:iam::000000000001:/role/test"
	const awsOtherSnsRoleArn = "arn:aws:iam::000000000001:/role/other"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegration),
		Steps: []resource.TestStep{
			{
				Config: amazonPushConfig(id, awsSnsTopicArn, awsSnsRoleArn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "AWS_SNS"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "aws_sns_topic_arn", awsSnsTopicArn),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "aws_sns_role_arn", awsSnsRoleArn),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "OUTBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "aws_sns_iam_user_arn"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "aws_sns_external_id"),
				),
			},
			// change parameters
			{
				Config: amazonPushConfig(id, awsOtherSnsTopicArn, awsOtherSnsRoleArn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "AWS_SNS"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "aws_sns_topic_arn", awsOtherSnsTopicArn),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "aws_sns_role_arn", awsOtherSnsRoleArn),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "OUTBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "aws_sns_iam_user_arn"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "aws_sns_external_id"),
				),
			},
			// IMPORT
			{
				ResourceName:      "snowflake_notification_integration.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_NotificationIntegration_changeNotificationProvider(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"
	const awsSnsTopicArn = "arn:aws:sns:us-east-2:123456789012:MyTopic"
	const awsSnsRoleArn = "arn:aws:iam::000000000001:/role/test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegration),
		Steps: []resource.TestStep{
			{
				Config: googleAutoConfig(id, gcpPubsubSubscriptionName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "GCP_PUBSUB"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "gcp_pubsub_subscription_name", gcpPubsubSubscriptionName),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "gcp_pubsub_service_account"),
				),
			},
			// change provider to AWS
			{
				Config: amazonPushConfig(id, awsSnsTopicArn, awsSnsRoleArn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "AWS_SNS"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "aws_sns_topic_arn", awsSnsTopicArn),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "aws_sns_role_arn", awsSnsRoleArn),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "OUTBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "aws_sns_iam_user_arn"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "aws_sns_external_id"),
				),
			},
		},
	})
}

// Outbound Google Cloud Pub/Sub integrations can be created only on a Google Cloud account, so the test uses its profile.
func TestAcc_NotificationIntegration_PushGoogle(t *testing.T) {
	id := gcpTestClient().Ids.RandomAccountObjectIdentifier()

	const gcpPubsubTopicName = "projects/project-1234/topics/top2"
	providerModel := providermodel.SnowflakeProvider().WithProfile(testprofiles.Gcp)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: gcpAccountProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: func(state *terraform.State) error {
			for _, rs := range state.RootModule().Resources {
				if rs.Type != resources.NotificationIntegration.String() {
					continue
				}
				integrationId, ok := helpers.DecodeSnowflakeIDLegacy(rs.Primary.ID).(sdk.AccountObjectIdentifier)
				if !ok {
					return fmt.Errorf("could not decode the id of %s", resources.NotificationIntegration)
				}
				if _, err := atc.gcpTestEnv.client.NotificationIntegrations.ShowByID(context.Background(), integrationId); err == nil || !errors.Is(err, sdk.ErrObjectNotFound) {
					return fmt.Errorf("notification integration %s still exists on the Google Cloud account or could not be checked: %v", integrationId.Name(), err)
				}
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, providerModel) + googlePushConfig(id, gcpPubsubTopicName, "", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "notification_provider", "GCP_PUBSUB"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "gcp_pubsub_topic_name", gcpPubsubTopicName),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "OUTBOUND"),
					resource.TestCheckResourceAttrSet("snowflake_notification_integration.test", "gcp_pubsub_service_account"),
				),
			},
			// change enabled and comment, which are updated in place
			{
				Config: accconfig.FromModels(t, providerModel) + googlePushConfig(id, gcpPubsubTopicName, "changed comment", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "false"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "comment", "changed comment"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "gcp_pubsub_topic_name", gcpPubsubTopicName),
				),
			},
			// remove the comment
			{
				Config: accconfig.FromModels(t, providerModel) + googlePushConfig(id, gcpPubsubTopicName, "", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "false"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "comment", ""),
				),
			},
			// IMPORT
			{
				ResourceName:      "snowflake_notification_integration.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TODO [SNOW-1348345]: handle after AZURE_EVENT_GRID is added to the resource
func TestAcc_NotificationIntegration_PushAzure(t *testing.T) {
	t.Skip("Skipping because the resource does not support the AZURE_EVENT_GRID provider. The SDK integration tests cover it on the Azure account.")
}

// proves issue https://github.com/Snowflake-Labs/terraform-provider-snowflake/issues/2501
func TestAcc_NotificationIntegration_migrateFromVersion085(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegration),
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.85.0"),
				Config:            providerConfig + googleAutoConfig(id, gcpPubsubSubscriptionName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
				),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   googleAutoConfigWithoutDirection(id, gcpPubsubSubscriptionName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "enabled", "true"),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "direction", "INBOUND"),
				),
			},
		},
	})
}

func TestAcc_NotificationIntegration_migrateFromVersion085_explicitType(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	const gcpPubsubSubscriptionName = "projects/project-1234/subscriptions/sub2"
	providerConfig := providermodel.V097CompatibleProviderConfig(t)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegration),
		Steps: []resource.TestStep{
			{
				PreConfig:         func() { SetV097CompatibleConfigWithServiceUserPathEnv(t) },
				ExternalProviders: ExternalProviderWithExactVersion("0.85.0"),
				Config:            providerConfig + googleAutoConfigWithExplicitType(id, gcpPubsubSubscriptionName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
				),
			},
			{
				PreConfig:                func() { UnsetConfigPathEnv(t) },
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   googleAutoConfig(id, gcpPubsubSubscriptionName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_notification_integration.test", "name", id.Name()),
				),
			},
		},
	})
}

func googleAutoConfig(id sdk.AccountObjectIdentifier, gcpPubsubSubscriptionName string) string {
	return fmt.Sprintf(`
resource "snowflake_notification_integration" "test" {
  name                            = "%[1]s"
  notification_provider           = "GCP_PUBSUB"
  gcp_pubsub_subscription_name    = "%[2]s"
  direction                       = "INBOUND"
}
`, id.Name(), gcpPubsubSubscriptionName)
}

func googlePushConfig(id sdk.AccountObjectIdentifier, gcpPubsubTopicName string, comment string, enabled bool) string {
	commentLine := ""
	if comment != "" {
		commentLine = fmt.Sprintf("comment = %q", comment)
	}
	return fmt.Sprintf(`
resource "snowflake_notification_integration" "test" {
  name                            = "%[1]s"
  notification_provider           = "GCP_PUBSUB"
  gcp_pubsub_topic_name           = "%[2]s"
  direction                       = "OUTBOUND"
  enabled                         = %[3]t
  %[4]s
}
`, id.Name(), gcpPubsubTopicName, enabled, commentLine)
}

func googleAutoConfigWithoutDirection(id sdk.AccountObjectIdentifier, gcpPubsubSubscriptionName string) string {
	return fmt.Sprintf(`
resource "snowflake_notification_integration" "test" {
  name                            = "%[1]s"
  notification_provider           = "GCP_PUBSUB"
  gcp_pubsub_subscription_name    = "%[2]s"
}
`, id.Name(), gcpPubsubSubscriptionName)
}

func googleAutoConfigWithExplicitType(id sdk.AccountObjectIdentifier, gcpPubsubSubscriptionName string) string {
	return fmt.Sprintf(`
resource "snowflake_notification_integration" "test" {
  type                            = "QUEUE"
  name                            = "%[1]s"
  notification_provider           = "GCP_PUBSUB"
  gcp_pubsub_subscription_name    = "%[2]s"
  direction                       = "INBOUND"
}
`, id.Name(), gcpPubsubSubscriptionName)
}

func azureAutoConfig(id sdk.AccountObjectIdentifier, azureStorageQueuePrimaryUri string, azureTenantId string) string {
	return fmt.Sprintf(`
resource "snowflake_notification_integration" "test" {
  name                            = "%[1]s"
  notification_provider			  = "AZURE_STORAGE_QUEUE"
  azure_storage_queue_primary_uri = "%[2]s"
  azure_tenant_id                 = "%[3]s"
}
`, id.Name(), azureStorageQueuePrimaryUri, azureTenantId)
}

func amazonPushConfig(id sdk.AccountObjectIdentifier, awsSnsTopicArn string, awsSnsRoleArn string) string {
	return fmt.Sprintf(`
resource "snowflake_notification_integration" "test" {
  name                            = "%[1]s"
  notification_provider           = "AWS_SNS"
  aws_sns_topic_arn               = "%[2]s"
  aws_sns_role_arn                = "%[3]s"
  direction                       = "OUTBOUND"
}
`, id.Name(), awsSnsTopicArn, awsSnsRoleArn)
}
