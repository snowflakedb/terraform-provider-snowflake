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

func TestAcc_IngressPolicies_BasicUseCase_DifferentFiltering(t *testing.T) {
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

	model1 := model.IngressPolicyFromId("test1", id1, acchelpers.IngressPolicyAllowCorporateDefinition)
	model2 := model.IngressPolicyFromId("test2", id2, acchelpers.IngressPolicyAllowCorporateDefinition)
	model3 := model.IngressPolicyFromId("test3", id3, acchelpers.IngressPolicyAllowCorporateDefinition)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeFirst := datasourcemodel.IngressPolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.IngressPolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.IngressPolicies("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.IngressPolicies("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.IngressPolicies("test").
		WithInSchema(id1.SchemaId()).
		WithDependsOn(dependsOn...)
	startsWithInDatabase := datasourcemodel.IngressPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.IngressPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.IngressPolicies("test").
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
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeFirst.DatasourceReference(), "ingress_policies.#", "1")),
			},
			// LIKE with the prefix returns every policy in the database.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likePrefix.DatasourceReference(), "ingress_policies.#", "3")),
			},
			// LIKE is case-insensitive.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(likeOtherCase.DatasourceReference(), "ingress_policies.#", "3")),
			},
			// IN ACCOUNT with the prefix returns every policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inAccount.DatasourceReference(), "ingress_policies.#", "3")),
			},
			// IN SCHEMA returns only the policies of the first schema.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(inSchema.DatasourceReference(), "ingress_policies.#", "2")),
			},
			// STARTS WITH in the database returns every policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, startsWithInDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(startsWithInDatabase.DatasourceReference(), "ingress_policies.#", "3")),
			},
			// LIMIT returns one policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(withLimit.DatasourceReference(), "ingress_policies.#", "1")),
			},
			// Snowflake ignores FROM, so the result starts at the first name; this step fails once Snowflake applies FROM.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(withLimitFrom.DatasourceReference(), "ingress_policies.#", "1")),
					resourceshowoutputassert.IngressPoliciesDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(firstName),
				),
			},
		},
	})
}

func TestAcc_IngressPolicies_CompleteUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()
	policyModel := model.IngressPolicyFromId("test", id, acchelpers.IngressPolicyAllowCorporateDefinition).
		WithComment(comment)

	ingressPoliciesModel := datasourcemodel.IngressPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())
	ingressPoliciesModelWithoutDescribe := datasourcemodel.IngressPolicies("test").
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
				Config: accconfig.FromModels(t, policyModel, ingressPoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(ingressPoliciesModel.DatasourceReference(), "ingress_policies.#", "1")),
					resourceshowoutputassert.IngressPoliciesDatasourceShowOutput(t, ingressPoliciesModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasDatabaseName(id.DatabaseName()).
						HasSchemaName(id.SchemaName()).
						HasKind("INGRESS_POLICY").
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasOwnerRoleType("ROLE").
						HasOptions(""),
					resourceshowoutputassert.IngressPoliciesDatasourceDescribeOutput(t, ingressPoliciesModel.DatasourceReference()).
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasComment(comment).
						HasPolicyDefinition(acchelpers.IngressPolicyAllowCorporateDefinition),
				),
			},
			// With with_describe set to false, the read returns only the SHOW output.
			{
				Config: accconfig.FromModels(t, policyModel, ingressPoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(ingressPoliciesModelWithoutDescribe.DatasourceReference(), "ingress_policies.#", "1")),
					resourceshowoutputassert.IngressPoliciesDatasourceShowOutput(t, ingressPoliciesModelWithoutDescribe.DatasourceReference()).
						HasName(id.Name()).
						HasComment(comment),
					assert.Check(resource.TestCheckResourceAttr(ingressPoliciesModelWithoutDescribe.DatasourceReference(), "ingress_policies.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_IngressPolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// An empty in block is rejected.
			{
				Config:      accconfig.FromModels(t, datasourcemodel.IngressPolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_IngressPolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	ingressPoliciesModel := datasourcemodel.IngressPolicies("test").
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
				Config: accconfig.FromModels(t, ingressPoliciesModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ingressPoliciesModel.DatasourceReference(), "ingress_policies.#", "0")),
			},
		},
	})
}
