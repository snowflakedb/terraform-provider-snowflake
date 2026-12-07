//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const privacyPolicyBodyAnalysts = "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"

func TestAcc_PrivacyPolicies_BasicUseCase_DifferentFiltering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())

	firstName, secondName := id1.Name(), id2.Name()
	if firstName > secondName {
		firstName, secondName = secondName, firstName
	}

	model1 := model.PrivacyPolicy("test1", id1.DatabaseName(), id1.SchemaName(), id1.Name(), privacyPolicyBodyAnalysts)
	model2 := model.PrivacyPolicy("test2", id2.DatabaseName(), id2.SchemaName(), id2.Name(), privacyPolicyBodyAnalysts)
	model3 := model.PrivacyPolicy("test3", id3.DatabaseName(), id3.SchemaName(), id3.Name(), privacyPolicyBodyAnalysts)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeExact := datasourcemodel.PrivacyPolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.PrivacyPolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.PrivacyPolicies("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.PrivacyPolicies("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	inDatabase := datasourcemodel.PrivacyPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.PrivacyPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.PrivacyPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.PrivacyPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithRowsAndFrom(1, secondName).
		WithDependsOn(dependsOn...)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Filter by an exact LIKE pattern in the database.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeExact),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeExact.DatasourceReference(), "privacy_policies.#", "1")),
			},
			// Filter by a LIKE prefix pattern in the database.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "privacy_policies.#", "3")),
			},
			// Filter by a LIKE prefix pattern in the other case, as LIKE is case-insensitive.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "privacy_policies.#", "3")),
			},
			// Filter by a LIKE prefix pattern in the account.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inAccount.DatasourceReference(), "privacy_policies.#", "3")),
			},
			// Filter by STARTS WITH in the database.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inDatabase.DatasourceReference(), "privacy_policies.#", "3")),
			},
			// Filter by STARTS WITH in one schema.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchema.DatasourceReference(), "privacy_policies.#", "2")),
			},
			// Limit the result to one row.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(withLimit.DatasourceReference(), "privacy_policies.#", "1")),
			},
			// Snowflake ignores FROM in SHOW PRIVACY POLICIES, so the result starts at the first name, and this step fails once Snowflake applies FROM.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(withLimitFrom.DatasourceReference(), "privacy_policies.#", "1")),
					resourceshowoutputassert.PrivacyPoliciesDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(firstName),
				),
			},
		},
	})
}

func TestAcc_PrivacyPolicies_CompleteUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	policyModel := model.PrivacyPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name(), privacyPolicyBodyAnalysts).
		WithComment(comment)

	privacyPoliciesModel := datasourcemodel.PrivacyPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	privacyPoliciesModelWithoutDescribe := datasourcemodel.PrivacyPolicies("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Read the policy with the default with_describe and check every SHOW and DESCRIBE field.
			{
				Config: accconfig.FromModels(t, policyModel, privacyPoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(privacyPoliciesModel.DatasourceReference(), "privacy_policies.#", "1")),
					resourceshowoutputassert.PrivacyPoliciesDatasourceShowOutput(t, privacyPoliciesModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind("PRIVACY_POLICY").
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasOwnerRoleType("ROLE").
						HasOptions(""),
					resourceshowoutputassert.PrivacyPoliciesDatasourceDescribeOutput(t, privacyPoliciesModel.DatasourceReference()).
						HasName(id.Name()).
						HasSignature("()").
						HasReturnType("PRIVACY_BUDGET").
						HasBody(privacyPolicyBodyAnalysts),
				),
			},
			// Read the policy with with_describe turned off and check that describe_output is empty.
			{
				Config: accconfig.FromModels(t, policyModel, privacyPoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(privacyPoliciesModelWithoutDescribe.DatasourceReference(), "privacy_policies.#", "1")),
					resourceshowoutputassert.PrivacyPoliciesDatasourceShowOutput(t, privacyPoliciesModelWithoutDescribe.DatasourceReference()).
						HasName(id.Name()).
						HasComment(comment),
					assert.Check(resource.TestCheckResourceAttr(privacyPoliciesModelWithoutDescribe.DatasourceReference(), "privacy_policies.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_PrivacyPolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			// Reject an in block with no scope set.
			{
				Config:      accconfig.FromModels(t, datasourcemodel.PrivacyPolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_PrivacyPolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	privacyPoliciesModel := datasourcemodel.PrivacyPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Return an empty list when no policy matches.
			{
				Config: accconfig.FromModels(t, privacyPoliciesModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(privacyPoliciesModel.DatasourceReference(), "privacy_policies.#", "0")),
			},
		},
	})
}

func TestAcc_PrivacyPolicies_InApplicationPackage(t *testing.T) {
	applicationPackage, packageCleanup := testClient().ApplicationPackage.CreateApplicationPackage(t)
	t.Cleanup(packageCleanup)
	schema, schemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, applicationPackage.ID())
	t.Cleanup(schemaCleanup)
	id := testClient().Ids.RandomSchemaObjectIdentifierInSchema(schema.ID())
	_, policyCleanup := testClient().PrivacyPolicy.CreateWithRequest(t, sdk.NewCreatePrivacyPolicyRequest(id, "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"))
	t.Cleanup(policyCleanup)

	privacyPoliciesModel := datasourcemodel.PrivacyPolicies("test").
		WithInApplicationPackage(applicationPackage.ID())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Find the policy created in a schema of the application package.
			{
				Config: accconfig.FromModels(t, privacyPoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(privacyPoliciesModel.DatasourceReference(), "privacy_policies.#", "1")),
					resourceshowoutputassert.PrivacyPoliciesDatasourceShowOutput(t, privacyPoliciesModel.DatasourceReference()).
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()),
				),
			},
		},
	})
}

func TestAcc_PrivacyPolicies_InApplication(t *testing.T) {
	application, applicationCleanup := testClient().Application.CreateApplicationWithMinimalSetup(t)
	t.Cleanup(applicationCleanup)
	_, policyCleanup := testClient().PrivacyPolicy.CreateWithRequest(t, sdk.NewCreatePrivacyPolicyRequest(testClient().Ids.RandomSchemaObjectIdentifier(), "PRIVACY_BUDGET(BUDGET_NAME => 'analysts')"))
	t.Cleanup(policyCleanup)

	privacyPoliciesModel := datasourcemodel.PrivacyPolicies("test").
		WithInApplication(application.ID())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// A policy outside the application is not contained in it.
			{
				Config: accconfig.FromModels(t, privacyPoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(privacyPoliciesModel.DatasourceReference(), "privacy_policies.#", "0")),
				),
			},
		},
	})
}
