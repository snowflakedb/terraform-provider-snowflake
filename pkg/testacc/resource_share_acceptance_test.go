//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"strings"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	tfjson "github.com/hashicorp/terraform-json"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	r "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

// A share has no object parameters. The share in this test has no granted database, so describe_output is empty; the rows are
// asserted in TestAcc_Share_Regression_WithGrantedDatabase.
func TestAcc_Share_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	resourceId := helpers.EncodeResourceIdentifier(id)
	account := secondaryTestClient().Account.GetAccountIdentifier(t)
	comment := random.Comment()
	externalComment := random.Comment()

	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	basic := model.Share("t", id.Name())
	withOptionals := model.Share("t", id.Name()).
		WithComment(comment).
		WithAccountsSdk(account)
	// secure_objects_only cannot be changed on an existing share, so it is set to a non-default value only here.
	complete := model.Share("t", id.Name()).
		WithComment(comment).
		WithAccountsSdk(account).
		WithSecureObjectsOnlyBool(false)
	// The accounts ignore the case, so the same account in a different case is not a change.
	completeWithLowercasedAccount := model.Share("t", id.Name()).
		WithComment(comment).
		WithAccountsValue(tfconfig.SetVariable(tfconfig.StringVariable(strings.ToLower(account.Name())))).
		WithSecureObjectsOnlyBool(false)
	ref := basic.ResourceReference()

	assertBasic := []assert.TestCheckFuncProvider{
		resourceassert.ShareResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasKindString(string(sdk.ShareKindOutbound)).
			HasSecureObjectsOnlyString(r.BooleanDefault).
			HasCommentEmpty().
			HasAccountsEmpty(),
		assert.Check(resource.TestCheckResourceAttr(ref, "describe_output.#", "0")),
		resourceshowoutputassert.ShareShowOutput(t, ref).
			HasName(id.Name()).
			HasKind(sdk.ShareKindOutbound).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment("").
			HasListingGlobalName("").
			HasSecureObjectsOnly(true).
			HasToTotal(0),
		objectassert.Share(t, id).
			HasName(id.Name()).
			HasKind(sdk.ShareKindOutbound).
			HasOwnerAccountNotEmpty().
			HasComment("").
			HasSecureObjectsOnly(true).
			HasNoTo().
			HasToTotal(0),
	}
	assertWithOptionals := []assert.TestCheckFuncProvider{
		resourceassert.ShareResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasSecureObjectsOnlyString(r.BooleanDefault).
			HasCommentString(comment).
			HasAccountsSdk(account),
		assert.Check(resource.TestCheckResourceAttr(ref, "describe_output.#", "0")),
		resourceshowoutputassert.ShareShowOutput(t, ref).
			HasName(id.Name()).
			HasKind(sdk.ShareKindOutbound).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasListingGlobalName("").
			HasSecureObjectsOnly(true).
			HasToTotal(0),
		objectassert.Share(t, id).
			HasName(id.Name()).
			HasKind(sdk.ShareKindOutbound).
			HasOwnerAccountNotEmpty().
			HasComment(comment).
			HasSecureObjectsOnly(true).
			HasTo(account).
			HasToTotal(0),
	}
	assertComplete := []assert.TestCheckFuncProvider{
		resourceassert.ShareResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasSecureObjectsOnlyString("false").
			HasCommentString(comment).
			HasAccountsSdk(account),
		assert.Check(resource.TestCheckResourceAttr(ref, "describe_output.#", "0")),
		resourceshowoutputassert.ShareShowOutput(t, ref).
			HasName(id.Name()).
			HasKind(sdk.ShareKindOutbound).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasListingGlobalName("").
			HasSecureObjectsOnly(false).
			HasToTotal(0),
		objectassert.Share(t, id).
			HasName(id.Name()).
			HasKind(sdk.ShareKindOutbound).
			HasOwnerAccountNotEmpty().
			HasComment(comment).
			HasSecureObjectsOnly(false).
			HasTo(account).
			HasToTotal(0),
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// 1. Create - without optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: accconfig.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// 2. Import - without optionals (enforcing mode)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				// The configuration omits secure_objects_only, so the state has "default" and the import (enforcing mode) the value of the share.
				ImportStateVerifyIgnore: []string{"secure_objects_only"},
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedShareResource(t, resourceId).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasSecureObjectsOnlyString("true").
						HasCommentEmpty().
						HasAccountsEmpty(),
					resourceshowoutputassert.ImportedShareShowOutput(t, resourceId).
						HasName(id.Name()).
						HasKind(sdk.ShareKindOutbound).
						HasComment("").
						HasSecureObjectsOnly(true).
						HasToTotal(0),
				),
			},
			// 2b. Import - without optionals (permissive mode: the plan after the import is empty)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   accconfig.FromModels(t, providerModelImportPermissiveMode, basic),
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
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(""), sdk.String(comment)),
						planchecks.ExpectSetChange(ref, "accounts", tfjson.ActionUpdate, nil, []string{account.FullyQualifiedName()}),
						planchecks.ExpectNoChangeOnField(ref, "secure_objects_only"),
					},
				},
				Config: accconfig.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// 4. Import - with optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				// The configuration omits secure_objects_only, so the state has "default" and the import (enforcing mode) the value of the share.
				ImportStateVerifyIgnore: []string{"secure_objects_only"},
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedShareResource(t, resourceId).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasSecureObjectsOnlyString("true").
						HasCommentString(comment).
						HasAccountsSdk(account),
					resourceshowoutputassert.ImportedShareShowOutput(t, resourceId).
						HasName(id.Name()).
						HasKind(sdk.ShareKindOutbound).
						HasComment(comment).
						HasSecureObjectsOnly(true).
						HasToTotal(0),
				),
			},
			// 5. Update - unset optionals
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
						planchecks.ExpectSetElementsChange(ref, "accounts", tfjson.ActionUpdate, nil, []string{account.FullyQualifiedName()}),
						planchecks.ExpectNoChangeOnField(ref, "secure_objects_only"),
					},
				},
				Config: accconfig.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// 6. Destroy
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, basic),
				Destroy:                  true,
			},
			// 7. Create - with all fields (including the ForceNew secure_objects_only)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					_, err := testClient().Share.Show(t, id)
					require.ErrorIs(t, err, sdk.ErrObjectNotFound)
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: accconfig.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 8. Import - with all fields (the state equals the imported one, nothing is ignored)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, complete),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedShareResource(t, resourceId).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasSecureObjectsOnlyString("false").
						HasCommentString(comment).
						HasAccountsSdk(account),
					resourceshowoutputassert.ImportedShareShowOutput(t, resourceId).
						HasName(id.Name()).
						HasKind(sdk.ShareKindOutbound).
						HasComment(comment).
						HasSecureObjectsOnly(false).
						HasToTotal(0),
				),
			},
			// 8b. Update - the same account in a different case is not a change
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, completeWithLowercasedAccount),
				Check:  assertThat(t, assertComplete...),
			},
			// 9. Update - external changes of the updatable fields
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().Share.Alter(t, sdk.NewAlterShareRequest(id).WithSet(sdk.ShareSetRequest{Comment: sdk.String(externalComment)}))
					testClient().Share.Alter(t, sdk.NewAlterShareRequest(id).WithRemove(sdk.ShareRemoveRequest{Accounts: []sdk.AccountIdentifier{account}}))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectSetDrift(ref, "accounts", []string{account.FullyQualifiedName()}, nil),
						planchecks.ExpectSetElementsChange(ref, "accounts", tfjson.ActionUpdate, []string{account.FullyQualifiedName()}, nil),
						planchecks.ExpectNoChangeOnField(ref, "secure_objects_only"),
					},
				},
				Config: accconfig.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
			// 10. Update - external change of the ForceNew secure_objects_only (the share is replaced outside of Terraform, so it is created again)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().Share.CreateWithRequest(t, id, sdk.NewCreateShareRequest(id).WithOrReplace(true).WithSecureObjectsOnly(true))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "secure_objects_only", sdk.String("false"), sdk.String("true")),
					},
				},
				Config: accconfig.FromModels(t, complete),
				Check:  assertThat(t, assertComplete...),
			},
		},
	})
}

