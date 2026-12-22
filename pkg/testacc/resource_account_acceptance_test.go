//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"

	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_Account_Minimal(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := sdk.NewAccountObjectIdentifier(random.AccountName())
	accountId := sdk.NewAccountIdentifier(organizationName, id.Name())
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)
	region := testClient().Context.CurrentRegion(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id.Name(), name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminNameString(name).
						HasAdminRsaPublicKeyString(key).
						HasNoAdminUserType().
						HasEmailString(email).
						HasNoFirstName().
						HasNoLastName().
						HasMustChangePasswordString(r.BooleanDefault).
						HasNoRegionGroup().
						HasNoRegion().
						HasNoComment().
						HasNoConsumptionBillingEntity().
						HasIsOrgAdminString(r.BooleanDefault).
						HasGracePeriodInDaysString("3"),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id.Name()).
						HasSnowflakeRegion(region).
						HasRegionGroup("").
						HasEdition(sdk.AccountEditionStandard).
						HasAccountUrlNotEmpty().
						HasCreatedOnNotEmpty().
						HasComment("SNOWFLAKE").
						HasAccountLocatorNotEmpty().
						HasAccountLocatorUrlNotEmpty().
						HasManagedAccounts(0).
						HasContractNumberNotEmpty().
						// TODO [SNOW-3797718]: changed temporarily
						HasMarketplaceProviderBillingEntityName("").
						HasOldAccountURL("").
						HasIsOrgAdmin(false).
						HasAccountOldUrlSavedOnEmpty().
						HasAccountOldUrlLastUsedEmpty().
						HasOrganizationOldUrl("").
						HasOrganizationOldUrlSavedOnEmpty().
						HasOrganizationOldUrlLastUsedEmpty().
						HasIsEventsAccount(false).
						HasIsOrganizationAccount(false).
						HasDroppedOnEmpty().
						HasScheduledDeletionTimeEmpty().
						HasRestoredOnEmpty().
						HasMovedToOrganization("").
						HasMovedOn("").
						HasOrganizationUrlExpirationOnEmpty(),
				),
			},
			{
				ResourceName: configModel.ResourceReference(),
				Config:       config.FromModels(t, providerModel, configModel),
				ImportState:  true,
				ImportStateCheck: assertThatImport(
					t,
					resourceassert.ImportedAccountResource(t, helpers.EncodeResourceIdentifier(accountId)).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasNoAdminName().
						HasNoAdminRsaPublicKey().
						HasNoAdminUserType().
						HasNoEmail().
						HasNoFirstName().
						HasNoLastName().
						HasNoMustChangePassword().
						HasEditionString(string(sdk.AccountEditionStandard)).
						HasNoRegionGroup().
						HasRegionString(region).
						HasCommentString("SNOWFLAKE").
						HasIsOrgAdminString(r.BooleanFalse).
						HasContractNumberNotEmpty().
						HasNoGracePeriodInDays(),
				),
			},
		},
	})
}

