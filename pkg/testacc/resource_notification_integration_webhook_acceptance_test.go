//go:build non_account_level_tests

package testacc

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	resourcehelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

const (
	// Snowflake validates the format of the webhook URL per service, so these are fully formed Slack URLs.
	webhookIntegrationUrl      = "https://hooks.slack.com/services/T00000000/B00000000/AAAAAAAAAAAAAAAAAAAAAAAA" //nolint:gosec
	webhookIntegrationOtherUrl = "https://hooks.slack.com/services/T11111111/B11111111/BBBBBBBBBBBBBBBBBBBBBBBB" //nolint:gosec
	// Snowflake requires the body template to contain the SNOWFLAKE_WEBHOOK_MESSAGE placeholder.
	webhookIntegrationBodyTemplate      = `{"text": "SNOWFLAKE_WEBHOOK_MESSAGE"}`
	webhookIntegrationOtherBodyTemplate = `{"message": "SNOWFLAKE_WEBHOOK_MESSAGE"}`
)

func TestAcc_NotificationIntegrationWebhook_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	secretId := testClient().Ids.RandomSchemaObjectIdentifier()
	_, secretCleanup := testClient().Secret.CreateWithGenericString(t, secretId, "test_secret_string")
	t.Cleanup(secretCleanup)

	comment := random.Comment()
	externalComment := random.Comment()
	headers := []sdk.WebhookHeaderRequest{
		{Header: "Content-Type", Value: "application/json"},
		{Header: "Custom-Header", Value: "custom-value"},
	}

	basic := model.NotificationIntegrationWebhook("t", id.Name(), true, webhookIntegrationUrl)
	withOptionals := model.NotificationIntegrationWebhook("t", id.Name(), false, webhookIntegrationOtherUrl).
		WithWebhookSecret(secretId.FullyQualifiedName()).
		WithWebhookBodyTemplate(webhookIntegrationBodyTemplate).
		WithWebhookHeaders(headers...).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	assertBasic := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationWebhookResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(true).
			HasWebhookUrl(webhookIntegrationUrl).
			HasWebhookSecretEmpty().
			HasWebhookBodyTemplateEmpty().
			HasWebhookHeadersEmpty().
			HasCommentEmpty(),
		resourceshowoutputassert.NotificationIntegrationWebhookShowOutput(t, ref).
			HasName(id.Name()).
			HasType("WEBHOOK").
			HasCategory("NOTIFICATION").
			HasEnabled(true).
			HasComment("").
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasCreatedOnNotEmpty(),
		resourceshowoutputassert.NotificationIntegrationWebhookDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasComment("").
			HasWebhookSecretEmpty().
			HasWebhookBodyTemplate(""),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasType("WEBHOOK").
			HasEnabled(true).
			HasComment(""),
		objectassert.NotificationIntegrationWebhookDetails(t, id).
			HasEnabled(true).
			HasWebhookUrl(webhookIntegrationUrl).
			HasNoWebhookSecret().
			HasWebhookBodyTemplate("").
			HasNoWebhookHeaders(),
	}

	assertWithOptionals := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationWebhookResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(false).
			HasWebhookUrl(webhookIntegrationOtherUrl).
			HasWebhookSecretString(secretId.FullyQualifiedName()).
			HasWebhookBodyTemplate(webhookIntegrationBodyTemplate).
			HasWebhookHeaders(headers...).
			HasComment(comment),
		resourceshowoutputassert.NotificationIntegrationWebhookShowOutput(t, ref).
			HasName(id.Name()).
			HasType("WEBHOOK").
			HasEnabled(false).
			HasComment(comment),
		resourceshowoutputassert.NotificationIntegrationWebhookDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(false).
			HasComment(comment).
			HasWebhookSecret(secretId).
			HasWebhookBodyTemplate(webhookIntegrationBodyTemplate),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasEnabled(false).
			HasComment(comment),
		objectassert.NotificationIntegrationWebhookDetails(t, id).
			HasEnabled(false).
			HasComment(comment).
			HasWebhookUrl(webhookIntegrationOtherUrl).
			HasWebhookSecret(secretId).
			HasWebhookBodyTemplate(webhookIntegrationBodyTemplate).
			HasWebhookHeadersWith(
				objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Content-Type").HasValue("application/json"),
				objectassert.NewNotificationIntegrationWebhookHeaderDetailsAssert().HasHeader("Custom-Header").HasValue("custom-value"),
			),
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationWebhook),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// 2. Update - set optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "webhook_url", tfjson.ActionUpdate, sdk.String(webhookIntegrationUrl), sdk.String(webhookIntegrationOtherUrl)),
						planchecks.ExpectChange(ref, "webhook_secret", tfjson.ActionUpdate, nil, sdk.String(secretId.FullyQualifiedName())),
						planchecks.ExpectChange(ref, "webhook_body_template", tfjson.ActionUpdate, nil, sdk.String(webhookIntegrationBodyTemplate)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 3. Import - with optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedNotificationIntegrationWebhookResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasWebhookUrl(webhookIntegrationOtherUrl).
						HasWebhookSecretString(secretId.FullyQualifiedName()).
						HasWebhookBodyTemplate(webhookIntegrationBodyTemplate).
						HasWebhookHeaders(headers...).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationWebhookShowOutput(t, resourceId).
						HasName(id.Name()).
						HasEnabled(false).
						HasComment(comment),
				),
			},
			// 4. Update - unset optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
						planchecks.ExpectChange(ref, "webhook_url", tfjson.ActionUpdate, sdk.String(webhookIntegrationOtherUrl), sdk.String(webhookIntegrationUrl)),
						planchecks.ExpectChange(ref, "webhook_secret", tfjson.ActionUpdate, sdk.String(secretId.FullyQualifiedName()), nil),
						planchecks.ExpectChange(ref, "webhook_body_template", tfjson.ActionUpdate, sdk.String(webhookIntegrationBodyTemplate), nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// 5. Destroy
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Destroy:                  true,
			},
			// 6. Create - with optionals (the state equals the one reached by the update)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					_, err := testClient().NotificationIntegration.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 7. Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterWebhook(t, sdk.NewAlterWebhookNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationWebhookSetRequest().
							WithEnabled(true).
							WithWebhookUrl(webhookIntegrationUrl).
							WithWebhookBodyTemplate(webhookIntegrationOtherBodyTemplate).
							WithWebhookHeaders([]sdk.WebhookHeaderRequest{{Header: "Content-Type", Value: "application/json"}}).
							WithComment(externalComment)))
					testClient().NotificationIntegration.AlterWebhook(t, sdk.NewAlterWebhookNotificationIntegrationRequest(id).
						WithUnset(*sdk.NewNotificationIntegrationWebhookUnsetRequest().
							WithWebhookSecret(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "webhook_url", sdk.String(webhookIntegrationOtherUrl), sdk.String(webhookIntegrationUrl)),
						planchecks.ExpectDrift(ref, "webhook_secret", sdk.String(secretId.FullyQualifiedName()), nil),
						planchecks.ExpectDrift(ref, "webhook_body_template", sdk.String(webhookIntegrationBodyTemplate), sdk.String(webhookIntegrationOtherBodyTemplate)),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "webhook_url", tfjson.ActionUpdate, sdk.String(webhookIntegrationUrl), sdk.String(webhookIntegrationOtherUrl)),
						planchecks.ExpectChange(ref, "webhook_secret", tfjson.ActionUpdate, nil, sdk.String(secretId.FullyQualifiedName())),
						planchecks.ExpectChange(ref, "webhook_body_template", tfjson.ActionUpdate, sdk.String(webhookIntegrationOtherBodyTemplate), sdk.String(webhookIntegrationBodyTemplate)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationWebhook_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := testClient().NotificationIntegration.CreateWebhook(t, webhookIntegrationUrl)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	basic := model.NotificationIntegrationWebhook("t", id.Name(), true, webhookIntegrationUrl)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationWebhook),
		Steps: []resource.TestStep{
			// Import - without optionals (enforcing mode: the Snowflake values are imported)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateId:            resourceId,
				ImportStatePersist:       true,
			},
			// The Snowflake values of the optional fields are empty, so the plan after the import is empty
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.NotificationIntegrationWebhookResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasWebhookUrl(webhookIntegrationUrl).
						HasWebhookSecretEmpty().
						HasWebhookBodyTemplateEmpty().
						HasWebhookHeadersEmpty().
						HasCommentEmpty(),
					objectassert.NotificationIntegrationWebhookDetails(t, id).
						HasWebhookUrl(webhookIntegrationUrl).
						HasNoWebhookSecret().
						HasWebhookBodyTemplate("").
						HasNoWebhookHeaders(),
				),
			},
		},
	})
}