// TestAcc_Share_CompleteUseCase covers a share with a granted database: the whole show_output and describe_output, and adding
// an account directly (without the temporary database).
func TestAcc_Share_CompleteUseCase(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(databaseCleanup)

	id := testClient().Ids.RandomAccountObjectIdentifier()
	resourceId := helpers.EncodeResourceIdentifier(id)
	account := secondaryTestClient().Account.GetAccountIdentifier(t)
	comment, newComment := random.Comment(), random.Comment()

	withoutAccount := model.Share("t", id.Name()).WithComment(comment).WithSecureObjectsOnlyBool(false)
	withAccount := model.Share("t", id.Name()).WithComment(newComment).WithAccountsSdk(account).WithSecureObjectsOnlyBool(false)
	grant := model.GrantPrivilegesToShare("test", []string{sdk.ObjectPrivilegeUsage.String()}, id.Name()).
		WithOnDatabase(database.ID().Name()).
		WithDependsOn(withoutAccount.ResourceReference())
	ref := withoutAccount.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// 1. Create - the share is read before the grant exists, so its outputs are asserted in the next steps
			{
				Config: accconfig.FromModels(t, withoutAccount, grant),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).HasCommentString(comment).HasAccountsEmpty(),
					objectassert.Share(t, id).HasDatabaseName(database.ID()).HasNoTo(),
				),
			},
			// 2. Update - the comment changes, so show_output is recomputed
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: accconfig.FromModels(t, withAccount, grant),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasSecureObjectsOnlyString("false").
						HasCommentString(newComment).
						HasAccountsSdk(account),
					resourceshowoutputassert.ShareShowOutput(t, ref).
						HasName(id.Name()).
						HasKind(sdk.ShareKindOutbound).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasDatabaseName(database.ID()).
						HasComment(newComment).
						HasListingGlobalName("").
						HasSecureObjectsOnly(false).
						HasToTotal(0),
					assert.Check(resource.TestCheckResourceAttr(ref, "show_output.0.to.#", "1")),
					assert.Check(resource.TestCheckResourceAttr(ref, "show_output.0.to.0", account.Name())),
					// DESCRIBE returns the granted database first and can add system objects after it
					resourceshowoutputassert.ShareDescribeOutputRow(t, ref, 0).
						HasKind(sdk.ObjectTypeDatabase).
						HasName(database.ID()),
					assert.Check(resource.TestCheckResourceAttrSet(ref, "describe_output.0.shared_on")),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasKind(sdk.ShareKindOutbound).
						HasOwnerAccountNotEmpty().
						HasDatabaseName(database.ID()).
						HasComment(newComment).
						HasSecureObjectsOnly(false).
						HasTo(account).
						HasToTotal(0),
				),
			},
			// 3. Import
			{
				Config:            accconfig.FromModels(t, withAccount, grant),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedShareResource(t, resourceId).
						HasNameString(id.Name()).
						HasSecureObjectsOnlyString("false").
						HasCommentString(newComment).
						HasAccountsSdk(account),
					resourceshowoutputassert.ImportedShareShowOutput(t, resourceId).
						HasDatabaseName(database.ID()).
						HasComment(newComment),
				),
			},
		},
	})
}