// TODO [SNOW-3797718]: default consumption billing entity removed; address during billing entity removal
func TestAcc_Account_Complete(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)
	firstName := random.AlphaN(30)
	lastName := random.AlphaN(30)
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)
	region := testClient().Context.CurrentRegion(t)
	comment := random.Comment()

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypePerson).
		WithAdminRsaPublicKey(key).
		WithFirstName(firstName).
		WithLastName(lastName).
		WithMustChangePassword(r.BooleanTrue).
		WithRegionGroup("PUBLIC").
		WithRegion(region).
		WithComment(comment).
		WithIsOrgAdmin(r.BooleanFalse)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(sdk.NewAccountIdentifier(organizationName, id).FullyQualifiedName()).
						HasAdminNameString(name).
						HasAdminRsaPublicKeyString(key).
						HasAdminUserTypeEnum(sdk.UserTypePerson).
						HasEmailString(email).
						HasFirstNameString(firstName).
						HasLastNameString(lastName).
						HasMustChangePasswordString(r.BooleanTrue).
						HasRegionGroupString("PUBLIC").
						HasRegionString(region).
						HasCommentString(comment).
						HasIsOrgAdminString(r.BooleanFalse).
						HasGracePeriodInDaysString("3"),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasSnowflakeRegion(region).
						HasRegionGroup("").
						HasEdition(sdk.AccountEditionStandard).
						HasAccountUrlNotEmpty().
						HasCreatedOnNotEmpty().
						HasComment(comment).
						HasAccountLocatorNotEmpty().
						HasAccountLocatorUrlNotEmpty().
						HasManagedAccounts(0).
						HasMarketplaceConsumerBillingEntityName("").
						HasOldAccountURL("").
						HasIsOrgAdmin(false).
						HasAccountOldUrlSavedOnEmpty().
						HasAccountOldUrlLastUsedEmpty().
						HasOrganizationOldUrl("").
						HasOrganizationOldUrlSavedOnEmpty().
						HasOrganizationOldUrlLastUsedEmpty().
						HasIsEventsAccount(false).
						HasIsOrganizationAccount(false).
						HasDroppedOnEmpty().
						HasScheduledDeletionTimeEmpty().
						HasRestoredOnEmpty().
						HasMovedToOrganization("").
						HasMovedOn("").
						HasOrganizationUrlExpirationOnEmpty(),
				),
			},
			{
				ResourceName: configModel.ResourceReference(),
				Config:       config.FromModels(t, providerModel, configModel),
				ImportState:  true,
				ImportStateCheck: assertThatImport(
					t,
					resourceassert.ImportedAccountResource(t, helpers.EncodeResourceIdentifier(accountId)).
						HasNameString(id).
						HasFullyQualifiedNameString(sdk.NewAccountIdentifier(organizationName, id).FullyQualifiedName()).
						HasNoAdminName().
						HasNoAdminRsaPublicKey().
						HasNoEmail().
						HasNoFirstName().
						HasNoLastName().
						HasNoAdminUserType().
						HasNoMustChangePassword().
						HasEditionString(string(sdk.AccountEditionStandard)).
						HasNoRegionGroup().
						HasRegionString(region).
						HasCommentString(comment).
						HasIsOrgAdminString(r.BooleanFalse).
						HasNoGracePeriodInDays(),
				),
			},
		},
	})
}

func TestAcc_Account_Rename(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)

	newId := testClient().Ids.RandomSensitiveAccountObjectIdentifier()
	newAccountId := sdk.NewAccountIdentifier(organizationName, newId.Name())

	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	newConfigModel := model.Account("test", newId.Name(), name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminUserTypeEnum(sdk.UserTypeService),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id),
				),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(newConfigModel.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, newConfigModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, newConfigModel.ResourceReference()).
						HasNameString(newId.Name()).
						HasFullyQualifiedNameString(newAccountId.FullyQualifiedName()).
						HasAdminUserTypeEnum(sdk.UserTypeService),
					resourceshowoutputassert.AccountShowOutput(t, newConfigModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(newId.Name()),
				),
			},
		},
	})
}

func TestAcc_Account_IsOrgAdmin(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)

	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModelWithOrgAdminTrue := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key).
		WithIsOrgAdmin(r.BooleanTrue)

	configModelWithOrgAdminFalse := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key).
		WithIsOrgAdmin(r.BooleanFalse)

	configModelWithoutOrgAdmin := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			// Create with ORGADMIN enabled
			{
				Config: config.FromModels(t, providerModel, configModelWithOrgAdminTrue),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModelWithOrgAdminTrue.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminUserTypeEnum(sdk.UserTypeService).
						HasIsOrgAdminString(r.BooleanTrue),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithOrgAdminTrue.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasIsOrgAdmin(true),
				),
			},
			// Disable ORGADMIN
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithOrgAdminFalse.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithOrgAdminFalse),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModelWithOrgAdminFalse.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminUserTypeEnum(sdk.UserTypeService).
						HasIsOrgAdminString(r.BooleanFalse),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithOrgAdminFalse.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasIsOrgAdmin(false),
				),
			},
			// Remove is_org_admin from the config and go back to default (disabled)
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithoutOrgAdmin.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithoutOrgAdmin),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModelWithoutOrgAdmin.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminUserTypeEnum(sdk.UserTypeService).
						HasIsOrgAdminString(r.BooleanDefault),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithoutOrgAdmin.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasIsOrgAdmin(false),
				),
			},
			// External change (enable ORGADMIN)
			{
				PreConfig: func() {
					testClient().Account.Alter(t, sdk.NewAlterAccountRequest().WithName(accountId.AsAccountObjectIdentifier()).WithSet(*sdk.NewAccountSetRequest().WithOrgAdmin(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithoutOrgAdmin.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithoutOrgAdmin),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModelWithoutOrgAdmin.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminUserTypeEnum(sdk.UserTypeService).
						HasIsOrgAdminString(r.BooleanDefault),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithoutOrgAdmin.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasIsOrgAdmin(false),
				),
			},
		},
	})
}

