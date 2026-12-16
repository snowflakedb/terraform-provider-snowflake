//go:build non_account_level_tests

package testacc

import (
	"reflect"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/planchecks"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

type packagesPolicyExpected struct {
	allowlist                   []string
	blocklist                   []string
	additionalCreationBlocklist []string
	comment                     string
}

func TestAcc_PackagesPolicy_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	externalComment := random.Comment()

	basic := model.PackagesPolicyFromId("t", id)
	withOptionals := model.PackagesPolicyFromId("t", id).
		WithAllowlist("numpy").
		WithBlocklist("numpy==1.2.3").
		WithAdditionalCreationBlocklist("scipy").
		WithComment(comment)
	ref := basic.ResourceReference()
	providerModelImportPermissiveMode := providermodel.SnowflakeProvider().
		WithExperimentalFeaturesEnabled(experimentalfeatures.ImportPermissiveMode)

	assertBasic := packagesPolicyAssertions(t, ref, id, packagesPolicyExpected{allowlist: []string{"*"}})
	assertWithOptionals := packagesPolicyAssertions(t, ref, id, packagesPolicyExpected{
		allowlist:                   []string{"numpy"},
		blocklist:                   []string{"numpy==1.2.3"},
		additionalCreationBlocklist: []string{"scipy"},
		comment:                     comment,
	})

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.PackagesPolicy),
		Steps: []resource.TestStep{
			// Create the policy without optional fields, so Snowflake uses the default lists.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Import the policy in the permissive mode and check that the plan after import is empty.
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, basic),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// Set every optional field in place.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "allowlist", tfjson.ActionUpdate, nil, []string{"numpy"}),
						planchecks.ExpectSetChange(ref, "blocklist", tfjson.ActionUpdate, nil, []string{"numpy==1.2.3"}),
						planchecks.ExpectSetChange(ref, "additional_creation_blocklist", tfjson.ActionUpdate, nil, []string{"scipy"}),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, nil, sdk.String(comment)),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Import the policy and check that the lists are read from DESCRIBE.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateVerify:        true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedPackagesPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasAllowlist("numpy").
						HasBlocklist("numpy==1.2.3").
						HasAdditionalCreationBlocklist("scipy").
						HasCommentString(comment),
					resourceshowoutputassert.ImportedPackagesPolicyShowOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasName(id.Name()).
						HasComment(comment),
					resourceshowoutputassert.ImportedPackagesPolicyDescribeOutput(t, helpers.EncodeResourceIdentifier(id)).
						HasAllowlist("numpy").
						HasBlocklist("numpy==1.2.3").
						HasAdditionalCreationBlocklist("scipy").
						HasComment(comment),
				),
			},
			// Import the policy with every optional field set in the permissive mode, and check that the plan after import is empty.
			{
				ProtoV6ProviderFactories: importPermissiveModeProviderFactory,
				Config:                   config.FromModels(t, providerModelImportPermissiveMode, withOptionals),
				ResourceName:             ref,
				ImportState:              true,
				ImportStateKind:          resource.ImportBlockWithID,
			},
			// Remove every optional field from the config, which unsets them in place.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "allowlist", tfjson.ActionUpdate, []string{"numpy"}, nil),
						planchecks.ExpectSetChange(ref, "blocklist", tfjson.ActionUpdate, []string{"numpy==1.2.3"}, nil),
						planchecks.ExpectSetChange(ref, "additional_creation_blocklist", tfjson.ActionUpdate, []string{"scipy"}, nil),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(comment), nil),
					},
				},
				Config: config.FromModels(t, basic),
				Check:  assertThat(t, assertBasic...),
			},
			// Destroy the policy.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   config.FromModels(t, basic),
				Destroy:                  true,
			},
			// Create the policy again with every optional field set.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					_, err := testClient().PackagesPolicy.Show(t, id)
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
			// Change the allowlist and comment and unset the blocklist outside Terraform, and check that the plan restores them.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().PackagesPolicy.Alter(t, sdk.NewAlterPackagesPolicyRequest(id).
						WithSet(*sdk.NewPackagesPolicySetRequest().
							WithAllowlist([]string{"pandas", "scipy"}).
							WithComment(externalComment)))
					testClient().PackagesPolicy.Alter(t, sdk.NewAlterPackagesPolicyRequest(id).
						WithUnset(*sdk.NewPackagesPolicyUnsetRequest().WithBlocklist(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetDrift(ref, "allowlist", []string{"numpy"}, []string{"pandas", "scipy"}),
						planchecks.ExpectSetChange(ref, "allowlist", tfjson.ActionUpdate, []string{"pandas", "scipy"}, []string{"numpy"}),
						planchecks.ExpectSetDrift(ref, "blocklist", []string{"numpy==1.2.3"}, nil),
						planchecks.ExpectSetChange(ref, "blocklist", tfjson.ActionUpdate, nil, []string{"numpy==1.2.3"}),
						planchecks.ExpectDrift(ref, "comment", sdk.String(comment), sdk.String(externalComment)),
						planchecks.ExpectChange(ref, "comment", tfjson.ActionUpdate, sdk.String(externalComment), sdk.String(comment)),
						planchecks.ExpectNoChangeOnField(ref, "additional_creation_blocklist"),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
			// Unset the allowlist outside Terraform, which brings back the default allowlist, and check that the plan sets it again.
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				PreConfig: func() {
					testClient().PackagesPolicy.Alter(t, sdk.NewAlterPackagesPolicyRequest(id).
						WithUnset(*sdk.NewPackagesPolicyUnsetRequest().WithAllowlist(true)))
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetDrift(ref, "allowlist", []string{"numpy"}, []string{"*"}),
						planchecks.ExpectSetChange(ref, "allowlist", tfjson.ActionUpdate, []string{"*"}, []string{"numpy"}),
					},
				},
				Config: config.FromModels(t, withOptionals),
				Check:  assertThat(t, assertWithOptionals...),
			},
		},
	})
}

