//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	resourcehelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

func TestAcc_NotificationIntegrationEmail_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	// Snowflake sets this subject on UNSET, and keeps it empty when none was given on CREATE.
	const defaultEmailSubject = "Snowflake Email Notification"
	comment := random.Comment()
	subject := "subject"
	externalComment := random.Comment()
	externalSubject := "changed externally"

	basic := model.NotificationIntegrationEmail("t", id.Name(), true)
	withOptionals := model.NotificationIntegrationEmail("t", id.Name(), false).
		WithAllowedRecipients(helpers.VerifiedEmail).
		WithDefaultRecipients(helpers.VerifiedEmail).
		WithDefaultSubject(subject).
		WithComment(comment)
	ref := basic.ResourceReference()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	assertBasic := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationEmailResource(t, ref).
			HasNameString(id.Name()).
			HasType("EMAIL").
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(true).
			HasAllowedRecipientsEmpty().
			HasDefaultRecipientsEmpty().
			HasNoDefaultSubject().
			HasCommentEmpty(),
		resourceshowoutputassert.NotificationIntegrationEmailShowOutput(t, ref).
			HasName(id.Name()).
			HasType("EMAIL").
			HasCategory("NOTIFICATION").
			HasEnabled(true).
			HasComment("").
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasCreatedOnNotEmpty(),
		resourceshowoutputassert.NotificationIntegrationEmailDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasComment("").
			HasNoAllowedRecipients().
			HasNoDefaultRecipients().
			HasDefaultSubject(""),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasType("EMAIL").
			HasEnabled(true).
			HasComment(""),
		objectassert.NotificationIntegrationEmailDetails(t, id).
			HasEnabled(true).
			HasNoAllowedRecipients().
			HasNoDefaultRecipients().
			HasDefaultSubject(""),
	}

	assertAfterUnset := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationEmailResource(t, ref).
			HasNameString(id.Name()).
			HasType("EMAIL").
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(true).
			HasAllowedRecipientsEmpty().
			HasDefaultRecipientsEmpty().
			HasDefaultSubjectEmpty().
			HasCommentEmpty(),
		resourceshowoutputassert.NotificationIntegrationEmailShowOutput(t, ref).
			HasName(id.Name()).
			HasType("EMAIL").
			HasCategory("NOTIFICATION").
			HasEnabled(true).
			HasComment("").
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasCreatedOnNotEmpty(),
		resourceshowoutputassert.NotificationIntegrationEmailDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(true).
			HasDirection(sdk.NotificationIntegrationDirectionOutbound).
			HasComment("").
			HasNoAllowedRecipients().
			HasNoDefaultRecipients().
			HasDefaultSubject(defaultEmailSubject),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasType("EMAIL").
			HasEnabled(true).
			HasComment(""),
		objectassert.NotificationIntegrationEmailDetails(t, id).
			HasEnabled(true).
			HasNoAllowedRecipients().
			HasNoDefaultRecipients().
			HasDefaultSubject(defaultEmailSubject),
	}

	assertWithOptionals := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationEmailResource(t, ref).
			HasNameString(id.Name()).
			HasType("EMAIL").
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasEnabled(false).
			HasAllowedRecipients(helpers.VerifiedEmail).
			HasDefaultRecipients(helpers.VerifiedEmail).
			HasDefaultSubject(subject).
			HasComment(comment),
		resourceshowoutputassert.NotificationIntegrationEmailShowOutput(t, ref).
			HasName(id.Name()).
			HasType("EMAIL").
			HasEnabled(false).
			HasComment(comment),
		resourceshowoutputassert.NotificationIntegrationEmailDescribeOutput(t, ref).
			HasId(id).
			HasEnabled(false).
			HasComment(comment).
			HasAllowedRecipients(helpers.VerifiedEmail).
			HasDefaultRecipients(helpers.VerifiedEmail).
			HasDefaultSubject(subject),
		objectassert.NotificationIntegration(t, id).
			HasName(id.Name()).
			HasEnabled(false).
			HasComment(comment),
		objectassert.NotificationIntegrationEmailDetails(t, id).
			HasEnabled(false).
			HasAllowedRecipients(helpers.VerifiedEmail).
			HasDefaultRecipients(helpers.VerifiedEmail).
			HasDefaultSubject(subject).
			HasComment(comment),
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationEmail),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check:                    assertThat(t, assertBasic...),
			},
			// 2. Import - without optionals (permissive mode: the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// 3. Update - set optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectSetChange(ref, "allowed_recipients", tfjson.ActionUpdate, nil, []string{helpers.VerifiedEmail}),
						planchecks.ExpectSetChange(ref, "default_recipients", tfjson.ActionUpdate, nil, []string{helpers.VerifiedEmail}),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 4. Import - with optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedNotificationIntegrationEmailResource(t, resourceId).
						HasNameString(id.Name()).
						HasEnabled(false).
						HasAllowedRecipients(helpers.VerifiedEmail).
						HasDefaultRecipients(helpers.VerifiedEmail).
						HasDefaultSubject(subject).
						HasComment(comment),
					resourceshowoutputassert.ImportedNotificationIntegrationEmailShowOutput(t, resourceId).
						HasName(id.Name()).
						HasEnabled(false).
						HasComment(comment),
				),
			},
			// 5. Update - unset optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("false"), sdk.String("true")),
						planchecks.ExpectSetChange(ref, "allowed_recipients", tfjson.ActionUpdate, []string{helpers.VerifiedEmail}, nil),
						planchecks.ExpectSetChange(ref, "default_recipients", tfjson.ActionUpdate, []string{helpers.VerifiedEmail}, nil),
						planchecks.ExpectChange(ref, "default_subject", tfjson.ActionUpdate, sdk.String(subject), nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertAfterUnset...),
			},
			// 6. Destroy
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Destroy:                  true,
			},
			// 7. Create - with optionals (the state equals the one reached by the update)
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
			// 7b. Import - with optionals (permissive mode: the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// 8. Update - external changes
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterEmail(t, sdk.NewAlterEmailNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationEmailSetRequest().
							WithEnabled(true).
							WithDefaultSubject(externalSubject).
							WithComment(externalComment)))
					testClient().NotificationIntegration.AlterEmail(t, sdk.NewAlterEmailNotificationIntegrationRequest(id).
						WithUnset(*sdk.NewNotificationIntegrationEmailUnsetRequest().
							WithAllowedRecipients(true).
							WithDefaultRecipients(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "enabled", sdk.String("false"), sdk.String("true")),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectDrift(ref, "default_subject", sdk.String(subject), sdk.String(externalSubject)),
						planchecks.ExpectSetDrift(ref, "allowed_recipients", []string{helpers.VerifiedEmail}, nil),
						planchecks.ExpectSetDrift(ref, "default_recipients", []string{helpers.VerifiedEmail}, nil),
						planchecks.ExpectChange(ref, "enabled", tfjson.ActionUpdate, sdk.String("true"), sdk.String("false")),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectChange(ref, "default_subject", tfjson.ActionUpdate, sdk.String(externalSubject), sdk.String(subject)),
						planchecks.ExpectSetChange(ref, "allowed_recipients", tfjson.ActionUpdate, nil, []string{helpers.VerifiedEmail}),
						planchecks.ExpectSetChange(ref, "default_recipients", tfjson.ActionUpdate, nil, []string{helpers.VerifiedEmail}),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 9. Update - the integration is replaced outside of Terraform with one of another type, so it is recreated
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.ReplaceWithOutboundAwsSns(t, id)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "type", sdk.String("EMAIL"), sdk.String("QUEUE - AWS_SNS")),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_NotificationIntegrationEmail_BasicUseCase_Import(t *testing.T) {
	// Only the required fields are set, so the object has the Snowflake values of every optional field.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalEmail(t)
	t.Cleanup(cleanup)
	id := integration.ID()
	resourceId := resourcehelpers.EncodeResourceIdentifier(id)

	basic := model.NotificationIntegrationEmail("t", id.Name(), true)
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationEmail),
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
					resourceassert.NotificationIntegrationEmailResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasEnabled(true).
						HasAllowedRecipientsEmpty().
						HasDefaultRecipientsEmpty().
						HasDefaultSubjectEmpty().
						HasCommentEmpty(),
					objectassert.NotificationIntegrationEmailDetails(t, id).
						HasNoAllowedRecipients().
						HasNoDefaultRecipients().
						HasDefaultSubject(""),
				),
			},
		},
	})
}