func TestAcc_Account_UpdatingConsumptionBillingEntity(t *testing.T) {
	_ = testenvs.GetOrSkipTest(t, testenvs.TestAccountCreate)

	defaultConsumptionBillingEntity := testClient().Context.DefaultConsumptionBillingEntity(t).Name()
	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminRsaPublicKey(key)

	configModelWithConsumptionBillingEntity := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminRsaPublicKey(key).
		WithConsumptionBillingEntity(defaultConsumptionBillingEntity)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasNoConsumptionBillingEntity(),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasConsumptionBillingEntityName(defaultConsumptionBillingEntity),
				),
			},
			// Set consumption billing entity
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithConsumptionBillingEntity.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithConsumptionBillingEntity),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModelWithConsumptionBillingEntity.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasNoConsumptionBillingEntity(),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithConsumptionBillingEntity.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasConsumptionBillingEntityName(defaultConsumptionBillingEntity),
				),
			},
			// Unset consumption billing entity
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModel.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasNoConsumptionBillingEntity(),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasConsumptionBillingEntityName(defaultConsumptionBillingEntity),
				),
			},
		},
		// TODO(SNOW-2131939): Test with external changes
	})
}

func TestAcc_Account_IgnoreUpdateAfterCreationOnCertainFields(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)

	firstName := random.AlphaN(30)
	lastName := random.AlphaN(30)
	email := random.Email()
	name := random.AdminName()
	pass := random.Password()

	newFirstName := random.AlphaN(30)
	newLastName := random.AlphaN(30)
	newEmail := random.Email()
	newName := random.AdminName()
	newPass := random.Password()

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypePerson).
		WithFirstName(firstName).
		WithLastName(lastName).
		WithMustChangePassword(r.BooleanTrue).
		WithAdminPassword(pass)

	newConfigModel := model.Account("test", id, newName, string(sdk.AccountEditionStandard), newEmail, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminPassword(newPass).
		WithFirstName(newFirstName).
		WithLastName(newLastName)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminNameString(name).
						HasAdminPasswordString(pass).
						HasAdminUserTypeEnum(sdk.UserTypePerson).
						HasEmailString(email).
						HasFirstNameString(firstName).
						HasLastNameString(lastName).
						HasMustChangePasswordString(r.BooleanTrue),
				),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(newConfigModel.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				Config: config.FromModels(t, providerModel, newConfigModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, newConfigModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasAdminNameString(name).
						HasAdminPasswordString(pass).
						HasAdminUserTypeEnum(sdk.UserTypePerson).
						HasEmailString(email).
						HasFirstNameString(firstName).
						HasLastNameString(lastName).
						HasMustChangePasswordString(r.BooleanTrue),
				),
			},
		},
	})
}

func TestAcc_Account_TryToCreateWithoutOrgadmin(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	id := random.AccountName()
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Accountadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: explicitAccountAdminRoleProviderFactory,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config:      config.FromModels(t, providerModel, configModel),
				ExpectError: regexp.MustCompile("Insufficient privileges to operate on account '.*'. Your primary role ACCOUNTADMIN must have MANAGE ORGANIZATION ACCOUNTS granted on ACCOUNT .*"),
			},
		},
	})
}

func TestAcc_Account_InvalidValues(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	id := random.AccountName()
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModelInvalidUserType := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserType("invalid_user_type").
		WithAdminRsaPublicKey(key)

	configModelInvalidAccountEdition := model.Account("test", id, name, "invalid_account_edition", email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	configModelInvalidGracePeriodInDays := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 2).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	configModelInvalidContractNumber := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key).
		WithContractNumber(0)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config:      config.FromModels(t, providerModel, configModelInvalidContractNumber),
				ExpectError: regexp.MustCompile(`expected contract_number to be at least \(1\), got 0`),
			},
			{
				Config:      config.FromModels(t, providerModel, configModelInvalidUserType),
				ExpectError: regexp.MustCompile("invalid user type: INVALID_USER_TYPE"),
			},
			{
				Config:      config.FromModels(t, providerModel, configModelInvalidAccountEdition),
				ExpectError: regexp.MustCompile("invalid account edition: INVALID_ACCOUNT_EDITION"),
			},
			{
				Config:      config.FromModels(t, providerModel, configModelInvalidGracePeriodInDays),
				ExpectError: regexp.MustCompile(`Error: expected grace_period_in_days to be at least \(3\), got 2`),
			},
		},
	})
}

