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

const joinPolicyBodyRequired = "JOIN_CONSTRAINT(JOIN_REQUIRED => TRUE)"

func TestAcc_JoinPolicies_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	policyModel := model.JoinPolicy("test", id.DatabaseName(), id.SchemaName(), id.Name(), joinPolicyBodyRequired).
		WithComment(comment)

	joinPoliciesModel := datasourcemodel.JoinPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	joinPoliciesModelWithoutDescribe := datasourcemodel.JoinPolicies("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	showOutputAssertions := resourceshowoutputassert.JoinPoliciesDatasourceShowOutput(t, joinPoliciesModel.DatasourceReference()).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("JOIN_POLICY").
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
			{
				Config: accconfig.FromModels(t, policyModel, joinPoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(joinPoliciesModel.DatasourceReference(), "join_policies.#", "1")),
					showOutputAssertions,
					resourceshowoutputassert.JoinPoliciesDatasourceDescribeOutput(t, joinPoliciesModel.DatasourceReference()).
						HasName(id.Name()).
						HasSignature("()").
						HasReturnType("JOIN_CONSTRAINT").
						HasBody(joinPolicyBodyRequired),
				),
			},
			{
				Config: accconfig.FromModels(t, policyModel, joinPoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(joinPoliciesModelWithoutDescribe.DatasourceReference(), "join_policies.#", "1")),
					showOutputAssertions,
					assert.Check(resource.TestCheckResourceAttr(joinPoliciesModelWithoutDescribe.DatasourceReference(), "join_policies.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_JoinPolicies_Filtering(t *testing.T) {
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

	model1 := model.JoinPolicy("test1", id1.DatabaseName(), id1.SchemaName(), id1.Name(), joinPolicyBodyRequired)
	model2 := model.JoinPolicy("test2", id2.DatabaseName(), id2.SchemaName(), id2.Name(), joinPolicyBodyRequired)
	model3 := model.JoinPolicy("test3", id3.DatabaseName(), id3.SchemaName(), id3.Name(), joinPolicyBodyRequired)

	likeFirst := datasourcemodel.JoinPolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	likePrefix := datasourcemodel.JoinPolicies("test").
		WithLike(prefix+"%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	inSchema := datasourcemodel.JoinPolicies("test").
		WithInSchema(id1.SchemaId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	inDatabase := datasourcemodel.JoinPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	withLimit := datasourcemodel.JoinPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.JoinPolicies("test").
		WithLike(otherCasePrefix+"%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	inAccount := datasourcemodel.JoinPolicies("test").
		WithLike(prefix+"%").
		WithInAccount().
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	withLimitFrom := datasourcemodel.JoinPolicies("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithRowsAndFrom(1, secondName).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())
	likePrefixWithoutDescribe := datasourcemodel.JoinPolicies("test").
		WithLike(prefix+"%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeFirst.DatasourceReference(), "join_policies.#", "1")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				// With more than one result, every item holds its own show and describe output.
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "id", "join_policies_read")),
					assert.Check(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "join_policies.#", "3")),
					resourceshowoutputassert.JoinPoliciesDatasourceDescribeOutput(t, likePrefix.DatasourceReference()),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "join_policies.0.show_output.0.name",
						likePrefix.DatasourceReference(), "join_policies.0.describe_output.0.name",
					)),
					resourceshowoutputassert.JoinPoliciesDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), 1),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "join_policies.1.show_output.0.name",
						likePrefix.DatasourceReference(), "join_policies.1.describe_output.0.name",
					)),
					resourceshowoutputassert.JoinPoliciesDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), 2),
					assert.Check(resource.TestCheckResourceAttrPair(
						likePrefix.DatasourceReference(), "join_policies.2.show_output.0.name",
						likePrefix.DatasourceReference(), "join_policies.2.describe_output.0.name",
					)),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefixWithoutDescribe),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "join_policies.#", "3"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "join_policies.0.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "join_policies.1.describe_output.#", "0"),
					resource.TestCheckResourceAttr(likePrefixWithoutDescribe.DatasourceReference(), "join_policies.2.describe_output.#", "0"),
				),
			},
			{
				// LIKE is case-insensitive.
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "join_policies.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inAccount.DatasourceReference(), "join_policies.#", "3")),
			},
			{
				// Snowflake ignores FROM in SHOW JOIN POLICIES, so the result starts at the first name, not at secondName.
				// This step fails once Snowflake applies FROM.
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(withLimitFrom.DatasourceReference(), "join_policies.#", "1")),
					resourceshowoutputassert.JoinPoliciesDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(firstName),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchema.DatasourceReference(), "join_policies.#", "2")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inDatabase.DatasourceReference(), "join_policies.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(withLimit.DatasourceReference(), "join_policies.#", "1")),
			},
		},
	})
}

func TestAcc_JoinPolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, datasourcemodel.JoinPolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_JoinPolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	joinPoliciesModel := datasourcemodel.JoinPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, joinPoliciesModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(joinPoliciesModel.DatasourceReference(), "join_policies.#", "0")),
			},
		},
	})
}