// TestAcc_NotificationIntegrationEmail_Regression_DefaultSubjectChangedExternally proves that an integration created without
// a subject does not drift forever after the subject is changed outside of Terraform. The apply unsets the subject, which makes
// Snowflake set its default subject, and the plans after that are empty because the change to the current Snowflake value is suppressed.
func TestAcc_NotificationIntegrationEmail_Regression_DefaultSubjectChangedExternally(t *testing.T) {
	const defaultEmailSubject = "Snowflake Email Notification"
	id := testClient().Ids.RandomAccountObjectIdentifier()
	externalSubject := "changed externally"

	basic := model.NotificationIntegrationEmail("t", id.Name(), true)
	ref := basic.ResourceReference()

	assertWithDefaultSubject := []assert.TestCheckFuncProvider{
		resourceassert.NotificationIntegrationEmailResource(t, ref).
			HasNameString(id.Name()).
			HasDefaultSubjectEmpty(),
		resourceshowoutputassert.NotificationIntegrationEmailDescribeOutput(t, ref).
			HasDefaultSubject(defaultEmailSubject),
		objectassert.NotificationIntegrationEmailDetails(t, id).
			HasDefaultSubject(defaultEmailSubject),
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationEmail),
		Steps: []resource.TestStep{
			// 1. Create - without the subject, so Snowflake keeps it empty
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.NotificationIntegrationEmailResource(t, ref).
						HasNameString(id.Name()).
						HasNoDefaultSubject(),
					resourceshowoutputassert.NotificationIntegrationEmailDescribeOutput(t, ref).
						HasDefaultSubject(""),
					objectassert.NotificationIntegrationEmailDetails(t, id).
						HasDefaultSubject(""),
				),
			},
			// 2. Update - external change of the subject is cleaned with UNSET, which gives the Snowflake default (the empty plan after the apply proves it does not drift)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().NotificationIntegration.AlterEmail(t, sdk.NewAlterEmailNotificationIntegrationRequest(id).
						WithSet(*sdk.NewNotificationIntegrationEmailSetRequest().WithDefaultSubject(externalSubject)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "default_subject", nil, sdk.String(externalSubject)),
						planchecks.ExpectChange(ref, "default_subject", tfjson.ActionUpdate, sdk.String(externalSubject), nil),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertWithDefaultSubject...),
			},
		},
	})
}