// TestAcc_Share_BasicUseCase_Import imports a share that is created outside of Terraform (enforcing mode, the default).
func TestAcc_Share_BasicUseCase_Import(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	resourceId := helpers.EncodeResourceIdentifier(id)

	basic := model.Share("t", id.Name())
	ref := basic.ResourceReference()

	_, cleanup := testClient().Share.CreateWithIdentifier(t, id)
	t.Cleanup(cleanup)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// Import - without optionals
			{
				Config:             accconfig.FromModels(t, basic),
				ResourceName:       ref,
				ImportState:        true,
				ImportStateId:      resourceId,
				ImportStatePersist: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedShareResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasSecureObjectsOnlyString("true").
						HasCommentEmpty().
						HasAccountsEmpty(),
				),
			},
			// secure_objects_only cannot be changed in place, so omitting it replaces the share; the plan after that is empty
			{
				Config: accconfig.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectChange(ref, "secure_objects_only", tfjson.ActionDelete, sdk.String("true"), sdk.String(r.BooleanDefault)),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasSecureObjectsOnlyString(r.BooleanDefault).
						HasCommentEmpty().
						HasAccountsEmpty(),
				),
			},
		},
	})
}

// createInboundShare creates a share with the given name in the secondary account and shares it with the main account,
// so the main account sees an inbound share with that name.
func createInboundShare(t *testing.T, id sdk.AccountObjectIdentifier) {
	t.Helper()
	providerDatabase, providerDatabaseCleanup := secondaryTestClient().Database.CreateDatabase(t)
	t.Cleanup(providerDatabaseCleanup)
	_, shareCleanup := secondaryTestClient().Share.CreateWithIdentifier(t, id)
	t.Cleanup(shareCleanup)
	t.Cleanup(secondaryTestClient().Grant.GrantPrivilegeOnDatabaseToShare(t, providerDatabase.ID(), id, []sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage}))
	secondaryTestClient().Share.Alter(t, sdk.NewAlterShareRequest(id).WithAdd(sdk.ShareAddRequest{
		Accounts:          []sdk.AccountIdentifier{testClient().Account.GetAccountIdentifier(t)},
		ShareRestrictions: sdk.Bool(false),
	}))
}

