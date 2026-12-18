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
	acchelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_FeaturePolicies_BasicUseCase_DifferentFiltering(t *testing.T) {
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

	model1 := model.FeaturePolicyFromId("test1", id1).WithBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks)
	model2 := model.FeaturePolicyFromId("test2", id2).WithBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks)
	model3 := model.FeaturePolicyFromId("test3", id3).WithBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeFirst := datasourcemodel.FeaturePolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.FeaturePolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.FeaturePolicies("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.FeaturePolicies("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.FeaturePolicies("test").
		WithInSchema(id1.SchemaId()).
		WithDependsOn(dependsOn...)
	startsWithInDatabase := datasourcemodel.FeaturePolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.FeaturePolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.FeaturePolicies("test").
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
			// LIKE with the exact name returns one policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeFirst.DatasourceReference(), "feature_policies.#", "1")),
			},
			// LIKE with the prefix returns every policy in the database.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "feature_policies.#", "3")),
			},
			// LIKE is case-insensitive.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "feature_policies.#", "3")),
			},
			// IN ACCOUNT with the prefix returns every policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inAccount.DatasourceReference(), "feature_policies.#", "3")),
			},
			// IN SCHEMA returns only the policies of the first schema.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchema.DatasourceReference(), "feature_policies.#", "2")),
			},
			// STARTS WITH in the database returns every policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, startsWithInDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(startsWithInDatabase.DatasourceReference(), "feature_policies.#", "3")),
			},
			// LIMIT returns one policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(withLimit.DatasourceReference(), "feature_policies.#", "1")),
			},
			// Snowflake ignores FROM, so the result starts at the first name; this step fails once Snowflake applies FROM.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(withLimitFrom.DatasourceReference(), "feature_policies.#", "1")),
					resourceshowoutputassert.FeaturePoliciesDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(firstName),
				),
			},
		},
	})
}

func TestAcc_FeaturePolicies_CompleteUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	const policyDefinition = acchelpers.FeaturePolicyBlockTemporaryTablesDefinition

	policyModel := model.FeaturePolicyFromId("test", id).
		WithBlockedObjectTypesForCreation("TASKS", "VIEW").
		WithComment(comment).
		WithPolicyDefinitionMultiline(policyDefinition)

	featurePoliciesModel := datasourcemodel.FeaturePolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())
	featurePoliciesModelWithoutDescribe := datasourcemodel.FeaturePolicies("test").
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
			// The default read returns the SHOW and DESCRIBE output of the policy.
			{
				Config: accconfig.FromModels(t, policyModel, featurePoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(featurePoliciesModel.DatasourceReference(), "feature_policies.#", "1")),
					resourceshowoutputassert.FeaturePoliciesDatasourceShowOutput(t, featurePoliciesModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind("FEATURE_POLICY").
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasOwnerRoleType("ROLE").
						HasOptions(""),
					resourceshowoutputassert.FeaturePoliciesDatasourceDescribeOutput(t, featurePoliciesModel.DatasourceReference()).
						HasBlockedObjectTypesForCreationEnum(sdk.FeaturePolicyObjectTypeTasks, sdk.FeaturePolicyObjectTypeViews).
						HasPolicyDefinition(acchelpers.FeaturePolicyNormalizedDefinition(t, policyDefinition)),
				),
			},
			// With with_describe set to false, the read returns only the SHOW output.
			{
				Config: accconfig.FromModels(t, policyModel, featurePoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(featurePoliciesModelWithoutDescribe.DatasourceReference(), "feature_policies.#", "1")),
					resourceshowoutputassert.FeaturePoliciesDatasourceShowOutput(t, featurePoliciesModelWithoutDescribe.DatasourceReference()).
						HasName(id.Name()).
						HasComment(comment),
					assert.Check(resource.TestCheckResourceAttr(featurePoliciesModelWithoutDescribe.DatasourceReference(), "feature_policies.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_FeaturePolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// An empty in block is rejected.
			{
				Config:      accconfig.FromModels(t, datasourcemodel.FeaturePolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_FeaturePolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	featurePoliciesModel := datasourcemodel.FeaturePolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// A filter that matches no policy returns an empty list.
			{
				Config: accconfig.FromModels(t, featurePoliciesModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(featurePoliciesModel.DatasourceReference(), "feature_policies.#", "0")),
			},
		},
	})
}