// An explicit empty list of allowed recipients is the same as an omitted one: Snowflake accepts an integration without them,
// so the empty list must not be sent as an empty ALLOWED_RECIPIENTS (https://github.com/Snowflake-Labs/terraform-provider-snowflake/issues/2223).
func TestAcc_NotificationIntegrationEmail_Regression_EmptyAllowedRecipients(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	emptyRecipients := model.NotificationIntegrationEmail("t", id.Name(), true).
		WithAllowedRecipients().
		WithDefaultRecipients()
	ref := emptyRecipients.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.NotificationIntegrationEmail),
		Steps: []resource.TestStep{
			// 1. Create - with empty lists of the recipients
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, emptyRecipients),
				Check: assertThat(t,
					resourceassert.NotificationIntegrationEmailResource(t, ref).
						HasNameString(id.Name()).
						HasEnabled(true).
						HasAllowedRecipientsEmpty().
						HasDefaultRecipientsEmpty(),
					objectassert.NotificationIntegrationEmailDetails(t, id).
						HasEnabled(true).
						HasNoAllowedRecipients().
						HasNoDefaultRecipients(),
				),
			},
		},
	})
}

func TestAcc_NotificationIntegrationEmail_Import_AnotherType(t *testing.T) {
	// An integration of another type cannot be imported into this resource.
	integration, cleanup := testClient().NotificationIntegration.CreateMinimalOutboundAwsSns(t, outboundAwsSnsTopicArn, outboundAwsSnsRoleArn)
	t.Cleanup(cleanup)
	id := integration.ID()

	basic := model.NotificationIntegrationEmail("t", id.Name(), true)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				ResourceName:             basic.ResourceReference(),
				ImportState:              true,
				ImportStateId:            resourcehelpers.EncodeResourceIdentifier(id),
				ExpectError:              regexp.MustCompile(`invalid type, expected EMAIL, got QUEUE - AWS_SNS`),
			},
		},
	})
}