func TestAcc_Account_UpgradeFrom_v0_99_0(t *testing.T) {
	t.Skip("SNOW-3797718: try with old config")
	testClient().EnsureValidNonProdAccountIsUsed(t)

	id := random.AccountName()
	email := random.Email()
	adminName := random.AdminName()
	adminPassword := random.Password()
	firstName := random.AlphaN(30)
	lastName := random.AlphaN(30)
	region := testClient().Context.CurrentRegion(t)
	comment := random.Comment()

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, adminName, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminPassword(adminPassword).
		WithFirstName(firstName).
		WithLastName(lastName).
		WithMustChangePasswordValue(tfconfig.BoolVariable(true)).
		WithRegion(region).
		WithIsOrgAdmin(r.BooleanFalse).
		WithComment(comment)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("0.99.0"),
				Config:            accountConfig_v0_99_0(id, adminName, adminPassword, email, sdk.AccountEditionStandard, firstName, lastName, true, region, 3, comment),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasAdminNameString(adminName).
						HasAdminPasswordString(adminPassword).
						HasEmailString(email).
						HasFirstNameString(firstName).
						HasLastNameString(lastName).
						HasMustChangePasswordString(r.BooleanTrue).
						HasRegionGroupString("").
						HasRegionString(region).
						HasCommentString(comment).
						HasIsOrgAdminString(r.BooleanFalse).
						HasGracePeriodInDaysString("3"),
				),
			},
		},
	})
}

func accountConfig_v0_99_0(
	name string,
	adminName string,
	adminPassword string,
	email string,
	edition sdk.AccountEdition,
	firstName string,
	lastName string,
	mustChangePassword bool,
	region string,
	gracePeriodInDays int,
	comment string,
) string {
	return fmt.Sprintf(
		`
provider "snowflake" {
	role = "ORGADMIN"
}

resource "snowflake_account" "test" {
	name = "%[1]s"
	admin_name = "%[2]s"
	admin_password = "%[3]s"
	email = "%[4]s"
	edition = "%[5]s"
	first_name = "%[6]s"
	last_name = "%[7]s"
	must_change_password = %[8]t
	region = "%[9]s"
	grace_period_in_days = %[10]d
	comment = "%[11]s"
}
`,
		name,
		adminName,
		adminPassword,
		email,
		edition,
		firstName,
		lastName,
		mustChangePassword,
		region,
		gracePeriodInDays,
		comment,
	)
}

func TestAcc_Account_UpgradeFrom_v210(t *testing.T) {
	_ = testenvs.GetOrSkipTest(t, testenvs.TestAccountCreate)

	defaultConsumptionBillingEntity := testClient().Context.DefaultConsumptionBillingEntity(t).Name()
	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.1.0"),
				Config:            config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasNoConsumptionBillingEntity(),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasConsumptionBillingEntityName(defaultConsumptionBillingEntity),
				),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModel.ResourceReference(), plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModel.ResourceReference(), plancheck.ResourceActionNoop),
					},
				},
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, providerModel, configModel),
				Check: assertThat(
					t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasNoConsumptionBillingEntity(),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).
						HasOrganizationName(organizationName).
						HasAccountName(id).
						HasConsumptionBillingEntityName(defaultConsumptionBillingEntity),
				),
			},
		},
	})
}

// TODO(SNOW-1875369): add a state upgrader test for an imported account with optional parameters

