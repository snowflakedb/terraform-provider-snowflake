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

func TestAcc_DataMovementPolicies_BasicUseCase(t *testing.T) {
	// Snowflake upper-cases rule names in ENFORCE_RULES and ALERT_RULES, and the test database name has lower-case letters.
	rulesDatabase, rulesDatabaseCleanup := testClient().Database.CreateDatabase(t)
	t.Cleanup(rulesDatabaseCleanup)
	rulesSchema, rulesSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, rulesDatabase.ID())
	t.Cleanup(rulesSchemaCleanup)

	enforceRule, enforceRuleCleanup := testClient().DataMovementPolicy.CreateRuleInSchema(t, sdk.DataMovementRuleTypeCopyIntoExternalStage, rulesSchema.ID())
	t.Cleanup(enforceRuleCleanup)
	alertRule, alertRuleCleanup := testClient().DataMovementPolicy.CreateRuleInSchema(t, sdk.DataMovementRuleTypeProgrammaticFetch, rulesSchema.ID())
	t.Cleanup(alertRuleCleanup)

	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	policyModel := model.DataMovementPolicyFromId("test", id).
		WithEnforceRules(enforceRule).
		WithAlertRules(alertRule).
		WithComment(comment)

	dataMovementPoliciesModel := datasourcemodel.DataMovementPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	dataMovementPoliciesModelWithoutDescribe := datasourcemodel.DataMovementPolicies("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	showOutputAssertions := resourceshowoutputassert.DataMovementPoliciesDatasourceShowOutput(t, dataMovementPoliciesModel.DatasourceReference()).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("DATA_MOVEMENT_POLICY").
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
				Config: accconfig.FromModels(t, policyModel, dataMovementPoliciesModel),
				Check: assertThat(
					t,
					resourceshowoutputassert.DataMovementPoliciesDatasourceShowOutputWithCount(t, dataMovementPoliciesModel.DatasourceReference(), 1),
					showOutputAssertions,
					// DESCRIBE returns the rule names without database and schema.
					resourceshowoutputassert.DataMovementPoliciesDatasourceDescribeOutput(t, dataMovementPoliciesModel.DatasourceReference()).
						HasEnforceRules(enforceRule.Name()).
						HasAlertRules(alertRule.Name()).
						HasComment(comment),
				),
			},
			{
				Config: accconfig.FromModels(t, policyModel, dataMovementPoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					resourceshowoutputassert.DataMovementPoliciesDatasourceShowOutputWithCount(t, dataMovementPoliciesModelWithoutDescribe.DatasourceReference(), 1),
					showOutputAssertions,
					assert.Check(resource.TestCheckResourceAttr(dataMovementPoliciesModelWithoutDescribe.DatasourceReference(), "data_movement_policies.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_DataMovementPolicies_Filtering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())

	model1 := model.DataMovementPolicyFromId("test1", id1)
	model2 := model.DataMovementPolicyFromId("test2", id2)
	model3 := model.DataMovementPolicyFromId("test3", id3)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeFirst := datasourcemodel.DataMovementPolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.DataMovementPolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefixWithoutDescribe := datasourcemodel.DataMovementPolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.DataMovementPolicies("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.DataMovementPolicies("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.DataMovementPolicies("test").
		WithInSchema(id1.SchemaId()).
		WithStartsWith(prefix).
		WithDependsOn(dependsOn...)
	startsWithInDatabase := datasourcemodel.DataMovementPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.DataMovementPolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.DataMovementPolicies("test").
		WithInDatabase(id1.DatabaseId()).
		WithRowsAndFrom(2, prefix).
		WithDependsOn(dependsOn...)

	ref := likePrefix.DatasourceReference()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "1")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				// With more than one result, every item holds its own show and describe output.
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ref, "id", "data_movement_policies_read"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "3"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.0.describe_output.#", "1"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.1.describe_output.#", "1"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.2.describe_output.#", "1"),
				),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefixWithoutDescribe),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "3"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.0.describe_output.#", "0"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.1.describe_output.#", "0"),
					resource.TestCheckResourceAttr(ref, "data_movement_policies.2.describe_output.#", "0"),
				),
			},
			{
				// LIKE is case-insensitive.
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "2")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, startsWithInDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "3")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "1")),
			},
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "data_movement_policies.#", "2")),
			},
		},
	})
}

func TestAcc_DataMovementPolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, datasourcemodel.DataMovementPolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_DataMovementPolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	dataMovementPoliciesModel := datasourcemodel.DataMovementPolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config: accconfig.FromModels(t, dataMovementPoliciesModel),
				Check: assertThat(
					t,
					resourceshowoutputassert.DataMovementPoliciesDatasourceShowOutputWithCount(t, dataMovementPoliciesModel.DatasourceReference(), 0),
				),
			},
		},
	})
}