// TestAcc_Share_Import_InboundShare checks that a share provided by another account cannot be imported.
func TestAcc_Share_Import_InboundShare(t *testing.T) {
	id := secondaryTestClient().Ids.RandomAccountObjectIdentifier()
	createInboundShare(t, id)

	basic := model.Share("t", id.Name())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config:        accconfig.FromModels(t, basic),
				ResourceName:  basic.ResourceReference(),
				ImportState:   true,
				ImportStateId: helpers.EncodeResourceIdentifier(id),
				ExpectError:   regexp.MustCompile(`invalid kind, expected OUTBOUND, got INBOUND`),
			},
		},
	})
}

// TestAcc_Share_ExternalReplacementWithInboundShare checks that a share replaced outside of Terraform by a share
// provided by another account with the same name is planned for recreation.
func TestAcc_Share_ExternalReplacementWithInboundShare(t *testing.T) {
	id := secondaryTestClient().Ids.RandomAccountObjectIdentifier()
	basic := model.Share("t", id.Name())
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, basic),
				Check:  assertThat(t, resourceassert.ShareResource(t, ref).HasNameString(id.Name()).HasKindString(string(sdk.ShareKindOutbound))),
			},
			{
				PreConfig: func() {
					testClient().Share.DropFunc(t, id)()
					createInboundShare(t, id)
				},
				Config:             accconfig.FromModels(t, basic),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "kind", sdk.String(string(sdk.ShareKindOutbound)), sdk.String(string(sdk.ShareKindInbound))),
					},
				},
			},
			// the main account loses access to the inbound share, so the share is created again and the destroy at the end works
			{
				PreConfig: func() {
					secondaryTestClient().Share.Alter(t, sdk.NewAlterShareRequest(id).WithRemove(*sdk.NewShareRemoveRequest([]sdk.AccountIdentifier{testClient().Account.GetAccountIdentifier(t)})))
				},
				Config: accconfig.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Check: assertThat(t, resourceassert.ShareResource(t, ref).HasNameString(id.Name()).HasKindString(string(sdk.ShareKindOutbound))),
			},
		},
	})
}

// TestAcc_Share_SecureObjectsOnly covers secure_objects_only, which Snowflake cannot change on an existing share, so a
// change in the configuration or outside of Terraform recreates the share. BasicUseCase covers the external change when the
// field is set in the configuration; this test covers it when the field is not set, and the import in both modes.
func TestAcc_Share_SecureObjectsOnly(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	unset := model.Share("t", id.Name())
	secureObjectsOnlyFalse := model.Share("t", id.Name()).WithSecureObjectsOnlyBool(false)
	ref := unset.ResourceReference()

	replaceShare := func(secureObjectsOnly bool) {
		testClient().Share.CreateWithRequest(t, id, sdk.NewCreateShareRequest(id).WithOrReplace(true).WithSecureObjectsOnly(secureObjectsOnly))
	}
	assertShare := func(configured string, secureObjectsOnly bool) []assert.TestCheckFuncProvider {
		return []assert.TestCheckFuncProvider{
			resourceassert.ShareResource(t, ref).
				HasNameString(id.Name()).
				HasSecureObjectsOnlyString(configured),
			resourceshowoutputassert.ShareShowOutput(t, ref).
				HasName(id.Name()).
				HasSecureObjectsOnly(secureObjectsOnly),
			objectassert.Share(t, id).
				HasName(id.Name()).
				HasSecureObjectsOnly(secureObjectsOnly),
		}
	}

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// Create - not set, so Snowflake uses its default (true)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, unset),
				Check:                    assertThat(t, assertShare(r.BooleanDefault, true)...),
			},
			// External change - not set in the configuration, the share is replaced with false in Snowflake
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig:                func() { replaceShare(false) },
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "secure_objects_only", sdk.String(r.BooleanDefault), sdk.String("false")),
					},
				},
				Config: accconfig.FromModels(t, unset),
				Check:  assertThat(t, assertShare(r.BooleanDefault, true)...),
			},
			// Update - set to false in the configuration (recreate)
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: accconfig.FromModels(t, secureObjectsOnlyFalse),
				Check:  assertThat(t, assertShare("false", false)...),
			},
			// Import - enforcing mode
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, secureObjectsOnlyFalse),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
			},
			// Import - permissive mode (the configuration sets the value of the share)
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   accconfig.FromModels(t, providermodel.SnowflakeProvider().WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode), secureObjectsOnlyFalse),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// External change - set in the configuration, the share is replaced with true in Snowflake
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig:                func() { replaceShare(true) },
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionDestroyBeforeCreate),
						planchecks.ExpectDrift(ref, "secure_objects_only", sdk.String("false"), sdk.String("true")),
					},
				},
				Config: accconfig.FromModels(t, secureObjectsOnlyFalse),
				Check:  assertThat(t, assertShare("false", false)...),
			},
		},
	})
}