// TestAcc_Account_ContractNumber tests creating and updating an account with a contract_number.
// It needs an organization with at least two contracts, so that the contract can be changed from the default one.
func TestAcc_Account_ContractNumber(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	contractNumbers := collections.Map(testClient().Account.ShowOrganizationContracts(t), func(c sdk.OrganizationContract) int { return c.ContractNumber })
	if len(contractNumbers) < 2 {
		t.Skip("The organization has less than two contracts, so the contract number cannot be changed")
	}
	// Snowflake assigns the first contract to accounts by default.
	defaultContractNumber := contractNumbers[0]
	otherContractNumber := contractNumbers[1]

	organizationName := testClient().Context.CurrentAccountId(t).OrganizationName()
	id := random.AccountName()
	accountId := sdk.NewAccountIdentifier(organizationName, id)
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModelWithOtherContractNumber := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key).
		WithContractNumber(otherContractNumber)

	configModelWithDefaultContractNumber := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key).
		WithContractNumber(defaultContractNumber)

	configModelWithoutContractNumber := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			// Create with a contract_number different from the default one
			{
				Config: config.FromModels(t, providerModel, configModelWithOtherContractNumber),
				Check: assertThat(t,
					resourceassert.AccountResource(t, configModelWithOtherContractNumber.ResourceReference()).
						HasNameString(id).
						HasFullyQualifiedNameString(accountId.FullyQualifiedName()).
						HasContractNumber(otherContractNumber),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithOtherContractNumber.ResourceReference()).
						HasContractNumber(otherContractNumber),
				),
			},
			// Update contract_number
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithDefaultContractNumber.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithDefaultContractNumber),
				Check: assertThat(t,
					resourceassert.AccountResource(t, configModelWithDefaultContractNumber.ResourceReference()).
						HasNameString(id).
						HasContractNumber(defaultContractNumber),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithDefaultContractNumber.ResourceReference()).
						HasContractNumber(defaultContractNumber),
				),
			},
			// Update contract_number back
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithOtherContractNumber.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithOtherContractNumber),
				Check: assertThat(t,
					resourceassert.AccountResource(t, configModelWithOtherContractNumber.ResourceReference()).
						HasContractNumber(otherContractNumber),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithOtherContractNumber.ResourceReference()).
						HasContractNumber(otherContractNumber),
				),
			},
			// Remove contract_number from config; the update changes nothing in Snowflake because it has no UNSET for it
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(configModelWithoutContractNumber.ResourceReference(), plancheck.ResourceActionUpdate),
					},
				},
				Config: config.FromModels(t, providerModel, configModelWithoutContractNumber),
				Check: assertThat(t,
					resourceassert.AccountResource(t, configModelWithoutContractNumber.ResourceReference()).
						HasContractNumberString(r.IntDefaultString),
					resourceshowoutputassert.AccountShowOutput(t, configModelWithoutContractNumber.ResourceReference()).
						HasContractNumber(otherContractNumber),
				),
			},
			{
				Config:   config.FromModels(t, providerModel, configModelWithoutContractNumber),
				PlanOnly: true,
			},
		},
	})
}

// TestAcc_Account_WithoutContractNumber checks that the contract number returned by Snowflake for an account that has none configured does not cause a diff.
func TestAcc_Account_WithoutContractNumber(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	id := random.AccountName()
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModel := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Account),
		Steps: []resource.TestStep{
			{
				Config: config.FromModels(t, providerModel, configModel),
				Check: assertThat(t,
					resourceassert.AccountResource(t, configModel.ResourceReference()).HasContractNumberString(r.IntDefaultString),
					resourceshowoutputassert.AccountShowOutput(t, configModel.ResourceReference()).HasContractNumberNotEmpty(),
				),
			},
			{
				Config:   config.FromModels(t, providerModel, configModel),
				PlanOnly: true,
			},
		},
	})
}

func TestAcc_Account_ContractNumberAndConsumptionBillingEntityMutuallyExclusive(t *testing.T) {
	testClient().EnsureValidNonProdAccountIsUsed(t)

	id := random.AccountName()
	email := random.Email()
	name := random.AdminName()
	key, _ := random.GenerateRSAPublicKey(t)

	providerModel := providermodel.SnowflakeProvider().WithRole(snowflakeroles.Orgadmin.Name())

	configModelWithBoth := model.Account("test", id, name, string(sdk.AccountEditionStandard), email, 3).
		WithAdminUserTypeEnum(sdk.UserTypeService).
		WithAdminRsaPublicKey(key).
		WithConsumptionBillingEntity("some_billing_entity").
		WithContractNumber(12345)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      config.FromModels(t, providerModel, configModelWithBoth),
				ExpectError: regexp.MustCompile("Conflicting configuration arguments"),
			},
		},
	})
}