func TestAcc_PackagesPolicy_BasicUseCase_Import(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	basic := model.PackagesPolicyFromId("t", id)
	ref := basic.ResourceReference()

	// The policy holds only the Snowflake defaults, because the test shows what the import writes for them.
	_, cleanup := testClient().PackagesPolicy.CreateWithRequest(t, sdk.NewCreatePackagesPolicyRequest(id))
	t.Cleanup(cleanup)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.PackagesPolicy),
		Steps: []resource.TestStep{
			// Import the policy in the enforcing mode, and check that the default allowlist is imported.
			{
				Config:             config.FromModels(t, basic),
				ResourceName:       ref,
				ImportState:        true,
				ImportStateId:      helpers.EncodeResourceIdentifier(id),
				ImportStatePersist: true,
				ImportStateCheck: assertThatImport(t,
					resourceassert.ImportedPackagesPolicyResource(t, helpers.EncodeResourceIdentifier(id)).
						HasNameString(id.Name()).
						HasDatabaseString(id.DatabaseName()).
						HasSchemaString(id.SchemaName()).
						HasFullyQualifiedNameString(id.FullyQualifiedName()).
						HasAllowlist("*").
						HasBlocklistEmpty().
						HasAdditionalCreationBlocklistEmpty().
						HasCommentEmpty(),
				),
			},
			// Apply the basic config, which resets the allowlist, and check that the next plan is empty.
			{
				Config: config.FromModels(t, basic),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionUpdate),
						planchecks.ExpectSetChange(ref, "allowlist", tfjson.ActionUpdate, []string{"*"}, nil),
						planchecks.ExpectNoChangeOnField(ref, "blocklist"),
						planchecks.ExpectNoChangeOnField(ref, "additional_creation_blocklist"),
						planchecks.ExpectNoChangeOnField(ref, "comment"),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: assertThat(t, packagesPolicyAssertions(t, ref, id, packagesPolicyExpected{allowlist: []string{"*"}})...),
			},
		},
	})
}

func TestAcc_PackagesPolicy_WildcardAllowlist(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()

	withWildcard := model.PackagesPolicyFromId("t", id).
		WithAllowlist("*")
	ref := withWildcard.ResourceReference()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.PackagesPolicy),
		Steps: []resource.TestStep{
			// Create the policy with an allowlist equal to the default, and check that the next plan is empty.
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(ref, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: config.FromModels(t, withWildcard),
				Check: assertThat(t,
					resourceassert.PackagesPolicyResource(t, ref).
						HasAllowlist("*"),
					resourceshowoutputassert.PackagesPolicyDescribeOutput(t, ref).
						HasAllowlist("*"),
				),
			},
		},
	})
}

func packagesPolicyAssertions(t *testing.T, ref string, id sdk.SchemaObjectIdentifier, expected packagesPolicyExpected) []assert.TestCheckFuncProvider {
	t.Helper()
	resourceCheck := resourceassert.PackagesPolicyResource(t, ref).
		HasNameString(id.Name()).
		HasDatabaseString(id.DatabaseName()).
		HasSchemaString(id.SchemaName()).
		HasFullyQualifiedNameString(id.FullyQualifiedName())
	showCheck := resourceshowoutputassert.PackagesPolicyShowOutput(t, ref).
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("PACKAGES_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(expected.comment)
	describeCheck := resourceshowoutputassert.PackagesPolicyDescribeOutput(t, ref).
		HasName(id.Name()).
		HasLanguage("PYTHON").
		HasAllowlist(expected.allowlist...).
		HasBlocklist(expected.blocklist...).
		HasAdditionalCreationBlocklist(expected.additionalCreationBlocklist...).
		HasComment(expected.comment)
	showObject := objectassert.PackagesPolicy(t, id).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("PACKAGES_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasOwnerRoleType("ROLE").
		HasOptions("").
		HasComment(expected.comment)
	details := objectassert.PackagesPolicyDetails(t, id).
		HasLanguage("PYTHON").
		HasAllowlist(expected.allowlist...).
		HasBlocklist(expected.blocklist...).
		HasAdditionalCreationBlocklist(expected.additionalCreationBlocklist...).
		HasComment(expected.comment)

	if reflect.DeepEqual(expected.allowlist, []string{"*"}) {
		resourceCheck = resourceCheck.HasAllowlistEmpty()
	} else {
		resourceCheck = resourceCheck.HasAllowlist(expected.allowlist...)
	}
	if len(expected.blocklist) == 0 {
		resourceCheck = resourceCheck.HasBlocklistEmpty()
	} else {
		resourceCheck = resourceCheck.HasBlocklist(expected.blocklist...)
	}
	if len(expected.additionalCreationBlocklist) == 0 {
		resourceCheck = resourceCheck.HasAdditionalCreationBlocklistEmpty()
	} else {
		resourceCheck = resourceCheck.HasAdditionalCreationBlocklist(expected.additionalCreationBlocklist...)
	}
	if expected.comment == "" {
		resourceCheck = resourceCheck.HasCommentEmpty()
	} else {
		resourceCheck = resourceCheck.HasCommentString(expected.comment)
	}
	return []assert.TestCheckFuncProvider{resourceCheck, showCheck, describeCheck, showObject, details}
}