// TestAcc_Share_ExternalDeletion checks that a share dropped outside of Terraform is removed from the state and created again.
func TestAcc_Share_ExternalDeletion(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	basic := model.Share("t", id.Name())
	ref := basic.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, basic),
				Check:  assertThat(t, resourceassert.ShareResource(t, ref).HasNameString(id.Name())),
			},
			{
				PreConfig: testClient().Share.DropFunc(t, id),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: accconfig.FromModels(t, basic),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).HasNameString(id.Name()),
					objectassert.Share(t, id).HasName(id.Name()),
				),
			},
		},
	})
}

// TestAcc_Share_migrateFromV2_22_1 checks the state upgrader: the id changes from the plain name to the fully qualified name,
// secure_objects_only is filled with its default, and the share is not changed or replaced.
func TestAcc_Share_migrateFromV2_22_1(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	account := secondaryTestClient().Account.GetAccountIdentifier(t)
	comment := random.Comment()

	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.ShareResource))
	// The old provider version expects the accounts as organization.account.
	complete := model.Share("t", id.Name()).WithComment(comment).WithAccountsValue(shareAccountsAsNames(account))
	ref := complete.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.22.1"),
				Config:            accconfig.FromModels(t, providerModel, complete),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(ref, "id", id.Name())),
				),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, providerModel, complete),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(ref, "id", id.FullyQualifiedName())),
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasSecureObjectsOnlyString(r.BooleanDefault).
						HasCommentString(comment).
						HasAccountsSdk(account),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasSecureObjectsOnly(true).
						HasComment(comment).
						HasTo(account),
				),
			},
		},
	})
}

// shareAccountsAsNames renders the accounts as organization.account, the form the old provider versions store and expect.
func shareAccountsAsNames(accounts ...sdk.AccountIdentifier) tfconfig.Variable {
	return tfconfig.SetVariable(collections.Map(accounts, func(account sdk.AccountIdentifier) tfconfig.Variable {
		return tfconfig.StringVariable(account.Name())
	})...)
}

// v2.25.0 stores the accounts as organization.account. The current version stores them fully qualified, so the first plan after the upgrade has no changes.
func TestAcc_Share_migrateFromV2_25_0_AccountsStoredFullyQualified(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	account := secondaryTestClient().Account.GetAccountIdentifier(t)

	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.ShareResource))
	withAccount := model.Share("t", id.Name()).WithAccountsValue(shareAccountsAsNames(account))
	ref := withAccount.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.25.0"),
				Config:            accconfig.FromModels(t, providerModel, withAccount),
				Check: assertThat(t,
					assert.Check(resource.TestCheckTypeSetElemAttr(ref, "accounts.*", account.Name())),
				),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, providerModel, withAccount),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsSdk(account),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasTo(account),
				),
			},
		},
	})
}

