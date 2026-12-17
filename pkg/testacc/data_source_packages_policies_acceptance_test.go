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

func TestAcc_PackagesPolicies_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	policyModel := model.PackagesPolicyFromId("test", id).
		WithAllowlist("numpy").
		WithBlocklist("numpy==1.2.3").
		WithAdditionalCreationBlocklist("scipy").
		WithComment(comment)

	packagesPoliciesModel := datasourcemodel.PackagesPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	packagesPoliciesModelWithoutDescribe := datasourcemodel.PackagesPolicies("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	showOutputAssertions := resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, packagesPoliciesModel.DatasourceReference(), 1).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("PACKAGES_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(comment).
		HasOwnerRoleType("ROLE").
		HasOptions("")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Read the policy with DESCRIBE and check its show and describe output.
			{
				Config: accconfig.FromModels(t, policyModel, packagesPoliciesModel),
				Check: assertThat(
					t,
					showOutputAssertions,
					resourceshowoutputassert.PackagesPoliciesDatasourceDescribeOutput(t, packagesPoliciesModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasLanguage("PYTHON").
						HasAllowlist("numpy").
						HasBlocklist("numpy==1.2.3").
						HasAdditionalCreationBlocklist("scipy").
						HasComment(comment),
				),
			},
			// Read the policy without DESCRIBE and check that the describe output is empty.
			{
				Config: accconfig.FromModels(t, policyModel, packagesPoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					showOutputAssertions,
					resourceshowoutputassert.PackagesPoliciesDatasourceDescribeOutput(t, packagesPoliciesModelWithoutDescribe.DatasourceReference()).IsAbsent(),
				),
			},
		},
	})
}

func TestAcc_PackagesPolicies_Filtering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())

	model1 := model.PackagesPolicyFromId("test1", id1)
	model2 := model.PackagesPolicyFromId("test2", id2)
	model3 := model.PackagesPolicyFromId("test3", id3)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeFirst := datasourcemodel.PackagesPolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.PackagesPolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefixWithoutDescribe := datasourcemodel.PackagesPolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.PackagesPolicies("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.PackagesPolicies("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.PackagesPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithDependsOn(dependsOn...)
	inDatabase := datasourcemodel.PackagesPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Filter by the exact name of one policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, likeFirst.DatasourceReference(), 1).
						HasName(id1.Name()),
				),
			},
			// Filter by a LIKE prefix in the database, and check that every item holds its own describe output.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "id", "packages_policies_read")),
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, likePrefix.DatasourceReference(), 3),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "packages_policies.0.show_output.0.name",
						likePrefix.DatasourceReference(), "packages_policies.0.describe_output.0.name",
					)),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "packages_policies.1.show_output.0.name",
						likePrefix.DatasourceReference(), "packages_policies.1.describe_output.0.name",
					)),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "packages_policies.2.show_output.0.name",
						likePrefix.DatasourceReference(), "packages_policies.2.describe_output.0.name",
					)),
				),
			},
			// Filter by the same prefix without DESCRIBE, and check that no item has describe output.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefixWithoutDescribe),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, likePrefixWithoutDescribe.DatasourceReference(), 3),
					resourceshowoutputassert.PackagesPoliciesDatasourceDescribeOutput(t, likePrefixWithoutDescribe.DatasourceReference()).IsAbsent(),
					resourceshowoutputassert.PackagesPoliciesDatasourceDescribeOutputOnIdx(t, likePrefixWithoutDescribe.DatasourceReference(), 1).IsAbsent(),
					resourceshowoutputassert.PackagesPoliciesDatasourceDescribeOutputOnIdx(t, likePrefixWithoutDescribe.DatasourceReference(), 2).IsAbsent(),
				),
			},
			// Filter by the prefix in the other case, because LIKE is case-insensitive.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, likeOtherCase.DatasourceReference(), 3),
				),
			},
			// Filter by the prefix in the whole account.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, inAccount.DatasourceReference(), 3),
				),
			},
			// Filter by STARTS WITH in one schema, which leaves out the policy in the second schema.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, inSchema.DatasourceReference(), 2),
				),
			},
			// Filter by STARTS WITH in the database, which includes both schemas.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inDatabase),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, inDatabase.DatasourceReference(), 3),
				),
			},
		},
	})
}

func TestAcc_PackagesPolicies_Limit(t *testing.T) {
	// The policies are alone in their schema, because Snowflake applies LIMIT before LIKE and STARTS WITH,
	// so the number of returned policies is deterministic only when every row in the schema matches.
	schema, schemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(schemaCleanup)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())
	id2 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, schema.ID())

	model1 := model.PackagesPolicyFromId("test1", id1)
	model2 := model.PackagesPolicyFromId("test2", id2)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference()}

	withLimit := datasourcemodel.PackagesPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(schema.ID()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	withLimitAboveCount := datasourcemodel.PackagesPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(schema.ID()).
		WithLimit(5).
		WithDependsOn(dependsOn...)
	// Snowflake ignores FROM in SHOW PACKAGES POLICIES, so it does not change the result.
	withLimitFrom := datasourcemodel.PackagesPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(schema.ID()).
		WithRowsAndFrom(1, id2.Name()).
		WithDependsOn(dependsOn...)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Limit the result to one policy out of two.
			{
				Config: accconfig.FromModels(t, model1, model2, withLimit),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, withLimit.DatasourceReference(), 1),
				),
			},
			// Use a limit that is higher than the number of policies.
			{
				Config: accconfig.FromModels(t, model1, model2, withLimitAboveCount),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, withLimitAboveCount.DatasourceReference(), 2),
				),
			},
			// Set limit.from, which Snowflake ignores.
			{
				Config: accconfig.FromModels(t, model1, model2, withLimitFrom),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, withLimitFrom.DatasourceReference(), 1),
				),
			},
		},
	})
}

func TestAcc_PackagesPolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			// Use an empty in block, which the schema rejects.
			{
				Config:      accconfig.FromModels(t, datasourcemodel.PackagesPolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_PackagesPolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	packagesPoliciesModel := datasourcemodel.PackagesPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Filter by a name that no policy has, and check that the result is empty.
			{
				Config: accconfig.FromModels(t, packagesPoliciesModel),
				Check: assertThat(
					t,
					resourceshowoutputassert.PackagesPoliciesDatasourceShowOutputWithCount(t, packagesPoliciesModel.DatasourceReference(), 0),
				),
			},
		},
	})
}