// The accounts ignore the case, so an account configured in lowercase is not a change after the upgrade either.
// Snowflake rejects a lowercase account on create, so the share is created with the account as Snowflake spells it.
func TestAcc_Share_migrateFromV2_25_0_LowercasedAccount(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	account := secondaryTestClient().Account.GetAccountIdentifier(t)

	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.ShareResource))
	asNames := model.Share("t", id.Name()).WithAccountsValue(shareAccountsAsNames(account))
	withLowercasedAccount := model.Share("t", id.Name()).
		WithAccountsValue(tfconfig.SetVariable(tfconfig.StringVariable(strings.ToLower(account.Name()))))
	ref := asNames.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.25.0"),
				Config:            accconfig.FromModels(t, providerModel, asNames),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, providerModel, withLowercasedAccount),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsSdk(account),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasTo(account),
				),
			},
		},
	})
}

// Switching the configuration from organization.account to the fully qualified form is not a change.
func TestAcc_Share_migrateFromV2_25_0_ConfigSwitchedToFullyQualified(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	account := secondaryTestClient().Account.GetAccountIdentifier(t)

	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.ShareResource))
	asNames := model.Share("t", id.Name()).WithAccountsValue(shareAccountsAsNames(account))
	fullyQualified := model.Share("t", id.Name()).WithAccountsSdk(account)
	ref := asNames.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.25.0"),
				Config:            accconfig.FromModels(t, providerModel, asNames),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, providerModel, fullyQualified),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsSdk(account),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasTo(account),
				),
			},
		},
	})
}

// TestAcc_Share_migrateFromV2_22_1_WithDependentGrant checks that the new id of the share (the fully qualified name) does not
// recreate a resource that refers to the share by its id.
func TestAcc_Share_migrateFromV2_22_1_WithDependentGrant(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(databaseCleanup)

	id := testClient().Ids.RandomAccountObjectIdentifier()
	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.ShareResource))
	shareModel := model.Share("t", id.Name())
	grantModel := model.GrantPrivilegesToShare("g", []string{"USAGE"}, "placeholder").
		WithToShareValue(accconfig.UnquotedWrapperVariable(shareModel.ResourceReference() + ".id")).
		WithOnDatabase(database.ID().Name())
	shareRef := shareModel.ResourceReference()
	grantRef := grantModel.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.22.1"),
				Config:            accconfig.FromModels(t, providerModel, shareModel, grantModel),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(shareRef, "id", id.Name())),
					assert.Check(resource.TestCheckResourceAttr(grantRef, "to_share", id.Name())),
				),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(shareRef, plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction(grantRef, plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, providerModel, shareModel, grantModel),
				Check: assertThat(t,
					assert.Check(resource.TestCheckResourceAttr(shareRef, "id", id.FullyQualifiedName())),
					assert.Check(resource.TestCheckResourceAttr(grantRef, "to_share", id.Name())),
				),
			},
		},
	})
}

// TestAcc_Share_Regression_ThreeAccounts adds two recipients to a share and removes them again.
func TestAcc_Share_Regression_ThreeAccounts(t *testing.T) {
	// The prod environment has no setup with three accounts on the same deployment, which is needed to add two recipients.
	// TODO [SNOW-4428377]: Enable the test on the prod environment when the three accounts on the same deployment are set up there.
	if testenvs.GetSnowflakeEnvironmentWithProdDefault() == testenvs.SnowflakeProdEnvironment {
		t.Skip("Skipping for the prod Snowflake environment: three accounts on the same deployment are required")
	}

	account2 := secondaryTestClient().Account.GetAccountIdentifier(t)
	account3 := thirdTestClient().Account.GetAccountIdentifier(t)

	comment := random.Comment()
	id := testClient().Ids.RandomAccountObjectIdentifier()

	noAccounts := model.Share("t", id.Name()).WithComment(comment)
	twoAccounts := model.Share("t", id.Name()).WithComment(comment).WithAccountsSdk(account2, account3)
	oneAccount := model.Share("t", id.Name()).WithComment(comment).WithAccountsSdk(account2)
	// The accounts are a set that ignores the case, so a different order and case of the same accounts is not a change.
	twoAccountsReorderedAndLowercased := model.Share("t", id.Name()).WithComment(comment).WithAccountsValue(tfconfig.SetVariable(tfconfig.StringVariable(strings.ToLower(account3.Name())), tfconfig.StringVariable(account2.Name())))
	ref := noAccounts.ResourceReference()

	noAccountsAssertions := []assert.TestCheckFuncProvider{
		resourceassert.ShareResource(t, ref).
			HasNameString(id.Name()).
			HasFullyQualifiedNameString(id.FullyQualifiedName()).
			HasCommentString(comment).
			HasAccountsEmpty(),
		objectassert.Share(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasNoTo().
			HasToTotal(0),
	}
	twoAccountsAssertions := []assert.TestCheckFuncProvider{
		resourceassert.ShareResource(t, ref).
			HasNameString(id.Name()).
			HasCommentString(comment).
			HasAccountsSdk(account2, account3),
		objectassert.Share(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasTo(account2, account3).
			HasToTotal(0),
	}
	oneAccountAssertions := []assert.TestCheckFuncProvider{
		resourceassert.ShareResource(t, ref).
			HasNameString(id.Name()).
			HasCommentString(comment).
			HasAccountsSdk(account2),
		objectassert.Share(t, id).
			HasName(id.Name()).
			HasComment(comment).
			HasTo(account2).
			HasToTotal(0),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// Create - without accounts
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: accconfig.FromModels(t, noAccounts),
				Check:  assertThat(t, noAccountsAssertions...),
			},
			// Update - add two accounts
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "accounts", tfjson.ActionUpdate, nil, []string{account2.FullyQualifiedName(), account3.FullyQualifiedName()}),
					},
				},
				Config: accconfig.FromModels(t, twoAccounts),
				Check:  assertThat(t, twoAccountsAssertions...),
			},
			// Update - the same accounts in a different order and case are not a change
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionNoop),
					},
				},
				Config: accconfig.FromModels(t, twoAccountsReorderedAndLowercased),
				Check:  assertThat(t, twoAccountsAssertions...),
			},
			// Update - remove one account
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetElementsChange(ref, "accounts", tfjson.ActionUpdate, nil, []string{account3.FullyQualifiedName()}),
					},
				},
				Config: accconfig.FromModels(t, oneAccount),
				Check:  assertThat(t, oneAccountAssertions...),
			},
			// Update - a recipient added outside of the configuration is detected and removed
			{
				PreConfig: func() {
					// Recipients can be added only to a share that has a database, and the provider removes its temporary one.
					testClient().Grant.GrantPrivilegeOnDatabaseToShare(t, testClient().Ids.DatabaseId(), id, []sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage})
					testClient().Share.Alter(t, sdk.NewAlterShareRequest(id).WithAdd(sdk.ShareAddRequest{
						Accounts:          []sdk.AccountIdentifier{account3},
						ShareRestrictions: sdk.Bool(false),
					}))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetElementsDrift(ref, "accounts", []string{account3.FullyQualifiedName()}, nil),
						planchecks.ExpectSetElementsChange(ref, "accounts", tfjson.ActionUpdate, nil, []string{account3.FullyQualifiedName()}),
					},
				},
				Config: accconfig.FromModels(t, oneAccount),
				Check:  assertThat(t, oneAccountAssertions...),
			},
			// Update - remove all accounts
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "accounts", tfjson.ActionUpdate, []string{account2.FullyQualifiedName()}, nil),
					},
				},
				Config: accconfig.FromModels(t, noAccounts),
				Check:  assertThat(t, noAccountsAssertions...),
			},
			// Import
			{
				Config:            accconfig.FromModels(t, noAccounts),
				ResourceName:      ref,
				ImportState:       true,
				ImportStateVerify: true,
				// The configuration omits secure_objects_only, so the state has "default" and the import the value of the share.
				ImportStateVerifyIgnore: []string{"secure_objects_only"},
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedShareResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasCommentString(comment).
						HasAccountsEmpty(),
				),
			},
		},
	})
}

func TestAcc_Share_Validations(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	comment := random.Comment()

	incorrectAccount := model.Share("t", id.Name()).WithComment(comment).WithAccountsValue(tfconfig.SetVariable(tfconfig.StringVariable("incorrect")))
	correctAndIncorrectAccounts := model.Share("t", id.Name()).WithComment(comment).WithAccountsValue(tfconfig.SetVariable(tfconfig.StringVariable("correct.one"), tfconfig.StringVariable("incorrect")))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, incorrectAccount),
				ExpectError: regexp.MustCompile("Unable to parse the account identifier"),
			},
			{
				Config:      accconfig.FromModels(t, correctAndIncorrectAccounts),
				ExpectError: regexp.MustCompile("Unable to parse the account identifier"),
			},
		},
	})
}

// TestAcc_Share_Regression_Issue4398 proves https://github.com/Snowflake-Labs/terraform-provider-snowflake/issues/4398 is fixed.
func TestAcc_Share_Regression_Issue4398(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(databaseCleanup)

	account := secondaryTestClient().Account.GetAccountIdentifier(t)
	id := testClient().Ids.RandomAccountObjectIdentifier()

	providerModel := providermodel.SnowflakeProvider().WithPreviewFeaturesEnabled(string(previewfeatures.ShareResource))
	noAccounts := model.Share("t", id.Name())
	oneAccount := model.Share("t", id.Name()).WithAccountsValue(shareAccountsAsNames(account))
	ref := noAccounts.ResourceReference()

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// Step 1: Share with no accounts
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.13.0"),
				Config:            accconfig.FromModels(t, providerModel, noAccounts),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsEmpty(),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasNoTo(),
				),
			},
			// Step 2: Grant USAGE on database to the share externally, then add accounts.
			// v2.13.0 fails because setShareAccounts creates a temp database and tries to
			// grant USAGE on it, conflicting with the already-granted USAGE on the real database.
			{
				PreConfig: func() {
					testClient().Grant.GrantPrivilegeOnDatabaseToShare(t, database.ID(), id, []sdk.ObjectPrivilege{sdk.ObjectPrivilegeUsage})
				},
				ExternalProviders: ExternalProviderWithExactVersion("2.13.0"),
				Config:            accconfig.FromModels(t, providerModel, oneAccount),
				ExpectError:       regexp.MustCompile("does not belong to the database that is being shared"),
			},
			// Step 3: Succeeds after fix (skip temp database when share already has a database granted).
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   accconfig.FromModels(t, oneAccount),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsSdk(account),
					resourceshowoutputassert.ShareDescribeOutputRow(t, ref, 0).
						HasKind(sdk.ObjectTypeDatabase).
						HasName(database.ID()),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasDatabaseName(database.ID()).
						HasTo(account),
				),
			},
		},
	})
}

// TestAcc_Share_Regression_WithGrantedDatabase proves that adding and updating accounts on a share
// that already has a database granted (via snowflake_grant_privileges_to_share) works correctly.
// This is the regression scenario reported after PR #4174 — previously, the provider would
// erroneously try to create a temp database even when a real DB was already in the share,
// causing a conflict on the USAGE grant.
// See: https://github.com/snowflakedb/terraform-provider-snowflake/pull/4174
func TestAcc_Share_Regression_WithGrantedDatabase(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(databaseCleanup)

	account := secondaryTestClient().Account.GetAccountIdentifier(t)
	id := testClient().Ids.RandomAccountObjectIdentifier()

	shareModel := model.ShareWithDefaultMeta(id.Name())
	shareModelWithAccount := model.ShareWithDefaultMeta(id.Name()).WithAccountsSdk(account)
	grantModel := model.GrantPrivilegesToShareWithDefaultMeta([]string{"USAGE"}, id.Name()).
		WithOnDatabase(database.ID().Name()).
		WithDependsOn(shareModel.ResourceReference())
	ref := shareModel.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.Share),
		Steps: []resource.TestStep{
			// Step 1: Share with no accounts + grant DB to share (no accounts yet).
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: accconfig.FromModels(t, shareModel, grantModel),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsEmpty(),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasDatabaseName(database.ID()).
						HasNoTo(),
				),
			},
			// Step 2: Add an account while DB is already on the share.
			// This exercises the UpdateShare path that directly adds accounts
			// (skipping the temp DB workaround) when share.DatabaseName is set.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: accconfig.FromModels(t, shareModelWithAccount, grantModel),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsSdk(account),
					resourceshowoutputassert.ShareDescribeOutputRow(t, ref, 0).
						HasKind(sdk.ObjectTypeDatabase).
						HasName(database.ID()),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasDatabaseName(database.ID()).
						HasTo(account),
				),
			},
			// Step 3: Remove account (DB still granted).
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
					},
				},
				Config: accconfig.FromModels(t, shareModel, grantModel),
				Check: assertThat(t,
					resourceassert.ShareResource(t, ref).
						HasNameString(id.Name()).
						HasAccountsEmpty(),
					resourceshowoutputassert.ShareDescribeOutputRow(t, ref, 0).
						HasKind(sdk.ObjectTypeDatabase).
						HasName(database.ID()),
					objectassert.Share(t, id).
						HasName(id.Name()).
						HasDatabaseName(database.ID()).
						HasNoTo(),
				),
			},
		},
	})
}
